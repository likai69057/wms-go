package repository

import (
	"context"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// CustomerRepository handles customer data access
type CustomerRepository struct {
	db *gorm.DB
}

// NewCustomerRepository creates a new CustomerRepository
func NewCustomerRepository() *CustomerRepository {
	return &CustomerRepository{
		db: database.GetDB(),
	}
}

// getDB returns the database instance, refreshing if needed
func (r *CustomerRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// CustomerListQuery represents the query parameters for customer list
type CustomerListQuery struct {
	Code     string
	Name     string
	Page     int
	PageSize int
}

// List returns a paginated list of customers
func (r *CustomerRepository) List(ctx context.Context, query *CustomerListQuery) ([]model.Customer, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var customers []model.Customer
	var total int64

	tx := db.WithContext(ctx).Model(&model.Customer{})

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
	if err := tx.Offset(offset).Limit(query.PageSize).Order("id DESC").Find(&customers).Error; err != nil {
		return nil, 0, err
	}

	return customers, total, nil
}

// FindByID finds a customer by ID
func (r *CustomerRepository) FindByID(ctx context.Context, id uint64) (*model.Customer, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var customer model.Customer
	err := db.WithContext(ctx).First(&customer, id).Error
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

// FindByCode finds a customer by code
func (r *CustomerRepository) FindByCode(ctx context.Context, code string) (*model.Customer, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var customer model.Customer
	err := db.WithContext(ctx).Where("code = ?", code).First(&customer).Error
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

// Create creates a new customer
func (r *CustomerRepository) Create(ctx context.Context, customer *model.Customer) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(customer).Error
}

// Update updates a customer
func (r *CustomerRepository) Update(ctx context.Context, customer *model.Customer) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(customer).Error
}

// Delete soft deletes a customer
func (r *CustomerRepository) Delete(ctx context.Context, id uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Delete(&model.Customer{}, id).Error
}

// ExistsByCode checks if a customer code already exists (excluding a specific customer ID)
func (r *CustomerRepository) ExistsByCode(ctx context.Context, code string, excludeID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	tx := db.WithContext(ctx).Model(&model.Customer{}).Where("code = ?", code)
	if excludeID > 0 {
		tx = tx.Where("id != ?", excludeID)
	}
	if err := tx.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// HasSalesOrders checks if a customer has any sales orders
func (r *CustomerRepository) HasSalesOrders(ctx context.Context, customerID uint64) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	err := db.WithContext(ctx).Table("sales_orders").
		Where("customer_id = ?", customerID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
