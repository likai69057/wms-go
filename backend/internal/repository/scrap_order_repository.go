package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// ScrapOrderRepository 报损单数据访问层
type ScrapOrderRepository struct {
	db *gorm.DB
}

// NewScrapOrderRepository 创建报损单仓库实例
func NewScrapOrderRepository() *ScrapOrderRepository {
	return &ScrapOrderRepository{
		db: database.GetDB(),
	}
}

// getDB 获取数据库实例
func (r *ScrapOrderRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// Create 创建报损单
func (r *ScrapOrderRepository) Create(ctx context.Context, order *model.ScrapOrder) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(order).Error
}

// FindByID 根据ID查询报损单
func (r *ScrapOrderRepository) FindByID(ctx context.Context, id uint64) (*model.ScrapOrder, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var order model.ScrapOrder
	err := db.WithContext(ctx).Preload("Items").First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// FindByOrderNo 根据单号查询报损单
func (r *ScrapOrderRepository) FindByOrderNo(ctx context.Context, orderNo string) (*model.ScrapOrder, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var order model.ScrapOrder
	err := db.WithContext(ctx).Preload("Items").Where("order_no = ?", orderNo).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// ScrapOrderListQuery 报损单查询参数
type ScrapOrderListQuery struct {
	OrderNo   string
	Status    string
	Reason    string
	StartDate *time.Time
	EndDate   *time.Time
	Page      int
	PageSize  int
}

// List 分页查询报损单列表
func (r *ScrapOrderRepository) List(ctx context.Context, query *ScrapOrderListQuery) ([]model.ScrapOrder, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var orders []model.ScrapOrder
	var total int64

	tx := db.WithContext(ctx).Model(&model.ScrapOrder{})

	// 应用筛选条件
	if query.OrderNo != "" {
		tx = tx.Where("order_no LIKE ?", "%"+query.OrderNo+"%")
	}
	if query.Status != "" {
		tx = tx.Where("status = ?", query.Status)
	}
	if query.StartDate != nil {
		tx = tx.Where("created_at >= ?", query.StartDate)
	}
	if query.EndDate != nil {
		tx = tx.Where("created_at <= ?", query.EndDate)
	}
	// 按报损原因筛选需要关联明细表
	if query.Reason != "" {
		tx = tx.Joins("JOIN scrap_order_items ON scrap_order_items.scrap_order_id = scrap_orders.id").
			Where("scrap_order_items.reason = ?", query.Reason).
			Distinct()
	}

	// 统计总数
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (query.Page - 1) * query.PageSize
	if err := tx.Preload("Items").Offset(offset).Limit(query.PageSize).Order("created_at DESC").Find(&orders).Error; err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

// AddItem 添加报损明细
func (r *ScrapOrderRepository) AddItem(ctx context.Context, item *model.ScrapOrderItem) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(item).Error
}

// UpdateTotalQty 更新报损单总数量
func (r *ScrapOrderRepository) UpdateTotalQty(ctx context.Context, orderID uint64, totalQty int) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Model(&model.ScrapOrder{}).Where("id = ?", orderID).Update("total_qty", totalQty).Error
}

// Confirm 确认报损单
func (r *ScrapOrderRepository) Confirm(ctx context.Context, orderID uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	now := time.Now()
	return db.WithContext(ctx).Model(&model.ScrapOrder{}).Where("id = ?", orderID).Updates(map[string]interface{}{
		"status":       model.ScrapOrderStatusConfirmed,
		"confirmed_at": now,
	}).Error
}

// Update 更新报损单
func (r *ScrapOrderRepository) Update(ctx context.Context, order *model.ScrapOrder) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(order).Error
}

// Delete 删除报损单（软删除）
func (r *ScrapOrderRepository) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.ScrapOrder{}, id).Error
}

// DeleteItem 删除报损明细
func (r *ScrapOrderRepository) DeleteItem(ctx context.Context, itemID uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.ScrapOrderItem{}, itemID).Error
}

// GetItemsByOrderID 获取报损单的所有明细
func (r *ScrapOrderRepository) GetItemsByOrderID(ctx context.Context, orderID uint64) ([]model.ScrapOrderItem, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var items []model.ScrapOrderItem
	err := db.WithContext(ctx).Where("scrap_order_id = ?", orderID).Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

// GenerateOrderNo generates a unique scrap order number
// Format: BS + YYYYMMDD + 4-digit sequence (e.g., BS202601280001)
func (r *ScrapOrderRepository) GenerateOrderNo(ctx context.Context) (string, error) {
	db := r.getDB()
	if db == nil {
		return "", ErrDatabaseNotConnected
	}

	today := time.Now().Format("20060102")
	prefix := "BS" + today

	// Find the max order number for today
	var maxOrderNo string
	err := db.WithContext(ctx).Model(&model.ScrapOrder{}).
		Where("order_no LIKE ?", prefix+"%").
		Order("order_no DESC").
		Limit(1).
		Pluck("order_no", &maxOrderNo).Error
	if err != nil {
		return "", err
	}

	var seq int
	if maxOrderNo != "" && len(maxOrderNo) >= 4 {
		// Extract sequence from the last 4 characters
		seqStr := maxOrderNo[len(maxOrderNo)-4:]
		fmt.Sscanf(seqStr, "%d", &seq)
	}

	// Generate new order number
	newOrderNo := fmt.Sprintf("%s%04d", prefix, seq+1)
	return newOrderNo, nil
}

// CheckBoxCodeInScrapOrder checks if a box code is already in a draft scrap order
func (r *ScrapOrderRepository) CheckBoxCodeInScrapOrder(ctx context.Context, boxCode string) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	err := db.WithContext(ctx).Model(&model.ScrapOrderItem{}).
		Joins("JOIN scrap_orders ON scrap_orders.id = scrap_order_items.scrap_order_id").
		Where("scrap_order_items.box_code = ?", boxCode).
		Where("scrap_orders.status = ?", model.ScrapOrderStatusDraft).
		Where("scrap_orders.deleted_at IS NULL").
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
