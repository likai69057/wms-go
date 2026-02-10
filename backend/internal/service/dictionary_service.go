package service

import (
	"context"
	"errors"
	"regexp"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/repository"
)

// Dictionary service errors
var (
	// ErrDictTypeNotFound is returned when dictionary type is not found
	ErrDictTypeNotFound = errors.New("字典类型不存在")
	// ErrDictTypeCodeExists is returned when dictionary type code already exists
	ErrDictTypeCodeExists = errors.New("字典类型编码已存在")
	// ErrDictTypeHasItems is returned when trying to delete a type that has items
	ErrDictTypeHasItems = errors.New("字典类型下存在字典项，无法删除")
	// ErrDictItemNotFound is returned when dictionary item is not found
	ErrDictItemNotFound = errors.New("字典项不存在")
	// ErrDictItemCodeExists is returned when dictionary item code already exists within a type
	ErrDictItemCodeExists = errors.New("字典项编码已存在")
	// ErrInvalidTypeCode is returned when type code format is invalid
	ErrInvalidTypeCode = errors.New("类型编码格式无效，只能包含小写字母、数字和下划线，长度2-50字符")
	// ErrValidationFailed is returned when validation fails
	ErrValidationFailed = errors.New("参数验证失败")
)

// Type code validation regex: lowercase letters, numbers, underscores only, length 2-50
var typeCodeRegex = regexp.MustCompile(`^[a-z0-9_]{2,50}$`)

// DictionaryService handles dictionary business logic
type DictionaryService struct {
	dictTypeRepo *repository.DictionaryTypeRepository
	dictItemRepo *repository.DictionaryItemRepository
}

// NewDictionaryService creates a new DictionaryService
func NewDictionaryService() *DictionaryService {
	return &DictionaryService{
		dictTypeRepo: repository.NewDictionaryTypeRepository(),
		dictItemRepo: repository.NewDictionaryItemRepository(),
	}
}

// ========== Type Request/Response Structs ==========

// TypeListRequest represents the request for listing dictionary types
type TypeListRequest struct {
	Code     string `form:"code"`
	Name     string `form:"name"`
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"pageSize,default=10"`
}

// TypeListResponse represents a dictionary type in the list response
type TypeListResponse struct {
	ID          uint64 `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ItemCount   int64  `json:"itemCount"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

// CreateTypeRequest represents the request for creating a dictionary type
type CreateTypeRequest struct {
	Code        string `json:"code" binding:"required,min=2,max=50"`
	Name        string `json:"name" binding:"required,min=1,max=100"`
	Description string `json:"description" binding:"max=500"`
}

// UpdateTypeRequest represents the request for updating a dictionary type
type UpdateTypeRequest struct {
	Code        string `json:"code" binding:"required,min=2,max=50"`
	Name        string `json:"name" binding:"required,min=1,max=100"`
	Description string `json:"description" binding:"max=500"`
}

// ========== Item Request/Response Structs ==========

// ItemListResponse represents a dictionary item in the list response
type ItemListResponse struct {
	ID        uint64 `json:"id"`
	TypeID    uint64 `json:"typeId"`
	TypeCode  string `json:"typeCode"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
	Status    string `json:"status"`
	Remark    string `json:"remark"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// CreateItemRequest represents the request for creating a dictionary item
type CreateItemRequest struct {
	TypeCode  string `json:"typeCode" binding:"required"`
	Code      string `json:"code" binding:"required,min=1,max=50"`
	Name      string `json:"name" binding:"required,min=1,max=100"`
	SortOrder *int   `json:"sortOrder"`
	Status    string `json:"status" binding:"omitempty,oneof=enabled disabled"`
	Remark    string `json:"remark" binding:"max=500"`
}

// UpdateItemRequest represents the request for updating a dictionary item
type UpdateItemRequest struct {
	Code      string `json:"code" binding:"required,min=1,max=50"`
	Name      string `json:"name" binding:"required,min=1,max=100"`
	SortOrder int    `json:"sortOrder"`
	Status    string `json:"status" binding:"omitempty,oneof=enabled disabled"`
	Remark    string `json:"remark" binding:"max=500"`
}

// OptionResponse represents a dictionary option for dropdown API
type OptionResponse struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// ========== Type Operations ==========

// ValidateTypeCode validates the type code format
func ValidateTypeCode(code string) bool {
	return typeCodeRegex.MatchString(code)
}

// ListTypes returns a paginated list of dictionary types with item counts
func (s *DictionaryService) ListTypes(ctx context.Context, req *TypeListRequest) ([]TypeListResponse, int64, error) {
	// Validate pagination
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}

	query := &repository.TypeListQuery{
		Code:     req.Code,
		Name:     req.Name,
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	types, total, err := s.dictTypeRepo.List(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	// Convert to response with item counts
	result := make([]TypeListResponse, len(types))
	for i, dictType := range types {
		itemCount, _ := s.dictTypeRepo.GetItemCount(ctx, dictType.ID)
		result[i] = TypeListResponse{
			ID:          dictType.ID,
			Code:        dictType.Code,
			Name:        dictType.Name,
			Description: dictType.Description,
			ItemCount:   itemCount,
			CreatedAt:   dictType.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:   dictType.UpdatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	return result, total, nil
}

// CreateType creates a new dictionary type
func (s *DictionaryService) CreateType(ctx context.Context, req *CreateTypeRequest) (*model.DictionaryType, error) {
	// Validate type code format
	if !ValidateTypeCode(req.Code) {
		return nil, ErrInvalidTypeCode
	}

	// Check if code exists
	exists, err := s.dictTypeRepo.ExistsByCode(ctx, req.Code, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrDictTypeCodeExists
	}

	dictType := &model.DictionaryType{
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
	}

	if err := s.dictTypeRepo.Create(ctx, dictType); err != nil {
		return nil, err
	}

	return dictType, nil
}

// UpdateType updates a dictionary type
func (s *DictionaryService) UpdateType(ctx context.Context, id uint64, req *UpdateTypeRequest) error {
	// Find existing type
	dictType, err := s.dictTypeRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrDictTypeNotFound
		}
		return err
	}

	// Validate type code format
	if !ValidateTypeCode(req.Code) {
		return ErrInvalidTypeCode
	}

	// Check if code exists (excluding current type)
	if req.Code != dictType.Code {
		exists, err := s.dictTypeRepo.ExistsByCode(ctx, req.Code, id)
		if err != nil {
			return err
		}
		if exists {
			return ErrDictTypeCodeExists
		}
	}

	dictType.Code = req.Code
	dictType.Name = req.Name
	dictType.Description = req.Description

	return s.dictTypeRepo.Update(ctx, dictType)
}

// DeleteType deletes a dictionary type
func (s *DictionaryService) DeleteType(ctx context.Context, id uint64) error {
	// Check if type exists
	_, err := s.dictTypeRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrDictTypeNotFound
		}
		return err
	}

	// Check if type has items
	itemCount, err := s.dictTypeRepo.GetItemCount(ctx, id)
	if err != nil {
		return err
	}
	if itemCount > 0 {
		return ErrDictTypeHasItems
	}

	return s.dictTypeRepo.Delete(ctx, id)
}

// ========== Item Operations ==========

// ListItems returns all dictionary items for a given type code
func (s *DictionaryService) ListItems(ctx context.Context, typeCode string) ([]ItemListResponse, error) {
	items, err := s.dictItemRepo.ListByTypeCode(ctx, typeCode)
	if err != nil {
		return nil, err
	}

	result := make([]ItemListResponse, len(items))
	for i, item := range items {
		result[i] = ItemListResponse{
			ID:        item.ID,
			TypeID:    item.TypeID,
			TypeCode:  item.TypeCode,
			Code:      item.Code,
			Name:      item.Name,
			SortOrder: item.SortOrder,
			Status:    string(item.Status),
			Remark:    item.Remark,
			CreatedAt: item.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt: item.UpdatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	return result, nil
}

// CreateItem creates a new dictionary item
func (s *DictionaryService) CreateItem(ctx context.Context, req *CreateItemRequest) (*model.DictionaryItem, error) {
	// Validate item code length (1-50 characters)
	if len(req.Code) < 1 || len(req.Code) > 50 {
		return nil, ErrValidationFailed
	}

	// Validate item name length (1-100 characters)
	if len(req.Name) < 1 || len(req.Name) > 100 {
		return nil, ErrValidationFailed
	}

	// Find the dictionary type by code
	dictType, err := s.dictTypeRepo.FindByCode(ctx, req.TypeCode)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrDictTypeNotFound
		}
		return nil, err
	}

	// Check if item code exists within the type
	exists, err := s.dictItemRepo.ExistsByCode(ctx, dictType.ID, req.Code, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrDictItemCodeExists
	}

	// Determine sort order
	sortOrder := 0
	if req.SortOrder != nil {
		sortOrder = *req.SortOrder
	} else {
		// Auto-assign: max existing + 1, or 1 if no items exist
		maxSortOrder, err := s.dictItemRepo.GetMaxSortOrder(ctx, dictType.ID)
		if err != nil {
			return nil, err
		}
		sortOrder = maxSortOrder + 1
	}

	// Set default status
	status := model.DictItemStatusEnabled
	if req.Status != "" {
		status = model.DictItemStatus(req.Status)
	}

	item := &model.DictionaryItem{
		TypeID:    dictType.ID,
		TypeCode:  dictType.Code,
		Code:      req.Code,
		Name:      req.Name,
		SortOrder: sortOrder,
		Status:    status,
		Remark:    req.Remark,
	}

	if err := s.dictItemRepo.Create(ctx, item); err != nil {
		return nil, err
	}

	return item, nil
}

// UpdateItem updates a dictionary item
func (s *DictionaryService) UpdateItem(ctx context.Context, id uint64, req *UpdateItemRequest) error {
	// Validate item code length (1-50 characters)
	if len(req.Code) < 1 || len(req.Code) > 50 {
		return ErrValidationFailed
	}

	// Validate item name length (1-100 characters)
	if len(req.Name) < 1 || len(req.Name) > 100 {
		return ErrValidationFailed
	}

	// Find existing item
	item, err := s.dictItemRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrDictItemNotFound
		}
		return err
	}

	// Check if code exists within the type (excluding current item)
	if req.Code != item.Code {
		exists, err := s.dictItemRepo.ExistsByCode(ctx, item.TypeID, req.Code, id)
		if err != nil {
			return err
		}
		if exists {
			return ErrDictItemCodeExists
		}
	}

	item.Code = req.Code
	item.Name = req.Name
	item.SortOrder = req.SortOrder
	if req.Status != "" {
		item.Status = model.DictItemStatus(req.Status)
	}
	item.Remark = req.Remark

	return s.dictItemRepo.Update(ctx, item)
}

// DeleteItem deletes a dictionary item
func (s *DictionaryService) DeleteItem(ctx context.Context, id uint64) error {
	// Check if item exists
	_, err := s.dictItemRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrDictItemNotFound
		}
		return err
	}

	return s.dictItemRepo.Delete(ctx, id)
}

// ========== Options API ==========

// GetOptions returns enabled dictionary items for dropdown API
// Returns items sorted by sort_order, with value=code and label=name
// Returns empty list if type code does not exist (per Requirement 4.4)
func (s *DictionaryService) GetOptions(ctx context.Context, typeCode string) ([]OptionResponse, error) {
	// Get only enabled items, sorted by sort_order
	items, err := s.dictItemRepo.ListEnabledByTypeCode(ctx, typeCode)
	if err != nil {
		return nil, err
	}

	// Convert to options format
	result := make([]OptionResponse, len(items))
	for i, item := range items {
		result[i] = OptionResponse{
			Value: item.Code,
			Label: item.Name,
		}
	}

	return result, nil
}

// ========== Status Toggle ==========

// ToggleItemStatus toggles the status of a dictionary item between enabled and disabled
func (s *DictionaryService) ToggleItemStatus(ctx context.Context, id uint64) error {
	// Find existing item
	item, err := s.dictItemRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrDictItemNotFound
		}
		return err
	}

	// Toggle status
	if item.Status == model.DictItemStatusEnabled {
		item.Status = model.DictItemStatusDisabled
	} else {
		item.Status = model.DictItemStatusEnabled
	}

	return s.dictItemRepo.Update(ctx, item)
}

// GetTypeByID returns a dictionary type by ID
func (s *DictionaryService) GetTypeByID(ctx context.Context, id uint64) (*model.DictionaryType, error) {
	dictType, err := s.dictTypeRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrDictTypeNotFound
		}
		return nil, err
	}
	return dictType, nil
}

// GetItemByID returns a dictionary item by ID
func (s *DictionaryService) GetItemByID(ctx context.Context, id uint64) (*model.DictionaryItem, error) {
	item, err := s.dictItemRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrDictItemNotFound
		}
		return nil, err
	}
	return item, nil
}
