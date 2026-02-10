package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/repository"
)

// Paper type service specific errors
var (
	// ErrPaperTypeNotFound is returned when paper type is not found
	ErrPaperTypeNotFound = errors.New("纸质不存在")
	// ErrPaperTypeCodeExists is returned when paper type code already exists
	ErrPaperTypeCodeExists = errors.New("纸质编码已存在")
	// ErrPaperTypeHasMaterials is returned when trying to delete a paper type that has associated materials
	ErrPaperTypeHasMaterials = errors.New("该纸质下存在关联物料，无法删除")
	// ErrPaperTypeDisabled is returned when trying to associate a disabled paper type
	ErrPaperTypeDisabled = errors.New("纸质已禁用，无法关联")
	// ErrPaperTypeNameExists is returned when paper type name already exists
	ErrPaperTypeNameExists = errors.New("纸质名称已存在")
	// ErrPaperTypeCategoryNotFound is returned when category is not found for paper type
	ErrPaperTypeCategoryNotFound = errors.New("物料类别不存在")
)

// ========== Request/Response DTOs ==========

// CreatePaperTypeRequest 创建纸质请求
type CreatePaperTypeRequest struct {
	Name       string  `json:"name" binding:"required,min=1,max=200"`
	CategoryID uint64  `json:"categoryId" binding:"required"`
	PaperKind  string  `json:"paperKind" binding:"required,oneof=coated whiteboard kraft corrugated offset newsprint other"`
	Grammage   float64 `json:"grammage" binding:"required,gt=0"`
	Brand      string  `json:"brand" binding:"max=100"`
	Origin     string  `json:"origin" binding:"max=100"`
	Remark     string  `json:"remark" binding:"max=500"`
}

// UpdatePaperTypeRequest 更新纸质请求
type UpdatePaperTypeRequest struct {
	Name       string  `json:"name" binding:"required,min=1,max=200"`
	CategoryID uint64  `json:"categoryId" binding:"required"`
	PaperKind  string  `json:"paperKind" binding:"required,oneof=coated whiteboard kraft corrugated offset newsprint other"`
	Grammage   float64 `json:"grammage" binding:"required,gt=0"`
	Brand      string  `json:"brand" binding:"max=100"`
	Origin     string  `json:"origin" binding:"max=100"`
	Status     string  `json:"status" binding:"omitempty,oneof=enabled disabled"`
	Remark     string  `json:"remark" binding:"max=500"`
}

// PaperTypeListResponse 纸质列表响应
type PaperTypeListResponse struct {
	List     []PaperTypeListItem `json:"list"`
	Total    int64               `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"pageSize"`
}

// PaperTypeListItem 纸质列表项
type PaperTypeListItem struct {
	ID           uint64  `json:"id"`
	Code         string  `json:"code"`
	Name         string  `json:"name"`
	CategoryID   uint64  `json:"categoryId"`
	CategoryName string  `json:"categoryName"`
	PaperKind    string  `json:"paperKind"`
	Grammage     float64 `json:"grammage"`
	Brand        string  `json:"brand"`
	Origin       string  `json:"origin"`
	Status       string  `json:"status"`
	CreatedBy    string  `json:"createdBy"`
	CreatedAt    string  `json:"createdAt"`
	UpdatedAt    string  `json:"updatedAt"`
}

// PaperTypeOption 纸质选项
type PaperTypeOption struct {
	ID        uint64  `json:"id"`
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	PaperKind string  `json:"paperKind"`
	Grammage  float64 `json:"grammage"`
	Brand     string  `json:"brand"`
}

// ========== Service ==========

// PaperTypeService handles paper type business logic
type PaperTypeService struct {
	repo         *repository.PaperTypeRepo
	categoryRepo *repository.MaterialCategoryRepo
	userRepo     *repository.UserRepository
}

// NewPaperTypeService creates a new PaperTypeService
func NewPaperTypeService() *PaperTypeService {
	return &PaperTypeService{
		repo:         repository.NewPaperTypeRepo(),
		categoryRepo: repository.NewMaterialCategoryRepo(),
		userRepo:     repository.NewUserRepository(),
	}
}

// NewPaperTypeServiceWithRepo creates a new PaperTypeService with specific repositories
// This is useful for testing with mock repositories
func NewPaperTypeServiceWithRepo(repo *repository.PaperTypeRepo, categoryRepo *repository.MaterialCategoryRepo) *PaperTypeService {
	return &PaperTypeService{
		repo:         repo,
		categoryRepo: categoryRepo,
	}
}

// ========== Code Generation ==========

// generateCode generates a unique paper type code in format: YYYYMMDD + 3-digit sequence
// e.g., 20250115001, 20250115002, etc.
// Validates: Requirement 1.1
func (s *PaperTypeService) generateCode(ctx context.Context) (string, error) {
	// Get today's date prefix
	datePrefix := time.Now().Format("20060102")

	// Get the max code with this date prefix
	maxCode, err := s.repo.GetMaxCodeByDatePrefix(ctx, datePrefix)
	if err != nil {
		return "", err
	}

	var sequence int
	if maxCode == "" {
		// First code of the day
		sequence = 1
	} else {
		// Extract the sequence number from the max code
		if len(maxCode) >= 11 {
			seqStr := maxCode[8:] // Get the sequence part after YYYYMMDD
			seq, err := strconv.Atoi(seqStr)
			if err != nil {
				sequence = 1
			} else {
				sequence = seq + 1
			}
		} else {
			sequence = 1
		}
	}

	// Format: YYYYMMDD + 3-digit sequence (e.g., 20250115001)
	return fmt.Sprintf("%s%03d", datePrefix, sequence), nil
}

// ========== CRUD Operations ==========

// CreatePaperType creates a new paper type
// Automatically generates code in format: YYYYMMDD + 3-digit sequence
// Validates: Requirements 1.1, 1.2, 1.3, 2.2, 2.3
func (s *PaperTypeService) CreatePaperType(ctx context.Context, req *CreatePaperTypeRequest) (*model.PaperType, error) {
	// Validate category exists
	_, err := s.categoryRepo.FindByID(ctx, req.CategoryID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPaperTypeCategoryNotFound
		}
		return nil, err
	}

	// Generate code automatically
	code, err := s.generateCode(ctx)
	if err != nil {
		return nil, err
	}

	// Check name uniqueness
	nameExists, err := s.repo.ExistsByName(ctx, req.Name, 0)
	if err != nil {
		return nil, err
	}
	if nameExists {
		return nil, ErrPaperTypeNameExists
	}

	// Create paper type entity
	paperType := &model.PaperType{
		Code:       code,
		Name:       req.Name,
		CategoryID: req.CategoryID,
		PaperKind:  model.PaperKind(req.PaperKind),
		Grammage:   req.Grammage,
		Brand:      req.Brand,
		Origin:     req.Origin,
		Status:     model.PaperTypeStatusEnabled, // Default to enabled
		Remark:     req.Remark,
	}

	// Create in database
	if err := s.repo.Create(ctx, paperType); err != nil {
		return nil, err
	}

	return paperType, nil
}

// UpdatePaperType updates an existing paper type
// Code field is immutable and cannot be changed
// Validates: Requirements 1.6, 2.2, 2.3, 2.4
func (s *PaperTypeService) UpdatePaperType(ctx context.Context, id uint64, req *UpdatePaperTypeRequest) error {
	// Find existing paper type
	paperType, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPaperTypeNotFound
		}
		return err
	}

	// Validate category exists
	_, err = s.categoryRepo.FindByID(ctx, req.CategoryID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPaperTypeCategoryNotFound
		}
		return err
	}

	// Update allowed fields (code is NOT updated - it's immutable per Requirement 1.6)
	paperType.Name = req.Name

	// Check name uniqueness (exclude current record)
	nameExists, err := s.repo.ExistsByName(ctx, req.Name, id)
	if err != nil {
		return err
	}
	if nameExists {
		return ErrPaperTypeNameExists
	}

	paperType.CategoryID = req.CategoryID
	paperType.PaperKind = model.PaperKind(req.PaperKind)
	paperType.Grammage = req.Grammage
	paperType.Brand = req.Brand
	paperType.Origin = req.Origin
	paperType.Remark = req.Remark

	// Update status if provided
	if req.Status != "" {
		paperType.Status = model.PaperTypeStatus(req.Status)
	}

	// Save to database (updated_at will be automatically updated per Requirement 2.4)
	return s.repo.Update(ctx, paperType)
}

// DeletePaperType deletes a paper type by ID
// Validates that paper type has no associated materials before deletion
// Validates: Requirement 4.4
func (s *PaperTypeService) DeletePaperType(ctx context.Context, id uint64) error {
	// Check if paper type exists
	_, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPaperTypeNotFound
		}
		return err
	}

	// Check if paper type has associated materials
	hasMaterials, err := s.repo.HasMaterials(ctx, id)
	if err != nil {
		return err
	}
	if hasMaterials {
		return ErrPaperTypeHasMaterials
	}

	// Delete paper type
	return s.repo.Delete(ctx, id)
}

// GetPaperType retrieves a paper type by ID
func (s *PaperTypeService) GetPaperType(ctx context.Context, id uint64) (*model.PaperType, error) {
	paperType, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPaperTypeNotFound
		}
		return nil, err
	}
	return paperType, nil
}

// ========== List and Query Operations ==========

// ListPaperTypes retrieves a paginated list of paper types with optional filters
// Supports filtering by name (fuzzy), category ID, status, and brand
// Validates: Requirements 5.1, 5.2, 5.3, 5.4, 5.5
func (s *PaperTypeService) ListPaperTypes(ctx context.Context, params *repository.PaperTypeQueryParams) (*PaperTypeListResponse, error) {
	// Get paper types from repository
	paperTypes, total, err := s.repo.FindAll(ctx, params)
	if err != nil {
		return nil, err
	}

	// Convert to list items
	list := make([]PaperTypeListItem, 0, len(paperTypes))
	for _, pt := range paperTypes {
		createdByName := ""
		if pt.CreatedBy > 0 {
			if user, err := s.userRepo.FindByID(ctx, pt.CreatedBy); err == nil {
				createdByName = user.Name
			}
		}

		item := PaperTypeListItem{
			ID:         pt.ID,
			Code:       pt.Code,
			Name:       pt.Name,
			CategoryID: pt.CategoryID,
			PaperKind:  string(pt.PaperKind),
			Grammage:   pt.Grammage,
			Brand:      pt.Brand,
			Origin:     pt.Origin,
			Status:     string(pt.Status),
			CreatedBy:  createdByName,
			CreatedAt:  pt.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:  pt.UpdatedAt.Format("2006-01-02 15:04:05"),
		}

		// Get category name if category is loaded
		if pt.Category != nil {
			item.CategoryName = pt.Category.Name
		}

		list = append(list, item)
	}

	return &PaperTypeListResponse{
		List:     list,
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
	}, nil
}

// GetOptions retrieves paper type options for dropdown selection
// Only returns enabled paper types
// If categoryID is provided, only returns paper types in that category
// Validates: Requirement 7.3
func (s *PaperTypeService) GetOptions(ctx context.Context, categoryID uint64) ([]PaperTypeOption, error) {
	var paperTypes []model.PaperType
	var err error

	if categoryID > 0 {
		// Get enabled paper types for specific category
		paperTypes, err = s.repo.FindEnabledOptionsByCategory(ctx, categoryID)
	} else {
		// Get all enabled paper types
		paperTypes, err = s.repo.FindEnabledOptions(ctx)
	}

	if err != nil {
		return nil, err
	}

	// Convert to options
	options := make([]PaperTypeOption, 0, len(paperTypes))
	for _, pt := range paperTypes {
		options = append(options, PaperTypeOption{
			ID:        pt.ID,
			Code:      pt.Code,
			Name:      pt.Name,
			PaperKind: string(pt.PaperKind),
			Grammage:  pt.Grammage,
			Brand:     pt.Brand,
		})
	}

	return options, nil
}

// ========== Status Management ==========

// CheckPaperTypeEnabled checks if a paper type is enabled
// Returns error if paper type is disabled
// Validates: Requirement 1.5
func (s *PaperTypeService) CheckPaperTypeEnabled(ctx context.Context, id uint64) error {
	paperType, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPaperTypeNotFound
		}
		return err
	}

	if !paperType.IsEnabled() {
		return ErrPaperTypeDisabled
	}

	return nil
}
