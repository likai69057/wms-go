package repository

import (
	"context"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// InventoryReservationRepository handles inventory reservation data access
type InventoryReservationRepository struct {
	db *gorm.DB
}

// NewInventoryReservationRepository creates a new InventoryReservationRepository
func NewInventoryReservationRepository() *InventoryReservationRepository {
	return &InventoryReservationRepository{
		db: database.GetDB(),
	}
}

// getDB returns the database instance, refreshing if needed
func (r *InventoryReservationRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// GetDB returns the database instance for transaction support
func (r *InventoryReservationRepository) GetDB() *gorm.DB {
	return r.getDB()
}

// Create creates a new inventory reservation record
func (r *InventoryReservationRepository) Create(ctx context.Context, reservation *model.InventoryReservation) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(reservation).Error
}

// CreateWithTx creates a new inventory reservation record within a transaction
func (r *InventoryReservationRepository) CreateWithTx(ctx context.Context, tx *gorm.DB, reservation *model.InventoryReservation) error {
	return tx.WithContext(ctx).Create(reservation).Error
}

// Update updates an inventory reservation record
func (r *InventoryReservationRepository) Update(ctx context.Context, reservation *model.InventoryReservation) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(reservation).Error
}

// UpdateWithTx updates an inventory reservation record within a transaction
func (r *InventoryReservationRepository) UpdateWithTx(ctx context.Context, tx *gorm.DB, reservation *model.InventoryReservation) error {
	return tx.WithContext(ctx).Save(reservation).Error
}

// Delete soft deletes an inventory reservation record
func (r *InventoryReservationRepository) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.InventoryReservation{}, id).Error
}

// DeleteWithTx soft deletes an inventory reservation record within a transaction
func (r *InventoryReservationRepository) DeleteWithTx(ctx context.Context, tx *gorm.DB, id uint64) error {
	return tx.WithContext(ctx).Delete(&model.InventoryReservation{}, id).Error
}

// DeleteByItemID deletes reservation by sales order item ID
func (r *InventoryReservationRepository) DeleteByItemID(ctx context.Context, itemID uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Where("sales_order_item_id = ?", itemID).Delete(&model.InventoryReservation{}).Error
}

// DeleteByItemIDWithTx deletes reservation by sales order item ID within a transaction
func (r *InventoryReservationRepository) DeleteByItemIDWithTx(ctx context.Context, tx *gorm.DB, itemID uint64) error {
	return tx.WithContext(ctx).Where("sales_order_item_id = ?", itemID).Delete(&model.InventoryReservation{}).Error
}

// FindByItemID finds a reservation by sales order item ID
func (r *InventoryReservationRepository) FindByItemID(ctx context.Context, itemID uint64) (*model.InventoryReservation, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var reservation model.InventoryReservation
	err := db.WithContext(ctx).Where("sales_order_item_id = ?", itemID).First(&reservation).Error
	if err != nil {
		return nil, err
	}
	return &reservation, nil
}

// FindByOrderID finds all reservations for a sales order
func (r *InventoryReservationRepository) FindByOrderID(ctx context.Context, orderID uint64) ([]model.InventoryReservation, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var reservations []model.InventoryReservation
	err := db.WithContext(ctx).Where("sales_order_id = ?", orderID).Find(&reservations).Error
	if err != nil {
		return nil, err
	}
	return reservations, nil
}

// GetTotalReservedByProduct gets the total reserved quantity for a product
func (r *InventoryReservationRepository) GetTotalReservedByProduct(ctx context.Context, productID uint64) (int, error) {
	db := r.getDB()
	if db == nil {
		return 0, ErrDatabaseNotConnected
	}
	var total int
	err := db.WithContext(ctx).Model(&model.InventoryReservation{}).
		Select("COALESCE(SUM(reserved_quantity), 0)").
		Where("product_id = ?", productID).
		Scan(&total).Error
	if err != nil {
		return 0, err
	}
	return total, nil
}

// GetTotalReservedByProductWithTx gets the total reserved quantity for a product within a transaction
func (r *InventoryReservationRepository) GetTotalReservedByProductWithTx(ctx context.Context, tx *gorm.DB, productID uint64) (int, error) {
	var total int
	err := tx.WithContext(ctx).Model(&model.InventoryReservation{}).
		Select("COALESCE(SUM(reserved_quantity), 0)").
		Where("product_id = ?", productID).
		Scan(&total).Error
	if err != nil {
		return 0, err
	}
	return total, nil
}

// GetPendingItemsByProduct gets sales order items that need inventory for a product
// Returns items sorted by delivery date priority:
// 1. Items with delivery date, sorted by delivery_date ASC
// 2. Items without delivery date, sorted by created_at ASC
// Only returns items from pending/partial status orders where quantity > shipped_quantity + reserved_quantity
func (r *InventoryReservationRepository) GetPendingItemsByProduct(ctx context.Context, productID uint64) ([]model.SalesOrderItemWithReservation, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	return r.getPendingItemsByProductInternal(ctx, db, productID, 0) // 0 means don't exclude any order
}

// GetPendingItemsByProductWithTx gets pending items within a transaction
func (r *InventoryReservationRepository) GetPendingItemsByProductWithTx(ctx context.Context, tx *gorm.DB, productID uint64) ([]model.SalesOrderItemWithReservation, error) {
	return r.getPendingItemsByProductInternal(ctx, tx, productID, 0) // 0 means don't exclude any order
}

// GetPendingItemsByProductExcludingOrderWithTx gets pending items excluding a specific order
func (r *InventoryReservationRepository) GetPendingItemsByProductExcludingOrderWithTx(ctx context.Context, tx *gorm.DB, productID uint64, excludeOrderID uint64) ([]model.SalesOrderItemWithReservation, error) {
	return r.getPendingItemsByProductInternal(ctx, tx, productID, excludeOrderID)
}

// getPendingItemsByProductInternal is the internal implementation for getting pending items
// Returns ALL pending items for a product, including those already fully reserved
// This is needed for priority preemption logic
// If excludeOrderID > 0, items from that order will be excluded
func (r *InventoryReservationRepository) getPendingItemsByProductInternal(ctx context.Context, db *gorm.DB, productID uint64, excludeOrderID uint64) ([]model.SalesOrderItemWithReservation, error) {
	var results []model.SalesOrderItemWithReservation

	// Build query - 同时查询占用库存和预分配库存
	query := db.WithContext(ctx).
		Table("sales_order_items AS soi").
		Select(`
			soi.id,
			soi.sales_order_id,
			soi.product_id,
			soi.quantity,
			soi.unit_price,
			soi.amount,
			soi.shipped_quantity,
			soi.delivery_date,
			soi.customer_po,
			soi.created_by,
			soi.created_at,
			COALESCE(ir.reserved_quantity, 0) AS reserved_quantity,
			COALESCE(pre_alloc.pre_allocated_qty, 0) AS pre_allocated_qty
		`).
		Joins("INNER JOIN sales_orders AS so ON so.id = soi.sales_order_id").
		Joins("LEFT JOIN inventory_reservations AS ir ON ir.sales_order_item_id = soi.id AND ir.deleted_at IS NULL").
		Joins(`LEFT JOIN (
			SELECT sales_order_item_id, SUM(quantity) as pre_allocated_qty
			FROM box_codes
			WHERE is_pre_allocated = 1 
			AND status = 'on_shelf'
			AND is_frozen = 0 
			AND quality_status = 'good'
			AND quantity > 0
			AND (expiry_date IS NULL OR expiry_date > NOW())
			AND sales_order_item_id IS NOT NULL
			GROUP BY sales_order_item_id
		) AS pre_alloc ON pre_alloc.sales_order_item_id = soi.id`).
		Where("soi.product_id = ?", productID).
		Where("so.status IN (?, ?)", model.SalesOrderStatusPending, model.SalesOrderStatusPartial).
		Where("so.deleted_at IS NULL").
		// All items that are not fully shipped
		Where("soi.quantity > soi.shipped_quantity")

	// Exclude specific order if provided
	if excludeOrderID > 0 {
		query = query.Where("soi.sales_order_id != ?", excludeOrderID)
	}

	// Sort by delivery date priority
	err := query.
		Order("CASE WHEN soi.delivery_date IS NULL THEN 1 ELSE 0 END ASC").
		Order("soi.delivery_date ASC").
		Order("soi.created_at ASC").
		Scan(&results).Error

	if err != nil {
		return nil, err
	}

	return results, nil
}

// BatchFindByItemIDs finds reservations for multiple item IDs
func (r *InventoryReservationRepository) BatchFindByItemIDs(ctx context.Context, itemIDs []uint64) (map[uint64]*model.InventoryReservation, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	if len(itemIDs) == 0 {
		return make(map[uint64]*model.InventoryReservation), nil
	}

	var reservations []model.InventoryReservation
	err := db.WithContext(ctx).Where("sales_order_item_id IN ?", itemIDs).Find(&reservations).Error
	if err != nil {
		return nil, err
	}

	result := make(map[uint64]*model.InventoryReservation)
	for i := range reservations {
		result[reservations[i].SalesOrderItemID] = &reservations[i]
	}
	return result, nil
}

// UpdateReservedQuantity updates only the reserved quantity field
func (r *InventoryReservationRepository) UpdateReservedQuantity(ctx context.Context, id uint64, quantity int) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Model(&model.InventoryReservation{}).
		Where("id = ?", id).
		Update("reserved_quantity", quantity).Error
}

// UpdateReservedQuantityWithTx updates only the reserved quantity field within a transaction
func (r *InventoryReservationRepository) UpdateReservedQuantityWithTx(ctx context.Context, tx *gorm.DB, id uint64, quantity int) error {
	return tx.WithContext(ctx).Model(&model.InventoryReservation{}).
		Where("id = ?", id).
		Update("reserved_quantity", quantity).Error
}

// DeleteByOrderID deletes all reservations for a sales order
func (r *InventoryReservationRepository) DeleteByOrderID(ctx context.Context, orderID uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Where("sales_order_id = ?", orderID).Delete(&model.InventoryReservation{}).Error
}

// DeleteByOrderIDWithTx deletes all reservations for a sales order within a transaction
func (r *InventoryReservationRepository) DeleteByOrderIDWithTx(ctx context.Context, tx *gorm.DB, orderID uint64) error {
	return tx.WithContext(ctx).Where("sales_order_id = ?", orderID).Delete(&model.InventoryReservation{}).Error
}
