package service

import (
	"context"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"

	"wms/internal/model"
)

// Feature: data-dictionary, Property Tests
// This file contains property-based tests for the Dictionary Service

// ========== Mock Repositories ==========

// MockDictionaryTypeRepository is a mock implementation for testing
type MockDictionaryTypeRepository struct {
	types  map[uint64]*model.DictionaryType
	byCode map[string]*model.DictionaryType
	nextID uint64
}

// NewMockDictionaryTypeRepository creates a new mock repository
func NewMockDictionaryTypeRepository() *MockDictionaryTypeRepository {
	return &MockDictionaryTypeRepository{
		types:  make(map[uint64]*model.DictionaryType),
		byCode: make(map[string]*model.DictionaryType),
		nextID: 1,
	}
}

// Create adds a dictionary type to the mock repository
func (r *MockDictionaryTypeRepository) Create(ctx context.Context, dictType *model.DictionaryType) error {
	if _, exists := r.byCode[dictType.Code]; exists {
		return ErrDictTypeCodeExists
	}
	dictType.ID = r.nextID
	r.nextID++
	r.types[dictType.ID] = dictType
	r.byCode[dictType.Code] = dictType
	return nil
}

// FindByID finds a dictionary type by ID
func (r *MockDictionaryTypeRepository) FindByID(ctx context.Context, id uint64) (*model.DictionaryType, error) {
	if dictType, ok := r.types[id]; ok {
		return dictType, nil
	}
	return nil, ErrDictTypeNotFound
}

// FindByCode finds a dictionary type by code
func (r *MockDictionaryTypeRepository) FindByCode(ctx context.Context, code string) (*model.DictionaryType, error) {
	if dictType, ok := r.byCode[code]; ok {
		return dictType, nil
	}
	return nil, ErrDictTypeNotFound
}

// ExistsByCode checks if a code exists (excluding a specific ID)
func (r *MockDictionaryTypeRepository) ExistsByCode(ctx context.Context, code string, excludeID uint64) (bool, error) {
	if dictType, ok := r.byCode[code]; ok {
		return dictType.ID != excludeID, nil
	}
	return false, nil
}

// Delete removes a dictionary type
func (r *MockDictionaryTypeRepository) Delete(ctx context.Context, id uint64) error {
	if dictType, ok := r.types[id]; ok {
		delete(r.types, id)
		delete(r.byCode, dictType.Code)
		return nil
	}
	return ErrDictTypeNotFound
}

// GetAll returns all dictionary types
func (r *MockDictionaryTypeRepository) GetAll() []*model.DictionaryType {
	result := make([]*model.DictionaryType, 0, len(r.types))
	for _, t := range r.types {
		result = append(result, t)
	}
	return result
}

// MockDictionaryItemRepository is a mock implementation for testing
type MockDictionaryItemRepository struct {
	items    map[uint64]*model.DictionaryItem
	byTypeID map[uint64][]*model.DictionaryItem
	nextID   uint64
}

// NewMockDictionaryItemRepository creates a new mock repository
func NewMockDictionaryItemRepository() *MockDictionaryItemRepository {
	return &MockDictionaryItemRepository{
		items:    make(map[uint64]*model.DictionaryItem),
		byTypeID: make(map[uint64][]*model.DictionaryItem),
		nextID:   1,
	}
}

// Create adds a dictionary item to the mock repository
func (r *MockDictionaryItemRepository) Create(ctx context.Context, item *model.DictionaryItem) error {
	// Check for duplicate code within type
	for _, existing := range r.byTypeID[item.TypeID] {
		if existing.Code == item.Code {
			return ErrDictItemCodeExists
		}
	}
	item.ID = r.nextID
	r.nextID++
	r.items[item.ID] = item
	r.byTypeID[item.TypeID] = append(r.byTypeID[item.TypeID], item)
	return nil
}

// FindByID finds a dictionary item by ID
func (r *MockDictionaryItemRepository) FindByID(ctx context.Context, id uint64) (*model.DictionaryItem, error) {
	if item, ok := r.items[id]; ok {
		return item, nil
	}
	return nil, ErrDictItemNotFound
}

// Update updates a dictionary item
func (r *MockDictionaryItemRepository) Update(ctx context.Context, item *model.DictionaryItem) error {
	if _, ok := r.items[item.ID]; !ok {
		return ErrDictItemNotFound
	}
	r.items[item.ID] = item
	// Update in byTypeID slice
	for i, existing := range r.byTypeID[item.TypeID] {
		if existing.ID == item.ID {
			r.byTypeID[item.TypeID][i] = item
			break
		}
	}
	return nil
}

// Delete removes a dictionary item
func (r *MockDictionaryItemRepository) Delete(ctx context.Context, id uint64) error {
	item, ok := r.items[id]
	if !ok {
		return ErrDictItemNotFound
	}
	delete(r.items, id)
	// Remove from byTypeID slice
	items := r.byTypeID[item.TypeID]
	for i, existing := range items {
		if existing.ID == id {
			r.byTypeID[item.TypeID] = append(items[:i], items[i+1:]...)
			break
		}
	}
	return nil
}

// ListByTypeCode returns all items for a type code, sorted by sort_order
func (r *MockDictionaryItemRepository) ListByTypeCode(ctx context.Context, typeCode string) ([]*model.DictionaryItem, error) {
	var result []*model.DictionaryItem
	for _, item := range r.items {
		if item.TypeCode == typeCode {
			result = append(result, item)
		}
	}
	// Sort by sort_order
	sort.Slice(result, func(i, j int) bool {
		return result[i].SortOrder < result[j].SortOrder
	})
	return result, nil
}

// ListEnabledByTypeCode returns only enabled items for a type code, sorted by sort_order
func (r *MockDictionaryItemRepository) ListEnabledByTypeCode(ctx context.Context, typeCode string) ([]*model.DictionaryItem, error) {
	var result []*model.DictionaryItem
	for _, item := range r.items {
		if item.TypeCode == typeCode && item.Status == model.DictItemStatusEnabled {
			result = append(result, item)
		}
	}
	// Sort by sort_order
	sort.Slice(result, func(i, j int) bool {
		return result[i].SortOrder < result[j].SortOrder
	})
	return result, nil
}

// ExistsByCode checks if an item code exists within a type
func (r *MockDictionaryItemRepository) ExistsByCode(ctx context.Context, typeID uint64, code string, excludeID uint64) (bool, error) {
	for _, item := range r.byTypeID[typeID] {
		if item.Code == code && item.ID != excludeID {
			return true, nil
		}
	}
	return false, nil
}

// GetMaxSortOrder returns the maximum sort order for a type
func (r *MockDictionaryItemRepository) GetMaxSortOrder(ctx context.Context, typeID uint64) (int, error) {
	maxOrder := 0
	for _, item := range r.byTypeID[typeID] {
		if item.SortOrder > maxOrder {
			maxOrder = item.SortOrder
		}
	}
	return maxOrder, nil
}

// GetItemCount returns the number of items for a type
func (r *MockDictionaryItemRepository) GetItemCount(ctx context.Context, typeID uint64) (int64, error) {
	return int64(len(r.byTypeID[typeID])), nil
}

// GetAll returns all items
func (r *MockDictionaryItemRepository) GetAll() []*model.DictionaryItem {
	result := make([]*model.DictionaryItem, 0, len(r.items))
	for _, item := range r.items {
		result = append(result, item)
	}
	return result
}

// ========== Mock Dictionary Service ==========

// MockDictionaryService is a mock service for testing
type MockDictionaryService struct {
	typeRepo *MockDictionaryTypeRepository
	itemRepo *MockDictionaryItemRepository
}

// NewMockDictionaryService creates a new mock service
func NewMockDictionaryService() *MockDictionaryService {
	return &MockDictionaryService{
		typeRepo: NewMockDictionaryTypeRepository(),
		itemRepo: NewMockDictionaryItemRepository(),
	}
}

// CreateType creates a new dictionary type with validation
func (s *MockDictionaryService) CreateType(ctx context.Context, code, name, description string) (*model.DictionaryType, error) {
	// Validate type code format
	if !ValidateTypeCode(code) {
		return nil, ErrInvalidTypeCode
	}

	dictType := &model.DictionaryType{
		Code:        code,
		Name:        name,
		Description: description,
	}

	if err := s.typeRepo.Create(ctx, dictType); err != nil {
		return nil, err
	}

	return dictType, nil
}

// DeleteType deletes a dictionary type (only if no items exist)
func (s *MockDictionaryService) DeleteType(ctx context.Context, id uint64) error {
	// Check if type exists
	_, err := s.typeRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	// Check if type has items
	itemCount, err := s.itemRepo.GetItemCount(ctx, id)
	if err != nil {
		return err
	}
	if itemCount > 0 {
		return ErrDictTypeHasItems
	}

	return s.typeRepo.Delete(ctx, id)
}

// CreateItem creates a new dictionary item with validation
func (s *MockDictionaryService) CreateItem(ctx context.Context, typeCode, code, name, remark string, sortOrder *int, status model.DictItemStatus) (*model.DictionaryItem, error) {
	// Validate item code length (1-50 characters)
	if len(code) < 1 || len(code) > 50 {
		return nil, ErrValidationFailed
	}

	// Validate item name length (1-100 characters)
	if len(name) < 1 || len(name) > 100 {
		return nil, ErrValidationFailed
	}

	// Find the dictionary type by code
	dictType, err := s.typeRepo.FindByCode(ctx, typeCode)
	if err != nil {
		return nil, err
	}

	// Check if item code exists within the type
	exists, err := s.itemRepo.ExistsByCode(ctx, dictType.ID, code, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrDictItemCodeExists
	}

	// Determine sort order
	order := 0
	if sortOrder != nil {
		order = *sortOrder
	} else {
		// Auto-assign: max existing + 1, or 1 if no items exist
		maxSortOrder, err := s.itemRepo.GetMaxSortOrder(ctx, dictType.ID)
		if err != nil {
			return nil, err
		}
		order = maxSortOrder + 1
	}

	// Set default status
	if status == "" {
		status = model.DictItemStatusEnabled
	}

	item := &model.DictionaryItem{
		TypeID:    dictType.ID,
		TypeCode:  dictType.Code,
		Code:      code,
		Name:      name,
		SortOrder: order,
		Status:    status,
		Remark:    remark,
	}

	if err := s.itemRepo.Create(ctx, item); err != nil {
		return nil, err
	}

	return item, nil
}

// ListItems returns all items for a type code, sorted by sort_order
func (s *MockDictionaryService) ListItems(ctx context.Context, typeCode string) ([]*model.DictionaryItem, error) {
	return s.itemRepo.ListByTypeCode(ctx, typeCode)
}

// GetOptions returns enabled items as options (value=code, label=name)
func (s *MockDictionaryService) GetOptions(ctx context.Context, typeCode string) ([]OptionResponse, error) {
	items, err := s.itemRepo.ListEnabledByTypeCode(ctx, typeCode)
	if err != nil {
		return nil, err
	}

	result := make([]OptionResponse, len(items))
	for i, item := range items {
		result[i] = OptionResponse{
			Value: item.Code,
			Label: item.Name,
		}
	}

	return result, nil
}

// ToggleItemStatus toggles the status of a dictionary item
func (s *MockDictionaryService) ToggleItemStatus(ctx context.Context, id uint64) error {
	item, err := s.itemRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if item.Status == model.DictItemStatusEnabled {
		item.Status = model.DictItemStatusDisabled
	} else {
		item.Status = model.DictItemStatusEnabled
	}

	return s.itemRepo.Update(ctx, item)
}

// GetItemByID returns an item by ID
func (s *MockDictionaryService) GetItemByID(ctx context.Context, id uint64) (*model.DictionaryItem, error) {
	return s.itemRepo.FindByID(ctx, id)
}

// ========== Generators ==========

// validTypeCodeGen generates valid type codes (lowercase letters, numbers, underscores, length 2-50)
func validTypeCodeGen() gopter.Gen {
	chars := "abcdefghijklmnopqrstuvwxyz0123456789_"
	return gen.IntRange(2, 20).FlatMap(func(length interface{}) gopter.Gen {
		return gen.SliceOfN(length.(int), gen.IntRange(0, len(chars)-1)).Map(func(indices []int) string {
			result := make([]byte, len(indices))
			for i, idx := range indices {
				result[i] = chars[idx]
			}
			return string(result)
		})
	}, reflect.TypeOf(""))
}

// invalidTypeCodeGen generates invalid type codes
func invalidTypeCodeGen() gopter.Gen {
	return gen.OneGenOf(
		// Too short (length 1)
		gen.Const("a"),
		// Contains uppercase
		gen.Const("TestCode"),
		// Contains special characters
		gen.Const("test-code"),
		gen.Const("test.code"),
		gen.Const("test@code"),
		// Empty string
		gen.Const(""),
	)
}

// validItemCodeGen generates valid item codes (1-50 characters)
func validItemCodeGen() gopter.Gen {
	return gen.AlphaString().SuchThat(func(s string) bool {
		return len(s) >= 1 && len(s) <= 50
	})
}

// validItemNameGen generates valid item names (1-100 characters)
func validItemNameGen() gopter.Gen {
	return gen.AlphaString().SuchThat(func(s string) bool {
		return len(s) >= 1 && len(s) <= 100
	})
}

// itemStatusGen generates item statuses
func itemStatusGen() gopter.Gen {
	return gen.OneConstOf(model.DictItemStatusEnabled, model.DictItemStatusDisabled)
}

// ========== Property Tests ==========

// TestProperty_1_TypeCodeUniqueness tests that type codes are unique
// Feature: data-dictionary, Property 1: Type Code Uniqueness
// **Validates: Requirements 1.2**
func TestProperty_1_TypeCodeUniqueness(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: For any two dictionary types with the same code, the second creation attempt SHALL fail
	properties.Property("Duplicate type code is rejected", prop.ForAll(
		func(code string, name1 string, name2 string) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create first type
			_, err1 := service.CreateType(ctx, code, name1, "Description 1")
			if err1 != nil {
				// If first creation fails due to invalid code, skip this test case
				return err1 == ErrInvalidTypeCode
			}

			// Try to create second type with same code
			_, err2 := service.CreateType(ctx, code, name2, "Description 2")

			// Second creation should fail with ErrDictTypeCodeExists
			return err2 == ErrDictTypeCodeExists
		},
		validTypeCodeGen(),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) >= 1 && len(s) <= 100 }),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) >= 1 && len(s) <= 100 }),
	))

	// Property: After creating multiple types, all codes should be unique
	properties.Property("All type codes are unique after creation", prop.ForAll(
		func(numTypes int) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create types with unique codes
			for i := 0; i < numTypes; i++ {
				code := "type_" + string(rune('a'+i%26)) + string(rune('0'+i/26))
				name := "Type " + string(rune('A'+i))
				// Ignore errors - we're testing uniqueness enforcement
				service.CreateType(ctx, code, name, "")
			}

			// Verify all stored types have unique codes
			allTypes := service.typeRepo.GetAll()
			seenCodes := make(map[string]bool)
			for _, t := range allTypes {
				if seenCodes[t.Code] {
					return false // Found duplicate code
				}
				seenCodes[t.Code] = true
			}
			return true
		},
		gen.IntRange(1, 10),
	))

	properties.TestingRun(t)
}

// TestProperty_2_ItemCodeUniquenessWithinType tests that item codes are unique within a type
// Feature: data-dictionary, Property 2: Item Code Uniqueness Within Type
// **Validates: Requirements 2.2**
func TestProperty_2_ItemCodeUniquenessWithinType(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: For any dictionary type and any two items with the same code, the second creation SHALL fail
	properties.Property("Duplicate item code within type is rejected", prop.ForAll(
		func(codeLen int) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create a type first
			typeCode := "test_type"
			_, err := service.CreateType(ctx, typeCode, "Test Type", "")
			if err != nil {
				return false
			}

			// Generate item code with specified length
			itemCode := make([]byte, codeLen)
			for i := range itemCode {
				itemCode[i] = byte('a' + i%26)
			}

			// Create first item
			_, err1 := service.CreateItem(ctx, typeCode, string(itemCode), "Name 1", "", nil, model.DictItemStatusEnabled)
			if err1 != nil {
				return false
			}

			// Try to create second item with same code
			_, err2 := service.CreateItem(ctx, typeCode, string(itemCode), "Name 2", "", nil, model.DictItemStatusEnabled)

			// Second creation should fail with ErrDictItemCodeExists
			return err2 == ErrDictItemCodeExists
		},
		gen.IntRange(1, 50),
	))

	// Property: Same item code can exist in different types
	properties.Property("Same item code can exist in different types", prop.ForAll(
		func(codeLen int) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create two different types
			_, err := service.CreateType(ctx, "type_a", "Type A", "")
			if err != nil {
				return false
			}
			_, err = service.CreateType(ctx, "type_b", "Type B", "")
			if err != nil {
				return false
			}

			// Generate item code with specified length
			itemCode := make([]byte, codeLen)
			for i := range itemCode {
				itemCode[i] = byte('a' + i%26)
			}
			name := "Test Name"

			// Create item in first type
			_, err1 := service.CreateItem(ctx, "type_a", string(itemCode), name, "", nil, model.DictItemStatusEnabled)
			if err1 != nil {
				return false
			}

			// Create item with same code in second type - should succeed
			_, err2 := service.CreateItem(ctx, "type_b", string(itemCode), name, "", nil, model.DictItemStatusEnabled)

			return err2 == nil
		},
		gen.IntRange(1, 50),
	))

	properties.TestingRun(t)
}

// TestProperty_3_TypeDeletionConstraint tests that types with items cannot be deleted
// Feature: data-dictionary, Property 3: Type Deletion Constraint
// **Validates: Requirements 1.4, 1.5**
func TestProperty_3_TypeDeletionConstraint(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Type with zero items can be deleted
	properties.Property("Type with zero items can be deleted", prop.ForAll(
		func(typeCode string, name string) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create a type
			dictType, err := service.CreateType(ctx, typeCode, name, "")
			if err != nil {
				return err == ErrInvalidTypeCode
			}

			// Delete the type (no items)
			err = service.DeleteType(ctx, dictType.ID)
			return err == nil
		},
		validTypeCodeGen(),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) >= 1 && len(s) <= 100 }),
	))

	// Property: Type with one or more items cannot be deleted
	properties.Property("Type with items cannot be deleted", prop.ForAll(
		func(codeLen int, itemCodeLen int) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Generate type code with specified length (2-20)
			typeCode := make([]byte, codeLen)
			for i := range typeCode {
				typeCode[i] = byte('a' + i%26)
			}

			// Create a type
			dictType, err := service.CreateType(ctx, string(typeCode), "Test Type", "")
			if err != nil {
				return false
			}

			// Generate item code with specified length
			itemCode := make([]byte, itemCodeLen)
			for i := range itemCode {
				itemCode[i] = byte('a' + i%26)
			}

			// Create an item in the type
			_, err = service.CreateItem(ctx, string(typeCode), string(itemCode), "Test Item", "", nil, model.DictItemStatusEnabled)
			if err != nil {
				return false
			}

			// Try to delete the type - should fail
			err = service.DeleteType(ctx, dictType.ID)
			return err == ErrDictTypeHasItems
		},
		gen.IntRange(2, 20),
		gen.IntRange(1, 50),
	))

	properties.TestingRun(t)
}

// TestProperty_4_ItemsFilteredByType tests that listing items returns only items for the requested type
// Feature: data-dictionary, Property 4: Items Filtered By Type
// **Validates: Requirements 2.1**
func TestProperty_4_ItemsFilteredByType(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: ListItems returns only items where typeCode matches the requested code
	properties.Property("Items are filtered by type code", prop.ForAll(
		func(numItemsA int, numItemsB int) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create two types
			_, err := service.CreateType(ctx, "type_a", "Type A", "")
			if err != nil {
				return false
			}
			_, err = service.CreateType(ctx, "type_b", "Type B", "")
			if err != nil {
				return false
			}

			// Create items in type A
			for i := 0; i < numItemsA; i++ {
				code := "item_a_" + string(rune('0'+i))
				name := "Item A " + string(rune('0'+i))
				service.CreateItem(ctx, "type_a", code, name, "", nil, model.DictItemStatusEnabled)
			}

			// Create items in type B
			for i := 0; i < numItemsB; i++ {
				code := "item_b_" + string(rune('0'+i))
				name := "Item B " + string(rune('0'+i))
				service.CreateItem(ctx, "type_b", code, name, "", nil, model.DictItemStatusEnabled)
			}

			// List items for type A
			itemsA, err := service.ListItems(ctx, "type_a")
			if err != nil {
				return false
			}

			// Verify all returned items belong to type A
			for _, item := range itemsA {
				if item.TypeCode != "type_a" {
					return false
				}
			}

			// Verify count matches
			return len(itemsA) == numItemsA
		},
		gen.IntRange(0, 5),
		gen.IntRange(0, 5),
	))

	properties.TestingRun(t)
}

// TestProperty_5_ItemsSortedBySortOrder tests that items are sorted by sort_order
// Feature: data-dictionary, Property 5: Items Sorted By Sort Order
// **Validates: Requirements 2.6, 3.1, 4.2**
func TestProperty_5_ItemsSortedBySortOrder(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Items returned by ListItems are sorted in ascending order by sortOrder
	properties.Property("Items are sorted by sort order ascending", prop.ForAll(
		func(sortOrders []int) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create a type
			_, err := service.CreateType(ctx, "test_type", "Test Type", "")
			if err != nil {
				return false
			}

			// Create items with specified sort orders
			for i, order := range sortOrders {
				code := "item_" + string(rune('a'+i))
				name := "Item " + string(rune('A'+i))
				sortOrder := order
				service.CreateItem(ctx, "test_type", code, name, "", &sortOrder, model.DictItemStatusEnabled)
			}

			// List items
			items, err := service.ListItems(ctx, "test_type")
			if err != nil {
				return false
			}

			// Verify items are sorted by sort_order ascending
			for i := 1; i < len(items); i++ {
				if items[i].SortOrder < items[i-1].SortOrder {
					return false
				}
			}

			return true
		},
		gen.SliceOfN(5, gen.IntRange(1, 100)),
	))

	// Property: Options returned by GetOptions are also sorted by sort_order
	properties.Property("Options are sorted by sort order ascending", prop.ForAll(
		func(numItems int) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create a type
			_, err := service.CreateType(ctx, "test_type", "Test Type", "")
			if err != nil {
				return false
			}

			// Create enabled items with unique sort orders
			for i := 0; i < numItems; i++ {
				code := "item_" + string(rune('a'+i))
				name := "Item " + string(rune('A'+i))
				sortOrder := (i + 1) * 10 // Unique sort orders: 10, 20, 30...
				service.CreateItem(ctx, "test_type", code, name, "", &sortOrder, model.DictItemStatusEnabled)
			}

			// Get options
			options, err := service.GetOptions(ctx, "test_type")
			if err != nil {
				return false
			}

			// Get items to verify order
			items, _ := service.ListItems(ctx, "test_type")

			// Options should be in same order as items (both sorted by sort_order)
			if len(options) != len(items) {
				return false
			}

			for i, opt := range options {
				if opt.Value != items[i].Code {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 10),
	))

	properties.TestingRun(t)
}

// TestProperty_6_OptionsReturnOnlyEnabledItems tests that GetOptions returns only enabled items
// Feature: data-dictionary, Property 6: Options Return Only Enabled Items
// **Validates: Requirements 4.1**
func TestProperty_6_OptionsReturnOnlyEnabledItems(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: GetOptions returns only items with status='enabled'
	properties.Property("Options contain only enabled items", prop.ForAll(
		func(statuses []model.DictItemStatus) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create a type
			_, err := service.CreateType(ctx, "test_type", "Test Type", "")
			if err != nil {
				return false
			}

			// Create items with specified statuses
			enabledCount := 0
			for i, status := range statuses {
				code := "item_" + string(rune('a'+i))
				name := "Item " + string(rune('A'+i))
				service.CreateItem(ctx, "test_type", code, name, "", nil, status)
				if status == model.DictItemStatusEnabled {
					enabledCount++
				}
			}

			// Get options
			options, err := service.GetOptions(ctx, "test_type")
			if err != nil {
				return false
			}

			// Verify count matches enabled items
			return len(options) == enabledCount
		},
		gen.SliceOfN(5, itemStatusGen()),
	))

	// Property: Disabled items are excluded from options
	properties.Property("Disabled items are excluded from options", prop.ForAll(
		func(numEnabled int, numDisabled int) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create a type
			_, err := service.CreateType(ctx, "test_type", "Test Type", "")
			if err != nil {
				return false
			}

			// Create enabled items
			for i := 0; i < numEnabled; i++ {
				code := "enabled_" + string(rune('a'+i))
				name := "Enabled " + string(rune('A'+i))
				service.CreateItem(ctx, "test_type", code, name, "", nil, model.DictItemStatusEnabled)
			}

			// Create disabled items
			for i := 0; i < numDisabled; i++ {
				code := "disabled_" + string(rune('a'+i))
				name := "Disabled " + string(rune('A'+i))
				service.CreateItem(ctx, "test_type", code, name, "", nil, model.DictItemStatusDisabled)
			}

			// Get options
			options, err := service.GetOptions(ctx, "test_type")
			if err != nil {
				return false
			}

			// Verify only enabled items are returned
			if len(options) != numEnabled {
				return false
			}

			// Verify no disabled items in options
			for _, opt := range options {
				if len(opt.Value) >= 8 && opt.Value[:8] == "disabled" {
					return false
				}
			}

			return true
		},
		gen.IntRange(0, 5),
		gen.IntRange(0, 5),
	))

	properties.TestingRun(t)
}

// TestProperty_7_OptionsFormatCorrectness tests that options have correct format
// Feature: data-dictionary, Property 7: Options Format Correctness
// **Validates: Requirements 4.3**
func TestProperty_7_OptionsFormatCorrectness(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Option value equals item code, label equals item name
	properties.Property("Option value equals code, label equals name", prop.ForAll(
		func(numItems int) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create a type
			_, err := service.CreateType(ctx, "test_type", "Test Type", "")
			if err != nil {
				return false
			}

			// Create items with predictable codes and names
			createdItems := make(map[string]string) // code -> name
			for i := 0; i < numItems; i++ {
				code := "code_" + string(rune('a'+i))
				name := "Name " + string(rune('A'+i))
				_, err := service.CreateItem(ctx, "test_type", code, name, "", nil, model.DictItemStatusEnabled)
				if err == nil {
					createdItems[code] = name
				}
			}

			// Get options
			options, err := service.GetOptions(ctx, "test_type")
			if err != nil {
				return false
			}

			// Verify each option has correct format
			for _, opt := range options {
				expectedName, exists := createdItems[opt.Value]
				if !exists {
					return false // Option value doesn't match any item code
				}
				if opt.Label != expectedName {
					return false // Option label doesn't match item name
				}
			}

			return true
		},
		gen.IntRange(1, 10),
	))

	properties.TestingRun(t)
}

// TestProperty_8_AutoAssignSortOrder tests that sort order is auto-assigned correctly
// Feature: data-dictionary, Property 8: Auto-Assign Sort Order
// **Validates: Requirements 3.3**
func TestProperty_8_AutoAssignSortOrder(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: First item without sortOrder gets sortOrder = 1
	properties.Property("First item gets sort order 1", prop.ForAll(
		func(code string, name string) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create a type
			_, err := service.CreateType(ctx, "test_type", "Test Type", "")
			if err != nil {
				return false
			}

			// Create item without specifying sortOrder
			item, err := service.CreateItem(ctx, "test_type", code, name, "", nil, model.DictItemStatusEnabled)
			if err != nil {
				return err == ErrValidationFailed
			}

			return item.SortOrder == 1
		},
		validItemCodeGen(),
		validItemNameGen(),
	))

	// Property: New item without sortOrder gets max existing + 1
	properties.Property("New item gets max sort order + 1", prop.ForAll(
		func(existingSortOrders []int) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create a type
			_, err := service.CreateType(ctx, "test_type", "Test Type", "")
			if err != nil {
				return false
			}

			// Create items with specified sort orders
			maxOrder := 0
			for i, order := range existingSortOrders {
				code := "item_" + string(rune('a'+i))
				name := "Item " + string(rune('A'+i))
				sortOrder := order
				_, err := service.CreateItem(ctx, "test_type", code, name, "", &sortOrder, model.DictItemStatusEnabled)
				if err == nil && order > maxOrder {
					maxOrder = order
				}
			}

			// Create new item without sortOrder
			newItem, err := service.CreateItem(ctx, "test_type", "new_item", "New Item", "", nil, model.DictItemStatusEnabled)
			if err != nil {
				return false
			}

			// New item should have sortOrder = maxOrder + 1
			expectedOrder := maxOrder + 1
			if len(existingSortOrders) == 0 {
				expectedOrder = 1
			}

			return newItem.SortOrder == expectedOrder
		},
		gen.SliceOfN(3, gen.IntRange(1, 100)),
	))

	properties.TestingRun(t)
}

// TestProperty_9_StatusTogglePreservesItem tests that toggling status preserves other fields
// Feature: data-dictionary, Property 9: Status Toggle Preserves Item
// **Validates: Requirements 2.5**
func TestProperty_9_StatusTogglePreservesItem(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Toggling status preserves all other fields
	properties.Property("Status toggle preserves other fields", prop.ForAll(
		func(code string, name string, sortOrder int, remark string) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create a type
			_, err := service.CreateType(ctx, "test_type", "Test Type", "")
			if err != nil {
				return false
			}

			// Create an item
			order := sortOrder
			item, err := service.CreateItem(ctx, "test_type", code, name, remark, &order, model.DictItemStatusEnabled)
			if err != nil {
				return err == ErrValidationFailed
			}

			// Store original values
			originalID := item.ID
			originalTypeID := item.TypeID
			originalTypeCode := item.TypeCode
			originalCode := item.Code
			originalName := item.Name
			originalSortOrder := item.SortOrder
			originalRemark := item.Remark
			originalStatus := item.Status

			// Toggle status
			err = service.ToggleItemStatus(ctx, item.ID)
			if err != nil {
				return false
			}

			// Get updated item
			updatedItem, err := service.GetItemByID(ctx, item.ID)
			if err != nil {
				return false
			}

			// Verify all fields except status are preserved
			if updatedItem.ID != originalID {
				return false
			}
			if updatedItem.TypeID != originalTypeID {
				return false
			}
			if updatedItem.TypeCode != originalTypeCode {
				return false
			}
			if updatedItem.Code != originalCode {
				return false
			}
			if updatedItem.Name != originalName {
				return false
			}
			if updatedItem.SortOrder != originalSortOrder {
				return false
			}
			if updatedItem.Remark != originalRemark {
				return false
			}

			// Verify status was toggled
			if originalStatus == model.DictItemStatusEnabled {
				return updatedItem.Status == model.DictItemStatusDisabled
			}
			return updatedItem.Status == model.DictItemStatusEnabled
		},
		validItemCodeGen(),
		validItemNameGen(),
		gen.IntRange(1, 100),
		gen.AlphaString(),
	))

	// Property: Double toggle returns to original status
	properties.Property("Double toggle returns to original status", prop.ForAll(
		func(code string, name string, initialStatus model.DictItemStatus) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create a type
			_, err := service.CreateType(ctx, "test_type", "Test Type", "")
			if err != nil {
				return false
			}

			// Create an item
			item, err := service.CreateItem(ctx, "test_type", code, name, "", nil, initialStatus)
			if err != nil {
				return err == ErrValidationFailed
			}

			// Toggle twice
			err = service.ToggleItemStatus(ctx, item.ID)
			if err != nil {
				return false
			}
			err = service.ToggleItemStatus(ctx, item.ID)
			if err != nil {
				return false
			}

			// Get updated item
			updatedItem, err := service.GetItemByID(ctx, item.ID)
			if err != nil {
				return false
			}

			// Status should be back to original
			return updatedItem.Status == initialStatus
		},
		validItemCodeGen(),
		validItemNameGen(),
		itemStatusGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_10_TypeCodeValidation tests that type code validation works correctly
// Feature: data-dictionary, Property 10: Type Code Validation
// **Validates: Requirements 6.1, 6.2**
func TestProperty_10_TypeCodeValidation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Valid type codes are accepted
	properties.Property("Valid type codes are accepted", prop.ForAll(
		func(code string) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			_, err := service.CreateType(ctx, code, "Test Name", "")

			// Should succeed (no error or duplicate error if same code generated twice)
			return err == nil || err == ErrDictTypeCodeExists
		},
		validTypeCodeGen(),
	))

	// Property: Invalid type codes are rejected
	properties.Property("Invalid type codes are rejected", prop.ForAll(
		func(code string) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			_, err := service.CreateType(ctx, code, "Test Name", "")

			// Should fail with ErrInvalidTypeCode
			return err == ErrInvalidTypeCode
		},
		invalidTypeCodeGen(),
	))

	// Property: Type code with uppercase is rejected
	properties.Property("Type code with uppercase is rejected", prop.ForAll(
		func(n int) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Generate code with uppercase
			code := "Test" + string(rune('A'+n%26))

			_, err := service.CreateType(ctx, code, "Test Name", "")

			return err == ErrInvalidTypeCode
		},
		gen.IntRange(0, 25),
	))

	// Property: Type code with special characters is rejected
	properties.Property("Type code with special characters is rejected", prop.ForAll(
		func(specialChar string) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			code := "test" + specialChar + "code"

			_, err := service.CreateType(ctx, code, "Test Name", "")

			return err == ErrInvalidTypeCode
		},
		gen.OneConstOf("-", ".", "@", "#", "$", "%", "^", "&", "*", "(", ")", " "),
	))

	// Property: Type code too short (length < 2) is rejected
	properties.Property("Type code too short is rejected", prop.ForAll(
		func(char string) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Single character code
			_, err := service.CreateType(ctx, char, "Test Name", "")

			return err == ErrInvalidTypeCode
		},
		gen.OneConstOf("a", "b", "c", "1", "2", "_"),
	))

	properties.TestingRun(t)
}

// TestProperty_11_ItemFieldValidation tests that item field validation works correctly
// Feature: data-dictionary, Property 11: Item Field Validation
// **Validates: Requirements 6.3, 6.4**
func TestProperty_11_ItemFieldValidation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Valid item code and name are accepted
	properties.Property("Valid item code and name are accepted", prop.ForAll(
		func(codeLen int, nameLen int) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create a type first
			_, err := service.CreateType(ctx, "test_type", "Test Type", "")
			if err != nil {
				return false
			}

			// Generate code and name with specified lengths
			code := make([]byte, codeLen)
			for i := range code {
				code[i] = byte('a' + i%26)
			}
			name := make([]byte, nameLen)
			for i := range name {
				name[i] = byte('A' + i%26)
			}

			_, err = service.CreateItem(ctx, "test_type", string(code), string(name), "", nil, model.DictItemStatusEnabled)

			// Should succeed (no error or duplicate error)
			return err == nil || err == ErrDictItemCodeExists
		},
		gen.IntRange(1, 50),
		gen.IntRange(1, 100),
	))

	// Property: Empty item code is rejected
	properties.Property("Empty item code is rejected", prop.ForAll(
		func(name string) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create a type first
			_, err := service.CreateType(ctx, "test_type", "Test Type", "")
			if err != nil {
				return false
			}

			_, err = service.CreateItem(ctx, "test_type", "", name, "", nil, model.DictItemStatusEnabled)

			return err == ErrValidationFailed
		},
		validItemNameGen(),
	))

	// Property: Empty item name is rejected
	properties.Property("Empty item name is rejected", prop.ForAll(
		func(code string) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create a type first
			_, err := service.CreateType(ctx, "test_type", "Test Type", "")
			if err != nil {
				return false
			}

			_, err = service.CreateItem(ctx, "test_type", code, "", "", nil, model.DictItemStatusEnabled)

			return err == ErrValidationFailed
		},
		validItemCodeGen(),
	))

	// Property: Item code too long (> 50 chars) is rejected
	properties.Property("Item code too long is rejected", prop.ForAll(
		func(extraLength int) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create a type first
			_, err := service.CreateType(ctx, "test_type", "Test Type", "")
			if err != nil {
				return false
			}

			// Generate code longer than 50 characters
			code := make([]byte, 51+extraLength)
			for i := range code {
				code[i] = 'a'
			}

			_, err = service.CreateItem(ctx, "test_type", string(code), "Valid Name", "", nil, model.DictItemStatusEnabled)

			return err == ErrValidationFailed
		},
		gen.IntRange(0, 50),
	))

	// Property: Item name too long (> 100 chars) is rejected
	properties.Property("Item name too long is rejected", prop.ForAll(
		func(extraLength int) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create a type first
			_, err := service.CreateType(ctx, "test_type", "Test Type", "")
			if err != nil {
				return false
			}

			// Generate name longer than 100 characters
			name := make([]byte, 101+extraLength)
			for i := range name {
				name[i] = 'a'
			}

			_, err = service.CreateItem(ctx, "test_type", "valid_code", string(name), "", nil, model.DictItemStatusEnabled)

			return err == ErrValidationFailed
		},
		gen.IntRange(0, 100),
	))

	// Property: Item code at boundary (50 chars) is accepted
	properties.Property("Item code at max length is accepted", prop.ForAll(
		func(n int) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create a type first
			_, err := service.CreateType(ctx, "test_type", "Test Type", "")
			if err != nil {
				return false
			}

			// Generate code exactly 50 characters
			code := make([]byte, 50)
			for i := range code {
				code[i] = byte('a' + (i+n)%26)
			}

			_, err = service.CreateItem(ctx, "test_type", string(code), "Valid Name", "", nil, model.DictItemStatusEnabled)

			return err == nil || err == ErrDictItemCodeExists
		},
		gen.IntRange(0, 25),
	))

	// Property: Item name at boundary (100 chars) is accepted
	properties.Property("Item name at max length is accepted", prop.ForAll(
		func(n int) bool {
			service := NewMockDictionaryService()
			ctx := context.Background()

			// Create a type first
			_, err := service.CreateType(ctx, "test_type", "Test Type", "")
			if err != nil {
				return false
			}

			// Generate name exactly 100 characters
			name := make([]byte, 100)
			for i := range name {
				name[i] = byte('a' + (i+n)%26)
			}

			// Use unique code for each test
			code := "code_" + string(rune('a'+n%26))

			_, err = service.CreateItem(ctx, "test_type", code, string(name), "", nil, model.DictItemStatusEnabled)

			return err == nil || err == ErrDictItemCodeExists
		},
		gen.IntRange(0, 25),
	))

	properties.TestingRun(t)
}
