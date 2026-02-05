package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// SalesOrderRepository handles sales order data access
type SalesOrderRepository struct {
	db *gorm.DB
}

// NewSalesOrderRepository creates a new SalesOrderRepository
func NewSalesOrderRepository() *SalesOrderRepository {
	return &SalesOrderRepository{
		db: database.GetDB(),
	}
}

// getDB returns the database instance, refreshing if needed
func (r *SalesOrderRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// SalesOrderListQuery represents the query parameters for sales order list
type SalesOrderListQuery struct {
	OrderNo    string
	CustomerPO string
	CustomerID *uint64
	CreatedBy  *uint64
	Status     string
	StartDate  *time.Time
	EndDate    *time.Time
	Page       int
	PageSize   int
}

// List returns a paginated list of sales orders
func (r *SalesOrderRepository) List(ctx context.Context, query *SalesOrderListQuery) ([]model.SalesOrder, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var orders []model.SalesOrder
	var total int64

	tx := db.WithContext(ctx).Model(&model.SalesOrder{})

	// Apply filters
	if query.OrderNo != "" {
		tx = tx.Where("order_no LIKE ?", "%"+query.OrderNo+"%")
	}
	if query.CustomerPO != "" {
		tx = tx.Where("customer_po LIKE ?", "%"+query.CustomerPO+"%")
	}
	if query.CustomerID != nil {
		tx = tx.Where("customer_id = ?", *query.CustomerID)
	}
	if query.CreatedBy != nil {
		tx = tx.Where("created_by = ?", *query.CreatedBy)
	}
	if query.Status != "" {
		tx = tx.Where("status = ?", query.Status)
	}
	if query.StartDate != nil {
		tx = tx.Where("order_date >= ?", query.StartDate)
	}
	if query.EndDate != nil {
		tx = tx.Where("order_date <= ?", query.EndDate)
	}

	// Count total
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	offset := (query.Page - 1) * query.PageSize
	if err := tx.Offset(offset).Limit(query.PageSize).Order("id DESC").Find(&orders).Error; err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

// FindByID finds a sales order by ID
func (r *SalesOrderRepository) FindByID(ctx context.Context, id uint64) (*model.SalesOrder, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var order model.SalesOrder
	err := db.WithContext(ctx).First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// FindByIDWithItems finds a sales order by ID with items
func (r *SalesOrderRepository) FindByIDWithItems(ctx context.Context, id uint64) (*model.SalesOrder, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var order model.SalesOrder
	err := db.WithContext(ctx).Preload("Items").First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// FindByOrderNo finds a sales order by order number
func (r *SalesOrderRepository) FindByOrderNo(ctx context.Context, orderNo string) (*model.SalesOrder, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var order model.SalesOrder
	err := db.WithContext(ctx).Where("order_no = ?", orderNo).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// Create creates a new sales order with items
func (r *SalesOrderRepository) Create(ctx context.Context, order *model.SalesOrder) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(order).Error
}

// Update updates a sales order
func (r *SalesOrderRepository) Update(ctx context.Context, order *model.SalesOrder) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(order).Error
}

// UpdateStatus updates a sales order's status
func (r *SalesOrderRepository) UpdateStatus(ctx context.Context, id uint64, status string) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Model(&model.SalesOrder{}).Where("id = ?", id).Update("status", status).Error
}

// Delete soft deletes a sales order and its items
func (r *SalesOrderRepository) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}

	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Delete items first
		if err := tx.Where("sales_order_id = ?", id).Delete(&model.SalesOrderItem{}).Error; err != nil {
			return err
		}
		// Delete order
		return tx.Delete(&model.SalesOrder{}, id).Error
	})
}

// ExistsByOrderNo checks if an order number already exists (excluding a specific order ID)
func (r *SalesOrderRepository) ExistsByOrderNo(ctx context.Context, orderNo string, excludeID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	tx := db.WithContext(ctx).Model(&model.SalesOrder{}).Where("order_no = ?", orderNo)
	if excludeID > 0 {
		tx = tx.Where("id != ?", excludeID)
	}
	if err := tx.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// HasOutboundOrders checks if a sales order has any outbound orders
func (r *SalesOrderRepository) HasOutboundOrders(ctx context.Context, salesOrderID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	err := db.WithContext(ctx).Table("outbound_orders").
		Where("sales_order_id = ?", salesOrderID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// GenerateOrderNo generates a unique order number
// Format: SO + YYYYMMDD + 4-digit sequence (e.g., SO202401150001)
func (r *SalesOrderRepository) GenerateOrderNo(ctx context.Context) (string, error) {
	db := r.getDB()
	if db == nil {
		return "", ErrDatabaseNotConnected
	}

	today := time.Now().Format("20060102")
	prefix := "SO" + today

	var maxOrderNo string
	err := db.WithContext(ctx).Model(&model.SalesOrder{}).
		Where("order_no LIKE ?", prefix+"%").
		Order("order_no DESC").
		Limit(1).
		Pluck("order_no", &maxOrderNo).Error
	if err != nil {
		return "", err
	}

	var seq int
	if maxOrderNo != "" && len(maxOrderNo) >= 14 {
		fmt.Sscanf(maxOrderNo[10:], "%d", &seq)
	}
	seq++

	return fmt.Sprintf("%s%04d", prefix, seq), nil
}
