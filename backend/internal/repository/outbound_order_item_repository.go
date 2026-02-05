package repository

import (
	"context"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// OutboundOrderItemRepository handles outbound order item data access
type OutboundOrderItemRepository struct {
	db *gorm.DB
}

// NewOutboundOrderItemRepository creates a new OutboundOrderItemRepository
func NewOutboundOrderItemRepository() *OutboundOrderItemRepository {
	return &OutboundOrderItemRepository{
		db: database.GetDB(),
	}
}

// getDB returns the database instance, refreshing if needed
func (r *OutboundOrderItemRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// FindByID finds an outbound order item by ID
func (r *OutboundOrderItemRepository) FindByID(ctx context.Context, id uint64) (*model.OutboundOrderItem, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var item model.OutboundOrderItem
	err := db.WithContext(ctx).First(&item, id).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// FindByOrderID finds all items for an outbound order
func (r *OutboundOrderItemRepository) FindByOrderID(ctx context.Context, orderID uint64) ([]model.OutboundOrderItem, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var items []model.OutboundOrderItem
	err := db.WithContext(ctx).Where("outbound_order_id = ?", orderID).Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

// Create creates a new outbound order item
func (r *OutboundOrderItemRepository) Create(ctx context.Context, item *model.OutboundOrderItem) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(item).Error
}

// BatchCreate creates multiple outbound order items
func (r *OutboundOrderItemRepository) BatchCreate(ctx context.Context, items []model.OutboundOrderItem) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	if len(items) == 0 {
		return nil
	}
	return db.WithContext(ctx).Create(&items).Error
}

// Update updates an outbound order item
func (r *OutboundOrderItemRepository) Update(ctx context.Context, item *model.OutboundOrderItem) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(item).Error
}

// UpdatePickedQuantity updates the picked quantity for an item
func (r *OutboundOrderItemRepository) UpdatePickedQuantity(ctx context.Context, id uint64, pickedQuantity int) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Model(&model.OutboundOrderItem{}).
		Where("id = ?", id).
		Update("picked_quantity", pickedQuantity).Error
}

// IncrementPickedQuantity increments the picked quantity for an item
func (r *OutboundOrderItemRepository) IncrementPickedQuantity(ctx context.Context, id uint64, quantity int) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Model(&model.OutboundOrderItem{}).
		Where("id = ?", id).
		UpdateColumn("picked_quantity", gorm.Expr("picked_quantity + ?", quantity)).Error
}

// DeleteByOrderID deletes all items for an outbound order
func (r *OutboundOrderItemRepository) DeleteByOrderID(ctx context.Context, orderID uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Where("outbound_order_id = ?", orderID).Delete(&model.OutboundOrderItem{}).Error
}
