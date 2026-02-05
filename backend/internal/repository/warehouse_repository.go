package repository

import (
	"context"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// WarehouseRepository handles warehouse data access
type WarehouseRepository struct {
	db *gorm.DB
}

// NewWarehouseRepository creates a new WarehouseRepository
func NewWarehouseRepository() *WarehouseRepository {
	return &WarehouseRepository{
		db: database.GetDB(),
	}
}

// getDB returns the database instance, refreshing if needed
func (r *WarehouseRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// WarehouseListQuery represents the query parameters for warehouse list
type WarehouseListQuery struct {
	Code     string
	Name     string
	Status   *int8
	Page     int
	PageSize int
}

// List returns a paginated list of warehouses
func (r *WarehouseRepository) List(ctx context.Context, query *WarehouseListQuery) ([]model.Warehouse, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var warehouses []model.Warehouse
	var total int64

	tx := db.WithContext(ctx).Model(&model.Warehouse{})

	// Apply filters - fuzzy search for code and name
	if query.Code != "" {
		tx = tx.Where("code LIKE ?", "%"+query.Code+"%")
	}
	if query.Name != "" {
		tx = tx.Where("name LIKE ?", "%"+query.Name+"%")
	}
	if query.Status != nil {
		tx = tx.Where("status = ?", *query.Status)
	}

	// Count total
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	offset := (query.Page - 1) * query.PageSize
	if err := tx.Offset(offset).Limit(query.PageSize).Order("id DESC").Find(&warehouses).Error; err != nil {
		return nil, 0, err
	}

	return warehouses, total, nil
}

// FindByID finds a warehouse by ID
func (r *WarehouseRepository) FindByID(ctx context.Context, id uint64) (*model.Warehouse, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var warehouse model.Warehouse
	err := db.WithContext(ctx).First(&warehouse, id).Error
	if err != nil {
		return nil, err
	}
	return &warehouse, nil
}

// FindByCode finds a warehouse by code
func (r *WarehouseRepository) FindByCode(ctx context.Context, code string) (*model.Warehouse, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var warehouse model.Warehouse
	err := db.WithContext(ctx).Where("code = ?", code).First(&warehouse).Error
	if err != nil {
		return nil, err
	}
	return &warehouse, nil
}

// Create creates a new warehouse
func (r *WarehouseRepository) Create(ctx context.Context, warehouse *model.Warehouse) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(warehouse).Error
}

// Update updates a warehouse
func (r *WarehouseRepository) Update(ctx context.Context, warehouse *model.Warehouse) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(warehouse).Error
}

// Delete soft deletes a warehouse
func (r *WarehouseRepository) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.Warehouse{}, id).Error
}

// ExistsByCode checks if a warehouse code already exists (excluding a specific warehouse ID)
func (r *WarehouseRepository) ExistsByCode(ctx context.Context, code string, excludeID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	tx := db.WithContext(ctx).Model(&model.Warehouse{}).Where("code = ?", code)
	if excludeID > 0 {
		tx = tx.Where("id != ?", excludeID)
	}
	if err := tx.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// HasLocations checks if a warehouse has any locations
func (r *WarehouseRepository) HasLocations(ctx context.Context, warehouseID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	// Check if there are any locations for this warehouse
	err := db.WithContext(ctx).Table("locations").
		Where("warehouse_id = ?", warehouseID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// UpdateStatus updates a warehouse's status
func (r *WarehouseRepository) UpdateStatus(ctx context.Context, id uint64, status int8) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Model(&model.Warehouse{}).Where("id = ?", id).Update("status", status).Error
}

// GetAll returns all enabled warehouses (for dropdown lists)
func (r *WarehouseRepository) GetAll(ctx context.Context) ([]model.Warehouse, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var warehouses []model.Warehouse
	err := db.WithContext(ctx).Where("status = ?", model.WarehouseStatusEnabled).Order("code ASC").Find(&warehouses).Error
	if err != nil {
		return nil, err
	}
	return warehouses, nil
}
