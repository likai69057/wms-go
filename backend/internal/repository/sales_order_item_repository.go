package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"wms/internal/model"
	ctxpkg "wms/internal/pkg/context"
	"wms/internal/pkg/database"
)

// SalesOrderItemRepository handles sales order item data access
type SalesOrderItemRepository struct {
	db *gorm.DB
}

// NewSalesOrderItemRepository creates a new SalesOrderItemRepository
func NewSalesOrderItemRepository() *SalesOrderItemRepository {
	return &SalesOrderItemRepository{
		db: database.GetDB(),
	}
}

// getDB returns the database instance, refreshing if needed
func (r *SalesOrderItemRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// FindByOrderID finds all items for a sales order
func (r *SalesOrderItemRepository) FindByOrderID(ctx context.Context, orderID uint64) ([]model.SalesOrderItem, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var items []model.SalesOrderItem
	err := db.WithContext(ctx).Where("sales_order_id = ?", orderID).Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

// FindByID finds a sales order item by ID
func (r *SalesOrderItemRepository) FindByID(ctx context.Context, id uint64) (*model.SalesOrderItem, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var item model.SalesOrderItem
	err := db.WithContext(ctx).First(&item, id).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// Create creates a new sales order item
func (r *SalesOrderItemRepository) Create(ctx context.Context, item *model.SalesOrderItem) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}

	// Set audit fields
	item.CreatedAt = time.Now()
	if ctx != nil {
		userID := ctxpkg.GetUserID(ctx)
		if userID > 0 {
			item.CreatedBy = userID
		}
	}

	return db.WithContext(ctx).Create(item).Error
}

// BatchCreate creates multiple sales order items
func (r *SalesOrderItemRepository) BatchCreate(ctx context.Context, items []model.SalesOrderItem) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}

	// Set audit fields for all items
	now := time.Now()
	var userID uint64
	if ctx != nil {
		userID = ctxpkg.GetUserID(ctx)
	}

	for i := range items {
		items[i].CreatedAt = now
		if userID > 0 {
			items[i].CreatedBy = userID
		}
	}

	return db.WithContext(ctx).Create(&items).Error
}

// Update updates a sales order item
func (r *SalesOrderItemRepository) Update(ctx context.Context, item *model.SalesOrderItem) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(item).Error
}

// UpdateShippedQuantity updates the shipped quantity of an item
func (r *SalesOrderItemRepository) UpdateShippedQuantity(ctx context.Context, id uint64, shippedQuantity int) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Model(&model.SalesOrderItem{}).
		Where("id = ?", id).
		Update("shipped_quantity", shippedQuantity).Error
}

// Delete deletes a sales order item
func (r *SalesOrderItemRepository) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.SalesOrderItem{}, id).Error
}

// DeleteByOrderID deletes all items for a sales order
func (r *SalesOrderItemRepository) DeleteByOrderID(ctx context.Context, orderID uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Where("sales_order_id = ?", orderID).Delete(&model.SalesOrderItem{}).Error
}

// FindByProductIDsWithPendingOrders finds sales order items by product IDs
// Only returns items from orders with status 'pending' or 'partial'
func (r *SalesOrderItemRepository) FindByProductIDsWithPendingOrders(ctx context.Context, productIDs []uint64) ([]model.SalesOrderItem, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	if len(productIDs) == 0 {
		return []model.SalesOrderItem{}, nil
	}
	var items []model.SalesOrderItem
	err := db.WithContext(ctx).
		Joins("JOIN sales_orders ON sales_orders.id = sales_order_items.sales_order_id").
		Where("sales_order_items.product_id IN ?", productIDs).
		Where("sales_orders.status IN ?", []string{model.SalesOrderStatusPending, model.SalesOrderStatusPartial}).
		Where("sales_orders.deleted_at IS NULL").
		Order("sales_order_items.delivery_date ASC, sales_order_items.id ASC").
		Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}
