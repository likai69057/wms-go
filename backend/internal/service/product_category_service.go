package service

import (
	"context"
	"errors"

	"wms/internal/model"
	"wms/internal/repository"

	"gorm.io/gorm"
)

var (
	// ErrCategoryNotFound is returned when category is not found
	ErrCategoryNotFound = errors.New("类别不存在")
	// ErrCategoryNameExists is returned when category name already exists
	ErrCategoryNameExists = errors.New("类别名称已存在")
	// ErrCategoryHasProducts is returned when trying to delete a category with products
	ErrCategoryHasProducts = errors.New("该类别下存在成品，无法删除")
)

// ProductCategoryService handles product category business logic
type ProductCategoryService struct {
	categoryRepo *repository.ProductCategoryRepository
}

// NewProductCategoryService creates a new ProductCategoryService
func NewProductCategoryService() *ProductCategoryService {
	return &ProductCategoryService{
		categoryRepo: repository.NewProductCategoryRepository(),
	}
}

// CategoryListResponse represents a category in the list response
type CategoryListResponse struct {
	ID        uint64 `json:"id"`
	Name      string `json:"name"`
	Sort      int    `json:"sort"`
	CreatedAt string `json:"createdAt"`
}

// List returns all product categories
func (s *ProductCategoryService) List(ctx context.Context) ([]CategoryListResponse, error) {
	categories, err := s.categoryRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]CategoryListResponse, len(categories))
	for i, cat := range categories {
		result[i] = CategoryListResponse{
			ID:        cat.ID,
			Name:      cat.Name,
			Sort:      cat.Sort,
			CreatedAt: cat.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	return result, nil
}

// CreateCategoryRequest represents the request for creating a category
type CreateCategoryRequest struct {
	Name string `json:"name" binding:"required,min=1,max=50"`
	Sort int    `json:"sort"`
}

// Create creates a new product category
func (s *ProductCategoryService) Create(ctx context.Context, req *CreateCategoryRequest) (*model.ProductCategory, error) {
	// Check if name exists
	exists, err := s.categoryRepo.ExistsByName(ctx, req.Name, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrCategoryNameExists
	}

	category := &model.ProductCategory{
		Name: req.Name,
		Sort: req.Sort,
	}

	if err := s.categoryRepo.Create(ctx, category); err != nil {
		return nil, err
	}

	return category, nil
}

// UpdateCategoryRequest represents the request for updating a category
type UpdateCategoryRequest struct {
	Name string `json:"name" binding:"required,min=1,max=50"`
	Sort int    `json:"sort"`
}

// Update updates a product category
func (s *ProductCategoryService) Update(ctx context.Context, id uint64, req *UpdateCategoryRequest) error {
	category, err := s.categoryRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrCategoryNotFound
		}
		return err
	}

	// Check if name exists (excluding current category)
	if req.Name != category.Name {
		exists, err := s.categoryRepo.ExistsByName(ctx, req.Name, id)
		if err != nil {
			return err
		}
		if exists {
			return ErrCategoryNameExists
		}
	}

	category.Name = req.Name
	category.Sort = req.Sort

	return s.categoryRepo.Update(ctx, category)
}

// Delete deletes a product category
func (s *ProductCategoryService) Delete(ctx context.Context, id uint64) error {
	// Check if category exists
	_, err := s.categoryRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrCategoryNotFound
		}
		return err
	}

	// Check if category has products
	hasProducts, err := s.categoryRepo.HasProducts(ctx, id)
	if err != nil {
		return err
	}
	if hasProducts {
		return ErrCategoryHasProducts
	}

	return s.categoryRepo.Delete(ctx, id)
}
