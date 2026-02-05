package repository

import (
	"context"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// FreezeRecordRepository 冻结记录数据访问层
type FreezeRecordRepository struct {
	db *gorm.DB
}

// NewFreezeRecordRepository 创建冻结记录仓库实例
func NewFreezeRecordRepository() *FreezeRecordRepository {
	return &FreezeRecordRepository{
		db: database.GetDB(),
	}
}

// getDB 获取数据库实例
func (r *FreezeRecordRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// Create 创建冻结记录
func (r *FreezeRecordRepository) Create(ctx context.Context, record *model.FreezeRecord) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(record).Error
}

// FindByBoxCode 根据箱码查询冻结记录
func (r *FreezeRecordRepository) FindByBoxCode(ctx context.Context, boxCode string) ([]model.FreezeRecord, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var records []model.FreezeRecord
	err := db.WithContext(ctx).Where("box_code = ?", boxCode).Order("created_at DESC").Find(&records).Error
	if err != nil {
		return nil, err
	}
	return records, nil
}

// FreezeRecordListQuery 冻结记录查询参数
type FreezeRecordListQuery struct {
	BoxCode    string
	Action     string
	OperatorID *uint64
	Page       int
	PageSize   int
}

// List 分页查询冻结记录列表
func (r *FreezeRecordRepository) List(ctx context.Context, query *FreezeRecordListQuery) ([]model.FreezeRecord, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var records []model.FreezeRecord
	var total int64

	tx := db.WithContext(ctx).Model(&model.FreezeRecord{})

	// 应用筛选条件
	if query.BoxCode != "" {
		tx = tx.Where("box_code = ?", query.BoxCode)
	}
	if query.Action != "" {
		tx = tx.Where("action = ?", query.Action)
	}
	if query.OperatorID != nil {
		tx = tx.Where("operator_id = ?", *query.OperatorID)
	}

	// 统计总数
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (query.Page - 1) * query.PageSize
	if err := tx.Offset(offset).Limit(query.PageSize).Order("created_at DESC").Find(&records).Error; err != nil {
		return nil, 0, err
	}

	return records, total, nil
}
