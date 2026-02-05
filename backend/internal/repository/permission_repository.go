package repository

import (
	"context"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// PermissionRepository handles permission data access
type PermissionRepository struct {
	db *gorm.DB
}

// NewPermissionRepository creates a new PermissionRepository
func NewPermissionRepository() *PermissionRepository {
	return &PermissionRepository{
		db: database.GetDB(),
	}
}

// getDB returns the database instance, refreshing if needed
func (r *PermissionRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// ListAll returns all permissions
func (r *PermissionRepository) ListAll(ctx context.Context) ([]model.Permission, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	var permissions []model.Permission
	if err := db.WithContext(ctx).Order("sort ASC, id ASC").Find(&permissions).Error; err != nil {
		return nil, err
	}
	return permissions, nil
}

// FindByID finds a permission by ID
func (r *PermissionRepository) FindByID(ctx context.Context, id uint64) (*model.Permission, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var permission model.Permission
	err := db.WithContext(ctx).First(&permission, id).Error
	if err != nil {
		return nil, err
	}
	return &permission, nil
}

// FindByIDs finds permissions by IDs
func (r *PermissionRepository) FindByIDs(ctx context.Context, ids []uint64) ([]model.Permission, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var permissions []model.Permission
	if err := db.WithContext(ctx).Where("id IN ?", ids).Order("sort ASC, id ASC").Find(&permissions).Error; err != nil {
		return nil, err
	}
	return permissions, nil
}

// GetRolePermissions returns all permission IDs for a role
func (r *PermissionRepository) GetRolePermissions(ctx context.Context, roleID uint64) ([]uint64, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	var rolePermissions []model.RolePermission
	if err := db.WithContext(ctx).Where("role_id = ?", roleID).Find(&rolePermissions).Error; err != nil {
		return nil, err
	}

	permissionIDs := make([]uint64, len(rolePermissions))
	for i, rp := range rolePermissions {
		permissionIDs[i] = rp.PermissionID
	}
	return permissionIDs, nil
}

// SetRolePermissions sets the permissions for a role (replaces existing)
func (r *PermissionRepository) SetRolePermissions(ctx context.Context, roleID uint64, permissionIDs []uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}

	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Delete existing role permissions
		if err := tx.Where("role_id = ?", roleID).Delete(&model.RolePermission{}).Error; err != nil {
			return err
		}

		// Insert new role permissions
		if len(permissionIDs) > 0 {
			rolePermissions := make([]model.RolePermission, len(permissionIDs))
			for i, permID := range permissionIDs {
				rolePermissions[i] = model.RolePermission{
					RoleID:       roleID,
					PermissionID: permID,
				}
			}
			if err := tx.Create(&rolePermissions).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// GetUserRoles returns all role IDs for a user
func (r *PermissionRepository) GetUserRoles(ctx context.Context, userID uint64) ([]uint64, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	var userRoles []model.UserRole
	if err := db.WithContext(ctx).Where("user_id = ?", userID).Find(&userRoles).Error; err != nil {
		return nil, err
	}

	roleIDs := make([]uint64, len(userRoles))
	for i, ur := range userRoles {
		roleIDs[i] = ur.RoleID
	}
	return roleIDs, nil
}

// SetUserRoles sets the roles for a user (replaces existing)
func (r *PermissionRepository) SetUserRoles(ctx context.Context, userID uint64, roleIDs []uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}

	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Delete existing user roles
		if err := tx.Where("user_id = ?", userID).Delete(&model.UserRole{}).Error; err != nil {
			return err
		}

		// Insert new user roles
		if len(roleIDs) > 0 {
			userRoles := make([]model.UserRole, len(roleIDs))
			for i, roleID := range roleIDs {
				userRoles[i] = model.UserRole{
					UserID: userID,
					RoleID: roleID,
				}
			}
			if err := tx.Create(&userRoles).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// GetUserPermissions returns all permissions for a user (through their roles)
func (r *PermissionRepository) GetUserPermissions(ctx context.Context, userID uint64) ([]model.Permission, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	var permissions []model.Permission
	err := db.WithContext(ctx).
		Distinct().
		Joins("JOIN role_permissions ON role_permissions.permission_id = permissions.id").
		Joins("JOIN user_roles ON user_roles.role_id = role_permissions.role_id").
		Where("user_roles.user_id = ?", userID).
		Order("permissions.sort ASC, permissions.id ASC").
		Find(&permissions).Error

	if err != nil {
		return nil, err
	}
	return permissions, nil
}
