package service

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/repository"
)

var (
	// ErrUsernameExists is returned when username already exists
	ErrUsernameExists = errors.New("用户名已存在")
	// ErrCannotDeleteSelf is returned when user tries to delete themselves
	ErrCannotDeleteSelf = errors.New("不能删除自己的账号")
	// ErrCannotDisableSelf is returned when user tries to disable themselves
	ErrCannotDisableSelf = errors.New("不能禁用自己的账号")
)

// UserService handles user business logic
type UserService struct {
	userRepo *repository.UserRepository
}

// NewUserService creates a new UserService
func NewUserService() *UserService {
	return &UserService{
		userRepo: repository.NewUserRepository(),
	}
}

// UserListRequest represents the request for listing users
type UserListRequest struct {
	Username string `form:"username"`
	Name     string `form:"name"`
	Status   *int8  `form:"status"`
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"pageSize,default=10"`
}

// UserListResponse represents a user in the list response
type UserListResponse struct {
	ID        uint64 `json:"id"`
	Username  string `json:"username"`
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	Status    int8   `json:"status"`
	CreatedAt string `json:"createdAt"`
}

// List returns a paginated list of users
func (s *UserService) List(ctx context.Context, req *UserListRequest) ([]UserListResponse, int64, error) {
	// Validate pagination
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}

	query := &repository.UserListQuery{
		Username: req.Username,
		Name:     req.Name,
		Status:   req.Status,
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	users, total, err := s.userRepo.List(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	// Convert to response
	result := make([]UserListResponse, len(users))
	for i, user := range users {
		result[i] = UserListResponse{
			ID:        user.ID,
			Username:  user.Username,
			Name:      user.Name,
			Phone:     user.Phone,
			Status:    user.Status,
			CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	return result, total, nil
}

// CreateUserRequest represents the request for creating a user
type CreateUserRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=6"`
	Name     string `json:"name" binding:"required,max=50"`
	Phone    string `json:"phone" binding:"max=20"`
}

// Create creates a new user
func (s *UserService) Create(ctx context.Context, req *CreateUserRequest) (*model.User, error) {
	// Check if username exists
	exists, err := s.userRepo.ExistsByUsername(ctx, req.Username, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrUsernameExists
	}

	// Hash password
	hashedPassword, err := HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username: req.Username,
		Password: hashedPassword,
		Name:     req.Name,
		Phone:    req.Phone,
		Status:   model.UserStatusEnabled,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// UserDetailResponse represents the detailed user response
type UserDetailResponse struct {
	ID        uint64 `json:"id"`
	Username  string `json:"username"`
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	Status    int8   `json:"status"`
	CreatedBy uint64 `json:"createdBy"`
	CreatedAt string `json:"createdAt"`
	UpdatedBy uint64 `json:"updatedBy"`
	UpdatedAt string `json:"updatedAt"`
}

// GetByID returns a user by ID
func (s *UserService) GetByID(ctx context.Context, id uint64) (*UserDetailResponse, error) {
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &UserDetailResponse{
		ID:        user.ID,
		Username:  user.Username,
		Name:      user.Name,
		Phone:     user.Phone,
		Status:    user.Status,
		CreatedBy: user.CreatedBy,
		CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedBy: user.UpdatedBy,
		UpdatedAt: user.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// UpdateUserRequest represents the request for updating a user
type UpdateUserRequest struct {
	Name  string `json:"name" binding:"required,max=50"`
	Phone string `json:"phone" binding:"max=20"`
}

// Update updates a user
func (s *UserService) Update(ctx context.Context, id uint64, req *UpdateUserRequest) error {
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserNotFound
		}
		return err
	}

	user.Name = req.Name
	user.Phone = req.Phone

	return s.userRepo.Update(ctx, user)
}

// Delete deletes a user
func (s *UserService) Delete(ctx context.Context, id uint64, currentUserID uint64) error {
	// Check if trying to delete self
	if id == currentUserID {
		return ErrCannotDeleteSelf
	}

	// Check if user exists
	_, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserNotFound
		}
		return err
	}

	return s.userRepo.Delete(ctx, id)
}

// UpdateStatusRequest represents the request for updating user status
type UpdateStatusRequest struct {
	Status int8 `json:"status" binding:"oneof=0 1"`
}

// UpdateStatus updates a user's status (enable/disable)
func (s *UserService) UpdateStatus(ctx context.Context, id uint64, status int8, currentUserID uint64) error {
	// Check if trying to disable self
	if id == currentUserID && status == model.UserStatusDisabled {
		return ErrCannotDisableSelf
	}

	// Check if user exists
	_, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserNotFound
		}
		return err
	}

	return s.userRepo.UpdateStatus(ctx, id, status)
}

// ResetPasswordRequest represents the request for resetting password
type ResetPasswordRequest struct {
	NewPassword string `json:"newPassword" binding:"required,min=6"`
}

// ResetPassword resets a user's password (admin operation)
func (s *UserService) ResetPassword(ctx context.Context, id uint64, newPassword string) error {
	// Check if user exists
	_, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserNotFound
		}
		return err
	}

	// Hash new password
	hashedPassword, err := HashPassword(newPassword)
	if err != nil {
		return err
	}

	return s.userRepo.UpdatePassword(ctx, id, hashedPassword)
}
