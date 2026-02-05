package repository

import (
	"context"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// ProductRepository handles product data access
type ProductRepository struct {
	db *gorm.DB
}

// NewProductRepository creates a new ProductRepository
func NewProductRepository() *ProductRepository {
	return &ProductRepository{
		db: database.GetDB(),
	}
}

// getDB returns the database instance, refreshing if needed
func (r *ProductRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// ProductListQuery represents the query parameters for product list
type ProductListQuery struct {
	Code     string
	Name     string
	Status   *int8
	Page     int
	PageSize int
}

// List returns a paginated list of products
func (r *ProductRepository) List(ctx context.Context, query *ProductListQuery) ([]model.Product, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var products []model.Product
	var total int64

	tx := db.WithContext(ctx).Model(&model.Product{})

	// Apply filters - fuzzy search for code and name
	if query.Code != "" {
		tx = tx.Where("code LIKE ?", "%"+query.Code+"%")
	}
	if query.Name != "" {
		tx = tx.Where("name LIKE ?", "%"+query.Name+"%")
	}
	if query.Status != nil {
		tx = tx.Where("status = ?", *query.Status)
	}

	// Count total
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	offset := (query.Page - 1) * query.PageSize
	if err := tx.Offset(offset).Limit(query.PageSize).Order("id DESC").Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// FindByID finds a product by ID
func (r *ProductRepository) FindByID(ctx context.Context, id uint64) (*model.Product, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var product model.Product
	err := db.WithContext(ctx).First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// FindByCode finds a product by code
func (r *ProductRepository) FindByCode(ctx context.Context, code string) (*model.Product, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var product model.Product
	err := db.WithContext(ctx).Where("code = ?", code).First(&product).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// Create creates a new product
func (r *ProductRepository) Create(ctx context.Context, product *model.Product) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(product).Error
}

// Update updates a product
func (r *ProductRepository) Update(ctx context.Context, product *model.Product) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(product).Error
}

// Delete soft deletes a product
func (r *ProductRepository) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.Product{}, id).Error
}

// ExistsByCode checks if a product code already exists (excluding a specific product ID)
func (r *ProductRepository) ExistsByCode(ctx context.Context, code string, excludeID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	tx := db.WithContext(ctx).Model(&model.Product{}).Where("code = ?", code)
	if excludeID > 0 {
		tx = tx.Where("id != ?", excludeID)
	}
	if err := tx.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// HasStock checks if a product has any stock (box_codes with quantity > 0)
func (r *ProductRepository) HasStock(ctx context.Context, productID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	// Check if there are any box_codes for this product with status 'on_shelf' and quantity > 0
	err := db.WithContext(ctx).Table("box_codes").
		Where("product_id = ? AND status = 'on_shelf' AND quantity > 0", productID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// UpdateStatus updates a product's status
func (r *ProductRepository) UpdateStatus(ctx context.Context, id uint64, status int8) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Model(&model.Product{}).Where("id = ?", id).Update("status", status).Error
}

// GetByIDs returns products by IDs
func (r *ProductRepository) GetByIDs(ctx context.Context, ids []uint64) ([]model.Product, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var products []model.Product
	if err := db.WithContext(ctx).Where("id IN ?", ids).Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

// BatchCreate creates multiple products in a single transaction
func (r *ProductRepository) BatchCreate(ctx context.Context, products []*model.Product) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	// 使用批量插入，每批100条
	return db.WithContext(ctx).CreateInBatches(products, 100).Error
}

// GetAllCodes returns all existing product codes for quick lookup
func (r *ProductRepository) GetAllCodes(ctx context.Context) (map[string]bool, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var codes []string
	if err := db.WithContext(ctx).Model(&model.Product{}).Pluck("code", &codes).Error; err != nil {
		return nil, err
	}
	result := make(map[string]bool, len(codes))
	for _, code := range codes {
		result[code] = true
	}
	return result, nil
}

// GetAll returns all products without pagination (for export)
func (r *ProductRepository) GetAll(ctx context.Context) ([]model.Product, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var products []model.Product
	if err := db.WithContext(ctx).Order("id DESC").Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

// GetByCodes returns products by their codes
func (r *ProductRepository) GetByCodes(ctx context.Context, codes []string) ([]model.Product, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	if len(codes) == 0 {
		return []model.Product{}, nil
	}
	var products []model.Product
	if err := db.WithContext(ctx).Where("code IN ?", codes).Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

// GetAllByCodeMap returns all products as a map keyed by code
func (r *ProductRepository) GetAllByCodeMap(ctx context.Context) (map[string]*model.Product, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var products []model.Product
	// 只查询需要的字段，减少数据传输量
	if err := db.WithContext(ctx).Select("id", "code", "name", "spec", "unit", "barcode", "version", "description", "shelf_life_days", "warning_days", "min_stock", "max_stock").Find(&products).Error; err != nil {
		return nil, err
	}
	result := make(map[string]*model.Product, len(products))
	for i := range products {
		result[products[i].Code] = &products[i]
	}
	return result, nil
}

// BatchUpdate updates multiple products in a single transaction
func (r *ProductRepository) BatchUpdate(ctx context.Context, products []*model.Product) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}

	// 分批处理，每批100条
	batchSize := 100
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i := 0; i < len(products); i += batchSize {
			end := i + batchSize
			if end > len(products) {
				end = len(products)
			}
			batch := products[i:end]
			for _, product := range batch {
				// 只更新需要的字段，避免全字段更新
				if err := tx.Model(product).Updates(map[string]interface{}{
					"name":            product.Name,
					"spec":            product.Spec,
					"unit":            product.Unit,
					"barcode":         product.Barcode,
					"version":         product.Version,
					"description":     product.Description,
					"shelf_life_days": product.ShelfLifeDays,
					"warning_days":    product.WarningDays,
					"min_stock":       product.MinStock,
					"max_stock":       product.MaxStock,
				}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// SearchByCode searches products by code (fuzzy match)
func (r *ProductRepository) SearchByCode(ctx context.Context, code string) ([]model.Product, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	if code == "" {
		return []model.Product{}, nil
	}
	var products []model.Product
	if err := db.WithContext(ctx).Where("code LIKE ?", "%"+code+"%").Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}
