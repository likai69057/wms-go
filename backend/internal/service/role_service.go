package service

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/repository"
)

var (
	// ErrRoleNotFound is returned when role is not found
	ErrRoleNotFound = errors.New("角色不存在")
	// ErrRoleNameExists is returned when role name already exists
	ErrRoleNameExists = errors.New("角色名称已存在")
	// ErrRoleHasUsers is returned when trying to delete a role that has users
	ErrRoleHasUsers = errors.New("角色已分配给用户，无法删除")
)

// RoleService handles role business logic
type RoleService struct {
	roleRepo       *repository.RoleRepository
	permissionRepo *repository.PermissionRepository
}

// NewRoleService creates a new RoleService
func NewRoleService() *RoleService {
	return &RoleService{
		roleRepo:       repository.NewRoleRepository(),
		permissionRepo: repository.NewPermissionRepository(),
	}
}

// RoleListRequest represents the request for listing roles
type RoleListRequest struct {
	Name     string `form:"name"`
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"pageSize,default=10"`
}

// RoleListResponse represents a role in the list response
type RoleListResponse struct {
	ID          uint64 `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
}

// List returns a paginated list of roles
func (s *RoleService) List(ctx context.Context, req *RoleListRequest) ([]RoleListResponse, int64, error) {
	// Validate pagination
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}

	query := &repository.RoleListQuery{
		Name:     req.Name,
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	roles, total, err := s.roleRepo.List(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	// Convert to response
	result := make([]RoleListResponse, len(roles))
	for i, role := range roles {
		result[i] = RoleListResponse{
			ID:          role.ID,
			Name:        role.Name,
			Description: role.Description,
			CreatedAt:   role.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	return result, total, nil
}

// CreateRoleRequest represents the request for creating a role
type CreateRoleRequest struct {
	Name        string `json:"name" binding:"required,min=2,max=50"`
	Description string `json:"description" binding:"max=200"`
}

// Create creates a new role
func (s *RoleService) Create(ctx context.Context, req *CreateRoleRequest) (*model.Role, error) {
	// Check if role name exists
	exists, err := s.roleRepo.ExistsByName(ctx, req.Name, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrRoleNameExists
	}

	role := &model.Role{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := s.roleRepo.Create(ctx, role); err != nil {
		return nil, err
	}

	return role, nil
}

// RoleDetailResponse represents the detailed role response
type RoleDetailResponse struct {
	ID            uint64   `json:"id"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	PermissionIDs []uint64 `json:"permissionIds"`
	CreatedBy     uint64   `json:"createdBy"`
	CreatedAt     string   `json:"createdAt"`
	UpdatedBy     uint64   `json:"updatedBy"`
	UpdatedAt     string   `json:"updatedAt"`
}

// GetByID returns a role by ID with its permissions
func (s *RoleService) GetByID(ctx context.Context, id uint64) (*RoleDetailResponse, error) {
	role, err := s.roleRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrRoleNotFound
		}
		return nil, err
	}

	// Get role permissions
	permissionIDs, err := s.permissionRepo.GetRolePermissions(ctx, id)
	if err != nil {
		return nil, err
	}

	return &RoleDetailResponse{
		ID:            role.ID,
		Name:          role.Name,
		Description:   role.Description,
		PermissionIDs: permissionIDs,
		CreatedBy:     role.CreatedBy,
		CreatedAt:     role.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedBy:     role.UpdatedBy,
		UpdatedAt:     role.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// UpdateRoleRequest represents the request for updating a role
type UpdateRoleRequest struct {
	Name        string `json:"name" binding:"required,min=2,max=50"`
	Description string `json:"description" binding:"max=200"`
}

// Update updates a role
func (s *RoleService) Update(ctx context.Context, id uint64, req *UpdateRoleRequest) error {
	role, err := s.roleRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRoleNotFound
		}
		return err
	}

	// Check if new name conflicts with existing role
	if role.Name != req.Name {
		exists, err := s.roleRepo.ExistsByName(ctx, req.Name, id)
		if err != nil {
			return err
		}
		if exists {
			return ErrRoleNameExists
		}
	}

	role.Name = req.Name
	role.Description = req.Description

	return s.roleRepo.Update(ctx, role)
}

// Delete deletes a role
func (s *RoleService) Delete(ctx context.Context, id uint64) error {
	// Check if role exists
	_, err := s.roleRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRoleNotFound
		}
		return err
	}

	// Check if role has users
	hasUsers, err := s.roleRepo.HasUsers(ctx, id)
	if err != nil {
		return err
	}
	if hasUsers {
		return ErrRoleHasUsers
	}

	return s.roleRepo.Delete(ctx, id)
}

// AssignPermissionsRequest represents the request for assigning permissions to a role
type AssignPermissionsRequest struct {
	PermissionIDs []uint64 `json:"permissionIds" binding:"required"`
}

// AssignPermissions assigns permissions to a role
func (s *RoleService) AssignPermissions(ctx context.Context, roleID uint64, req *AssignPermissionsRequest) error {
	// Check if role exists
	_, err := s.roleRepo.FindByID(ctx, roleID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrRoleNotFound
		}
		return err
	}

	return s.permissionRepo.SetRolePermissions(ctx, roleID, req.PermissionIDs)
}

// PermissionTreeNode represents a permission node in the tree structure
type PermissionTreeNode struct {
	ID       uint64                `json:"id"`
	Code     string                `json:"code"`
	Name     string                `json:"name"`
	Type     string                `json:"type"`
	Path     string                `json:"path"`
	Icon     string                `json:"icon"`
	Sort     int                   `json:"sort"`
	Children []*PermissionTreeNode `json:"children,omitempty"`
}

// GetAllPermissions returns all permissions in a tree structure
func (s *RoleService) GetAllPermissions(ctx context.Context) ([]*PermissionTreeNode, error) {
	permissions, err := s.permissionRepo.ListAll(ctx)
	if err != nil {
		return nil, err
	}

	return buildPermissionTree(permissions), nil
}

// buildPermissionTree builds a tree structure from flat permission list
func buildPermissionTree(permissions []model.Permission) []*PermissionTreeNode {
	nodeMap := make(map[uint64]*PermissionTreeNode)
	var roots []*PermissionTreeNode

	// First pass: create all nodes
	for _, p := range permissions {
		nodeMap[p.ID] = &PermissionTreeNode{
			ID:       p.ID,
			Code:     p.Code,
			Name:     p.Name,
			Type:     p.Type,
			Path:     p.Path,
			Icon:     p.Icon,
			Sort:     p.Sort,
			Children: []*PermissionTreeNode{},
		}
	}

	// Second pass: build tree
	for _, p := range permissions {
		node := nodeMap[p.ID]
		if p.ParentID == nil || *p.ParentID == 0 {
			roots = append(roots, node)
		} else {
			if parent, ok := nodeMap[*p.ParentID]; ok {
				parent.Children = append(parent.Children, node)
			} else {
				// Parent not found, treat as root
				roots = append(roots, node)
			}
		}
	}

	return roots
}

// AssignUserRolesRequest represents the request for assigning roles to a user
type AssignUserRolesRequest struct {
	RoleIDs []uint64 `json:"roleIds" binding:"required"`
}

// AssignUserRoles assigns roles to a user
func (s *RoleService) AssignUserRoles(ctx context.Context, userID uint64, req *AssignUserRolesRequest) error {
	return s.permissionRepo.SetUserRoles(ctx, userID, req.RoleIDs)
}

// GetUserRoles returns all role IDs for a user
func (s *RoleService) GetUserRoles(ctx context.Context, userID uint64) ([]uint64, error) {
	return s.permissionRepo.GetUserRoles(ctx, userID)
}

// GetUserPermissions returns all permissions for a user
func (s *RoleService) GetUserPermissions(ctx context.Context, userID uint64) ([]*PermissionTreeNode, error) {
	permissions, err := s.permissionRepo.GetUserPermissions(ctx, userID)
	if err != nil {
		return nil, err
	}

	return buildPermissionTree(permissions), nil
}
