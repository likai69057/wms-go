package repository

import (
	"context"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// UnitRepository handles unit data access
type UnitRepository struct {
	db *gorm.DB
}

// NewUnitRepository creates a new UnitRepository
func NewUnitRepository() *UnitRepository {
	return &UnitRepository{
		db: database.GetDB(),
	}
}

func (r *UnitRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// List returns all units
func (r *UnitRepository) List(ctx context.Context) ([]model.Unit, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var units []model.Unit
	err := db.WithContext(ctx).Order("id ASC").Find(&units).Error
	return units, err
}

// FindByID finds a unit by ID
func (r *UnitRepository) FindByID(ctx context.Context, id uint64) (*model.Unit, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var unit model.Unit
	err := db.WithContext(ctx).First(&unit, id).Error
	return &unit, err
}

// FindByCode finds a unit by code
func (r *UnitRepository) FindByCode(ctx context.Context, code string) (*model.Unit, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var unit model.Unit
	err := db.WithContext(ctx).Where("code = ?", code).First(&unit).Error
	return &unit, err
}

// Create creates a new unit
func (r *UnitRepository) Create(ctx context.Context, unit *model.Unit) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(unit).Error
}

// Update updates a unit
func (r *UnitRepository) Update(ctx context.Context, unit *model.Unit) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(unit).Error
}

// Delete deletes a unit
func (r *UnitRepository) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.Unit{}, id).Error
}

// ExistsByCode checks if a unit code exists
func (r *UnitRepository) ExistsByCode(ctx context.Context, code string, excludeID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	tx := db.WithContext(ctx).Model(&model.Unit{}).Where("code = ?", code)
	if excludeID > 0 {
		tx = tx.Where("id != ?", excludeID)
	}
	err := tx.Count(&count).Error
	return count > 0, err
}

// IsInUse checks if a unit is used by materials
func (r *UnitRepository) IsInUse(ctx context.Context, unitID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	err := db.WithContext(ctx).Model(&model.Material{}).Where("base_unit_id = ?", unitID).Count(&count).Error
	return count > 0, err
}

// GetConversion gets the conversion rate between two units
func (r *UnitRepository) GetConversion(ctx context.Context, fromUnitID, toUnitID uint64) (*model.UnitConversion, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var conversion model.UnitConversion
	err := db.WithContext(ctx).Where("from_unit_id = ? AND to_unit_id = ?", fromUnitID, toUnitID).First(&conversion).Error
	return &conversion, err
}

// ListConversions returns all unit conversions
func (r *UnitRepository) ListConversions(ctx context.Context) ([]model.UnitConversion, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var conversions []model.UnitConversion
	err := db.WithContext(ctx).Preload("FromUnit").Preload("ToUnit").Find(&conversions).Error
	return conversions, err
}

// CreateConversion creates a new unit conversion
func (r *UnitRepository) CreateConversion(ctx context.Context, conversion *model.UnitConversion) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(conversion).Error
}

// UpdateConversion updates a unit conversion
func (r *UnitRepository) UpdateConversion(ctx context.Context, conversion *model.UnitConversion) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(conversion).Error
}

// DeleteConversion deletes a unit conversion
func (r *UnitRepository) DeleteConversion(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.UnitConversion{}, id).Error
}
