package service

import (
	"context"
	"errors"

	"wms/internal/model"
	"wms/internal/repository"

	"gorm.io/gorm"
)

var (
	// ErrCustomerNotFound is returned when customer is not found
	ErrCustomerNotFound = errors.New("客户不存在")
	// ErrCustomerCodeExists is returned when customer code already exists
	ErrCustomerCodeExists = errors.New("客户编码已存在")
	// ErrCustomerHasOrders is returned when trying to delete a customer with orders
	ErrCustomerHasOrders = errors.New("客户已关联销售订单，无法删除")
)

// CustomerService handles customer business logic
type CustomerService struct {
	customerRepo *repository.CustomerRepository
	userRepo     *repository.UserRepository
}

// NewCustomerService creates a new CustomerService
func NewCustomerService() *CustomerService {
	return &CustomerService{
		customerRepo: repository.NewCustomerRepository(),
		userRepo:     repository.NewUserRepository(),
	}
}

// CustomerListRequest represents the request for listing customers
type CustomerListRequest struct {
	Code     string `form:"code"`
	Name     string `form:"name"`
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"pageSize,default=10"`
}

// CustomerListResponse represents a customer in the list response
type CustomerListResponse struct {
	ID        uint64 `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Contact   string `json:"contact"`
	Phone     string `json:"phone"`
	Address   string `json:"address"`
	CreatedBy string `json:"createdBy"`
	CreatedAt string `json:"createdAt"`
	UpdatedBy string `json:"updatedBy"`
	UpdatedAt string `json:"updatedAt"`
}

// List returns a paginated list of customers
func (s *CustomerService) List(ctx context.Context, req *CustomerListRequest) ([]CustomerListResponse, int64, error) {
	// Validate pagination
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}

	query := &repository.CustomerListQuery{
		Code:     req.Code,
		Name:     req.Name,
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	customers, total, err := s.customerRepo.List(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	// Convert to response
	result := make([]CustomerListResponse, len(customers))
	for i, customer := range customers {
		createdByName := ""
		if user, err := s.userRepo.FindByID(ctx, customer.CreatedBy); err == nil {
			createdByName = user.Name
		}
		updatedByName := ""
		if user, err := s.userRepo.FindByID(ctx, customer.UpdatedBy); err == nil {
			updatedByName = user.Name
		}
		result[i] = CustomerListResponse{
			ID:        customer.ID,
			Code:      customer.Code,
			Name:      customer.Name,
			Contact:   customer.Contact,
			Phone:     customer.Phone,
			Address:   customer.Address,
			CreatedBy: createdByName,
			CreatedAt: customer.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedBy: updatedByName,
			UpdatedAt: customer.UpdatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	return result, total, nil
}

// CreateCustomerRequest represents the request for creating a customer
type CreateCustomerRequest struct {
	Code    string `json:"code" binding:"required,min=1,max=50"`
	Name    string `json:"name" binding:"required,min=1,max=100"`
	Contact string `json:"contact" binding:"max=50"`
	Phone   string `json:"phone" binding:"max=20"`
	Address string `json:"address" binding:"max=200"`
}

// Create creates a new customer
func (s *CustomerService) Create(ctx context.Context, req *CreateCustomerRequest) (*model.Customer, error) {
	// Check if code exists
	exists, err := s.customerRepo.ExistsByCode(ctx, req.Code, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrCustomerCodeExists
	}

	customer := &model.Customer{
		Code:    req.Code,
		Name:    req.Name,
		Contact: req.Contact,
		Phone:   req.Phone,
		Address: req.Address,
	}

	if err := s.customerRepo.Create(ctx, customer); err != nil {
		return nil, err
	}

	return customer, nil
}

// CustomerDetailResponse represents the detailed customer response
type CustomerDetailResponse struct {
	ID        uint64 `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Contact   string `json:"contact"`
	Phone     string `json:"phone"`
	Address   string `json:"address"`
	CreatedBy string `json:"createdBy"`
	CreatedAt string `json:"createdAt"`
	UpdatedBy string `json:"updatedBy"`
	UpdatedAt string `json:"updatedAt"`
}

// GetByID returns a customer by ID
func (s *CustomerService) GetByID(ctx context.Context, id uint64) (*CustomerDetailResponse, error) {
	customer, err := s.customerRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCustomerNotFound
		}
		return nil, err
	}

	createdByName := ""
	if user, err := s.userRepo.FindByID(ctx, customer.CreatedBy); err == nil {
		createdByName = user.Name
	}
	updatedByName := ""
	if user, err := s.userRepo.FindByID(ctx, customer.UpdatedBy); err == nil {
		updatedByName = user.Name
	}

	return &CustomerDetailResponse{
		ID:        customer.ID,
		Code:      customer.Code,
		Name:      customer.Name,
		Contact:   customer.Contact,
		Phone:     customer.Phone,
		Address:   customer.Address,
		CreatedBy: createdByName,
		CreatedAt: customer.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedBy: updatedByName,
		UpdatedAt: customer.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// UpdateCustomerRequest represents the request for updating a customer
type UpdateCustomerRequest struct {
	Code    string `json:"code" binding:"required,min=1,max=50"`
	Name    string `json:"name" binding:"required,min=1,max=100"`
	Contact string `json:"contact" binding:"max=50"`
	Phone   string `json:"phone" binding:"max=20"`
	Address string `json:"address" binding:"max=200"`
}

// Update updates a customer
func (s *CustomerService) Update(ctx context.Context, id uint64, req *UpdateCustomerRequest) error {
	customer, err := s.customerRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrCustomerNotFound
		}
		return err
	}

	// Check if code exists (excluding current customer)
	if req.Code != customer.Code {
		exists, err := s.customerRepo.ExistsByCode(ctx, req.Code, id)
		if err != nil {
			return err
		}
		if exists {
			return ErrCustomerCodeExists
		}
	}

	customer.Code = req.Code
	customer.Name = req.Name
	customer.Contact = req.Contact
	customer.Phone = req.Phone
	customer.Address = req.Address

	return s.customerRepo.Update(ctx, customer)
}

// Delete deletes a customer
func (s *CustomerService) Delete(ctx context.Context, id uint64) error {
	// Check if customer exists
	_, err := s.customerRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrCustomerNotFound
		}
		return err
	}

	// Check if customer has sales orders
	hasOrders, err := s.customerRepo.HasSalesOrders(ctx, id)
	if err != nil {
		return err
	}
	if hasOrders {
		return ErrCustomerHasOrders
	}

	return s.customerRepo.Delete(ctx, id)
}
