package service

import (
	"context"
	"errors"

	"wms/internal/model"
	"wms/internal/repository"

	"gorm.io/gorm"
)

var (
	// ErrSupplierNotFound is returned when supplier is not found
	ErrSupplierNotFound = errors.New("供应商不存在")
	// ErrSupplierCodeExists is returned when supplier code already exists
	ErrSupplierCodeExists = errors.New("供应商编码已存在")
	// ErrSupplierHasPurchaseOrders is returned when trying to delete a supplier with purchase orders
	ErrSupplierHasPurchaseOrders = errors.New("供应商已关联采购订单，无法删除")
	// ErrSupplierHasMaterials is returned when trying to delete a supplier that is default for materials
	ErrSupplierHasMaterials = errors.New("供应商已关联物料，无法删除")
)

// SupplierService handles supplier business logic
type SupplierService struct {
	supplierRepo *repository.SupplierRepository
	userRepo     *repository.UserRepository
}

// NewSupplierService creates a new SupplierService
func NewSupplierService() *SupplierService {
	return &SupplierService{
		supplierRepo: repository.NewSupplierRepository(),
		userRepo:     repository.NewUserRepository(),
	}
}

// SupplierListRequest represents the request for listing suppliers
type SupplierListRequest struct {
	Code     string `form:"code"`
	Name     string `form:"name"`
	Type     string `form:"type"`
	Grade    string `form:"grade"`
	Status   string `form:"status"`
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"pageSize,default=10"`
}

// SupplierListResponse represents a supplier in the list response
type SupplierListResponse struct {
	ID            uint64 `json:"id"`
	Code          string `json:"code"`
	Name          string `json:"name"`
	ShortName     string `json:"shortName"`
	Type          string `json:"type"`
	ContactPerson string `json:"contactPerson"`
	Phone         string `json:"phone"`
	Email         string `json:"email"`
	Grade         string `json:"grade"`
	Status        string `json:"status"`
	PaymentTerms  int    `json:"paymentTerms"`
	CreatedBy     string `json:"createdBy"`
	CreatedAt     string `json:"createdAt"`
}

// List returns a paginated list of suppliers
func (s *SupplierService) List(ctx context.Context, req *SupplierListRequest) ([]SupplierListResponse, int64, error) {
	// Validate pagination
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}

	query := &repository.SupplierListQuery{
		Code:     req.Code,
		Name:     req.Name,
		Type:     req.Type,
		Grade:    req.Grade,
		Status:   req.Status,
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	suppliers, total, err := s.supplierRepo.List(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	// Convert to response
	result := make([]SupplierListResponse, len(suppliers))
	for i, supplier := range suppliers {
		createdByName := ""
		if user, err := s.userRepo.FindByID(ctx, supplier.CreatedBy); err == nil {
			createdByName = user.Name
		}
		result[i] = SupplierListResponse{
			ID:            supplier.ID,
			Code:          supplier.Code,
			Name:          supplier.Name,
			ShortName:     supplier.ShortName,
			Type:          string(supplier.Type),
			ContactPerson: supplier.ContactPerson,
			Phone:         supplier.Phone,
			Email:         supplier.Email,
			Grade:         string(supplier.Grade),
			Status:        string(supplier.Status),
			PaymentTerms:  supplier.PaymentTerms,
			CreatedBy:     createdByName,
			CreatedAt:     supplier.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	return result, total, nil
}

// CreateSupplierRequest represents the request for creating a supplier
type CreateSupplierRequest struct {
	Code          string `json:"code" binding:"required,min=1,max=50"`
	Name          string `json:"name" binding:"required,min=1,max=200"`
	ShortName     string `json:"shortName" binding:"max=100"`
	Type          string `json:"type" binding:"required,oneof=paper ink auxiliary comprehensive"`
	ContactPerson string `json:"contactPerson" binding:"max=100"`
	Phone         string `json:"phone" binding:"max=50"`
	Email         string `json:"email" binding:"max=100"`
	Address       string `json:"address" binding:"max=500"`
	BankName      string `json:"bankName" binding:"max=200"`
	BankAccount   string `json:"bankAccount" binding:"max=100"`
	TaxNumber     string `json:"taxNumber" binding:"max=50"`
	Grade         string `json:"grade" binding:"omitempty,oneof=A B C D"`
	Status        string `json:"status" binding:"omitempty,oneof=qualified pending blacklist"`
	Qualification string `json:"qualification"`
	PaymentTerms  int    `json:"paymentTerms"`
	Remark        string `json:"remark"`
}

// Create creates a new supplier
func (s *SupplierService) Create(ctx context.Context, req *CreateSupplierRequest) (*model.Supplier, error) {
	// Check if code exists
	exists, err := s.supplierRepo.ExistsByCode(ctx, req.Code, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrSupplierCodeExists
	}

	// Set defaults
	grade := model.SupplierGrade(req.Grade)
	if grade == "" {
		grade = model.SupplierGradeC
	}
	status := model.SupplierStatus(req.Status)
	if status == "" {
		status = model.SupplierStatusPending
	}

	paymentTerms := req.PaymentTerms
	if paymentTerms <= 0 {
		paymentTerms = 30 // 默认30天
	}

	supplier := &model.Supplier{
		Code:          req.Code,
		Name:          req.Name,
		ShortName:     req.ShortName,
		Type:          model.SupplierType(req.Type),
		ContactPerson: req.ContactPerson,
		Phone:         req.Phone,
		Email:         req.Email,
		Address:       req.Address,
		BankName:      req.BankName,
		BankAccount:   req.BankAccount,
		TaxNumber:     req.TaxNumber,
		Grade:         grade,
		Status:        status,
		Qualification: req.Qualification,
		PaymentTerms:  paymentTerms,
		Remark:        req.Remark,
	}

	if err := s.supplierRepo.Create(ctx, supplier); err != nil {
		return nil, err
	}

	return supplier, nil
}

// SupplierDetailResponse represents the detailed supplier response
type SupplierDetailResponse struct {
	ID            uint64 `json:"id"`
	Code          string `json:"code"`
	Name          string `json:"name"`
	ShortName     string `json:"shortName"`
	Type          string `json:"type"`
	ContactPerson string `json:"contactPerson"`
	Phone         string `json:"phone"`
	Email         string `json:"email"`
	Address       string `json:"address"`
	BankName      string `json:"bankName"`
	BankAccount   string `json:"bankAccount"`
	TaxNumber     string `json:"taxNumber"`
	Grade         string `json:"grade"`
	Status        string `json:"status"`
	Qualification string `json:"qualification"`
	PaymentTerms  int    `json:"paymentTerms"`
	Remark        string `json:"remark"`
	CreatedBy     string `json:"createdBy"`
	CreatedAt     string `json:"createdAt"`
	UpdatedBy     string `json:"updatedBy"`
	UpdatedAt     string `json:"updatedAt"`
}

// GetByID returns a supplier by ID
func (s *SupplierService) GetByID(ctx context.Context, id uint64) (*SupplierDetailResponse, error) {
	supplier, err := s.supplierRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSupplierNotFound
		}
		return nil, err
	}

	createdByName := ""
	if user, err := s.userRepo.FindByID(ctx, supplier.CreatedBy); err == nil {
		createdByName = user.Name
	}
	updatedByName := ""
	if user, err := s.userRepo.FindByID(ctx, supplier.UpdatedBy); err == nil {
		updatedByName = user.Name
	}

	return &SupplierDetailResponse{
		ID:            supplier.ID,
		Code:          supplier.Code,
		Name:          supplier.Name,
		ShortName:     supplier.ShortName,
		Type:          string(supplier.Type),
		ContactPerson: supplier.ContactPerson,
		Phone:         supplier.Phone,
		Email:         supplier.Email,
		Address:       supplier.Address,
		BankName:      supplier.BankName,
		BankAccount:   supplier.BankAccount,
		TaxNumber:     supplier.TaxNumber,
		Grade:         string(supplier.Grade),
		Status:        string(supplier.Status),
		Qualification: supplier.Qualification,
		PaymentTerms:  supplier.PaymentTerms,
		Remark:        supplier.Remark,
		CreatedBy:     createdByName,
		CreatedAt:     supplier.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedBy:     updatedByName,
		UpdatedAt:     supplier.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// UpdateSupplierRequest represents the request for updating a supplier
type UpdateSupplierRequest struct {
	Code          string `json:"code" binding:"required,min=1,max=50"`
	Name          string `json:"name" binding:"required,min=1,max=200"`
	ShortName     string `json:"shortName" binding:"max=100"`
	Type          string `json:"type" binding:"required,oneof=paper ink auxiliary comprehensive"`
	ContactPerson string `json:"contactPerson" binding:"max=100"`
	Phone         string `json:"phone" binding:"max=50"`
	Email         string `json:"email" binding:"max=100"`
	Address       string `json:"address" binding:"max=500"`
	BankName      string `json:"bankName" binding:"max=200"`
	BankAccount   string `json:"bankAccount" binding:"max=100"`
	TaxNumber     string `json:"taxNumber" binding:"max=50"`
	Grade         string `json:"grade" binding:"omitempty,oneof=A B C D"`
	Status        string `json:"status" binding:"omitempty,oneof=qualified pending blacklist"`
	Qualification string `json:"qualification"`
	PaymentTerms  int    `json:"paymentTerms"`
	Remark        string `json:"remark"`
}

// Update updates a supplier
func (s *SupplierService) Update(ctx context.Context, id uint64, req *UpdateSupplierRequest) error {
	supplier, err := s.supplierRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrSupplierNotFound
		}
		return err
	}

	// Check if code exists (excluding current supplier)
	if req.Code != supplier.Code {
		exists, err := s.supplierRepo.ExistsByCode(ctx, req.Code, id)
		if err != nil {
			return err
		}
		if exists {
			return ErrSupplierCodeExists
		}
	}

	supplier.Code = req.Code
	supplier.Name = req.Name
	supplier.ShortName = req.ShortName
	supplier.Type = model.SupplierType(req.Type)
	supplier.ContactPerson = req.ContactPerson
	supplier.Phone = req.Phone
	supplier.Email = req.Email
	supplier.Address = req.Address
	supplier.BankName = req.BankName
	supplier.BankAccount = req.BankAccount
	supplier.TaxNumber = req.TaxNumber
	if req.Grade != "" {
		supplier.Grade = model.SupplierGrade(req.Grade)
	}
	if req.Status != "" {
		supplier.Status = model.SupplierStatus(req.Status)
	}
	supplier.Qualification = req.Qualification
	if req.PaymentTerms > 0 {
		supplier.PaymentTerms = req.PaymentTerms
	}
	supplier.Remark = req.Remark

	return s.supplierRepo.Update(ctx, supplier)
}

// Delete deletes a supplier
func (s *SupplierService) Delete(ctx context.Context, id uint64) error {
	// Check if supplier exists
	_, err := s.supplierRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrSupplierNotFound
		}
		return err
	}

	// Check if supplier has purchase orders
	hasPO, err := s.supplierRepo.HasPurchaseOrders(ctx, id)
	if err != nil {
		return err
	}
	if hasPO {
		return ErrSupplierHasPurchaseOrders
	}

	// Check if supplier is default for any materials
	hasMat, err := s.supplierRepo.HasMaterials(ctx, id)
	if err != nil {
		return err
	}
	if hasMat {
		return ErrSupplierHasMaterials
	}

	return s.supplierRepo.Delete(ctx, id)
}

// GetPurchaseStats returns purchase statistics for a supplier
func (s *SupplierService) GetPurchaseStats(ctx context.Context, id uint64) (*repository.SupplierPurchaseStats, error) {
	// Check if supplier exists
	_, err := s.supplierRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSupplierNotFound
		}
		return nil, err
	}

	return s.supplierRepo.GetPurchaseStats(ctx, id)
}

// SupplierOption represents a supplier option for dropdown
type SupplierOption struct {
	ID   uint64 `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// GetAllOptions returns all suppliers for dropdown
func (s *SupplierService) GetAllOptions(ctx context.Context) ([]SupplierOption, error) {
	suppliers, err := s.supplierRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]SupplierOption, len(suppliers))
	for i, supplier := range suppliers {
		result[i] = SupplierOption{
			ID:   supplier.ID,
			Code: supplier.Code,
			Name: supplier.Name,
			Type: string(supplier.Type),
		}
	}

	return result, nil
}
