package service

import (
	"context"
	"errors"
	"fmt"

	"wms/internal/model"
	"wms/internal/repository"

	"gorm.io/gorm"
)

var (
	// ErrLocationNotFound is returned when location is not found
	ErrLocationNotFound = errors.New("库位不存在")
	// ErrLocationCodeExists is returned when location code already exists in the warehouse
	ErrLocationCodeExists = errors.New("库位编码已存在")
	// ErrLocationHasStock is returned when trying to delete a location with stock
	ErrLocationHasStock = errors.New("库位存在库存，无法删除")
	// ErrWarehouseNotFoundForLocation is returned when warehouse is not found for location
	ErrWarehouseNotFoundForLocation = errors.New("所属仓库不存在")
)

// LocationService handles location business logic
type LocationService struct {
	locationRepo  *repository.LocationRepository
	warehouseRepo *repository.WarehouseRepository
	userRepo      *repository.UserRepository
}

// NewLocationService creates a new LocationService
func NewLocationService() *LocationService {
	return &LocationService{
		locationRepo:  repository.NewLocationRepository(),
		warehouseRepo: repository.NewWarehouseRepository(),
		userRepo:      repository.NewUserRepository(),
	}
}

// LocationListRequest represents the request for listing locations
type LocationListRequest struct {
	WarehouseID uint64 `form:"warehouseId"`
	Code        string `form:"code"`
	Zone        string `form:"zone"`
	Status      *int8  `form:"status"`
	Page        int    `form:"page,default=1"`
	PageSize    int    `form:"pageSize,default=10"`
}

// LocationListResponse represents a location in the list response
type LocationListResponse struct {
	ID            uint64 `json:"id"`
	WarehouseID   uint64 `json:"warehouseId"`
	WarehouseName string `json:"warehouseName"`
	Code          string `json:"code"`
	Zone          string `json:"zone"`
	Row           string `json:"row"`
	Shelf         string `json:"shelf"`
	Level         string `json:"level"`
	Barcode       string `json:"barcode"`
	Status        int8   `json:"status"`
	CreatedBy     string `json:"createdBy"`
	CreatedAt     string `json:"createdAt"`
	UpdatedBy     string `json:"updatedBy"`
	UpdatedAt     string `json:"updatedAt"`
}

// List returns a paginated list of locations
func (s *LocationService) List(ctx context.Context, req *LocationListRequest) ([]LocationListResponse, int64, error) {
	// Validate pagination
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}

	query := &repository.LocationListQuery{
		WarehouseID: req.WarehouseID,
		Code:        req.Code,
		Zone:        req.Zone,
		Status:      req.Status,
		Page:        req.Page,
		PageSize:    req.PageSize,
	}

	locations, total, err := s.locationRepo.List(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	// Convert to response
	result := make([]LocationListResponse, len(locations))
	for i, location := range locations {
		warehouseName := ""
		if location.Warehouse != nil {
			warehouseName = location.Warehouse.Name
		}
		createdByName := ""
		if user, err := s.userRepo.FindByID(ctx, location.CreatedBy); err == nil {
			createdByName = user.Name
		}
		updatedByName := ""
		if user, err := s.userRepo.FindByID(ctx, location.UpdatedBy); err == nil {
			updatedByName = user.Name
		}
		result[i] = LocationListResponse{
			ID:            location.ID,
			WarehouseID:   location.WarehouseID,
			WarehouseName: warehouseName,
			Code:          location.Code,
			Zone:          location.Zone,
			Row:           location.Row,
			Shelf:         location.Shelf,
			Level:         location.Level,
			Barcode:       location.Barcode,
			Status:        location.Status,
			CreatedBy:     createdByName,
			CreatedAt:     location.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedBy:     updatedByName,
			UpdatedAt:     location.UpdatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	return result, total, nil
}

// CreateLocationRequest represents the request for creating a location
type CreateLocationRequest struct {
	WarehouseID uint64 `json:"warehouseId" binding:"required"`
	Zone        string `json:"zone" binding:"required,min=1,max=10"`
	Row         string `json:"row" binding:"required,min=1,max=10"`
	Shelf       string `json:"shelf" binding:"required,min=1,max=10"`
	Level       string `json:"level" binding:"required,min=1,max=10"`
}

// Create creates a new location
func (s *LocationService) Create(ctx context.Context, req *CreateLocationRequest) (*model.Location, error) {
	// Check if warehouse exists
	warehouse, err := s.warehouseRepo.FindByID(ctx, req.WarehouseID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWarehouseNotFoundForLocation
		}
		return nil, err
	}
	if warehouse == nil {
		return nil, ErrWarehouseNotFoundForLocation
	}

	// Generate location code: Zone-Row-Shelf-Level
	code := model.GenerateLocationCode(req.Zone, req.Row, req.Shelf, req.Level)

	// Check if code exists in this warehouse
	exists, err := s.locationRepo.ExistsByCode(ctx, req.WarehouseID, code, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrLocationCodeExists
	}

	location := &model.Location{
		WarehouseID: req.WarehouseID,
		Code:        code,
		Zone:        req.Zone,
		Row:         req.Row,
		Shelf:       req.Shelf,
		Level:       req.Level,
		Status:      model.LocationStatusEnabled,
	}

	// Generate barcode
	location.Barcode = location.GenerateBarcode()

	if err := s.locationRepo.Create(ctx, location); err != nil {
		return nil, err
	}

	return location, nil
}

// LocationDetailResponse represents the detailed location response
type LocationDetailResponse struct {
	ID            uint64 `json:"id"`
	WarehouseID   uint64 `json:"warehouseId"`
	WarehouseName string `json:"warehouseName"`
	Code          string `json:"code"`
	Zone          string `json:"zone"`
	Row           string `json:"row"`
	Shelf         string `json:"shelf"`
	Level         string `json:"level"`
	Barcode       string `json:"barcode"`
	Status        int8   `json:"status"`
	CreatedBy     string `json:"createdBy"`
	CreatedAt     string `json:"createdAt"`
	UpdatedBy     string `json:"updatedBy"`
	UpdatedAt     string `json:"updatedAt"`
}

// GetByID returns a location by ID
func (s *LocationService) GetByID(ctx context.Context, id uint64) (*LocationDetailResponse, error) {
	location, err := s.locationRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrLocationNotFound
		}
		return nil, err
	}

	warehouseName := ""
	if location.Warehouse != nil {
		warehouseName = location.Warehouse.Name
	}

	createdByName := ""
	if user, err := s.userRepo.FindByID(ctx, location.CreatedBy); err == nil {
		createdByName = user.Name
	}
	updatedByName := ""
	if user, err := s.userRepo.FindByID(ctx, location.UpdatedBy); err == nil {
		updatedByName = user.Name
	}

	return &LocationDetailResponse{
		ID:            location.ID,
		WarehouseID:   location.WarehouseID,
		WarehouseName: warehouseName,
		Code:          location.Code,
		Zone:          location.Zone,
		Row:           location.Row,
		Shelf:         location.Shelf,
		Level:         location.Level,
		Barcode:       location.Barcode,
		Status:        location.Status,
		CreatedBy:     createdByName,
		CreatedAt:     location.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedBy:     updatedByName,
		UpdatedAt:     location.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// UpdateLocationRequest represents the request for updating a location
type UpdateLocationRequest struct {
	WarehouseID uint64 `json:"warehouseId" binding:"required"`
	Zone        string `json:"zone" binding:"required,min=1,max=10"`
	Row         string `json:"row" binding:"required,min=1,max=10"`
	Shelf       string `json:"shelf" binding:"required,min=1,max=10"`
	Level       string `json:"level" binding:"required,min=1,max=10"`
}

// Update updates a location
func (s *LocationService) Update(ctx context.Context, id uint64, req *UpdateLocationRequest) error {
	location, err := s.locationRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrLocationNotFound
		}
		return err
	}

	// Check if warehouse exists
	warehouse, err := s.warehouseRepo.FindByID(ctx, req.WarehouseID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrWarehouseNotFoundForLocation
		}
		return err
	}
	if warehouse == nil {
		return ErrWarehouseNotFoundForLocation
	}

	// Generate new location code
	newCode := model.GenerateLocationCode(req.Zone, req.Row, req.Shelf, req.Level)

	// Check if code exists (excluding current location)
	if newCode != location.Code || req.WarehouseID != location.WarehouseID {
		exists, err := s.locationRepo.ExistsByCode(ctx, req.WarehouseID, newCode, id)
		if err != nil {
			return err
		}
		if exists {
			return ErrLocationCodeExists
		}
	}

	location.WarehouseID = req.WarehouseID
	location.Code = newCode
	location.Zone = req.Zone
	location.Row = req.Row
	location.Shelf = req.Shelf
	location.Level = req.Level
	location.Barcode = location.GenerateBarcode()

	return s.locationRepo.Update(ctx, location)
}

// Delete deletes a location
func (s *LocationService) Delete(ctx context.Context, id uint64) error {
	// Check if location exists
	_, err := s.locationRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrLocationNotFound
		}
		return err
	}

	// Check if location has stock
	hasStock, err := s.locationRepo.HasStock(ctx, id)
	if err != nil {
		return err
	}
	if hasStock {
		return ErrLocationHasStock
	}

	return s.locationRepo.Delete(ctx, id)
}

// UpdateLocationStatusRequest represents the request for updating location status
type UpdateLocationStatusRequest struct {
	Status int8 `json:"status" binding:"oneof=0 1"`
}

// UpdateStatus updates a location's status (enable/disable)
func (s *LocationService) UpdateStatus(ctx context.Context, id uint64, status int8) error {
	// Check if location exists
	_, err := s.locationRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrLocationNotFound
		}
		return err
	}

	return s.locationRepo.UpdateStatus(ctx, id, status)
}

// LocationOption represents a location option for dropdown lists
type LocationOption struct {
	ID   uint64 `json:"id"`
	Code string `json:"code"`
}

// GetOptionsByWarehouse returns all enabled locations for a warehouse (for dropdown lists)
func (s *LocationService) GetOptionsByWarehouse(ctx context.Context, warehouseID uint64) ([]LocationOption, error) {
	locations, err := s.locationRepo.GetByWarehouse(ctx, warehouseID)
	if err != nil {
		return nil, err
	}

	result := make([]LocationOption, len(locations))
	for i, location := range locations {
		result[i] = LocationOption{
			ID:   location.ID,
			Code: location.Code,
		}
	}

	return result, nil
}

// GetZonesByWarehouse returns distinct zones for a warehouse
func (s *LocationService) GetZonesByWarehouse(ctx context.Context, warehouseID uint64) ([]string, error) {
	return s.locationRepo.GetZonesByWarehouse(ctx, warehouseID)
}

// BatchCreateLocationRequest represents the request for batch creating locations
type BatchCreateLocationRequest struct {
	WarehouseID uint64 `json:"warehouseId" binding:"required"`
	Zone        string `json:"zone" binding:"required,min=1,max=10"`
	RowStart    int    `json:"rowStart" binding:"required,min=1"`
	RowEnd      int    `json:"rowEnd" binding:"required,min=1"`
	ShelfStart  int    `json:"shelfStart" binding:"required,min=1"`
	ShelfEnd    int    `json:"shelfEnd" binding:"required,min=1"`
	LevelStart  int    `json:"levelStart" binding:"required,min=1"`
	LevelEnd    int    `json:"levelEnd" binding:"required,min=1"`
}

// BatchCreate creates multiple locations at once
func (s *LocationService) BatchCreate(ctx context.Context, req *BatchCreateLocationRequest) (int, error) {
	// Check if warehouse exists
	warehouse, err := s.warehouseRepo.FindByID(ctx, req.WarehouseID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, ErrWarehouseNotFoundForLocation
		}
		return 0, err
	}
	if warehouse == nil {
		return 0, ErrWarehouseNotFoundForLocation
	}

	// Validate ranges
	if req.RowEnd < req.RowStart || req.ShelfEnd < req.ShelfStart || req.LevelEnd < req.LevelStart {
		return 0, errors.New("结束值必须大于等于起始值")
	}

	// Generate locations
	var locations []model.Location
	for row := req.RowStart; row <= req.RowEnd; row++ {
		for shelf := req.ShelfStart; shelf <= req.ShelfEnd; shelf++ {
			for level := req.LevelStart; level <= req.LevelEnd; level++ {
				rowStr := fmt.Sprintf("%02d", row)
				shelfStr := fmt.Sprintf("%02d", shelf)
				levelStr := fmt.Sprintf("%02d", level)
				code := model.GenerateLocationCode(req.Zone, rowStr, shelfStr, levelStr)

				// Check if code already exists
				exists, err := s.locationRepo.ExistsByCode(ctx, req.WarehouseID, code, 0)
				if err != nil {
					return 0, err
				}
				if exists {
					continue // Skip existing locations
				}

				location := model.Location{
					WarehouseID: req.WarehouseID,
					Code:        code,
					Zone:        req.Zone,
					Row:         rowStr,
					Shelf:       shelfStr,
					Level:       levelStr,
					Status:      model.LocationStatusEnabled,
				}
				location.Barcode = location.GenerateBarcode()
				locations = append(locations, location)
			}
		}
	}

	if len(locations) == 0 {
		return 0, nil
	}

	if err := s.locationRepo.BatchCreate(ctx, locations); err != nil {
		return 0, err
	}

	return len(locations), nil
}

// LocationBarcodeResponse represents the barcode data for a location
type LocationBarcodeResponse struct {
	ID            uint64 `json:"id"`
	Code          string `json:"code"`
	Barcode       string `json:"barcode"`
	WarehouseName string `json:"warehouseName"`
	Zone          string `json:"zone"`
	Row           string `json:"row"`
	Shelf         string `json:"shelf"`
	Level         string `json:"level"`
}

// GetBarcodes returns barcode data for specified locations (for printing)
func (s *LocationService) GetBarcodes(ctx context.Context, ids []uint64) ([]LocationBarcodeResponse, error) {
	locations, err := s.locationRepo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	result := make([]LocationBarcodeResponse, len(locations))
	for i, location := range locations {
		warehouseName := ""
		if location.Warehouse != nil {
			warehouseName = location.Warehouse.Name
		}
		result[i] = LocationBarcodeResponse{
			ID:            location.ID,
			Code:          location.Code,
			Barcode:       location.Barcode,
			WarehouseName: warehouseName,
			Zone:          location.Zone,
			Row:           location.Row,
			Shelf:         location.Shelf,
			Level:         location.Level,
		}
	}

	return result, nil
}

// GetByBarcode returns a location by its barcode
func (s *LocationService) GetByBarcode(ctx context.Context, barcode string) (*LocationDetailResponse, error) {
	location, err := s.locationRepo.FindByBarcode(ctx, barcode)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrLocationNotFound
		}
		return nil, err
	}

	warehouseName := ""
	if location.Warehouse != nil {
		warehouseName = location.Warehouse.Name
	}

	createdByName := ""
	if user, err := s.userRepo.FindByID(ctx, location.CreatedBy); err == nil {
		createdByName = user.Name
	}
	updatedByName := ""
	if user, err := s.userRepo.FindByID(ctx, location.UpdatedBy); err == nil {
		updatedByName = user.Name
	}

	return &LocationDetailResponse{
		ID:            location.ID,
		WarehouseID:   location.WarehouseID,
		WarehouseName: warehouseName,
		Code:          location.Code,
		Zone:          location.Zone,
		Row:           location.Row,
		Shelf:         location.Shelf,
		Level:         location.Level,
		Barcode:       location.Barcode,
		Status:        location.Status,
		CreatedBy:     createdByName,
		CreatedAt:     location.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedBy:     updatedByName,
		UpdatedAt:     location.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}
