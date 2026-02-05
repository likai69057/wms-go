package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// PickWaveRepository handles pick wave data access
type PickWaveRepository struct {
	db *gorm.DB
}

// NewPickWaveRepository creates a new PickWaveRepository
func NewPickWaveRepository() *PickWaveRepository {
	return &PickWaveRepository{}
}

func (r *PickWaveRepository) getDB() *gorm.DB {
	if r.db != nil {
		return r.db
	}
	return database.GetDB()
}

// PickWaveListQuery represents query parameters for pick wave list
type PickWaveListQuery struct {
	WaveNo    string
	Status    string
	StartDate *time.Time
	EndDate   *time.Time
	Page      int
	PageSize  int
}

// List returns a paginated list of pick waves
func (r *PickWaveRepository) List(ctx context.Context, query *PickWaveListQuery) ([]model.PickWave, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	q := db.WithContext(ctx).Model(&model.PickWave{}).Where("deleted_at IS NULL")

	if query.WaveNo != "" {
		q = q.Where("wave_no LIKE ?", "%"+query.WaveNo+"%")
	}
	if query.Status != "" {
		q = q.Where("status = ?", query.Status)
	}
	if query.StartDate != nil {
		q = q.Where("created_at >= ?", *query.StartDate)
	}
	if query.EndDate != nil {
		q = q.Where("created_at <= ?", query.EndDate.Add(24*time.Hour))
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var waves []model.PickWave
	offset := (query.Page - 1) * query.PageSize
	err := q.Order("created_at DESC").
		Offset(offset).
		Limit(query.PageSize).
		Find(&waves).Error
	if err != nil {
		return nil, 0, err
	}

	return waves, total, nil
}

// FindByID returns a pick wave by ID
func (r *PickWaveRepository) FindByID(ctx context.Context, id uint64) (*model.PickWave, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var wave model.PickWave
	err := db.WithContext(ctx).Where("deleted_at IS NULL").First(&wave, id).Error
	if err != nil {
		return nil, err
	}
	return &wave, nil
}

// FindByIDWithOrders returns a pick wave by ID with associated orders
func (r *PickWaveRepository) FindByIDWithOrders(ctx context.Context, id uint64) (*model.PickWave, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var wave model.PickWave
	err := db.WithContext(ctx).
		Where("deleted_at IS NULL").
		Preload("Orders").
		First(&wave, id).Error
	if err != nil {
		return nil, err
	}
	return &wave, nil
}

// Create creates a new pick wave
func (r *PickWaveRepository) Create(ctx context.Context, wave *model.PickWave) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(wave).Error
}

// Update updates a pick wave
func (r *PickWaveRepository) Update(ctx context.Context, wave *model.PickWave) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(wave).Error
}

// Delete soft deletes a pick wave
func (r *PickWaveRepository) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	now := time.Now()
	return db.WithContext(ctx).Model(&model.PickWave{}).
		Where("id = ?", id).
		Update("deleted_at", now).Error
}

// GenerateWaveNo generates a unique wave number
func (r *PickWaveRepository) GenerateWaveNo(ctx context.Context) (string, error) {
	db := r.getDB()
	if db == nil {
		return "", ErrDatabaseNotConnected
	}

	// Format: BC + YYYYMMDD + 4-digit sequence
	prefix := fmt.Sprintf("BC%s", time.Now().Format("20060102"))

	var maxNo string
	err := db.WithContext(ctx).Model(&model.PickWave{}).
		Where("wave_no LIKE ?", prefix+"%").
		Order("wave_no DESC").
		Limit(1).
		Pluck("wave_no", &maxNo).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return "", err
	}

	seq := 1
	if maxNo != "" && len(maxNo) >= 12 {
		fmt.Sscanf(maxNo[len(prefix):], "%d", &seq)
		seq++
	}

	return fmt.Sprintf("%s%04d", prefix, seq), nil
}

// AddOrders adds outbound orders to a wave
func (r *PickWaveRepository) AddOrders(ctx context.Context, waveID uint64, orderIDs []uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}

	orders := make([]model.PickWaveOrder, len(orderIDs))
	for i, orderID := range orderIDs {
		orders[i] = model.PickWaveOrder{
			WaveID:          waveID,
			OutboundOrderID: orderID,
			CreatedAt:       time.Now(),
		}
	}

	return db.WithContext(ctx).Create(&orders).Error
}

// GetOrdersByWaveID returns outbound order IDs for a wave
func (r *PickWaveRepository) GetOrdersByWaveID(ctx context.Context, waveID uint64) ([]uint64, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	var orderIDs []uint64
	err := db.WithContext(ctx).Model(&model.PickWaveOrder{}).
		Where("wave_id = ?", waveID).
		Pluck("outbound_order_id", &orderIDs).Error
	if err != nil {
		return nil, err
	}

	return orderIDs, nil
}

// RemoveOrders removes outbound orders from a wave
func (r *PickWaveRepository) RemoveOrders(ctx context.Context, waveID uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}

	return db.WithContext(ctx).
		Where("wave_id = ?", waveID).
		Delete(&model.PickWaveOrder{}).Error
}

// GetPendingWaves returns pending pick waves for PDA
func (r *PickWaveRepository) GetPendingWaves(ctx context.Context) ([]model.PickWave, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	var waves []model.PickWave
	err := db.WithContext(ctx).
		Where("deleted_at IS NULL").
		Where("status IN ?", []string{model.PickWaveStatusPending, model.PickWaveStatusPicking}).
		Order("created_at ASC").
		Limit(100).
		Find(&waves).Error
	if err != nil {
		return nil, err
	}

	return waves, nil
}
