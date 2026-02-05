package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// OperationLogRepository handles operation log data access
type OperationLogRepository struct {
	db *gorm.DB
}

// NewOperationLogRepository creates a new OperationLogRepository
func NewOperationLogRepository() *OperationLogRepository {
	return &OperationLogRepository{
		db: database.GetDB(),
	}
}

// getDB returns the database instance, refreshing if needed
func (r *OperationLogRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// Create creates a new operation log entry
func (r *OperationLogRepository) Create(ctx context.Context, log *model.OperationLog) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	log.CreatedAt = time.Now()
	return db.WithContext(ctx).Create(log).Error
}

// OperationLogListQuery represents the query parameters for operation log list
type OperationLogListQuery struct {
	UserID        *uint64
	Username      string
	OperationType string
	StartTime     *time.Time
	EndTime       *time.Time
	Page          int
	PageSize      int
}

// List returns a paginated list of operation logs
func (r *OperationLogRepository) List(ctx context.Context, query *OperationLogListQuery) ([]model.OperationLog, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var logs []model.OperationLog
	var total int64

	tx := db.WithContext(ctx).Model(&model.OperationLog{})

	// Apply filters
	if query.UserID != nil {
		tx = tx.Where("user_id = ?", *query.UserID)
	}
	if query.Username != "" {
		tx = tx.Where("username LIKE ?", "%"+query.Username+"%")
	}
	if query.OperationType != "" {
		tx = tx.Where("operation_type = ?", query.OperationType)
	}
	if query.StartTime != nil {
		tx = tx.Where("created_at >= ?", *query.StartTime)
	}
	if query.EndTime != nil {
		tx = tx.Where("created_at <= ?", *query.EndTime)
	}

	// Count total
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	offset := (query.Page - 1) * query.PageSize
	if err := tx.Offset(offset).Limit(query.PageSize).Order("id DESC").Find(&logs).Error; err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}

// GetByID returns an operation log by ID
func (r *OperationLogRepository) GetByID(ctx context.Context, id uint64) (*model.OperationLog, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var log model.OperationLog
	err := db.WithContext(ctx).First(&log, id).Error
	if err != nil {
		return nil, err
	}
	return &log, nil
}
