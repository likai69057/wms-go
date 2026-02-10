package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// SortOrderUpdate represents a sort order update for batch operations
type SortOrderUpdate struct {
	ID        uint64
	SortOrder int
}

// MaterialCategoryRepo handles material category database operations
// This is the full implementation with all required methods for the material category management module
type MaterialCategoryRepo struct {
	db *gorm.DB
}

// NewMaterialCategoryRepo creates a new MaterialCategoryRepo
func NewMaterialCategoryRepo() *MaterialCategoryRepo {
	return &MaterialCategoryRepo{
		db: database.GetDB(),
	}
}

// NewMaterialCategoryRepoWithDB creates a new MaterialCategoryRepo with a specific DB instance
// This is useful for testing with a mock database
func NewMaterialCategoryRepoWithDB(db *gorm.DB) *MaterialCategoryRepo {
	return &MaterialCategoryRepo{
		db: db,
	}
}

func (r *MaterialCategoryRepo) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// ============================================================================
// CRUD Operations
// ============================================================================

// Create creates a new material category
func (r *MaterialCategoryRepo) Create(ctx context.Context, category *model.MaterialCategory) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(category).Error
}

// Update updates an existing material category
func (r *MaterialCategoryRepo) Update(ctx context.Context, category *model.MaterialCategory) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(category).Error
}

// Delete soft deletes a material category by ID
func (r *MaterialCategoryRepo) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.MaterialCategory{}, id).Error
}

// FindByID finds a material category by ID
func (r *MaterialCategoryRepo) FindByID(ctx context.Context, id uint64) (*model.MaterialCategory, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var category model.MaterialCategory
	err := db.WithContext(ctx).First(&category, id).Error
	if err != nil {
		return nil, err
	}
	return &category, nil
}

// ============================================================================
// Query Operations
// ============================================================================

// FindByCode finds a material category by its unique code
func (r *MaterialCategoryRepo) FindByCode(ctx context.Context, code string) (*model.MaterialCategory, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var category model.MaterialCategory
	err := db.WithContext(ctx).Where("code = ?", code).First(&category).Error
	if err != nil {
		return nil, err
	}
	return &category, nil
}

// ExistsByCode checks if a category with the given code exists
// excludeID can be used to exclude a specific category (useful for updates)
func (r *MaterialCategoryRepo) ExistsByCode(ctx context.Context, code string, excludeID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	query := db.WithContext(ctx).Model(&model.MaterialCategory{}).Where("code = ?", code)
	if excludeID > 0 {
		query = query.Where("id != ?", excludeID)
	}
	err := query.Count(&count).Error
	return count > 0, err
}

// FindChildren finds all direct children of a category
// If parentID is nil, returns all root categories (categories without a parent)
func (r *MaterialCategoryRepo) FindChildren(ctx context.Context, parentID *uint64) ([]model.MaterialCategory, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var categories []model.MaterialCategory
	query := db.WithContext(ctx).Model(&model.MaterialCategory{})
	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *parentID)
	}
	err := query.Order("sort_order ASC, id ASC").Find(&categories).Error
	return categories, err
}

// FindDescendants finds all descendant categories using the path field
// Uses LIKE query on path to find all categories whose path starts with the given path
func (r *MaterialCategoryRepo) FindDescendants(ctx context.Context, path string) ([]model.MaterialCategory, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var categories []model.MaterialCategory
	// Use LIKE to find all categories whose path starts with the given path
	// e.g., path = "/1/3/" will match "/1/3/7/", "/1/3/7/10/", etc.
	err := db.WithContext(ctx).
		Where("path LIKE ?", path+"%").
		Where("path != ?", path). // Exclude the category itself
		Order("level ASC, sort_order ASC, id ASC").
		Find(&categories).Error
	return categories, err
}

// FindAll returns all material categories ordered by sort_order
func (r *MaterialCategoryRepo) FindAll(ctx context.Context) ([]model.MaterialCategory, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var categories []model.MaterialCategory
	err := db.WithContext(ctx).Order("sort_order ASC, id ASC").Find(&categories).Error
	return categories, err
}

// ============================================================================
// Business Operations
// ============================================================================

// HasChildren checks if a category has any child categories
func (r *MaterialCategoryRepo) HasChildren(ctx context.Context, id uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	err := db.WithContext(ctx).
		Model(&model.MaterialCategory{}).
		Where("parent_id = ?", id).
		Count(&count).Error
	return count > 0, err
}

// HasMaterials checks if a category has any associated materials
func (r *MaterialCategoryRepo) HasMaterials(ctx context.Context, id uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	err := db.WithContext(ctx).
		Model(&model.Material{}).
		Where("category_id = ?", id).
		Count(&count).Error
	return count > 0, err
}

// UpdateDescendantPaths updates the path and level of all descendant categories
// when a category is moved to a new parent
// oldPath: the old path prefix to replace (e.g., "/1/3/")
// newPath: the new path prefix (e.g., "/2/5/")
// levelDiff: the difference in level (newLevel - oldLevel)
func (r *MaterialCategoryRepo) UpdateDescendantPaths(ctx context.Context, oldPath, newPath string, levelDiff int) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}

	// Update all descendants whose path starts with oldPath
	// Replace the oldPath prefix with newPath and adjust the level
	return db.WithContext(ctx).
		Model(&model.MaterialCategory{}).
		Where("path LIKE ?", oldPath+"%").
		Updates(map[string]interface{}{
			"path":  gorm.Expr("CONCAT(?, SUBSTRING(path, ?))", newPath, len(oldPath)+1),
			"level": gorm.Expr("level + ?", levelDiff),
		}).Error
}

// BatchUpdateSortOrder updates the sort order of multiple categories in a single transaction
func (r *MaterialCategoryRepo) BatchUpdateSortOrder(ctx context.Context, updates []SortOrderUpdate) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}

	if len(updates) == 0 {
		return nil
	}

	// Use transaction to ensure atomicity
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, update := range updates {
			if err := tx.Model(&model.MaterialCategory{}).
				Where("id = ?", update.ID).
				Update("sort_order", update.SortOrder).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// DisableDescendants disables all descendant categories of a given path
// This is used when a parent category is disabled to cascade the status change
func (r *MaterialCategoryRepo) DisableDescendants(ctx context.Context, path string) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}

	return db.WithContext(ctx).
		Model(&model.MaterialCategory{}).
		Where("path LIKE ?", path+"%").
		Where("path != ?", path). // Exclude the category itself
		Update("status", model.CategoryStatusDisabled).Error
}

// ============================================================================
// Additional Query Methods
// ============================================================================

// FindByStatus finds all categories with a specific status
func (r *MaterialCategoryRepo) FindByStatus(ctx context.Context, status model.CategoryStatus) ([]model.MaterialCategory, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var categories []model.MaterialCategory
	err := db.WithContext(ctx).
		Where("status = ?", status).
		Order("sort_order ASC, id ASC").
		Find(&categories).Error
	return categories, err
}

// FindEnabledCategories returns all enabled categories
func (r *MaterialCategoryRepo) FindEnabledCategories(ctx context.Context) ([]model.MaterialCategory, error) {
	return r.FindByStatus(ctx, model.CategoryStatusEnabled)
}

// FindByKeyword searches categories by code or name
func (r *MaterialCategoryRepo) FindByKeyword(ctx context.Context, keyword string) ([]model.MaterialCategory, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var categories []model.MaterialCategory
	searchPattern := "%" + keyword + "%"
	err := db.WithContext(ctx).
		Where("code LIKE ? OR name LIKE ?", searchPattern, searchPattern).
		Order("sort_order ASC, id ASC").
		Find(&categories).Error
	return categories, err
}

// FindAncestors finds all ancestor categories of a given category
// by parsing the path and fetching each ancestor
func (r *MaterialCategoryRepo) FindAncestors(ctx context.Context, path string) ([]model.MaterialCategory, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	// Parse the path to extract ancestor IDs
	// Path format: /1/3/7/ -> ancestors are 1, 3 (excluding the category itself)
	ancestorIDs := parsePathToIDs(path)
	if len(ancestorIDs) <= 1 {
		// No ancestors (root category or only self in path)
		return []model.MaterialCategory{}, nil
	}

	// Exclude the last ID (the category itself)
	ancestorIDs = ancestorIDs[:len(ancestorIDs)-1]

	var categories []model.MaterialCategory
	err := db.WithContext(ctx).
		Where("id IN ?", ancestorIDs).
		Order("level ASC").
		Find(&categories).Error
	return categories, err
}

// parsePathToIDs extracts category IDs from a path string
// e.g., "/1/3/7/" -> [1, 3, 7]
func parsePathToIDs(path string) []uint64 {
	var ids []uint64
	var currentID uint64

	for _, char := range path {
		if char >= '0' && char <= '9' {
			currentID = currentID*10 + uint64(char-'0')
		} else if char == '/' && currentID > 0 {
			ids = append(ids, currentID)
			currentID = 0
		}
	}

	return ids
}

// CountByParentID counts the number of children for a given parent
func (r *MaterialCategoryRepo) CountByParentID(ctx context.Context, parentID *uint64) (int64, error) {
	db := r.getDB()
	if db == nil {
		return 0, ErrDatabaseNotConnected
	}
	var count int64
	query := db.WithContext(ctx).Model(&model.MaterialCategory{})
	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *parentID)
	}
	err := query.Count(&count).Error
	return count, err
}

// GetMaxSortOrder returns the maximum sort order among siblings
func (r *MaterialCategoryRepo) GetMaxSortOrder(ctx context.Context, parentID *uint64) (int, error) {
	db := r.getDB()
	if db == nil {
		return 0, ErrDatabaseNotConnected
	}

	var result struct {
		MaxSortOrder *int
	}

	query := db.WithContext(ctx).
		Model(&model.MaterialCategory{}).
		Select("MAX(sort_order) as max_sort_order")

	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *parentID)
	}

	err := query.Scan(&result).Error
	if err != nil {
		return 0, err
	}

	if result.MaxSortOrder == nil {
		return 0, nil
	}
	return *result.MaxSortOrder, nil
}

// UpdateParentAndPath updates the parent_id, level, and path of a category
func (r *MaterialCategoryRepo) UpdateParentAndPath(ctx context.Context, id uint64, parentID *uint64, level int, path string) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}

	updates := map[string]interface{}{
		"parent_id": parentID,
		"level":     level,
		"path":      path,
	}

	return db.WithContext(ctx).
		Model(&model.MaterialCategory{}).
		Where("id = ?", id).
		Updates(updates).Error
}

// UpdateStatus updates the status of a category
func (r *MaterialCategoryRepo) UpdateStatus(ctx context.Context, id uint64, status model.CategoryStatus) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}

	return db.WithContext(ctx).
		Model(&model.MaterialCategory{}).
		Where("id = ?", id).
		Update("status", status).Error
}

// FindByIDs finds categories by a list of IDs
func (r *MaterialCategoryRepo) FindByIDs(ctx context.Context, ids []uint64) ([]model.MaterialCategory, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	if len(ids) == 0 {
		return []model.MaterialCategory{}, nil
	}

	var categories []model.MaterialCategory
	err := db.WithContext(ctx).
		Where("id IN ?", ids).
		Order("sort_order ASC, id ASC").
		Find(&categories).Error
	return categories, err
}

// IsDescendantOf checks if a category is a descendant of another category
// by checking if the descendant's path contains the ancestor's path
func (r *MaterialCategoryRepo) IsDescendantOf(ctx context.Context, descendantID, ancestorID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}

	// Get the ancestor's path
	var ancestor model.MaterialCategory
	if err := db.WithContext(ctx).Select("path").First(&ancestor, ancestorID).Error; err != nil {
		return false, err
	}

	// Check if descendant's path starts with ancestor's path
	var count int64
	err := db.WithContext(ctx).
		Model(&model.MaterialCategory{}).
		Where("id = ?", descendantID).
		Where("path LIKE ?", ancestor.Path+"%").
		Count(&count).Error

	return count > 0, err
}

// CheckCircularReference checks if moving a category to a new parent would create a circular reference
// Returns true if moving would create a circular reference (invalid move)
func (r *MaterialCategoryRepo) CheckCircularReference(ctx context.Context, categoryID uint64, newParentID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}

	// Get the category's path
	var category model.MaterialCategory
	if err := db.WithContext(ctx).Select("path").First(&category, categoryID).Error; err != nil {
		return false, err
	}

	// Check if the new parent's path contains the category's ID
	// This would indicate that the new parent is a descendant of the category
	pathPattern := fmt.Sprintf("%%/%d/%%", categoryID)
	var count int64
	err := db.WithContext(ctx).
		Model(&model.MaterialCategory{}).
		Where("id = ?", newParentID).
		Where("path LIKE ?", pathPattern).
		Count(&count).Error

	return count > 0, err
}

// GetMaxCodeByDatePrefix returns the maximum code with the given date prefix
// Used for generating sequential codes like 20260207001, 20260207002, etc.
func (r *MaterialCategoryRepo) GetMaxCodeByDatePrefix(ctx context.Context, datePrefix string) (string, error) {
	db := r.getDB()
	if db == nil {
		return "", ErrDatabaseNotConnected
	}

	var result struct {
		MaxCode *string
	}

	err := db.WithContext(ctx).
		Model(&model.MaterialCategory{}).
		Select("MAX(code) as max_code").
		Where("code LIKE ?", datePrefix+"%").
		Scan(&result).Error

	if err != nil {
		return "", err
	}

	if result.MaxCode == nil {
		return "", nil
	}
	return *result.MaxCode, nil
}
