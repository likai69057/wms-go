package repository

import (
	"context"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// LocationRepository handles location data access
type LocationRepository struct {
	db *gorm.DB
}

// NewLocationRepository creates a new LocationRepository
func NewLocationRepository() *LocationRepository {
	return &LocationRepository{
		db: database.GetDB(),
	}
}

// getDB returns the database instance, refreshing if needed
func (r *LocationRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// LocationListQuery represents the query parameters for location list
type LocationListQuery struct {
	WarehouseID uint64
	Code        string
	Zone        string
	Status      *int8
	Page        int
	PageSize    int
}

// List returns a paginated list of locations
func (r *LocationRepository) List(ctx context.Context, query *LocationListQuery) ([]model.Location, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var locations []model.Location
	var total int64

	tx := db.WithContext(ctx).Model(&model.Location{})

	// Apply filters
	if query.WarehouseID > 0 {
		tx = tx.Where("warehouse_id = ?", query.WarehouseID)
	}
	if query.Code != "" {
		tx = tx.Where("code LIKE ?", "%"+query.Code+"%")
	}
	if query.Zone != "" {
		tx = tx.Where("zone = ?", query.Zone)
	}
	if query.Status != nil {
		tx = tx.Where("status = ?", *query.Status)
	}

	// Count total
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination and preload warehouse
	offset := (query.Page - 1) * query.PageSize
	if err := tx.Preload("Warehouse").Offset(offset).Limit(query.PageSize).Order("id DESC").Find(&locations).Error; err != nil {
		return nil, 0, err
	}

	return locations, total, nil
}

// FindByID finds a location by ID
func (r *LocationRepository) FindByID(ctx context.Context, id uint64) (*model.Location, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var location model.Location
	err := db.WithContext(ctx).Preload("Warehouse").First(&location, id).Error
	if err != nil {
		return nil, err
	}
	return &location, nil
}

// FindByCode finds a location by code within a warehouse
func (r *LocationRepository) FindByCode(ctx context.Context, warehouseID uint64, code string) (*model.Location, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var location model.Location
	err := db.WithContext(ctx).Where("warehouse_id = ? AND code = ?", warehouseID, code).First(&location).Error
	if err != nil {
		return nil, err
	}
	return &location, nil
}

// FindByBarcode finds a location by barcode
func (r *LocationRepository) FindByBarcode(ctx context.Context, barcode string) (*model.Location, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var location model.Location
	err := db.WithContext(ctx).Preload("Warehouse").Where("barcode = ?", barcode).First(&location).Error
	if err != nil {
		return nil, err
	}
	return &location, nil
}

// FindByCodeGlobal finds a location by code across all warehouses
func (r *LocationRepository) FindByCodeGlobal(ctx context.Context, code string) (*model.Location, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var location model.Location
	err := db.WithContext(ctx).Preload("Warehouse").Where("code = ?", code).First(&location).Error
	if err != nil {
		return nil, err
	}
	return &location, nil
}

// Create creates a new location
func (r *LocationRepository) Create(ctx context.Context, location *model.Location) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(location).Error
}

// Update updates a location
func (r *LocationRepository) Update(ctx context.Context, location *model.Location) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(location).Error
}

// Delete soft deletes a location
func (r *LocationRepository) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.Location{}, id).Error
}

// ExistsByCode checks if a location code already exists within a warehouse (excluding a specific location ID)
func (r *LocationRepository) ExistsByCode(ctx context.Context, warehouseID uint64, code string, excludeID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	tx := db.WithContext(ctx).Model(&model.Location{}).Where("warehouse_id = ? AND code = ?", warehouseID, code)
	if excludeID > 0 {
		tx = tx.Where("id != ?", excludeID)
	}
	if err := tx.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// HasStock checks if a location has any stock (box codes)
func (r *LocationRepository) HasStock(ctx context.Context, locationID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	// Check if there are any box codes at this location with status 'on_shelf'
	err := db.WithContext(ctx).Table("box_codes").
		Where("location_id = ? AND status = ?", locationID, "on_shelf").
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// UpdateStatus updates a location's status
func (r *LocationRepository) UpdateStatus(ctx context.Context, id uint64, status int8) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Model(&model.Location{}).Where("id = ?", id).Update("status", status).Error
}

// GetByWarehouse returns all enabled locations for a warehouse (for dropdown lists)
func (r *LocationRepository) GetByWarehouse(ctx context.Context, warehouseID uint64) ([]model.Location, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var locations []model.Location
	err := db.WithContext(ctx).
		Where("warehouse_id = ? AND status = ?", warehouseID, model.LocationStatusEnabled).
		Order("code ASC").
		Find(&locations).Error
	if err != nil {
		return nil, err
	}
	return locations, nil
}

// GetZonesByWarehouse returns distinct zones for a warehouse
func (r *LocationRepository) GetZonesByWarehouse(ctx context.Context, warehouseID uint64) ([]string, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var zones []string
	err := db.WithContext(ctx).Model(&model.Location{}).
		Where("warehouse_id = ?", warehouseID).
		Distinct("zone").
		Order("zone ASC").
		Pluck("zone", &zones).Error
	if err != nil {
		return nil, err
	}
	return zones, nil
}

// BatchCreate creates multiple locations in a single transaction
func (r *LocationRepository) BatchCreate(ctx context.Context, locations []model.Location) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).CreateInBatches(locations, 100).Error
}

// GetByIDs returns locations by their IDs
func (r *LocationRepository) GetByIDs(ctx context.Context, ids []uint64) ([]model.Location, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var locations []model.Location
	err := db.WithContext(ctx).Preload("Warehouse").Where("id IN ?", ids).Find(&locations).Error
	if err != nil {
		return nil, err
	}
	return locations, nil
}
