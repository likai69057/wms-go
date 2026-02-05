package repository

import (
	"context"

	"wms/internal/model"
	"wms/internal/pkg/database"

	"gorm.io/gorm"
)

// ProductCategoryRepository handles product category database operations
type ProductCategoryRepository struct {
	db *gorm.DB
}

// NewProductCategoryRepository creates a new ProductCategoryRepository
func NewProductCategoryRepository() *ProductCategoryRepository {
	return &ProductCategoryRepository{
		db: database.GetDB(),
	}
}

// List returns all product categories ordered by sort
func (r *ProductCategoryRepository) List(ctx context.Context) ([]model.ProductCategory, error) {
	var categories []model.ProductCategory
	err := r.db.WithContext(ctx).Order("sort ASC, id ASC").Find(&categories).Error
	return categories, err
}

// FindByID finds a product category by ID
func (r *ProductCategoryRepository) FindByID(ctx context.Context, id uint64) (*model.ProductCategory, error) {
	var category model.ProductCategory
	err := r.db.WithContext(ctx).First(&category, id).Error
	return &category, err
}

// ExistsByName checks if a category with the given name exists
func (r *ProductCategoryRepository) ExistsByName(ctx context.Context, name string, excludeID uint64) (bool, error) {
	var count int64
	query := r.db.WithContext(ctx).Model(&model.ProductCategory{}).Where("name = ?", name)
	if excludeID > 0 {
		query = query.Where("id != ?", excludeID)
	}
	err := query.Count(&count).Error
	return count > 0, err
}

// Create creates a new product category
func (r *ProductCategoryRepository) Create(ctx context.Context, category *model.ProductCategory) error {
	return r.db.WithContext(ctx).Create(category).Error
}

// Update updates a product category
func (r *ProductCategoryRepository) Update(ctx context.Context, category *model.ProductCategory) error {
	return r.db.WithContext(ctx).Save(category).Error
}

// Delete soft deletes a product category
func (r *ProductCategoryRepository) Delete(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Delete(&model.ProductCategory{}, id).Error
}

// HasProducts checks if a category has associated products
func (r *ProductCategoryRepository) HasProducts(ctx context.Context, categoryID uint64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Product{}).Where("category_id = ?", categoryID).Count(&count).Error
	return count > 0, err
}

// FindByIDs finds product categories by IDs
func (r *ProductCategoryRepository) FindByIDs(ctx context.Context, ids []uint64) ([]model.ProductCategory, error) {
	var categories []model.ProductCategory
	err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&categories).Error
	return categories, err
}
