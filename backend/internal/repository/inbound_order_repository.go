package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// InboundOrderRepository handles inbound order data access
type InboundOrderRepository struct {
	db *gorm.DB
}

// NewInboundOrderRepository creates a new InboundOrderRepository
func NewInboundOrderRepository() *InboundOrderRepository {
	return &InboundOrderRepository{
		db: database.GetDB(),
	}
}

// getDB returns the database instance, refreshing if needed
func (r *InboundOrderRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// InboundOrderListQuery represents the query parameters for inbound order list
type InboundOrderListQuery struct {
	OrderNo     string
	Type        string
	Status      string
	CreatedBy   *uint64
	CustomerPO  string
	ProductCode string
	StartDate   *time.Time
	EndDate     *time.Time
	Page        int
	PageSize    int
}

// List returns a paginated list of inbound orders with items preloaded
func (r *InboundOrderRepository) List(ctx context.Context, query *InboundOrderListQuery) ([]model.InboundOrder, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var orders []model.InboundOrder
	var total int64

	tx := db.WithContext(ctx).Model(&model.InboundOrder{})

	// Apply filters
	if query.OrderNo != "" {
		tx = tx.Where("order_no LIKE ?", "%"+query.OrderNo+"%")
	}
	if query.Type != "" {
		tx = tx.Where("type = ?", query.Type)
	}
	if query.Status != "" {
		tx = tx.Where("status = ?", query.Status)
	}
	if query.CreatedBy != nil {
		tx = tx.Where("created_by = ?", *query.CreatedBy)
	}
	if query.StartDate != nil {
		tx = tx.Where("order_date >= ?", query.StartDate)
	}
	if query.EndDate != nil {
		tx = tx.Where("order_date <= ?", query.EndDate)
	}

	// Filter by customer PO (through box codes -> sales order items)
	if query.CustomerPO != "" {
		tx = tx.Where(`id IN (
			SELECT DISTINCT bc.inbound_order_id 
			FROM box_codes bc
			LEFT JOIN sales_order_items soi ON bc.sales_order_item_id = soi.id
			LEFT JOIN sales_orders so ON bc.sales_order_id = so.id
			WHERE bc.inbound_order_id IS NOT NULL
			AND (soi.customer_po LIKE ? OR so.customer_po LIKE ?)
		)`, "%"+query.CustomerPO+"%", "%"+query.CustomerPO+"%")
	}

	// Filter by product code (through inbound order items -> products)
	if query.ProductCode != "" {
		tx = tx.Where(`id IN (
			SELECT DISTINCT ioi.inbound_order_id 
			FROM inbound_order_items ioi
			INNER JOIN products p ON ioi.product_id = p.id
			WHERE p.code LIKE ?
		)`, "%"+query.ProductCode+"%")
	}

	// Count total
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination and preload Items for totals calculation
	offset := (query.Page - 1) * query.PageSize
	if err := tx.Preload("Items").Offset(offset).Limit(query.PageSize).Order("id DESC").Find(&orders).Error; err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

// FindByID finds an inbound order by ID
func (r *InboundOrderRepository) FindByID(ctx context.Context, id uint64) (*model.InboundOrder, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var order model.InboundOrder
	err := db.WithContext(ctx).First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// FindByIDWithItems finds an inbound order by ID with items
func (r *InboundOrderRepository) FindByIDWithItems(ctx context.Context, id uint64) (*model.InboundOrder, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var order model.InboundOrder
	err := db.WithContext(ctx).Preload("Items").First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// FindByOrderNo finds an inbound order by order number
func (r *InboundOrderRepository) FindByOrderNo(ctx context.Context, orderNo string) (*model.InboundOrder, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var order model.InboundOrder
	err := db.WithContext(ctx).Where("order_no = ?", orderNo).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// Create creates a new inbound order with items
func (r *InboundOrderRepository) Create(ctx context.Context, order *model.InboundOrder) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(order).Error
}

// Update updates an inbound order
func (r *InboundOrderRepository) Update(ctx context.Context, order *model.InboundOrder) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(order).Error
}

// UpdateStatus updates an inbound order's status
func (r *InboundOrderRepository) UpdateStatus(ctx context.Context, id uint64, status string) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Model(&model.InboundOrder{}).Where("id = ?", id).Update("status", status).Error
}

// Delete soft deletes an inbound order and its items
func (r *InboundOrderRepository) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}

	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Delete items first
		if err := tx.Where("inbound_order_id = ?", id).Delete(&model.InboundOrderItem{}).Error; err != nil {
			return err
		}
		// Delete order
		return tx.Delete(&model.InboundOrder{}, id).Error
	})
}

// ExistsByOrderNo checks if an order number already exists (excluding a specific order ID)
func (r *InboundOrderRepository) ExistsByOrderNo(ctx context.Context, orderNo string, excludeID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	tx := db.WithContext(ctx).Model(&model.InboundOrder{}).Where("order_no = ?", orderNo)
	if excludeID > 0 {
		tx = tx.Where("id != ?", excludeID)
	}
	if err := tx.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// HasBoxCodes checks if an inbound order has any box codes generated
func (r *InboundOrderRepository) HasBoxCodes(ctx context.Context, inboundOrderID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	err := db.WithContext(ctx).Table("box_codes").
		Where("inbound_order_id = ?", inboundOrderID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// GenerateOrderNo generates a unique order number
// Format: IN + YYYYMMDD + 4-digit sequence (e.g., IN202401150001)
func (r *InboundOrderRepository) GenerateOrderNo(ctx context.Context) (string, error) {
	db := r.getDB()
	if db == nil {
		return "", ErrDatabaseNotConnected
	}

	today := time.Now().Format("20060102")
	prefix := "IN" + today

	var maxOrderNo string
	err := db.WithContext(ctx).Model(&model.InboundOrder{}).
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

// GenerateBatchNo generates a batch number based on the order date
// Format: YYYYMMDD (e.g., 20240115)
func (r *InboundOrderRepository) GenerateBatchNo(orderDate time.Time) string {
	return orderDate.Format("20060102")
}
