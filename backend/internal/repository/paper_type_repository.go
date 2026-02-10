package repository

import (
	"context"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// PaperTypeQueryParams represents the query parameters for paper type list
type PaperTypeQueryParams struct {
	Name       string `form:"name"`
	CategoryID uint64 `form:"categoryId"`
	Status     string `form:"status"`
	Brand      string `form:"brand"`
	Page       int    `form:"page" binding:"required,min=1"`
	PageSize   int    `form:"pageSize" binding:"required,min=1,max=100"`
}

// PaperTypeRepo handles paper type database operations
type PaperTypeRepo struct {
	db *gorm.DB
}

// NewPaperTypeRepo creates a new PaperTypeRepo
func NewPaperTypeRepo() *PaperTypeRepo {
	return &PaperTypeRepo{
		db: database.GetDB(),
	}
}

// NewPaperTypeRepoWithDB creates a new PaperTypeRepo with a specific DB instance
// This is useful for testing with a mock database
func NewPaperTypeRepoWithDB(db *gorm.DB) *PaperTypeRepo {
	return &PaperTypeRepo{
		db: db,
	}
}

func (r *PaperTypeRepo) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// ============================================================================
// CRUD Operations
// ============================================================================

// Create creates a new paper type
func (r *PaperTypeRepo) Create(ctx context.Context, pt *model.PaperType) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(pt).Error
}

// Update updates an existing paper type
func (r *PaperTypeRepo) Update(ctx context.Context, pt *model.PaperType) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(pt).Error
}

// Delete soft deletes a paper type by ID
func (r *PaperTypeRepo) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.PaperType{}, id).Error
}

// FindByID finds a paper type by ID
func (r *PaperTypeRepo) FindByID(ctx context.Context, id uint64) (*model.PaperType, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var pt model.PaperType
	err := db.WithContext(ctx).Preload("Category").First(&pt, id).Error
	if err != nil {
		return nil, err
	}
	return &pt, nil
}

// ============================================================================
// Query Operations
// ============================================================================

// FindByCode finds a paper type by its unique code
func (r *PaperTypeRepo) FindByCode(ctx context.Context, code string) (*model.PaperType, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var pt model.PaperType
	err := db.WithContext(ctx).Where("code = ?", code).First(&pt).Error
	if err != nil {
		return nil, err
	}
	return &pt, nil
}

// FindAll returns a paginated list of paper types with optional filters
// Supports filtering by name (fuzzy), category ID, status, and brand
// Requirements: 5.1, 5.2, 5.3, 5.4, 5.5
func (r *PaperTypeRepo) FindAll(ctx context.Context, params *PaperTypeQueryParams) ([]model.PaperType, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var paperTypes []model.PaperType
	var total int64

	query := db.WithContext(ctx).Model(&model.PaperType{})

	// Apply filters
	// Requirement 5.1: Support fuzzy search by name
	if params.Name != "" {
		query = query.Where("name LIKE ?", "%"+params.Name+"%")
	}

	// Requirement 5.2: Support filter by category ID
	if params.CategoryID > 0 {
		query = query.Where("category_id = ?", params.CategoryID)
	}

	// Requirement 5.3: Support filter by status
	if params.Status != "" {
		query = query.Where("status = ?", params.Status)
	}

	// Requirement 5.4: Support filter by brand
	if params.Brand != "" {
		query = query.Where("brand = ?", params.Brand)
	}

	// Count total matching records
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Requirement 5.5: Return paginated results
	offset := (params.Page - 1) * params.PageSize
	if err := query.Preload("Category").
		Offset(offset).
		Limit(params.PageSize).
		Order("id DESC").
		Find(&paperTypes).Error; err != nil {
		return nil, 0, err
	}

	return paperTypes, total, nil
}

// ============================================================================
// Business Operations
// ============================================================================

// GetMaxCodeByDatePrefix returns the maximum code with the given date prefix
// Used for generating sequential codes like 20250115001, 20250115002, etc.
// Requirement 1.1: Auto-generate code with format YYYYMMDD + 3-digit sequence
func (r *PaperTypeRepo) GetMaxCodeByDatePrefix(ctx context.Context, prefix string) (string, error) {
	db := r.getDB()
	if db == nil {
		return "", ErrDatabaseNotConnected
	}

	var result struct {
		MaxCode *string
	}

	err := db.WithContext(ctx).
		Model(&model.PaperType{}).
		Select("MAX(code) as max_code").
		Where("code LIKE ?", prefix+"%").
		Scan(&result).Error

	if err != nil {
		return "", err
	}

	if result.MaxCode == nil {
		return "", nil
	}
	return *result.MaxCode, nil
}

// HasMaterials checks if a paper type has any associated materials
// Requirement 4.4: Prevent deletion if paper type has associated materials
func (r *PaperTypeRepo) HasMaterials(ctx context.Context, id uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}

	var count int64
	err := db.WithContext(ctx).
		Model(&model.Material{}).
		Where("paper_type_id = ?", id).
		Count(&count).Error

	return count > 0, err
}

// FindEnabledOptions returns all enabled paper types for dropdown selection
// Requirement 7.3: Only show enabled paper types in selector
func (r *PaperTypeRepo) FindEnabledOptions(ctx context.Context) ([]model.PaperType, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	var paperTypes []model.PaperType
	err := db.WithContext(ctx).
		Where("status = ?", model.PaperTypeStatusEnabled).
		Order("name ASC").
		Find(&paperTypes).Error

	return paperTypes, err
}

// FindEnabledOptionsByCategory returns enabled paper types for a specific category
func (r *PaperTypeRepo) FindEnabledOptionsByCategory(ctx context.Context, categoryID uint64) ([]model.PaperType, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	var paperTypes []model.PaperType
	err := db.WithContext(ctx).
		Where("status = ? AND category_id = ?", model.PaperTypeStatusEnabled, categoryID).
		Order("name ASC").
		Find(&paperTypes).Error

	return paperTypes, err
}

// ============================================================================
// Additional Query Methods
// ============================================================================

// ExistsByName checks if a paper type with the given name exists
// excludeID can be used to exclude a specific paper type (useful for updates)
func (r *PaperTypeRepo) ExistsByName(ctx context.Context, name string, excludeID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}

	var count int64
	query := db.WithContext(ctx).Model(&model.PaperType{}).Where("name = ?", name)
	if excludeID > 0 {
		query = query.Where("id != ?", excludeID)
	}
	err := query.Count(&count).Error
	return count > 0, err
}

// ExistsByCode checks if a paper type with the given code exists
// excludeID can be used to exclude a specific paper type (useful for updates)
func (r *PaperTypeRepo) ExistsByCode(ctx context.Context, code string, excludeID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}

	var count int64
	query := db.WithContext(ctx).Model(&model.PaperType{}).Where("code = ?", code)
	if excludeID > 0 {
		query = query.Where("id != ?", excludeID)
	}
	err := query.Count(&count).Error
	return count > 0, err
}

// UpdateStatus updates the status of a paper type
func (r *PaperTypeRepo) UpdateStatus(ctx context.Context, id uint64, status model.PaperTypeStatus) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}

	return db.WithContext(ctx).
		Model(&model.PaperType{}).
		Where("id = ?", id).
		Update("status", status).Error
}

// FindByIDs finds paper types by a list of IDs
func (r *PaperTypeRepo) FindByIDs(ctx context.Context, ids []uint64) ([]model.PaperType, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	if len(ids) == 0 {
		return []model.PaperType{}, nil
	}

	var paperTypes []model.PaperType
	err := db.WithContext(ctx).
		Where("id IN ?", ids).
		Order("name ASC").
		Find(&paperTypes).Error
	return paperTypes, err
}

// FindByCategoryID finds all paper types belonging to a specific category
func (r *PaperTypeRepo) FindByCategoryID(ctx context.Context, categoryID uint64) ([]model.PaperType, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	var paperTypes []model.PaperType
	err := db.WithContext(ctx).
		Where("category_id = ?", categoryID).
		Order("name ASC").
		Find(&paperTypes).Error
	return paperTypes, err
}
