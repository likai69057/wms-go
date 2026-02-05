package middleware

import (
	"context"

	"github.com/gin-gonic/gin"

	"wms/internal/pkg/response"
	"wms/internal/repository"
)

// PermissionChecker defines the interface for checking user permissions
type PermissionChecker interface {
	HasPermission(ctx context.Context, userID uint64, permissionCode string) (bool, error)
}

// DefaultPermissionChecker implements PermissionChecker using the repository
type DefaultPermissionChecker struct {
	permissionRepo *repository.PermissionRepository
}

// NewDefaultPermissionChecker creates a new DefaultPermissionChecker
func NewDefaultPermissionChecker() *DefaultPermissionChecker {
	return &DefaultPermissionChecker{
		permissionRepo: repository.NewPermissionRepository(),
	}
}

// HasPermission checks if a user has a specific permission
func (c *DefaultPermissionChecker) HasPermission(ctx context.Context, userID uint64, permissionCode string) (bool, error) {
	permissions, err := c.permissionRepo.GetUserPermissions(ctx, userID)
	if err != nil {
		return false, err
	}

	for _, p := range permissions {
		if p.Code == permissionCode {
			return true, nil
		}
	}
	return false, nil
}

// permissionCheckerInstance is the global permission checker instance
var permissionCheckerInstance PermissionChecker

// SetPermissionChecker sets the global permission checker (useful for testing)
func SetPermissionChecker(checker PermissionChecker) {
	permissionCheckerInstance = checker
}

// GetPermissionChecker returns the global permission checker
func GetPermissionChecker() PermissionChecker {
	if permissionCheckerInstance == nil {
		permissionCheckerInstance = NewDefaultPermissionChecker()
	}
	return permissionCheckerInstance
}

// RequirePermission creates a middleware that checks if the user has the required permission
// If the user doesn't have the permission, it returns a 403 Forbidden response
func RequirePermission(permissionCode string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user ID from context (set by JWTAuth middleware)
		userID := GetUserIDFromGin(c)
		if userID == 0 {
			response.Unauthorized(c, "未登录或登录已过期")
			c.Abort()
			return
		}

		// Check permission
		checker := GetPermissionChecker()
		hasPermission, err := checker.HasPermission(c.Request.Context(), userID, permissionCode)
		if err != nil {
			response.InternalError(c, "权限检查失败")
			c.Abort()
			return
		}

		if !hasPermission {
			response.Forbidden(c, "无权限访问")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAnyPermission creates a middleware that checks if the user has any of the required permissions
func RequireAnyPermission(permissionCodes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user ID from context (set by JWTAuth middleware)
		userID := GetUserIDFromGin(c)
		if userID == 0 {
			response.Unauthorized(c, "未登录或登录已过期")
			c.Abort()
			return
		}

		// Check permissions
		checker := GetPermissionChecker()
		for _, code := range permissionCodes {
			hasPermission, err := checker.HasPermission(c.Request.Context(), userID, code)
			if err != nil {
				response.InternalError(c, "权限检查失败")
				c.Abort()
				return
			}
			if hasPermission {
				c.Next()
				return
			}
		}

		response.Forbidden(c, "无权限访问")
		c.Abort()
	}
}
