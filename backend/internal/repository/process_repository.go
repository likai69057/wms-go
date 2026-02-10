package repository

import (
	"context"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// ProcessRepository handles process data access
type ProcessRepository struct {
	db *gorm.DB
}

// NewProcessRepository creates a new ProcessRepository
func NewProcessRepository() *ProcessRepository {
	return &ProcessRepository{
		db: database.GetDB(),
	}
}

func (r *ProcessRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// ProcessListQuery represents the query parameters for process list
type ProcessListQuery struct {
	Code        string
	Name        string
	ProcessType string
	Page        int
	PageSize    int
}

// List returns a paginated list of processes
func (r *ProcessRepository) List(ctx context.Context, query *ProcessListQuery) ([]model.Process, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var processes []model.Process
	var total int64

	tx := db.WithContext(ctx).Model(&model.Process{})

	if query.Code != "" {
		tx = tx.Where("code LIKE ?", "%"+query.Code+"%")
	}
	if query.Name != "" {
		tx = tx.Where("name LIKE ?", "%"+query.Name+"%")
	}
	if query.ProcessType != "" {
		tx = tx.Where("process_type = ?", query.ProcessType)
	}

	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (query.Page - 1) * query.PageSize
	if err := tx.Offset(offset).Limit(query.PageSize).Order("id DESC").Find(&processes).Error; err != nil {
		return nil, 0, err
	}

	return processes, total, nil
}

// FindByID finds a process by ID
func (r *ProcessRepository) FindByID(ctx context.Context, id uint64) (*model.Process, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var process model.Process
	err := db.WithContext(ctx).First(&process, id).Error
	return &process, err
}

// FindByCode finds a process by code
func (r *ProcessRepository) FindByCode(ctx context.Context, code string) (*model.Process, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var process model.Process
	err := db.WithContext(ctx).Where("code = ?", code).First(&process).Error
	return &process, err
}

// Create creates a new process
func (r *ProcessRepository) Create(ctx context.Context, process *model.Process) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(process).Error
}

// Update updates a process
func (r *ProcessRepository) Update(ctx context.Context, process *model.Process) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(process).Error
}

// Delete soft deletes a process
func (r *ProcessRepository) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.Process{}, id).Error
}

// ExistsByCode checks if a process code exists
func (r *ProcessRepository) ExistsByCode(ctx context.Context, code string, excludeID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	tx := db.WithContext(ctx).Model(&model.Process{}).Where("code = ?", code)
	if excludeID > 0 {
		tx = tx.Where("id != ?", excludeID)
	}
	err := tx.Count(&count).Error
	return count > 0, err
}

// IsInUse checks if a process is used in routing steps
func (r *ProcessRepository) IsInUse(ctx context.Context, processID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	err := db.WithContext(ctx).Table("routing_steps").Where("process_id = ?", processID).Count(&count).Error
	return count > 0, err
}

// GetAll returns all processes for dropdown
func (r *ProcessRepository) GetAll(ctx context.Context) ([]model.Process, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var processes []model.Process
	err := db.WithContext(ctx).Order("name ASC").Find(&processes).Error
	return processes, err
}
