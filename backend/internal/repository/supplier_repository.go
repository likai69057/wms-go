package repository

import (
	"context"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// SupplierRepository handles supplier data access
type SupplierRepository struct {
	db *gorm.DB
}

// NewSupplierRepository creates a new SupplierRepository
func NewSupplierRepository() *SupplierRepository {
	return &SupplierRepository{
		db: database.GetDB(),
	}
}

// getDB returns the database instance, refreshing if needed
func (r *SupplierRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// SupplierListQuery represents the query parameters for supplier list
type SupplierListQuery struct {
	Code     string
	Name     string
	Type     string
	Grade    string
	Status   string
	Page     int
	PageSize int
}

// List returns a paginated list of suppliers
func (r *SupplierRepository) List(ctx context.Context, query *SupplierListQuery) ([]model.Supplier, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var suppliers []model.Supplier
	var total int64

	tx := db.WithContext(ctx).Model(&model.Supplier{})

	// Apply filters
	if query.Code != "" {
		tx = tx.Where("code LIKE ?", "%"+query.Code+"%")
	}
	if query.Name != "" {
		tx = tx.Where("name LIKE ?", "%"+query.Name+"%")
	}
	if query.Type != "" {
		tx = tx.Where("type = ?", query.Type)
	}
	if query.Grade != "" {
		tx = tx.Where("grade = ?", query.Grade)
	}
	if query.Status != "" {
		tx = tx.Where("status = ?", query.Status)
	}

	// Count total
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	offset := (query.Page - 1) * query.PageSize
	if err := tx.Offset(offset).Limit(query.PageSize).Order("id DESC").Find(&suppliers).Error; err != nil {
		return nil, 0, err
	}

	return suppliers, total, nil
}

// FindByID finds a supplier by ID
func (r *SupplierRepository) FindByID(ctx context.Context, id uint64) (*model.Supplier, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var supplier model.Supplier
	err := db.WithContext(ctx).First(&supplier, id).Error
	if err != nil {
		return nil, err
	}
	return &supplier, nil
}

// FindByCode finds a supplier by code
func (r *SupplierRepository) FindByCode(ctx context.Context, code string) (*model.Supplier, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var supplier model.Supplier
	err := db.WithContext(ctx).Where("code = ?", code).First(&supplier).Error
	if err != nil {
		return nil, err
	}
	return &supplier, nil
}

// Create creates a new supplier
func (r *SupplierRepository) Create(ctx context.Context, supplier *model.Supplier) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(supplier).Error
}

// Update updates a supplier
func (r *SupplierRepository) Update(ctx context.Context, supplier *model.Supplier) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(supplier).Error
}

// Delete soft deletes a supplier
func (r *SupplierRepository) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.Supplier{}, id).Error
}

// ExistsByCode checks if a supplier code already exists (excluding a specific supplier ID)
func (r *SupplierRepository) ExistsByCode(ctx context.Context, code string, excludeID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	tx := db.WithContext(ctx).Model(&model.Supplier{}).Where("code = ?", code)
	if excludeID > 0 {
		tx = tx.Where("id != ?", excludeID)
	}
	if err := tx.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// HasPurchaseOrders checks if a supplier has any purchase orders
func (r *SupplierRepository) HasPurchaseOrders(ctx context.Context, supplierID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	err := db.WithContext(ctx).Table("purchase_orders").
		Where("supplier_id = ?", supplierID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// HasMaterials checks if a supplier is the default supplier for any materials
func (r *SupplierRepository) HasMaterials(ctx context.Context, supplierID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	err := db.WithContext(ctx).Table("materials").
		Where("default_supplier_id = ?", supplierID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// SupplierPurchaseStats represents purchase statistics for a supplier
type SupplierPurchaseStats struct {
	TotalOrders      int64   `json:"totalOrders"`
	TotalAmount      float64 `json:"totalAmount"`
	CompletedOrders  int64   `json:"completedOrders"`
	PendingOrders    int64   `json:"pendingOrders"`
	LastPurchaseDate string  `json:"lastPurchaseDate"`
}

// GetPurchaseStats returns purchase statistics for a supplier
func (r *SupplierRepository) GetPurchaseStats(ctx context.Context, supplierID uint64) (*SupplierPurchaseStats, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	stats := &SupplierPurchaseStats{}

	// Get total orders and amount
	var result struct {
		TotalOrders int64
		TotalAmount float64
	}
	err := db.WithContext(ctx).Table("purchase_orders").
		Select("COUNT(*) as total_orders, COALESCE(SUM(total_amount), 0) as total_amount").
		Where("supplier_id = ?", supplierID).
		Scan(&result).Error
	if err != nil {
		return nil, err
	}
	stats.TotalOrders = result.TotalOrders
	stats.TotalAmount = result.TotalAmount

	// Get completed orders count
	err = db.WithContext(ctx).Table("purchase_orders").
		Where("supplier_id = ? AND status = ?", supplierID, "completed").
		Count(&stats.CompletedOrders).Error
	if err != nil {
		return nil, err
	}

	// Get pending orders count
	err = db.WithContext(ctx).Table("purchase_orders").
		Where("supplier_id = ? AND status IN ?", supplierID, []string{"pending", "approved", "partial"}).
		Count(&stats.PendingOrders).Error
	if err != nil {
		return nil, err
	}

	// Get last purchase date
	var lastDate struct {
		OrderDate string
	}
	err = db.WithContext(ctx).Table("purchase_orders").
		Select("DATE_FORMAT(order_date, '%Y-%m-%d') as order_date").
		Where("supplier_id = ?", supplierID).
		Order("order_date DESC").
		Limit(1).
		Scan(&lastDate).Error
	if err == nil && lastDate.OrderDate != "" {
		stats.LastPurchaseDate = lastDate.OrderDate
	}

	return stats, nil
}

// GetAll returns all suppliers (for dropdown lists)
func (r *SupplierRepository) GetAll(ctx context.Context) ([]model.Supplier, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var suppliers []model.Supplier
	err := db.WithContext(ctx).Where("status = ?", "qualified").Order("name ASC").Find(&suppliers).Error
	if err != nil {
		return nil, err
	}
	return suppliers, nil
}
