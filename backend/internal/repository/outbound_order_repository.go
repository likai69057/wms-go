package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// OutboundOrderRepository handles outbound order data access
type OutboundOrderRepository struct {
	db *gorm.DB
}

// NewOutboundOrderRepository creates a new OutboundOrderRepository
func NewOutboundOrderRepository() *OutboundOrderRepository {
	return &OutboundOrderRepository{
		db: database.GetDB(),
	}
}

// getDB returns the database instance, refreshing if needed
func (r *OutboundOrderRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// OutboundOrderListQuery represents the query parameters for outbound order list
type OutboundOrderListQuery struct {
	OrderNo      string
	SalesOrderNo string
	CustomerID   *uint64
	Status       string
	Type         string
	ProductCode  string
	StartDate    *time.Time
	EndDate      *time.Time
	Page         int
	PageSize     int
}

// List returns a paginated list of outbound orders with items preloaded
func (r *OutboundOrderRepository) List(ctx context.Context, query *OutboundOrderListQuery) ([]model.OutboundOrder, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var orders []model.OutboundOrder
	var total int64

	tx := db.WithContext(ctx).Model(&model.OutboundOrder{})

	// Apply filters
	if query.OrderNo != "" {
		tx = tx.Where("order_no LIKE ?", "%"+query.OrderNo+"%")
	}
	if query.SalesOrderNo != "" {
		// Join with sales_orders to filter by sales order number
		tx = tx.Joins("LEFT JOIN sales_orders ON sales_orders.id = outbound_orders.sales_order_id").
			Where("sales_orders.order_no LIKE ?", "%"+query.SalesOrderNo+"%")
	}
	if query.CustomerID != nil {
		tx = tx.Joins("LEFT JOIN sales_orders so ON so.id = outbound_orders.sales_order_id").
			Where("so.customer_id = ?", *query.CustomerID)
	}
	if query.Status != "" {
		tx = tx.Where("outbound_orders.status = ?", query.Status)
	}
	if query.Type != "" {
		tx = tx.Where("outbound_orders.type = ?", query.Type)
	}
	if query.StartDate != nil {
		tx = tx.Where("outbound_orders.order_date >= ?", query.StartDate)
	}
	if query.EndDate != nil {
		tx = tx.Where("outbound_orders.order_date <= ?", query.EndDate)
	}

	// Filter by product code (through outbound order items -> products)
	if query.ProductCode != "" {
		tx = tx.Where(`outbound_orders.id IN (
			SELECT DISTINCT ooi.outbound_order_id 
			FROM outbound_order_items ooi
			INNER JOIN products p ON ooi.product_id = p.id
			WHERE p.code LIKE ?
		)`, "%"+query.ProductCode+"%")
	}

	// Count total
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination and preload Items
	offset := (query.Page - 1) * query.PageSize
	if err := tx.Preload("Items").
		Select("outbound_orders.*").
		Offset(offset).Limit(query.PageSize).
		Order("outbound_orders.id DESC").
		Find(&orders).Error; err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

// FindByID finds an outbound order by ID
func (r *OutboundOrderRepository) FindByID(ctx context.Context, id uint64) (*model.OutboundOrder, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var order model.OutboundOrder
	err := db.WithContext(ctx).First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// FindByIDWithItems finds an outbound order by ID with items
func (r *OutboundOrderRepository) FindByIDWithItems(ctx context.Context, id uint64) (*model.OutboundOrder, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var order model.OutboundOrder
	err := db.WithContext(ctx).Preload("Items").First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// FindByOrderNo finds an outbound order by order number
func (r *OutboundOrderRepository) FindByOrderNo(ctx context.Context, orderNo string) (*model.OutboundOrder, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var order model.OutboundOrder
	err := db.WithContext(ctx).Where("order_no = ?", orderNo).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// Create creates a new outbound order with items
func (r *OutboundOrderRepository) Create(ctx context.Context, order *model.OutboundOrder) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(order).Error
}

// Update updates an outbound order
func (r *OutboundOrderRepository) Update(ctx context.Context, order *model.OutboundOrder) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(order).Error
}

// UpdateStatus updates an outbound order's status
func (r *OutboundOrderRepository) UpdateStatus(ctx context.Context, id uint64, status string) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Model(&model.OutboundOrder{}).Where("id = ?", id).Update("status", status).Error
}

// Delete soft deletes an outbound order and its items
func (r *OutboundOrderRepository) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}

	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Delete items first
		if err := tx.Where("outbound_order_id = ?", id).Delete(&model.OutboundOrderItem{}).Error; err != nil {
			return err
		}
		// Delete order
		return tx.Delete(&model.OutboundOrder{}, id).Error
	})
}

// HasPickRecords checks if an outbound order has any pick records
func (r *OutboundOrderRepository) HasPickRecords(ctx context.Context, outboundOrderID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	err := db.WithContext(ctx).Model(&model.PickRecord{}).
		Where("outbound_order_id = ?", outboundOrderID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// GenerateOrderNo generates a unique order number
// Format: CK + YYYYMMDD + 4-digit sequence (e.g., CK202601210001)
func (r *OutboundOrderRepository) GenerateOrderNo(ctx context.Context) (string, error) {
	db := r.getDB()
	if db == nil {
		return "", ErrDatabaseNotConnected
	}

	today := time.Now().Format("20060102")
	prefix := "CK" + today

	var maxOrderNo string
	err := db.WithContext(ctx).Model(&model.OutboundOrder{}).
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

// GenerateOrderNoWithTx generates a unique order number within a transaction
// This version uses FOR UPDATE to lock the row and prevent duplicate order numbers
func (r *OutboundOrderRepository) GenerateOrderNoWithTx(ctx context.Context, tx *gorm.DB) (string, error) {
	today := time.Now().Format("20060102")
	prefix := "CK" + today

	var maxOrderNo string
	// Use FOR UPDATE to lock and prevent concurrent reads getting the same max
	err := tx.WithContext(ctx).Raw(`
		SELECT order_no FROM outbound_orders 
		WHERE order_no LIKE ? 
		ORDER BY order_no DESC 
		LIMIT 1 
		FOR UPDATE
	`, prefix+"%").Scan(&maxOrderNo).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return "", err
	}

	var seq int
	if maxOrderNo != "" && len(maxOrderNo) >= 14 {
		fmt.Sscanf(maxOrderNo[10:], "%d", &seq)
	}
	seq++

	return fmt.Sprintf("%s%04d", prefix, seq), nil
}

// GetPickRecordsByOrderID returns pick records for an outbound order
func (r *OutboundOrderRepository) GetPickRecordsByOrderID(ctx context.Context, outboundOrderID uint64) ([]model.PickRecord, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var records []model.PickRecord
	err := db.WithContext(ctx).
		Where("outbound_order_id = ?", outboundOrderID).
		Order("picked_at DESC").
		Find(&records).Error
	if err != nil {
		return nil, err
	}
	return records, nil
}

// PickRecordListQuery represents query parameters for pick record list
type PickRecordListQuery struct {
	OutboundOrderID *uint64
	BoxCode         string
	OperatorID      *uint64
	StartDate       *time.Time
	EndDate         *time.Time
	Page            int
	PageSize        int
}

// ListPickRecords returns a paginated list of pick records with filters
func (r *OutboundOrderRepository) ListPickRecords(ctx context.Context, query *PickRecordListQuery) ([]model.PickRecord, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	q := db.WithContext(ctx).Model(&model.PickRecord{})

	if query.OutboundOrderID != nil {
		q = q.Where("outbound_order_id = ?", *query.OutboundOrderID)
	}
	if query.BoxCode != "" {
		q = q.Where("box_code LIKE ?", "%"+query.BoxCode+"%")
	}
	if query.OperatorID != nil {
		q = q.Where("operator_id = ?", *query.OperatorID)
	}
	if query.StartDate != nil {
		q = q.Where("picked_at >= ?", *query.StartDate)
	}
	if query.EndDate != nil {
		q = q.Where("picked_at <= ?", query.EndDate.Add(24*time.Hour))
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var records []model.PickRecord
	offset := (query.Page - 1) * query.PageSize
	err := q.Order("picked_at DESC").
		Offset(offset).
		Limit(query.PageSize).
		Find(&records).Error
	if err != nil {
		return nil, 0, err
	}

	return records, total, nil
}

// GetPickRecordByID returns a pick record by ID
func (r *OutboundOrderRepository) GetPickRecordByID(ctx context.Context, id uint64) (*model.PickRecord, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var record model.PickRecord
	err := db.WithContext(ctx).First(&record, id).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}
