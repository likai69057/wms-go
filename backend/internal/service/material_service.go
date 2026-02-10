package service

import (
	"context"
	"errors"
	"math"

	"wms/internal/model"
	"wms/internal/repository"

	"gorm.io/gorm"
)

var (
	ErrMaterialNotFound           = errors.New("物料不存在")
	ErrMaterialCodeExists         = errors.New("物料编码已存在")
	ErrMaterialHasStock           = errors.New("物料存在库存，无法删除")
	ErrMaterialHasUsage           = errors.New("物料已被使用，无法删除")
	ErrMaterialCategoryUsed       = errors.New("物料分类已被使用，无法删除")
	ErrMaterialCategoryNotFound   = errors.New("物料分类不存在")
	ErrMaterialCategoryCodeExists = errors.New("物料分类编码已存在")
)

// MaterialService handles material business logic
type MaterialService struct {
	materialRepo     *repository.MaterialRepository
	categoryRepo     *repository.MaterialCategoryRepository
	unitRepo         *repository.UnitRepository
	userRepo         *repository.UserRepository
	paperTypeService *PaperTypeService
}

// NewMaterialService creates a new MaterialService
func NewMaterialService() *MaterialService {
	return &MaterialService{
		materialRepo:     repository.NewMaterialRepository(),
		categoryRepo:     repository.NewMaterialCategoryRepository(),
		unitRepo:         repository.NewUnitRepository(),
		userRepo:         repository.NewUserRepository(),
		paperTypeService: NewPaperTypeService(),
	}
}

// MaterialListRequest represents the request for listing materials
type MaterialListRequest struct {
	Code         string `form:"code"`
	Name         string `form:"name"`
	CategoryID   uint64 `form:"categoryId"`
	MaterialType string `form:"materialType"`
	Page         int    `form:"page,default=1"`
	PageSize     int    `form:"pageSize,default=10"`
}

// MaterialListResponse represents a material in the list response
type MaterialListResponse struct {
	ID                uint64  `json:"id"`
	Code              string  `json:"code"`
	Name              string  `json:"name"`
	Spec              string  `json:"spec"`
	CategoryID        *uint64 `json:"categoryId"`
	CategoryName      string  `json:"categoryName"`
	PaperTypeID       *uint64 `json:"paperTypeId"`
	BaseUnitID        uint64  `json:"baseUnitId"`
	UnitName          string  `json:"unitName"`
	MaterialType      string  `json:"materialType"`
	DefaultSupplierID *uint64 `json:"defaultSupplierId"`
	SupplierName      string  `json:"supplierName"`
	SafetyStockMin    float64 `json:"safetyStockMin"`
	SafetyStockMax    float64 `json:"safetyStockMax"`
	CreatedAt         string  `json:"createdAt"`
}

// List returns a paginated list of materials
func (s *MaterialService) List(ctx context.Context, req *MaterialListRequest) ([]MaterialListResponse, int64, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}

	query := &repository.MaterialListQuery{
		Code:         req.Code,
		Name:         req.Name,
		CategoryID:   req.CategoryID,
		MaterialType: req.MaterialType,
		Page:         req.Page,
		PageSize:     req.PageSize,
	}

	materials, total, err := s.materialRepo.List(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	result := make([]MaterialListResponse, len(materials))
	for i, m := range materials {
		result[i] = MaterialListResponse{
			ID:                m.ID,
			Code:              m.Code,
			Name:              m.Name,
			Spec:              m.Spec,
			CategoryID:        m.CategoryID,
			PaperTypeID:       m.PaperTypeID,
			BaseUnitID:        m.BaseUnitID,
			MaterialType:      string(m.MaterialType),
			DefaultSupplierID: m.DefaultSupplierID,
			SafetyStockMin:    m.SafetyStockMin,
			SafetyStockMax:    m.SafetyStockMax,
			CreatedAt:         m.CreatedAt.Format("2006-01-02 15:04:05"),
		}
		if m.Category != nil {
			result[i].CategoryName = m.Category.Name
		}
		if m.Unit != nil {
			result[i].UnitName = m.Unit.Name
		}
		if m.Supplier != nil {
			result[i].SupplierName = m.Supplier.Name
		}
	}

	return result, total, nil
}

// CreateMaterialRequest represents the request for creating a material
type CreateMaterialRequest struct {
	Code              string  `json:"code" binding:"required,min=1,max=50"`
	Name              string  `json:"name" binding:"required,min=1,max=200"`
	Spec              string  `json:"spec" binding:"max=200"`
	CategoryID        *uint64 `json:"categoryId"`
	PaperTypeID       *uint64 `json:"paperTypeId"`
	BaseUnitID        uint64  `json:"baseUnitId" binding:"required"`
	MaterialType      string  `json:"materialType" binding:"required,oneof=paper ink auxiliary packaging"`
	DefaultSupplierID *uint64 `json:"defaultSupplierId"`
	LeadTime          int     `json:"leadTime"`
	SafetyStockMin    float64 `json:"safetyStockMin"`
	SafetyStockMax    float64 `json:"safetyStockMax"`
	// Paper fields
	PaperGrammage *float64 `json:"paperGrammage"`
	PaperLength   *float64 `json:"paperLength"`
	PaperWidth    *float64 `json:"paperWidth"`
	PaperType     string   `json:"paperType"`
	PaperBrand    string   `json:"paperBrand"`
	PaperOrigin   string   `json:"paperOrigin"`
	// Ink fields
	InkColorType string `json:"inkColorType"`
	InkColorCode string `json:"inkColorCode"`
	InkBrand     string `json:"inkBrand"`
	InkSeries    string `json:"inkSeries"`
	InkPantone   string `json:"inkPantone"`
	InkFormula   string `json:"inkFormula"`
	// Film fields
	FilmType      string   `json:"filmType"`
	FilmThickness *float64 `json:"filmThickness"`
	FilmWidth     *float64 `json:"filmWidth"`
	// Auxiliary fields
	AuxiliaryType string `json:"auxiliaryType"`
	Remark        string `json:"remark"`
}

// Create creates a new material
func (s *MaterialService) Create(ctx context.Context, req *CreateMaterialRequest) (*model.Material, error) {
	exists, err := s.materialRepo.ExistsByCode(ctx, req.Code, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrMaterialCodeExists
	}

	// Handle paper type association for paper materials
	// Validates: Requirements 4.1, 4.2, 1.5
	var paperTypeID *uint64
	if req.MaterialType == "paper" && req.PaperTypeID != nil && *req.PaperTypeID > 0 {
		// Validate paper type exists and is enabled (Requirement 1.5)
		if err := s.paperTypeService.CheckPaperTypeEnabled(ctx, *req.PaperTypeID); err != nil {
			return nil, err
		}

		// Get paper type to inherit grammage and brand (Requirement 4.2)
		paperType, err := s.paperTypeService.GetPaperType(ctx, *req.PaperTypeID)
		if err != nil {
			return nil, err
		}

		paperTypeID = req.PaperTypeID
		// Inherit grammage from paper type
		req.PaperGrammage = &paperType.Grammage
		// Inherit brand from paper type
		req.PaperBrand = paperType.Brand
	}

	material := &model.Material{
		Code:              req.Code,
		Name:              req.Name,
		Spec:              req.Spec,
		CategoryID:        req.CategoryID,
		PaperTypeID:       paperTypeID,
		BaseUnitID:        req.BaseUnitID,
		MaterialType:      model.MaterialType(req.MaterialType),
		DefaultSupplierID: req.DefaultSupplierID,
		LeadTime:          req.LeadTime,
		SafetyStockMin:    req.SafetyStockMin,
		SafetyStockMax:    req.SafetyStockMax,
		PaperGrammage:     req.PaperGrammage,
		PaperLength:       req.PaperLength,
		PaperWidth:        req.PaperWidth,
		PaperType:         req.PaperType,
		PaperBrand:        req.PaperBrand,
		PaperOrigin:       req.PaperOrigin,
		InkColorCode:      req.InkColorCode,
		InkBrand:          req.InkBrand,
		InkSeries:         req.InkSeries,
		InkPantone:        req.InkPantone,
		InkFormula:        req.InkFormula,
		FilmType:          req.FilmType,
		FilmThickness:     req.FilmThickness,
		FilmWidth:         req.FilmWidth,
		AuxiliaryType:     req.AuxiliaryType,
		Remark:            req.Remark,
	}

	if req.InkColorType != "" {
		inkColorType := model.InkColorType(req.InkColorType)
		material.InkColorType = &inkColorType
	}

	if err := s.materialRepo.Create(ctx, material); err != nil {
		return nil, err
	}

	return material, nil
}

// MaterialDetailResponse represents the detailed material response
type MaterialDetailResponse struct {
	ID                uint64  `json:"id"`
	Code              string  `json:"code"`
	Name              string  `json:"name"`
	Spec              string  `json:"spec"`
	CategoryID        *uint64 `json:"categoryId"`
	CategoryName      string  `json:"categoryName"`
	PaperTypeID       *uint64 `json:"paperTypeId"`
	BaseUnitID        uint64  `json:"baseUnitId"`
	UnitName          string  `json:"unitName"`
	MaterialType      string  `json:"materialType"`
	DefaultSupplierID *uint64 `json:"defaultSupplierId"`
	SupplierName      string  `json:"supplierName"`
	LeadTime          int     `json:"leadTime"`
	SafetyStockMin    float64 `json:"safetyStockMin"`
	SafetyStockMax    float64 `json:"safetyStockMax"`
	// Paper fields
	PaperGrammage   *float64 `json:"paperGrammage"`
	PaperLength     *float64 `json:"paperLength"`
	PaperWidth      *float64 `json:"paperWidth"`
	PaperType       string   `json:"paperType"`
	PaperBrand      string   `json:"paperBrand"`
	PaperOrigin     string   `json:"paperOrigin"`
	PaperReamWeight *float64 `json:"paperReamWeight"` // Calculated field
	// Ink fields
	InkColorType string `json:"inkColorType"`
	InkColorCode string `json:"inkColorCode"`
	InkBrand     string `json:"inkBrand"`
	InkSeries    string `json:"inkSeries"`
	InkPantone   string `json:"inkPantone"`
	InkFormula   string `json:"inkFormula"`
	// Film fields
	FilmType      string   `json:"filmType"`
	FilmThickness *float64 `json:"filmThickness"`
	FilmWidth     *float64 `json:"filmWidth"`
	// Auxiliary fields
	AuxiliaryType string `json:"auxiliaryType"`
	Remark        string `json:"remark"`
	CreatedBy     string `json:"createdBy"`
	CreatedAt     string `json:"createdAt"`
	UpdatedBy     string `json:"updatedBy"`
	UpdatedAt     string `json:"updatedAt"`
}

// GetByID returns a material by ID
func (s *MaterialService) GetByID(ctx context.Context, id uint64) (*MaterialDetailResponse, error) {
	material, err := s.materialRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrMaterialNotFound
		}
		return nil, err
	}

	createdByName := ""
	if user, err := s.userRepo.FindByID(ctx, material.CreatedBy); err == nil {
		createdByName = user.Name
	}
	updatedByName := ""
	if user, err := s.userRepo.FindByID(ctx, material.UpdatedBy); err == nil {
		updatedByName = user.Name
	}

	resp := &MaterialDetailResponse{
		ID:                material.ID,
		Code:              material.Code,
		Name:              material.Name,
		Spec:              material.Spec,
		CategoryID:        material.CategoryID,
		PaperTypeID:       material.PaperTypeID,
		BaseUnitID:        material.BaseUnitID,
		MaterialType:      string(material.MaterialType),
		DefaultSupplierID: material.DefaultSupplierID,
		LeadTime:          material.LeadTime,
		SafetyStockMin:    material.SafetyStockMin,
		SafetyStockMax:    material.SafetyStockMax,
		PaperGrammage:     material.PaperGrammage,
		PaperLength:       material.PaperLength,
		PaperWidth:        material.PaperWidth,
		PaperType:         material.PaperType,
		PaperBrand:        material.PaperBrand,
		PaperOrigin:       material.PaperOrigin,
		InkColorCode:      material.InkColorCode,
		InkBrand:          material.InkBrand,
		InkSeries:         material.InkSeries,
		InkPantone:        material.InkPantone,
		InkFormula:        material.InkFormula,
		FilmType:          material.FilmType,
		FilmThickness:     material.FilmThickness,
		FilmWidth:         material.FilmWidth,
		AuxiliaryType:     material.AuxiliaryType,
		Remark:            material.Remark,
		CreatedBy:         createdByName,
		CreatedAt:         material.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedBy:         updatedByName,
		UpdatedAt:         material.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	if material.Category != nil {
		resp.CategoryName = material.Category.Name
	}
	if material.Unit != nil {
		resp.UnitName = material.Unit.Name
	}
	if material.Supplier != nil {
		resp.SupplierName = material.Supplier.Name
	}
	if material.InkColorType != nil {
		resp.InkColorType = string(*material.InkColorType)
	}

	// Calculate paper ream weight if applicable
	if material.MaterialType == model.MaterialTypePaper &&
		material.PaperGrammage != nil && material.PaperLength != nil && material.PaperWidth != nil {
		reamWeight := CalculatePaperReamWeight(*material.PaperGrammage, *material.PaperLength, *material.PaperWidth)
		resp.PaperReamWeight = &reamWeight
	}

	return resp, nil
}

// UpdateMaterialRequest represents the request for updating a material
type UpdateMaterialRequest struct {
	Code              string  `json:"code" binding:"required,min=1,max=50"`
	Name              string  `json:"name" binding:"required,min=1,max=200"`
	Spec              string  `json:"spec" binding:"max=200"`
	CategoryID        *uint64 `json:"categoryId"`
	PaperTypeID       *uint64 `json:"paperTypeId"`
	BaseUnitID        uint64  `json:"baseUnitId" binding:"required"`
	MaterialType      string  `json:"materialType" binding:"required,oneof=paper ink auxiliary packaging"`
	DefaultSupplierID *uint64 `json:"defaultSupplierId"`
	LeadTime          int     `json:"leadTime"`
	SafetyStockMin    float64 `json:"safetyStockMin"`
	SafetyStockMax    float64 `json:"safetyStockMax"`
	// Paper fields
	PaperGrammage *float64 `json:"paperGrammage"`
	PaperLength   *float64 `json:"paperLength"`
	PaperWidth    *float64 `json:"paperWidth"`
	PaperType     string   `json:"paperType"`
	PaperBrand    string   `json:"paperBrand"`
	PaperOrigin   string   `json:"paperOrigin"`
	// Ink fields
	InkColorType string `json:"inkColorType"`
	InkColorCode string `json:"inkColorCode"`
	InkBrand     string `json:"inkBrand"`
	InkSeries    string `json:"inkSeries"`
	InkPantone   string `json:"inkPantone"`
	InkFormula   string `json:"inkFormula"`
	// Film fields
	FilmType      string   `json:"filmType"`
	FilmThickness *float64 `json:"filmThickness"`
	FilmWidth     *float64 `json:"filmWidth"`
	// Auxiliary fields
	AuxiliaryType string `json:"auxiliaryType"`
	Remark        string `json:"remark"`
}

// Update updates a material
func (s *MaterialService) Update(ctx context.Context, id uint64, req *UpdateMaterialRequest) error {
	material, err := s.materialRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrMaterialNotFound
		}
		return err
	}

	if req.Code != material.Code {
		exists, err := s.materialRepo.ExistsByCode(ctx, req.Code, id)
		if err != nil {
			return err
		}
		if exists {
			return ErrMaterialCodeExists
		}
	}

	// Handle paper type association for paper materials
	// Validates: Requirements 4.1, 4.2, 1.5
	var paperTypeID *uint64
	if req.MaterialType == "paper" && req.PaperTypeID != nil && *req.PaperTypeID > 0 {
		// Validate paper type exists and is enabled (Requirement 1.5)
		if err := s.paperTypeService.CheckPaperTypeEnabled(ctx, *req.PaperTypeID); err != nil {
			return err
		}

		// Get paper type to inherit grammage and brand (Requirement 4.2)
		paperType, err := s.paperTypeService.GetPaperType(ctx, *req.PaperTypeID)
		if err != nil {
			return err
		}

		paperTypeID = req.PaperTypeID
		// Inherit grammage from paper type
		req.PaperGrammage = &paperType.Grammage
		// Inherit brand from paper type
		req.PaperBrand = paperType.Brand
	}
	// If material type is not "paper", PaperTypeID is cleared (set to nil)

	material.Code = req.Code
	material.Name = req.Name
	material.Spec = req.Spec
	material.CategoryID = req.CategoryID
	material.PaperTypeID = paperTypeID
	material.BaseUnitID = req.BaseUnitID
	material.MaterialType = model.MaterialType(req.MaterialType)
	material.DefaultSupplierID = req.DefaultSupplierID
	material.LeadTime = req.LeadTime
	material.SafetyStockMin = req.SafetyStockMin
	material.SafetyStockMax = req.SafetyStockMax
	material.PaperGrammage = req.PaperGrammage
	material.PaperLength = req.PaperLength
	material.PaperWidth = req.PaperWidth
	material.PaperType = req.PaperType
	material.PaperBrand = req.PaperBrand
	material.PaperOrigin = req.PaperOrigin
	material.InkColorCode = req.InkColorCode
	material.InkBrand = req.InkBrand
	material.InkSeries = req.InkSeries
	material.InkPantone = req.InkPantone
	material.InkFormula = req.InkFormula
	material.FilmType = req.FilmType
	material.FilmThickness = req.FilmThickness
	material.FilmWidth = req.FilmWidth
	material.AuxiliaryType = req.AuxiliaryType
	material.Remark = req.Remark

	if req.InkColorType != "" {
		inkColorType := model.InkColorType(req.InkColorType)
		material.InkColorType = &inkColorType
	} else {
		material.InkColorType = nil
	}

	return s.materialRepo.Update(ctx, material)
}

// Delete deletes a material
func (s *MaterialService) Delete(ctx context.Context, id uint64) error {
	_, err := s.materialRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrMaterialNotFound
		}
		return err
	}

	hasStock, err := s.materialRepo.HasStock(ctx, id)
	if err != nil {
		return err
	}
	if hasStock {
		return ErrMaterialHasStock
	}

	hasUsage, err := s.materialRepo.HasUsage(ctx, id)
	if err != nil {
		return err
	}
	if hasUsage {
		return ErrMaterialHasUsage
	}

	return s.materialRepo.Delete(ctx, id)
}

// CalculatePaperReamWeight calculates the weight of one ream of paper
// Formula: weight = grammage * length * width * 500 / 1000000000
// grammage: g/m², length: mm, width: mm, result: kg
func CalculatePaperReamWeight(grammage, length, width float64) float64 {
	// Convert mm to m: length/1000, width/1000
	// 1 ream = 500 sheets
	// weight = grammage * (length/1000) * (width/1000) * 500 / 1000 (convert g to kg)
	// Simplified: weight = grammage * length * width * 500 / 1000000000
	weight := grammage * length * width * 500 / 1000000000
	// Round to 2 decimal places
	return math.Round(weight*100) / 100
}

// ConvertUnit converts a quantity from one unit to another
func (s *MaterialService) ConvertUnit(ctx context.Context, quantity float64, fromUnitID, toUnitID uint64) (float64, error) {
	if fromUnitID == toUnitID {
		return quantity, nil
	}

	conversion, err := s.unitRepo.GetConversion(ctx, fromUnitID, toUnitID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Try reverse conversion
			reverseConversion, err := s.unitRepo.GetConversion(ctx, toUnitID, fromUnitID)
			if err != nil {
				return 0, errors.New("单位换算关系不存在")
			}
			return quantity / reverseConversion.ConversionRate, nil
		}
		return 0, err
	}

	return quantity * conversion.ConversionRate, nil
}

// MaterialOption represents a material option for dropdown
type MaterialOption struct {
	ID           uint64 `json:"id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	Spec         string `json:"spec"`
	MaterialType string `json:"materialType"`
}

// GetAllOptions returns all materials for dropdown
func (s *MaterialService) GetAllOptions(ctx context.Context, materialType string) ([]MaterialOption, error) {
	materials, err := s.materialRepo.GetAll(ctx, materialType)
	if err != nil {
		return nil, err
	}

	result := make([]MaterialOption, len(materials))
	for i, m := range materials {
		result[i] = MaterialOption{
			ID:           m.ID,
			Code:         m.Code,
			Name:         m.Name,
			Spec:         m.Spec,
			MaterialType: string(m.MaterialType),
		}
	}

	return result, nil
}

// GetCategories returns all material categories
func (s *MaterialService) GetCategories(ctx context.Context) ([]model.MaterialCategory, error) {
	return s.categoryRepo.List(ctx)
}
