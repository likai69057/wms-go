package repository

import (
	"context"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// InboundOrderItemRepository handles inbound order item data access
type InboundOrderItemRepository struct {
	db *gorm.DB
}

// NewInboundOrderItemRepository creates a new InboundOrderItemRepository
func NewInboundOrderItemRepository() *InboundOrderItemRepository {
	return &InboundOrderItemRepository{
		db: database.GetDB(),
	}
}

// getDB returns the database instance, refreshing if needed
func (r *InboundOrderItemRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// FindByOrderID finds all items for an inbound order
func (r *InboundOrderItemRepository) FindByOrderID(ctx context.Context, orderID uint64) ([]model.InboundOrderItem, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var items []model.InboundOrderItem
	err := db.WithContext(ctx).Where("inbound_order_id = ?", orderID).Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

// FindByID finds an inbound order item by ID
func (r *InboundOrderItemRepository) FindByID(ctx context.Context, id uint64) (*model.InboundOrderItem, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var item model.InboundOrderItem
	err := db.WithContext(ctx).First(&item, id).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// Create creates a new inbound order item
func (r *InboundOrderItemRepository) Create(ctx context.Context, item *model.InboundOrderItem) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(item).Error
}

// BatchCreate creates multiple inbound order items
func (r *InboundOrderItemRepository) BatchCreate(ctx context.Context, items []model.InboundOrderItem) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	if len(items) == 0 {
		return nil
	}
	return db.WithContext(ctx).Create(&items).Error
}

// Update updates an inbound order item
func (r *InboundOrderItemRepository) Update(ctx context.Context, item *model.InboundOrderItem) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(item).Error
}

// Delete deletes an inbound order item
func (r *InboundOrderItemRepository) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.InboundOrderItem{}, id).Error
}

// DeleteByOrderID deletes all items for an inbound order
func (r *InboundOrderItemRepository) DeleteByOrderID(ctx context.Context, orderID uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Where("inbound_order_id = ?", orderID).Delete(&model.InboundOrderItem{}).Error
}
