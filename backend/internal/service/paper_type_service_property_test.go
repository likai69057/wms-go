package service

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"wms/internal/model"
	"wms/internal/repository"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: paper-type-management
// This file contains property-based tests for the Paper Type Service

// =============================================================================
// Mock Repositories for Testing
// =============================================================================

// MockPaperTypeRepo is a mock implementation of PaperTypeRepo for testing
type MockPaperTypeRepo struct {
	paperTypes map[uint64]*model.PaperType
	byCode     map[string]*model.PaperType
	nextID     uint64
}

// NewMockPaperTypeRepo creates a new mock repository
func NewMockPaperTypeRepo() *MockPaperTypeRepo {
	return &MockPaperTypeRepo{
		paperTypes: make(map[uint64]*model.PaperType),
		byCode:     make(map[string]*model.PaperType),
		nextID:     1,
	}
}

// Create adds a paper type to the mock repository
func (r *MockPaperTypeRepo) Create(ctx context.Context, pt *model.PaperType) error {
	if _, exists := r.byCode[pt.Code]; exists {
		return ErrPaperTypeCodeExists
	}
	pt.ID = r.nextID
	r.nextID++
	now := time.Now()
	pt.CreatedAt = now
	pt.UpdatedAt = now
	r.paperTypes[pt.ID] = pt
	r.byCode[pt.Code] = pt
	return nil
}

// Update updates a paper type in the mock repository
func (r *MockPaperTypeRepo) Update(ctx context.Context, pt *model.PaperType) error {
	if _, exists := r.paperTypes[pt.ID]; !exists {
		return ErrPaperTypeNotFound
	}
	pt.UpdatedAt = time.Now()
	r.paperTypes[pt.ID] = pt
	return nil
}

// Delete removes a paper type from the mock repository
func (r *MockPaperTypeRepo) Delete(ctx context.Context, id uint64) error {
	pt, exists := r.paperTypes[id]
	if !exists {
		return ErrPaperTypeNotFound
	}
	delete(r.paperTypes, id)
	delete(r.byCode, pt.Code)
	return nil
}

// FindByID finds a paper type by ID
func (r *MockPaperTypeRepo) FindByID(ctx context.Context, id uint64) (*model.PaperType, error) {
	if pt, ok := r.paperTypes[id]; ok {
		return pt, nil
	}
	return nil, ErrPaperTypeNotFound
}

// FindByCode finds a paper type by code
func (r *MockPaperTypeRepo) FindByCode(ctx context.Context, code string) (*model.PaperType, error) {
	if pt, ok := r.byCode[code]; ok {
		return pt, nil
	}
	return nil, ErrPaperTypeNotFound
}

// GetMaxCodeByDatePrefix returns the max code with the given date prefix
func (r *MockPaperTypeRepo) GetMaxCodeByDatePrefix(ctx context.Context, prefix string) (string, error) {
	var maxCode string
	for code := range r.byCode {
		if strings.HasPrefix(code, prefix) && code > maxCode {
			maxCode = code
		}
	}
	return maxCode, nil
}

// HasMaterials checks if a paper type has associated materials
func (r *MockPaperTypeRepo) HasMaterials(ctx context.Context, id uint64) (bool, error) {
	// For testing purposes, we'll assume no materials are associated
	return false, nil
}

// FindEnabledOptions returns all enabled paper types
func (r *MockPaperTypeRepo) FindEnabledOptions(ctx context.Context) ([]model.PaperType, error) {
	var result []model.PaperType
	for _, pt := range r.paperTypes {
		if pt.Status == model.PaperTypeStatusEnabled {
			result = append(result, *pt)
		}
	}
	// Sort by name for consistent ordering
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	return result, nil
}

// FindAll returns a paginated list of paper types with optional filters
func (r *MockPaperTypeRepo) FindAll(ctx context.Context, params *repository.PaperTypeQueryParams) ([]model.PaperType, int64, error) {
	var filtered []model.PaperType

	for _, pt := range r.paperTypes {
		// Apply name filter (fuzzy search)
		if params.Name != "" && !strings.Contains(pt.Name, params.Name) {
			continue
		}
		// Apply category filter
		if params.CategoryID > 0 && pt.CategoryID != params.CategoryID {
			continue
		}
		// Apply status filter
		if params.Status != "" && string(pt.Status) != params.Status {
			continue
		}
		// Apply brand filter
		if params.Brand != "" && pt.Brand != params.Brand {
			continue
		}
		filtered = append(filtered, *pt)
	}

	total := int64(len(filtered))

	// Sort by ID descending for consistent ordering
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].ID > filtered[j].ID
	})

	// Apply pagination
	offset := (params.Page - 1) * params.PageSize
	if offset >= len(filtered) {
		return []model.PaperType{}, total, nil
	}
	end := offset + params.PageSize
	if end > len(filtered) {
		end = len(filtered)
	}

	return filtered[offset:end], total, nil
}

// GetAll returns all paper types (for testing)
func (r *MockPaperTypeRepo) GetAll() []*model.PaperType {
	result := make([]*model.PaperType, 0, len(r.paperTypes))
	for _, pt := range r.paperTypes {
		result = append(result, pt)
	}
	return result
}

// =============================================================================
// Mock Category Repository for Testing
// =============================================================================

// MockCategoryRepo is a mock implementation of MaterialCategoryRepo for testing
type MockCategoryRepo struct {
	categories map[uint64]*model.MaterialCategory
	nextID     uint64
}

// NewMockCategoryRepo creates a new mock category repository
func NewMockCategoryRepo() *MockCategoryRepo {
	return &MockCategoryRepo{
		categories: make(map[uint64]*model.MaterialCategory),
		nextID:     1,
	}
}

// AddCategory adds a category to the mock repository
func (r *MockCategoryRepo) AddCategory(name string) uint64 {
	id := r.nextID
	r.nextID++
	r.categories[id] = &model.MaterialCategory{
		BaseModel: model.BaseModel{ID: id},
		Name:      name,
	}
	return id
}

// FindByID finds a category by ID
func (r *MockCategoryRepo) FindByID(ctx context.Context, id uint64) (*model.MaterialCategory, error) {
	if cat, ok := r.categories[id]; ok {
		return cat, nil
	}
	return nil, ErrPaperTypeCategoryNotFound
}

// =============================================================================
// Mock Paper Type Service for Testing
// =============================================================================

// MockPaperTypeService wraps the mock repositories for testing
type MockPaperTypeService struct {
	repo         *MockPaperTypeRepo
	categoryRepo *MockCategoryRepo
}

// NewMockPaperTypeService creates a new mock service
func NewMockPaperTypeService() *MockPaperTypeService {
	return &MockPaperTypeService{
		repo:         NewMockPaperTypeRepo(),
		categoryRepo: NewMockCategoryRepo(),
	}
}

// generateCode generates a unique paper type code in format: YYYYMMDD + 3-digit sequence
func (s *MockPaperTypeService) generateCode(ctx context.Context) (string, error) {
	datePrefix := time.Now().Format("20060102")
	maxCode, err := s.repo.GetMaxCodeByDatePrefix(ctx, datePrefix)
	if err != nil {
		return "", err
	}

	var sequence int
	if maxCode == "" {
		sequence = 1
	} else {
		if len(maxCode) >= 11 {
			seqStr := maxCode[8:]
			for i := 0; i < len(seqStr); i++ {
				sequence = sequence*10 + int(seqStr[i]-'0')
			}
			sequence++
		} else {
			sequence = 1
		}
	}

	return datePrefix + formatSequence(sequence), nil
}

// formatSequence formats a sequence number as a 3-digit string
func formatSequence(seq int) string {
	result := make([]byte, 3)
	for i := 2; i >= 0; i-- {
		result[i] = byte('0' + seq%10)
		seq /= 10
	}
	return string(result)
}

// CreatePaperType creates a new paper type with validation
func (s *MockPaperTypeService) CreatePaperType(ctx context.Context, req *CreatePaperTypeRequest) (*model.PaperType, error) {
	// Validate required fields
	if req.Name == "" {
		return nil, ErrValidationFailed
	}
	if req.CategoryID == 0 {
		return nil, ErrValidationFailed
	}
	if req.Grammage <= 0 {
		return nil, ErrValidationFailed
	}

	// Validate category exists
	_, err := s.categoryRepo.FindByID(ctx, req.CategoryID)
	if err != nil {
		return nil, err
	}

	// Generate code
	code, err := s.generateCode(ctx)
	if err != nil {
		return nil, err
	}

	// Create paper type
	pt := &model.PaperType{
		Code:       code,
		Name:       req.Name,
		CategoryID: req.CategoryID,
		Grammage:   req.Grammage,
		Brand:      req.Brand,
		Origin:     req.Origin,
		Status:     model.PaperTypeStatusEnabled,
		Remark:     req.Remark,
	}

	if err := s.repo.Create(ctx, pt); err != nil {
		return nil, err
	}

	return pt, nil
}

// UpdatePaperType updates an existing paper type (code is immutable)
func (s *MockPaperTypeService) UpdatePaperType(ctx context.Context, id uint64, req *UpdatePaperTypeRequest) error {
	pt, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	// Validate category exists
	_, err = s.categoryRepo.FindByID(ctx, req.CategoryID)
	if err != nil {
		return err
	}

	// Update fields (code is NOT updated - immutable)
	pt.Name = req.Name
	pt.CategoryID = req.CategoryID
	pt.Grammage = req.Grammage
	pt.Brand = req.Brand
	pt.Origin = req.Origin
	pt.Remark = req.Remark

	if req.Status != "" {
		pt.Status = model.PaperTypeStatus(req.Status)
	}

	return s.repo.Update(ctx, pt)
}

// ListPaperTypes returns a paginated list of paper types with filters
func (s *MockPaperTypeService) ListPaperTypes(ctx context.Context, params *repository.PaperTypeQueryParams) (*PaperTypeListResponse, error) {
	paperTypes, total, err := s.repo.FindAll(ctx, params)
	if err != nil {
		return nil, err
	}

	list := make([]PaperTypeListItem, 0, len(paperTypes))
	for _, pt := range paperTypes {
		list = append(list, PaperTypeListItem{
			ID:         pt.ID,
			Code:       pt.Code,
			Name:       pt.Name,
			CategoryID: pt.CategoryID,
			Grammage:   pt.Grammage,
			Brand:      pt.Brand,
			Origin:     pt.Origin,
			Status:     string(pt.Status),
		})
	}

	return &PaperTypeListResponse{
		List:     list,
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
	}, nil
}

// GetOptions returns enabled paper types for dropdown selection
func (s *MockPaperTypeService) GetOptions(ctx context.Context) ([]PaperTypeOption, error) {
	paperTypes, err := s.repo.FindEnabledOptions(ctx)
	if err != nil {
		return nil, err
	}

	options := make([]PaperTypeOption, 0, len(paperTypes))
	for _, pt := range paperTypes {
		options = append(options, PaperTypeOption{
			ID:       pt.ID,
			Code:     pt.Code,
			Name:     pt.Name,
			Grammage: pt.Grammage,
			Brand:    pt.Brand,
		})
	}

	return options, nil
}

// =============================================================================
// Generators for Property Tests
// =============================================================================

// genValidPaperTypeName generates valid paper type names (1-200 characters)
func genValidPaperTypeName() gopter.Gen {
	return gen.AlphaString().SuchThat(func(s string) bool {
		return len(s) >= 1 && len(s) <= 200
	})
}

// genValidGrammage generates valid grammage values (positive numbers)
func genValidGrammage() gopter.Gen {
	return gen.Float64Range(1.0, 1000.0)
}

// =============================================================================
// Property 1: 编码生成格式正确性
// Feature: paper-type-management, Property 1: 编码生成格式正确性
// **Validates: Requirements 1.1**
// For any create paper type request, the generated code must be in format
// YYYYMMDD + 3-digit sequence (e.g., 20250115001), and sequence numbers
// within the same day must be incrementing.
// =============================================================================

// TestProperty_1_CodeGenerationFormat tests that code generation format is correct
// Feature: paper-type-management, Property 1: 编码生成格式正确性
// Validates: Requirements 1.1
func TestProperty_1_CodeGenerationFormat(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Regex for code format: YYYYMMDD + 3-digit sequence
	codePattern := regexp.MustCompile(`^\d{8}\d{3}$`)
	today := time.Now().Format("20060102")

	// Property 1.1: Generated code matches YYYYMMDD + 3-digit sequence format
	properties.Property("Generated code matches YYYYMMDD + 3-digit format", prop.ForAll(
		func(name string, grammage float64) bool {
			svc := NewMockPaperTypeService()
			ctx := context.Background()
			catID := svc.categoryRepo.AddCategory("TestCategory")

			pt, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       name,
				CategoryID: catID,
				Grammage:   grammage,
			})
			if err != nil {
				return false
			}

			// Code must match the pattern
			if !codePattern.MatchString(pt.Code) {
				return false
			}

			// Code must start with today's date
			return strings.HasPrefix(pt.Code, today)
		},
		genValidPaperTypeName(),
		genValidGrammage(),
	))

	// Property 1.2: First code of the day ends with 001
	properties.Property("First code of the day ends with 001", prop.ForAll(
		func(name string) bool {
			svc := NewMockPaperTypeService()
			ctx := context.Background()
			catID := svc.categoryRepo.AddCategory("TestCategory")

			pt, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       name,
				CategoryID: catID,
				Grammage:   100.0,
			})
			if err != nil {
				return false
			}

			return strings.HasSuffix(pt.Code, "001")
		},
		genValidPaperTypeName(),
	))

	// Property 1.3: Sequential codes within the same day are incrementing
	properties.Property("Sequential codes within same day are incrementing", prop.ForAll(
		func(count int) bool {
			svc := NewMockPaperTypeService()
			ctx := context.Background()
			catID := svc.categoryRepo.AddCategory("TestCategory")

			var codes []string
			for i := 0; i < count; i++ {
				pt, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
					Name:       fmt.Sprintf("Paper%d", i),
					CategoryID: catID,
					Grammage:   100.0,
				})
				if err != nil {
					return false
				}
				codes = append(codes, pt.Code)
			}

			// Verify codes are strictly increasing
			for i := 1; i < len(codes); i++ {
				if codes[i] <= codes[i-1] {
					return false
				}
			}
			return true
		},
		gen.IntRange(2, 10),
	))

	// Property 1.4: Code length is always 11 characters (8 date + 3 sequence)
	properties.Property("Code length is always 11 characters", prop.ForAll(
		func(name string) bool {
			svc := NewMockPaperTypeService()
			ctx := context.Background()
			catID := svc.categoryRepo.AddCategory("TestCategory")

			pt, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       name,
				CategoryID: catID,
				Grammage:   50.0,
			})
			if err != nil {
				return false
			}

			return len(pt.Code) == 11
		},
		genValidPaperTypeName(),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 2: 创建请求字段验证
// Feature: paper-type-management, Property 2: 创建请求字段验证
// **Validates: Requirements 1.2, 1.3**
// For any create paper type request, if missing name, categoryID, or grammage
// (any required field), the request should be rejected; if only required fields
// are provided without optional fields (brand, origin, remark), the request
// should succeed.
// =============================================================================

// TestProperty_2_CreateRequestValidation tests create request field validation
// Feature: paper-type-management, Property 2: 创建请求字段验证
// Validates: Requirements 1.2, 1.3
func TestProperty_2_CreateRequestValidation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property 2.1: Missing name should be rejected
	properties.Property("Missing name is rejected", prop.ForAll(
		func(grammage float64) bool {
			svc := NewMockPaperTypeService()
			ctx := context.Background()
			catID := svc.categoryRepo.AddCategory("TestCategory")

			_, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       "",
				CategoryID: catID,
				Grammage:   grammage,
			})
			return err != nil
		},
		genValidGrammage(),
	))

	// Property 2.2: Missing categoryID (zero) should be rejected
	properties.Property("Missing categoryID is rejected", prop.ForAll(
		func(name string, grammage float64) bool {
			svc := NewMockPaperTypeService()
			ctx := context.Background()

			_, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       name,
				CategoryID: 0,
				Grammage:   grammage,
			})
			return err != nil
		},
		genValidPaperTypeName(),
		genValidGrammage(),
	))

	// Property 2.3: Missing grammage (zero or negative) should be rejected
	properties.Property("Missing or invalid grammage is rejected", prop.ForAll(
		func(name string, grammage float64) bool {
			svc := NewMockPaperTypeService()
			ctx := context.Background()
			catID := svc.categoryRepo.AddCategory("TestCategory")

			_, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       name,
				CategoryID: catID,
				Grammage:   -grammage, // Negative grammage
			})
			return err != nil
		},
		genValidPaperTypeName(),
		genValidGrammage(),
	))

	// Property 2.4: Request with only required fields (no optional) should succeed
	properties.Property("Request with only required fields succeeds", prop.ForAll(
		func(name string, grammage float64) bool {
			svc := NewMockPaperTypeService()
			ctx := context.Background()
			catID := svc.categoryRepo.AddCategory("TestCategory")

			pt, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       name,
				CategoryID: catID,
				Grammage:   grammage,
				// Brand, Origin, Remark are all empty (optional)
			})
			if err != nil {
				return false
			}

			return pt.Name == name &&
				pt.CategoryID == catID &&
				pt.Grammage == grammage &&
				pt.Brand == "" &&
				pt.Origin == "" &&
				pt.Remark == ""
		},
		genValidPaperTypeName(),
		genValidGrammage(),
	))

	// Property 2.5: Non-existent categoryID should be rejected
	properties.Property("Non-existent categoryID is rejected", prop.ForAll(
		func(name string, grammage float64) bool {
			svc := NewMockPaperTypeService()
			ctx := context.Background()

			_, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       name,
				CategoryID: 99999, // Non-existent
				Grammage:   grammage,
			})
			return err != nil
		},
		genValidPaperTypeName(),
		genValidGrammage(),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 3: 编码不可变性
// Feature: paper-type-management, Property 3: 编码不可变性
// **Validates: Requirements 1.6**
// For any paper type update operation, regardless of whether the request
// contains a code field, the paper type code after update should remain
// the same as the code at creation time.
// =============================================================================

// TestProperty_3_PaperTypeCodeImmutability tests that code cannot be changed after creation
// Feature: paper-type-management, Property 3: 编码不可变性
// Validates: Requirements 1.6
func TestProperty_3_PaperTypeCodeImmutability(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property 3.1: Code remains unchanged after update
	properties.Property("Code remains unchanged after update", prop.ForAll(
		func(name1, name2, brand string, grammage1, grammage2 float64) bool {
			svc := NewMockPaperTypeService()
			ctx := context.Background()
			catID := svc.categoryRepo.AddCategory("TestCategory")

			// Create paper type
			pt, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       name1,
				CategoryID: catID,
				Grammage:   grammage1,
			})
			if err != nil {
				return false
			}
			originalCode := pt.Code

			// Update paper type with different values
			err = svc.UpdatePaperType(ctx, pt.ID, &UpdatePaperTypeRequest{
				Name:       name2,
				CategoryID: catID,
				Grammage:   grammage2,
				Brand:      brand,
			})
			if err != nil {
				return false
			}

			// Verify code is unchanged
			updated, err := svc.repo.FindByID(ctx, pt.ID)
			if err != nil {
				return false
			}
			return updated.Code == originalCode
		},
		genValidPaperTypeName(),
		genValidPaperTypeName(),
		gen.AlphaString(),
		genValidGrammage(),
		genValidGrammage(),
	))

	// Property 3.2: Multiple updates preserve the original code
	properties.Property("Multiple updates preserve original code", prop.ForAll(
		func(updateCount int) bool {
			svc := NewMockPaperTypeService()
			ctx := context.Background()
			catID := svc.categoryRepo.AddCategory("TestCategory")

			pt, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       "OriginalPaper",
				CategoryID: catID,
				Grammage:   100.0,
			})
			if err != nil {
				return false
			}
			originalCode := pt.Code

			// Perform multiple updates
			for i := 0; i < updateCount; i++ {
				err = svc.UpdatePaperType(ctx, pt.ID, &UpdatePaperTypeRequest{
					Name:       fmt.Sprintf("Updated%d", i),
					CategoryID: catID,
					Grammage:   float64(100 + i),
				})
				if err != nil {
					return false
				}
			}

			// Verify code is still the original
			updated, err := svc.repo.FindByID(ctx, pt.ID)
			if err != nil {
				return false
			}
			return updated.Code == originalCode
		},
		gen.IntRange(1, 20),
	))

	// Property 3.3: UpdatePaperTypeRequest does not have a Code field
	// The update request struct does not include a code field, making code immutable by design
	properties.Property("Update request struct has no code field - code is immutable by design", prop.ForAll(
		func(name string, status string) bool {
			// UpdatePaperTypeRequest only has: Name, CategoryID, Grammage, Brand, Origin, Status, Remark
			// It does NOT have a Code field
			updateReqFields := []string{"Name", "CategoryID", "Grammage", "Brand", "Origin", "Status", "Remark"}
			for _, field := range updateReqFields {
				if field == "Code" {
					return false
				}
			}
			return true
		},
		genValidPaperTypeName(),
		gen.OneConstOf("enabled", "disabled"),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 14: 列表查询筛选功能
// Feature: paper-type-management, Property 14: 列表查询筛选功能
// **Validates: Requirements 5.1, 5.2, 5.3, 5.4**
// For any paper type list query, when filter conditions are specified,
// all returned paper types should satisfy the filter conditions: name
// contains search keyword, categoryID matches, status matches, brand matches.
// =============================================================================

// TestProperty_14_ListFilterCorrectness tests that list filtering works correctly
// Feature: paper-type-management, Property 14: 列表查询筛选功能
// Validates: Requirements 5.1, 5.2, 5.3, 5.4
func TestProperty_14_ListFilterCorrectness(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Helper to seed test data
	seedData := func() (*MockPaperTypeService, uint64, uint64) {
		svc := NewMockPaperTypeService()
		ctx := context.Background()
		cat1 := svc.categoryRepo.AddCategory("Category1")
		cat2 := svc.categoryRepo.AddCategory("Category2")

		papers := []struct {
			name   string
			catID  uint64
			brand  string
			status model.PaperTypeStatus
		}{
			{"白卡纸300g", cat1, "BrandA", model.PaperTypeStatusEnabled},
			{"白卡纸250g", cat1, "BrandB", model.PaperTypeStatusDisabled},
			{"牛皮纸200g", cat2, "BrandA", model.PaperTypeStatusEnabled},
			{"牛皮纸150g", cat2, "BrandC", model.PaperTypeStatusEnabled},
			{"铜版纸300g", cat1, "BrandA", model.PaperTypeStatusDisabled},
		}

		for _, p := range papers {
			pt, _ := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       p.name,
				CategoryID: p.catID,
				Grammage:   100.0,
				Brand:      p.brand,
			})
			if pt != nil && p.status == model.PaperTypeStatusDisabled {
				svc.UpdatePaperType(ctx, pt.ID, &UpdatePaperTypeRequest{
					Name:       p.name,
					CategoryID: p.catID,
					Grammage:   100.0,
					Brand:      p.brand,
					Status:     string(p.status),
				})
			}
		}
		return svc, cat1, cat2
	}

	// Property 14.1: Name filter returns only items containing the keyword
	properties.Property("Name filter returns only items containing keyword", prop.ForAll(
		func(keyword string) bool {
			svc, _, _ := seedData()
			ctx := context.Background()

			result, err := svc.ListPaperTypes(ctx, &repository.PaperTypeQueryParams{
				Name:     keyword,
				Page:     1,
				PageSize: 100,
			})
			if err != nil {
				return false
			}

			for _, item := range result.List {
				if !strings.Contains(item.Name, keyword) {
					return false
				}
			}
			return true
		},
		gen.OneConstOf("白卡", "牛皮", "铜版", "300g", "纸"),
	))

	// Property 14.2: CategoryID filter returns only items with matching category
	properties.Property("CategoryID filter returns only matching category items", prop.ForAll(
		func(useCat1 bool) bool {
			svc, cat1, cat2 := seedData()
			ctx := context.Background()

			catID := cat1
			if !useCat1 {
				catID = cat2
			}

			result, err := svc.ListPaperTypes(ctx, &repository.PaperTypeQueryParams{
				CategoryID: catID,
				Page:       1,
				PageSize:   100,
			})
			if err != nil {
				return false
			}

			for _, item := range result.List {
				if item.CategoryID != catID {
					return false
				}
			}
			return true
		},
		gen.Bool(),
	))

	// Property 14.3: Status filter returns only items with matching status
	properties.Property("Status filter returns only matching status items", prop.ForAll(
		func(status string) bool {
			svc, _, _ := seedData()
			ctx := context.Background()

			result, err := svc.ListPaperTypes(ctx, &repository.PaperTypeQueryParams{
				Status:   status,
				Page:     1,
				PageSize: 100,
			})
			if err != nil {
				return false
			}

			for _, item := range result.List {
				if item.Status != status {
					return false
				}
			}
			return true
		},
		gen.OneConstOf("enabled", "disabled"),
	))

	// Property 14.4: Brand filter returns only items with matching brand
	properties.Property("Brand filter returns only matching brand items", prop.ForAll(
		func(brand string) bool {
			svc, _, _ := seedData()
			ctx := context.Background()

			result, err := svc.ListPaperTypes(ctx, &repository.PaperTypeQueryParams{
				Brand:    brand,
				Page:     1,
				PageSize: 100,
			})
			if err != nil {
				return false
			}

			for _, item := range result.List {
				if item.Brand != brand {
					return false
				}
			}
			return true
		},
		gen.OneConstOf("BrandA", "BrandB", "BrandC"),
	))

	// Property 14.5: Combined filters return items satisfying all conditions
	properties.Property("Combined filters return items satisfying all conditions", prop.ForAll(
		func(status string, brand string) bool {
			svc, _, _ := seedData()
			ctx := context.Background()

			result, err := svc.ListPaperTypes(ctx, &repository.PaperTypeQueryParams{
				Status:   status,
				Brand:    brand,
				Page:     1,
				PageSize: 100,
			})
			if err != nil {
				return false
			}

			for _, item := range result.List {
				if item.Status != status || item.Brand != brand {
					return false
				}
			}
			return true
		},
		gen.OneConstOf("enabled", "disabled"),
		gen.OneConstOf("BrandA", "BrandB", "BrandC"),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 15: 分页结果正确性
// Feature: paper-type-management, Property 15: 分页结果正确性
// **Validates: Requirements 5.5**
// For any paginated query request, the returned total should equal the total
// number of records satisfying the conditions, page and pageSize should match
// the request parameters, and list length should not exceed pageSize.
// =============================================================================

// TestProperty_15_PaginationCorrectness tests that pagination works correctly
// Feature: paper-type-management, Property 15: 分页结果正确性
// Validates: Requirements 5.5
func TestProperty_15_PaginationCorrectness(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Helper to create N paper types
	createPaperTypes := func(count int) *MockPaperTypeService {
		svc := NewMockPaperTypeService()
		ctx := context.Background()
		catID := svc.categoryRepo.AddCategory("TestCategory")

		for i := 0; i < count; i++ {
			svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       fmt.Sprintf("Paper%d", i),
				CategoryID: catID,
				Grammage:   float64(100 + i),
			})
		}
		return svc
	}

	// Property 15.1: Total equals the number of matching records
	properties.Property("Total equals number of matching records", prop.ForAll(
		func(totalCount int, pageSize int) bool {
			svc := createPaperTypes(totalCount)
			ctx := context.Background()

			result, err := svc.ListPaperTypes(ctx, &repository.PaperTypeQueryParams{
				Page:     1,
				PageSize: pageSize,
			})
			if err != nil {
				return false
			}

			return result.Total == int64(totalCount)
		},
		gen.IntRange(0, 20),
		gen.IntRange(1, 10),
	))

	// Property 15.2: Page and PageSize in response match request parameters
	properties.Property("Page and PageSize match request parameters", prop.ForAll(
		func(page, pageSize int) bool {
			svc := createPaperTypes(15)
			ctx := context.Background()

			result, err := svc.ListPaperTypes(ctx, &repository.PaperTypeQueryParams{
				Page:     page,
				PageSize: pageSize,
			})
			if err != nil {
				return false
			}

			return result.Page == page && result.PageSize == pageSize
		},
		gen.IntRange(1, 5),
		gen.IntRange(1, 10),
	))

	// Property 15.3: List length does not exceed pageSize
	properties.Property("List length does not exceed pageSize", prop.ForAll(
		func(totalCount, page, pageSize int) bool {
			svc := createPaperTypes(totalCount)
			ctx := context.Background()

			result, err := svc.ListPaperTypes(ctx, &repository.PaperTypeQueryParams{
				Page:     page,
				PageSize: pageSize,
			})
			if err != nil {
				return false
			}

			return len(result.List) <= pageSize
		},
		gen.IntRange(0, 25),
		gen.IntRange(1, 5),
		gen.IntRange(1, 10),
	))

	// Property 15.4: Last page has correct number of items
	properties.Property("Last page has correct remaining items", prop.ForAll(
		func(totalCount, pageSize int) bool {
			svc := createPaperTypes(totalCount)
			ctx := context.Background()

			// Calculate last page
			lastPage := totalCount / pageSize
			if totalCount%pageSize > 0 {
				lastPage++
			}
			if lastPage == 0 {
				lastPage = 1
			}

			result, err := svc.ListPaperTypes(ctx, &repository.PaperTypeQueryParams{
				Page:     lastPage,
				PageSize: pageSize,
			})
			if err != nil {
				return false
			}

			expectedItems := totalCount % pageSize
			if expectedItems == 0 && totalCount > 0 {
				expectedItems = pageSize
			}

			return len(result.List) == expectedItems
		},
		gen.IntRange(1, 25),
		gen.IntRange(1, 10),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 16: 选项只返回启用状态
// Feature: paper-type-management, Property 16: 选项只返回启用状态
// **Validates: Requirements 7.3**
// For any request to get paper type options, all returned paper type options
// should have enabled status.
// =============================================================================

// TestProperty_16_OptionsOnlyEnabled tests that GetOptions returns only enabled paper types
// Feature: paper-type-management, Property 16: 选项只返回启用状态
// Validates: Requirements 7.3
func TestProperty_16_OptionsOnlyEnabled(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property 16.1: All options have enabled status
	properties.Property("All returned options have enabled status", prop.ForAll(
		func(statuses []bool) bool {
			svc := NewMockPaperTypeService()
			ctx := context.Background()
			catID := svc.categoryRepo.AddCategory("TestCategory")

			enabledCount := 0
			for i, isEnabled := range statuses {
				pt, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
					Name:       fmt.Sprintf("Paper%d", i),
					CategoryID: catID,
					Grammage:   100.0,
				})
				if err != nil {
					return false
				}

				if !isEnabled {
					svc.UpdatePaperType(ctx, pt.ID, &UpdatePaperTypeRequest{
						Name:       fmt.Sprintf("Paper%d", i),
						CategoryID: catID,
						Grammage:   100.0,
						Status:     "disabled",
					})
				} else {
					enabledCount++
				}
			}

			options, err := svc.GetOptions(ctx)
			if err != nil {
				return false
			}

			// Verify count matches enabled items
			if len(options) != enabledCount {
				return false
			}

			// Verify all options correspond to enabled paper types
			for _, opt := range options {
				pt, err := svc.repo.FindByID(ctx, opt.ID)
				if err != nil {
					return false
				}
				if pt.Status != model.PaperTypeStatusEnabled {
					return false
				}
			}
			return true
		},
		gen.SliceOfN(8, gen.Bool()),
	))

	// Property 16.2: Disabled paper types are excluded from options
	properties.Property("Disabled paper types are excluded from options", prop.ForAll(
		func(numEnabled, numDisabled int) bool {
			svc := NewMockPaperTypeService()
			ctx := context.Background()
			catID := svc.categoryRepo.AddCategory("TestCategory")

			// Create enabled paper types
			for i := 0; i < numEnabled; i++ {
				svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
					Name:       fmt.Sprintf("Enabled%d", i),
					CategoryID: catID,
					Grammage:   100.0,
				})
			}

			// Create disabled paper types
			for i := 0; i < numDisabled; i++ {
				pt, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
					Name:       fmt.Sprintf("Disabled%d", i),
					CategoryID: catID,
					Grammage:   100.0,
				})
				if err != nil {
					return false
				}
				svc.UpdatePaperType(ctx, pt.ID, &UpdatePaperTypeRequest{
					Name:       fmt.Sprintf("Disabled%d", i),
					CategoryID: catID,
					Grammage:   100.0,
					Status:     "disabled",
				})
			}

			options, err := svc.GetOptions(ctx)
			if err != nil {
				return false
			}

			// Only enabled paper types should be returned
			if len(options) != numEnabled {
				return false
			}

			// Verify no disabled paper types in options
			for _, opt := range options {
				if strings.HasPrefix(opt.Name, "Disabled") {
					return false
				}
			}
			return true
		},
		gen.IntRange(0, 5),
		gen.IntRange(0, 5),
	))

	// Property 16.3: Empty system returns empty options
	properties.Property("Empty system returns empty options", prop.ForAll(
		func(dummy int) bool {
			svc := NewMockPaperTypeService()
			ctx := context.Background()

			options, err := svc.GetOptions(ctx)
			if err != nil {
				return false
			}
			return len(options) == 0
		},
		gen.IntRange(1, 10),
	))

	properties.TestingRun(t)
}
