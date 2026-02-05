package repository

import (
	"context"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// QualityChangeRecordRepository 质量状态变更记录数据访问层
type QualityChangeRecordRepository struct {
	db *gorm.DB
}

// NewQualityChangeRecordRepository 创建质量状态变更记录仓库实例
func NewQualityChangeRecordRepository() *QualityChangeRecordRepository {
	return &QualityChangeRecordRepository{
		db: database.GetDB(),
	}
}

// getDB 获取数据库实例
func (r *QualityChangeRecordRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// Create 创建质量状态变更记录
func (r *QualityChangeRecordRepository) Create(ctx context.Context, record *model.QualityChangeRecord) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(record).Error
}

// FindByBoxCode 根据箱码查询质量状态变更记录
func (r *QualityChangeRecordRepository) FindByBoxCode(ctx context.Context, boxCode string) ([]model.QualityChangeRecord, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var records []model.QualityChangeRecord
	err := db.WithContext(ctx).Where("box_code = ?", boxCode).Order("created_at DESC").Find(&records).Error
	if err != nil {
		return nil, err
	}
	return records, nil
}

// QualityChangeRecordListQuery 质量状态变更记录查询参数
type QualityChangeRecordListQuery struct {
	BoxCode    string
	OldStatus  string
	NewStatus  string
	OperatorID *uint64
	Page       int
	PageSize   int
}

// List 分页查询质量状态变更记录列表
func (r *QualityChangeRecordRepository) List(ctx context.Context, query *QualityChangeRecordListQuery) ([]model.QualityChangeRecord, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var records []model.QualityChangeRecord
	var total int64

	tx := db.WithContext(ctx).Model(&model.QualityChangeRecord{})

	// 应用筛选条件
	if query.BoxCode != "" {
		tx = tx.Where("box_code = ?", query.BoxCode)
	}
	if query.OldStatus != "" {
		tx = tx.Where("old_status = ?", query.OldStatus)
	}
	if query.NewStatus != "" {
		tx = tx.Where("new_status = ?", query.NewStatus)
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
