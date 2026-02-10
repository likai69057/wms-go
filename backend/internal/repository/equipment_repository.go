package repository

import (
	"context"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// EquipmentRepository handles equipment data access
type EquipmentRepository struct {
	db *gorm.DB
}

// NewEquipmentRepository creates a new EquipmentRepository
func NewEquipmentRepository() *EquipmentRepository {
	return &EquipmentRepository{
		db: database.GetDB(),
	}
}

func (r *EquipmentRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// EquipmentListQuery represents the query parameters for equipment list
type EquipmentListQuery struct {
	Code          string
	Name          string
	EquipmentType string
	Status        string
	Page          int
	PageSize      int
}

// List returns a paginated list of equipment
func (r *EquipmentRepository) List(ctx context.Context, query *EquipmentListQuery) ([]model.Equipment, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var equipments []model.Equipment
	var total int64

	tx := db.WithContext(ctx).Model(&model.Equipment{})

	if query.Code != "" {
		tx = tx.Where("code LIKE ?", "%"+query.Code+"%")
	}
	if query.Name != "" {
		tx = tx.Where("name LIKE ?", "%"+query.Name+"%")
	}
	if query.EquipmentType != "" {
		tx = tx.Where("equipment_type = ?", query.EquipmentType)
	}
	if query.Status != "" {
		tx = tx.Where("status = ?", query.Status)
	}

	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (query.Page - 1) * query.PageSize
	if err := tx.Offset(offset).Limit(query.PageSize).Order("id DESC").Find(&equipments).Error; err != nil {
		return nil, 0, err
	}

	return equipments, total, nil
}

// FindByID finds equipment by ID
func (r *EquipmentRepository) FindByID(ctx context.Context, id uint64) (*model.Equipment, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var equipment model.Equipment
	err := db.WithContext(ctx).First(&equipment, id).Error
	return &equipment, err
}

// FindByCode finds equipment by code
func (r *EquipmentRepository) FindByCode(ctx context.Context, code string) (*model.Equipment, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var equipment model.Equipment
	err := db.WithContext(ctx).Where("code = ?", code).First(&equipment).Error
	return &equipment, err
}

// Create creates new equipment
func (r *EquipmentRepository) Create(ctx context.Context, equipment *model.Equipment) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(equipment).Error
}

// Update updates equipment
func (r *EquipmentRepository) Update(ctx context.Context, equipment *model.Equipment) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(equipment).Error
}

// Delete soft deletes equipment
func (r *EquipmentRepository) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.Equipment{}, id).Error
}

// ExistsByCode checks if equipment code exists
func (r *EquipmentRepository) ExistsByCode(ctx context.Context, code string, excludeID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	tx := db.WithContext(ctx).Model(&model.Equipment{}).Where("code = ?", code)
	if excludeID > 0 {
		tx = tx.Where("id != ?", excludeID)
	}
	err := tx.Count(&count).Error
	return count > 0, err
}

// IsInUse checks if equipment is used in production schedules
func (r *EquipmentRepository) IsInUse(ctx context.Context, equipmentID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	err := db.WithContext(ctx).Table("production_schedules").Where("equipment_id = ?", equipmentID).Count(&count).Error
	return count > 0, err
}

// GetAll returns all equipment for dropdown
func (r *EquipmentRepository) GetAll(ctx context.Context, equipmentType string) ([]model.Equipment, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var equipments []model.Equipment
	tx := db.WithContext(ctx).Where("status = ?", "normal")
	if equipmentType != "" {
		tx = tx.Where("equipment_type = ?", equipmentType)
	}
	err := tx.Order("name ASC").Find(&equipments).Error
	return equipments, err
}

// ListMaintenanceRecords returns maintenance records for equipment
func (r *EquipmentRepository) ListMaintenanceRecords(ctx context.Context, equipmentID uint64) ([]model.EquipmentMaintenanceRecord, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var records []model.EquipmentMaintenanceRecord
	err := db.WithContext(ctx).Where("equipment_id = ?", equipmentID).Order("maintenance_date DESC").Find(&records).Error
	return records, err
}

// CreateMaintenanceRecord creates a new maintenance record
func (r *EquipmentRepository) CreateMaintenanceRecord(ctx context.Context, record *model.EquipmentMaintenanceRecord) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(record).Error
}
