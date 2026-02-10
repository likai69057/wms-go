package repository

import (
	"context"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// MaterialCategoryRepository handles material category data access
type MaterialCategoryRepository struct {
	db *gorm.DB
}

// NewMaterialCategoryRepository creates a new MaterialCategoryRepository
func NewMaterialCategoryRepository() *MaterialCategoryRepository {
	return &MaterialCategoryRepository{
		db: database.GetDB(),
	}
}

func (r *MaterialCategoryRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// List returns all material categories
func (r *MaterialCategoryRepository) List(ctx context.Context) ([]model.MaterialCategory, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var categories []model.MaterialCategory
	err := db.WithContext(ctx).Order("sort_order ASC, id ASC").Find(&categories).Error
	return categories, err
}

// FindByID finds a category by ID
func (r *MaterialCategoryRepository) FindByID(ctx context.Context, id uint64) (*model.MaterialCategory, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var category model.MaterialCategory
	err := db.WithContext(ctx).First(&category, id).Error
	return &category, err
}

// Create creates a new category
func (r *MaterialCategoryRepository) Create(ctx context.Context, category *model.MaterialCategory) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(category).Error
}

// Update updates a category
func (r *MaterialCategoryRepository) Update(ctx context.Context, category *model.MaterialCategory) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(category).Error
}

// Delete deletes a category
func (r *MaterialCategoryRepository) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.MaterialCategory{}, id).Error
}

// ExistsByCode checks if a category code exists
func (r *MaterialCategoryRepository) ExistsByCode(ctx context.Context, code string, excludeID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	tx := db.WithContext(ctx).Model(&model.MaterialCategory{}).Where("code = ?", code)
	if excludeID > 0 {
		tx = tx.Where("id != ?", excludeID)
	}
	err := tx.Count(&count).Error
	return count > 0, err
}

// HasMaterials checks if a category has materials
func (r *MaterialCategoryRepository) HasMaterials(ctx context.Context, categoryID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	err := db.WithContext(ctx).Model(&model.Material{}).Where("category_id = ?", categoryID).Count(&count).Error
	return count > 0, err
}

// MaterialRepository handles material data access
type MaterialRepository struct {
	db *gorm.DB
}

// NewMaterialRepository creates a new MaterialRepository
func NewMaterialRepository() *MaterialRepository {
	return &MaterialRepository{
		db: database.GetDB(),
	}
}

func (r *MaterialRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// MaterialListQuery represents the query parameters for material list
type MaterialListQuery struct {
	Code         string
	Name         string
	CategoryID   uint64
	MaterialType string
	Page         int
	PageSize     int
}

// List returns a paginated list of materials
func (r *MaterialRepository) List(ctx context.Context, query *MaterialListQuery) ([]model.Material, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var materials []model.Material
	var total int64

	tx := db.WithContext(ctx).Model(&model.Material{})

	// Apply filters
	if query.Code != "" {
		tx = tx.Where("code LIKE ?", "%"+query.Code+"%")
	}
	if query.Name != "" {
		tx = tx.Where("name LIKE ?", "%"+query.Name+"%")
	}
	if query.CategoryID > 0 {
		tx = tx.Where("category_id = ?", query.CategoryID)
	}
	if query.MaterialType != "" {
		tx = tx.Where("material_type = ?", query.MaterialType)
	}

	// Count total
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination and preload relations
	offset := (query.Page - 1) * query.PageSize
	if err := tx.Preload("Category").Preload("Unit").Preload("Supplier").
		Offset(offset).Limit(query.PageSize).Order("id DESC").Find(&materials).Error; err != nil {
		return nil, 0, err
	}

	return materials, total, nil
}

// FindByID finds a material by ID
func (r *MaterialRepository) FindByID(ctx context.Context, id uint64) (*model.Material, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var material model.Material
	err := db.WithContext(ctx).Preload("Category").Preload("Unit").Preload("Supplier").First(&material, id).Error
	return &material, err
}

// FindByCode finds a material by code
func (r *MaterialRepository) FindByCode(ctx context.Context, code string) (*model.Material, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var material model.Material
	err := db.WithContext(ctx).Where("code = ?", code).First(&material).Error
	return &material, err
}

// Create creates a new material
func (r *MaterialRepository) Create(ctx context.Context, material *model.Material) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(material).Error
}

// Update updates a material
func (r *MaterialRepository) Update(ctx context.Context, material *model.Material) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(material).Error
}

// Delete soft deletes a material
func (r *MaterialRepository) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.Material{}, id).Error
}

// ExistsByCode checks if a material code exists
func (r *MaterialRepository) ExistsByCode(ctx context.Context, code string, excludeID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	tx := db.WithContext(ctx).Model(&model.Material{}).Where("code = ?", code)
	if excludeID > 0 {
		tx = tx.Where("id != ?", excludeID)
	}
	err := tx.Count(&count).Error
	return count > 0, err
}

// HasStock checks if a material has inventory stock
func (r *MaterialRepository) HasStock(ctx context.Context, materialID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	err := db.WithContext(ctx).Table("material_inventory").
		Where("material_id = ? AND quantity > 0", materialID).
		Count(&count).Error
	return count > 0, err
}

// HasUsage checks if a material has been used in BOM or other records
func (r *MaterialRepository) HasUsage(ctx context.Context, materialID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	// Check BOM items
	err := db.WithContext(ctx).Table("bom_items").
		Where("material_id = ?", materialID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	if count > 0 {
		return true, nil
	}
	// Check purchase order items
	err = db.WithContext(ctx).Table("purchase_order_items").
		Where("material_id = ?", materialID).
		Count(&count).Error
	return count > 0, err
}

// GetAll returns all materials for dropdown
func (r *MaterialRepository) GetAll(ctx context.Context, materialType string) ([]model.Material, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var materials []model.Material
	tx := db.WithContext(ctx).Select("id, code, name, spec, material_type, base_unit_id")
	if materialType != "" {
		tx = tx.Where("material_type = ?", materialType)
	}
	err := tx.Order("name ASC").Find(&materials).Error
	return materials, err
}
