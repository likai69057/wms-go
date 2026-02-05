package service

import (
	"context"
	"errors"

	"wms/internal/model"
	"wms/internal/repository"

	"gorm.io/gorm"
)

var (
	// ErrWarehouseNotFound is returned when warehouse is not found
	ErrWarehouseNotFound = errors.New("仓库不存在")
	// ErrWarehouseCodeExists is returned when warehouse code already exists
	ErrWarehouseCodeExists = errors.New("仓库编码已存在")
	// ErrWarehouseHasLocations is returned when trying to delete a warehouse with locations
	ErrWarehouseHasLocations = errors.New("仓库存在库位，无法删除")
)

// WarehouseService handles warehouse business logic
type WarehouseService struct {
	warehouseRepo *repository.WarehouseRepository
	userRepo      *repository.UserRepository
}

// NewWarehouseService creates a new WarehouseService
func NewWarehouseService() *WarehouseService {
	return &WarehouseService{
		warehouseRepo: repository.NewWarehouseRepository(),
		userRepo:      repository.NewUserRepository(),
	}
}

// WarehouseListRequest represents the request for listing warehouses
type WarehouseListRequest struct {
	Code     string `form:"code"`
	Name     string `form:"name"`
	Status   *int8  `form:"status"`
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"pageSize,default=10"`
}

// WarehouseListResponse represents a warehouse in the list response
type WarehouseListResponse struct {
	ID        uint64  `json:"id"`
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Address   *string `json:"address"`
	Manager   *string `json:"manager"`
	Status    int8    `json:"status"`
	CreatedBy string  `json:"createdBy"`
	CreatedAt string  `json:"createdAt"`
	UpdatedBy string  `json:"updatedBy"`
	UpdatedAt string  `json:"updatedAt"`
}

// List returns a paginated list of warehouses
func (s *WarehouseService) List(ctx context.Context, req *WarehouseListRequest) ([]WarehouseListResponse, int64, error) {
	// Validate pagination
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}

	query := &repository.WarehouseListQuery{
		Code:     req.Code,
		Name:     req.Name,
		Status:   req.Status,
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	warehouses, total, err := s.warehouseRepo.List(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	// Convert to response
	result := make([]WarehouseListResponse, len(warehouses))
	for i, warehouse := range warehouses {
		createdByName := ""
		if user, err := s.userRepo.FindByID(ctx, warehouse.CreatedBy); err == nil {
			createdByName = user.Name
		}
		updatedByName := ""
		if user, err := s.userRepo.FindByID(ctx, warehouse.UpdatedBy); err == nil {
			updatedByName = user.Name
		}
		result[i] = WarehouseListResponse{
			ID:        warehouse.ID,
			Code:      warehouse.Code,
			Name:      warehouse.Name,
			Address:   warehouse.Address,
			Manager:   warehouse.Manager,
			Status:    warehouse.Status,
			CreatedBy: createdByName,
			CreatedAt: warehouse.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedBy: updatedByName,
			UpdatedAt: warehouse.UpdatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	return result, total, nil
}

// CreateWarehouseRequest represents the request for creating a warehouse
type CreateWarehouseRequest struct {
	Code    string  `json:"code" binding:"required,min=1,max=50"`
	Name    string  `json:"name" binding:"required,min=1,max=100"`
	Address *string `json:"address" binding:"omitempty,max=200"`
	Manager *string `json:"manager" binding:"omitempty,max=50"`
}

// Create creates a new warehouse
func (s *WarehouseService) Create(ctx context.Context, req *CreateWarehouseRequest) (*model.Warehouse, error) {
	// Check if code exists
	exists, err := s.warehouseRepo.ExistsByCode(ctx, req.Code, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrWarehouseCodeExists
	}

	warehouse := &model.Warehouse{
		Code:    req.Code,
		Name:    req.Name,
		Address: req.Address,
		Manager: req.Manager,
		Status:  model.WarehouseStatusEnabled,
	}

	if err := s.warehouseRepo.Create(ctx, warehouse); err != nil {
		return nil, err
	}

	return warehouse, nil
}

// WarehouseDetailResponse represents the detailed warehouse response
type WarehouseDetailResponse struct {
	ID        uint64  `json:"id"`
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Address   *string `json:"address"`
	Manager   *string `json:"manager"`
	Status    int8    `json:"status"`
	CreatedBy string  `json:"createdBy"`
	CreatedAt string  `json:"createdAt"`
	UpdatedBy string  `json:"updatedBy"`
	UpdatedAt string  `json:"updatedAt"`
}

// GetByID returns a warehouse by ID
func (s *WarehouseService) GetByID(ctx context.Context, id uint64) (*WarehouseDetailResponse, error) {
	warehouse, err := s.warehouseRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWarehouseNotFound
		}
		return nil, err
	}

	createdByName := ""
	if user, err := s.userRepo.FindByID(ctx, warehouse.CreatedBy); err == nil {
		createdByName = user.Name
	}
	updatedByName := ""
	if user, err := s.userRepo.FindByID(ctx, warehouse.UpdatedBy); err == nil {
		updatedByName = user.Name
	}

	return &WarehouseDetailResponse{
		ID:        warehouse.ID,
		Code:      warehouse.Code,
		Name:      warehouse.Name,
		Address:   warehouse.Address,
		Manager:   warehouse.Manager,
		Status:    warehouse.Status,
		CreatedBy: createdByName,
		CreatedAt: warehouse.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedBy: updatedByName,
		UpdatedAt: warehouse.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// UpdateWarehouseRequest represents the request for updating a warehouse
type UpdateWarehouseRequest struct {
	Code    string  `json:"code" binding:"required,min=1,max=50"`
	Name    string  `json:"name" binding:"required,min=1,max=100"`
	Address *string `json:"address" binding:"omitempty,max=200"`
	Manager *string `json:"manager" binding:"omitempty,max=50"`
}

// Update updates a warehouse
func (s *WarehouseService) Update(ctx context.Context, id uint64, req *UpdateWarehouseRequest) error {
	warehouse, err := s.warehouseRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrWarehouseNotFound
		}
		return err
	}

	// Check if code exists (excluding current warehouse)
	if req.Code != warehouse.Code {
		exists, err := s.warehouseRepo.ExistsByCode(ctx, req.Code, id)
		if err != nil {
			return err
		}
		if exists {
			return ErrWarehouseCodeExists
		}
	}

	warehouse.Code = req.Code
	warehouse.Name = req.Name
	warehouse.Address = req.Address
	warehouse.Manager = req.Manager

	return s.warehouseRepo.Update(ctx, warehouse)
}

// Delete deletes a warehouse
func (s *WarehouseService) Delete(ctx context.Context, id uint64) error {
	// Check if warehouse exists
	_, err := s.warehouseRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrWarehouseNotFound
		}
		return err
	}

	// Check if warehouse has locations
	hasLocations, err := s.warehouseRepo.HasLocations(ctx, id)
	if err != nil {
		return err
	}
	if hasLocations {
		return ErrWarehouseHasLocations
	}

	return s.warehouseRepo.Delete(ctx, id)
}

// UpdateWarehouseStatusRequest represents the request for updating warehouse status
type UpdateWarehouseStatusRequest struct {
	Status int8 `json:"status" binding:"oneof=0 1"`
}

// UpdateStatus updates a warehouse's status (enable/disable)
func (s *WarehouseService) UpdateStatus(ctx context.Context, id uint64, status int8) error {
	// Check if warehouse exists
	_, err := s.warehouseRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrWarehouseNotFound
		}
		return err
	}

	return s.warehouseRepo.UpdateStatus(ctx, id, status)
}

// WarehouseOption represents a warehouse option for dropdown lists
type WarehouseOption struct {
	ID   uint64 `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// GetAllOptions returns all enabled warehouses for dropdown lists
func (s *WarehouseService) GetAllOptions(ctx context.Context) ([]WarehouseOption, error) {
	warehouses, err := s.warehouseRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]WarehouseOption, len(warehouses))
	for i, warehouse := range warehouses {
		result[i] = WarehouseOption{
			ID:   warehouse.ID,
			Code: warehouse.Code,
			Name: warehouse.Name,
		}
	}

	return result, nil
}
