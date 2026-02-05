package repository

import (
	"context"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// BoxCodeTraceRepository handles box code trace data access
type BoxCodeTraceRepository struct {
	db *gorm.DB
}

// NewBoxCodeTraceRepository creates a new BoxCodeTraceRepository
func NewBoxCodeTraceRepository() *BoxCodeTraceRepository {
	return &BoxCodeTraceRepository{
		db: database.GetDB(),
	}
}

// getDB returns the database instance, refreshing if needed
func (r *BoxCodeTraceRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// Create creates a new box code trace record
func (r *BoxCodeTraceRepository) Create(ctx context.Context, trace *model.BoxCodeTrace) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(trace).Error
}

// FindByBoxCode finds all trace records for a box code
func (r *BoxCodeTraceRepository) FindByBoxCode(ctx context.Context, boxCode string) ([]model.BoxCodeTrace, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var traces []model.BoxCodeTrace
	err := db.WithContext(ctx).Where("box_code = ?", boxCode).Order("created_at DESC").Find(&traces).Error
	if err != nil {
		return nil, err
	}
	return traces, nil
}

// FindByBatch finds all trace records for a batch number
func (r *BoxCodeTraceRepository) FindByBatch(ctx context.Context, batchNo string) ([]model.BoxCodeTrace, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var traces []model.BoxCodeTrace
	// 通过关联箱码表查询批次号对应的追溯记录
	err := db.WithContext(ctx).
		Joins("JOIN box_codes ON box_codes.code = box_code_traces.box_code").
		Where("box_codes.batch_no = ?", batchNo).
		Order("box_code_traces.created_at DESC").
		Find(&traces).Error
	if err != nil {
		return nil, err
	}
	return traces, nil
}

// BoxCodeTraceListQuery represents the query parameters for box code trace list
type BoxCodeTraceListQuery struct {
	BoxCode        string
	Action         string
	RelatedOrderNo string
	OperatorID     *uint64
	Page           int
	PageSize       int
}

// List returns a paginated list of box code traces
func (r *BoxCodeTraceRepository) List(ctx context.Context, query *BoxCodeTraceListQuery) ([]model.BoxCodeTrace, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var traces []model.BoxCodeTrace
	var total int64

	tx := db.WithContext(ctx).Model(&model.BoxCodeTrace{})

	// Apply filters
	if query.BoxCode != "" {
		tx = tx.Where("box_code = ?", query.BoxCode)
	}
	if query.Action != "" {
		tx = tx.Where("action = ?", query.Action)
	}
	if query.RelatedOrderNo != "" {
		tx = tx.Where("related_order_no = ?", query.RelatedOrderNo)
	}
	if query.OperatorID != nil {
		tx = tx.Where("operator_id = ?", *query.OperatorID)
	}

	// Count total
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	offset := (query.Page - 1) * query.PageSize
	if err := tx.Offset(offset).Limit(query.PageSize).Order("created_at DESC").Find(&traces).Error; err != nil {
		return nil, 0, err
	}

	return traces, total, nil
}
