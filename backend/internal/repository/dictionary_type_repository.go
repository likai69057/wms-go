package repository

import (
	"context"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// DictionaryTypeRepository handles dictionary type data access
type DictionaryTypeRepository struct {
	db *gorm.DB
}

// NewDictionaryTypeRepository creates a new DictionaryTypeRepository
func NewDictionaryTypeRepository() *DictionaryTypeRepository {
	return &DictionaryTypeRepository{
		db: database.GetDB(),
	}
}

// getDB returns the database instance, refreshing if needed
func (r *DictionaryTypeRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// TypeListQuery represents the query parameters for dictionary type list
type TypeListQuery struct {
	Code     string
	Name     string
	Page     int
	PageSize int
}

// List returns a paginated list of dictionary types
func (r *DictionaryTypeRepository) List(ctx context.Context, query *TypeListQuery) ([]model.DictionaryType, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var types []model.DictionaryType
	var total int64

	tx := db.WithContext(ctx).Model(&model.DictionaryType{})

	// Apply filters - fuzzy search for code and name
	if query.Code != "" {
		tx = tx.Where("code LIKE ?", "%"+query.Code+"%")
	}
	if query.Name != "" {
		tx = tx.Where("name LIKE ?", "%"+query.Name+"%")
	}

	// Count total
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	offset := (query.Page - 1) * query.PageSize
	if err := tx.Offset(offset).Limit(query.PageSize).Order("id DESC").Find(&types).Error; err != nil {
		return nil, 0, err
	}

	return types, total, nil
}

// FindByID finds a dictionary type by ID
func (r *DictionaryTypeRepository) FindByID(ctx context.Context, id uint64) (*model.DictionaryType, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var dictType model.DictionaryType
	err := db.WithContext(ctx).First(&dictType, id).Error
	if err != nil {
		return nil, err
	}
	return &dictType, nil
}

// FindByCode finds a dictionary type by code
func (r *DictionaryTypeRepository) FindByCode(ctx context.Context, code string) (*model.DictionaryType, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var dictType model.DictionaryType
	err := db.WithContext(ctx).Where("code = ?", code).First(&dictType).Error
	if err != nil {
		return nil, err
	}
	return &dictType, nil
}

// Create creates a new dictionary type
func (r *DictionaryTypeRepository) Create(ctx context.Context, dictType *model.DictionaryType) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(dictType).Error
}

// Update updates a dictionary type
func (r *DictionaryTypeRepository) Update(ctx context.Context, dictType *model.DictionaryType) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(dictType).Error
}

// Delete soft deletes a dictionary type
func (r *DictionaryTypeRepository) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.DictionaryType{}, id).Error
}

// ExistsByCode checks if a dictionary type code already exists (excluding a specific type ID)
func (r *DictionaryTypeRepository) ExistsByCode(ctx context.Context, code string, excludeID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	tx := db.WithContext(ctx).Model(&model.DictionaryType{}).Where("code = ?", code)
	if excludeID > 0 {
		tx = tx.Where("id != ?", excludeID)
	}
	if err := tx.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetItemCount returns the count of dictionary items for a given type ID
func (r *DictionaryTypeRepository) GetItemCount(ctx context.Context, typeID uint64) (int64, error) {
	db := r.getDB()
	if db == nil {
		return 0, ErrDatabaseNotConnected
	}
	var count int64
	err := db.WithContext(ctx).Table("dictionary_items").
		Where("type_id = ?", typeID).
		Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}
