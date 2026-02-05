package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// TransferOrderRepository 调拨单数据访问层
type TransferOrderRepository struct {
	db *gorm.DB
}

// NewTransferOrderRepository 创建调拨单仓库实例
func NewTransferOrderRepository() *TransferOrderRepository {
	return &TransferOrderRepository{
		db: database.GetDB(),
	}
}

// getDB 获取数据库实例
func (r *TransferOrderRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// Create 创建调拨单
func (r *TransferOrderRepository) Create(ctx context.Context, order *model.TransferOrder) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(order).Error
}

// FindByID 根据ID查询调拨单
func (r *TransferOrderRepository) FindByID(ctx context.Context, id uint64) (*model.TransferOrder, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var order model.TransferOrder
	err := db.WithContext(ctx).Preload("Items").First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// FindByOrderNo 根据单号查询调拨单
func (r *TransferOrderRepository) FindByOrderNo(ctx context.Context, orderNo string) (*model.TransferOrder, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var order model.TransferOrder
	err := db.WithContext(ctx).Preload("Items").Where("order_no = ?", orderNo).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// TransferOrderListQuery 调拨单查询参数
type TransferOrderListQuery struct {
	OrderNo     string
	Status      string
	SourceLocID *uint64
	TargetLocID *uint64
	StartDate   *time.Time
	EndDate     *time.Time
	Page        int
	PageSize    int
}

// List 分页查询调拨单列表
func (r *TransferOrderRepository) List(ctx context.Context, query *TransferOrderListQuery) ([]model.TransferOrder, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var orders []model.TransferOrder
	var total int64

	tx := db.WithContext(ctx).Model(&model.TransferOrder{})

	// 应用筛选条件
	if query.OrderNo != "" {
		tx = tx.Where("order_no LIKE ?", "%"+query.OrderNo+"%")
	}
	if query.Status != "" {
		tx = tx.Where("status = ?", query.Status)
	}
	if query.SourceLocID != nil {
		tx = tx.Where("source_loc_id = ?", *query.SourceLocID)
	}
	if query.TargetLocID != nil {
		tx = tx.Where("target_loc_id = ?", *query.TargetLocID)
	}
	if query.StartDate != nil {
		tx = tx.Where("created_at >= ?", query.StartDate)
	}
	if query.EndDate != nil {
		tx = tx.Where("created_at <= ?", query.EndDate)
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

// AddItem 添加调拨明细
func (r *TransferOrderRepository) AddItem(ctx context.Context, item *model.TransferOrderItem) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(item).Error
}

// UpdateTotalQty 更新调拨单总数量
func (r *TransferOrderRepository) UpdateTotalQty(ctx context.Context, orderID uint64, totalQty int) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Model(&model.TransferOrder{}).Where("id = ?", orderID).Update("total_qty", totalQty).Error
}

// Confirm 确认调拨单
func (r *TransferOrderRepository) Confirm(ctx context.Context, orderID uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	now := time.Now()
	return db.WithContext(ctx).Model(&model.TransferOrder{}).Where("id = ?", orderID).Updates(map[string]interface{}{
		"status":       model.TransferOrderStatusConfirmed,
		"confirmed_at": now,
	}).Error
}

// Update 更新调拨单
func (r *TransferOrderRepository) Update(ctx context.Context, order *model.TransferOrder) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(order).Error
}

// Delete 删除调拨单（软删除）
func (r *TransferOrderRepository) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.TransferOrder{}, id).Error
}

// DeleteItem 删除调拨明细
func (r *TransferOrderRepository) DeleteItem(ctx context.Context, itemID uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.TransferOrderItem{}, itemID).Error
}

// GetItemsByOrderID 获取调拨单的所有明细
func (r *TransferOrderRepository) GetItemsByOrderID(ctx context.Context, orderID uint64) ([]model.TransferOrderItem, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var items []model.TransferOrderItem
	err := db.WithContext(ctx).Where("transfer_order_id = ?", orderID).Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}
