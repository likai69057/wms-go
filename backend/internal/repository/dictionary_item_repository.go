package repository

import (
	"context"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// DictionaryItemRepository handles dictionary item data access
type DictionaryItemRepository struct {
	db *gorm.DB
}

// NewDictionaryItemRepository creates a new DictionaryItemRepository
func NewDictionaryItemRepository() *DictionaryItemRepository {
	return &DictionaryItemRepository{
		db: database.GetDB(),
	}
}

// getDB returns the database instance, refreshing if needed
func (r *DictionaryItemRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// ListByTypeCode returns all dictionary items for a given type code, sorted by sort_order
func (r *DictionaryItemRepository) ListByTypeCode(ctx context.Context, typeCode string) ([]model.DictionaryItem, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var items []model.DictionaryItem
	err := db.WithContext(ctx).
		Where("type_code = ?", typeCode).
		Order("sort_order ASC, id ASC").
		Find(&items).Error
	return items, err
}

// ListEnabledByTypeCode returns only enabled dictionary items for a given type code, sorted by sort_order
func (r *DictionaryItemRepository) ListEnabledByTypeCode(ctx context.Context, typeCode string) ([]model.DictionaryItem, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var items []model.DictionaryItem
	err := db.WithContext(ctx).
		Where("type_code = ? AND status = ?", typeCode, model.DictItemStatusEnabled).
		Order("sort_order ASC, id ASC").
		Find(&items).Error
	return items, err
}

// FindByID finds a dictionary item by ID
func (r *DictionaryItemRepository) FindByID(ctx context.Context, id uint64) (*model.DictionaryItem, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var item model.DictionaryItem
	err := db.WithContext(ctx).First(&item, id).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// Create creates a new dictionary item
func (r *DictionaryItemRepository) Create(ctx context.Context, item *model.DictionaryItem) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(item).Error
}

// Update updates a dictionary item
func (r *DictionaryItemRepository) Update(ctx context.Context, item *model.DictionaryItem) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(item).Error
}

// Delete soft deletes a dictionary item
func (r *DictionaryItemRepository) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.DictionaryItem{}, id).Error
}

// ExistsByCode checks if a dictionary item code already exists within a type (excluding a specific item ID)
func (r *DictionaryItemRepository) ExistsByCode(ctx context.Context, typeID uint64, code string, excludeID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	tx := db.WithContext(ctx).Model(&model.DictionaryItem{}).
		Where("type_id = ? AND code = ?", typeID, code)
	if excludeID > 0 {
		tx = tx.Where("id != ?", excludeID)
	}
	if err := tx.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetMaxSortOrder returns the maximum sort_order value for items within a type
// Returns 0 if no items exist for the type
func (r *DictionaryItemRepository) GetMaxSortOrder(ctx context.Context, typeID uint64) (int, error) {
	db := r.getDB()
	if db == nil {
		return 0, ErrDatabaseNotConnected
	}
	var maxSortOrder *int
	err := db.WithContext(ctx).Model(&model.DictionaryItem{}).
		Where("type_id = ?", typeID).
		Select("MAX(sort_order)").
		Scan(&maxSortOrder).Error
	if err != nil {
		return 0, err
	}
	if maxSortOrder == nil {
		return 0, nil
	}
	return *maxSortOrder, nil
}
