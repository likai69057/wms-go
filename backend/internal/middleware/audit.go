package middleware

import (
	"github.com/gin-gonic/gin"

	ctxpkg "wms/internal/pkg/context"
)

const (
	// GinUserIDKey is the key used to store user ID in Gin context
	GinUserIDKey = "user_id"
	// GinUsernameKey is the key used to store username in Gin context
	GinUsernameKey = "username"
)

// AuditContext middleware extracts user information from JWT claims
// and stores it in the Gin context for use by GORM hooks
// This middleware should be applied after JWT authentication middleware
func AuditContext() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user ID from Gin context (set by JWT middleware)
		if userID, exists := c.Get(GinUserIDKey); exists {
			if uid, ok := userID.(uint64); ok {
				// Add user ID to request context for GORM hooks
				ctx := ctxpkg.WithUserID(c.Request.Context(), uid)
				c.Request = c.Request.WithContext(ctx)
			}
		}

		// Get username from Gin context (set by JWT middleware)
		if username, exists := c.Get(GinUsernameKey); exists {
			if uname, ok := username.(string); ok {
				ctx := ctxpkg.WithUsername(c.Request.Context(), uname)
				c.Request = c.Request.WithContext(ctx)
			}
		}

		c.Next()
	}
}

// SetUserContext is a helper function to set user info in Gin context
// This is typically called by the JWT authentication middleware after validating the token
func SetUserContext(c *gin.Context, userID uint64, username string) {
	c.Set(GinUserIDKey, userID)
	c.Set(GinUsernameKey, username)

	// Also set in request context for GORM hooks
	ctx := ctxpkg.WithUserID(c.Request.Context(), userID)
	ctx = ctxpkg.WithUsername(ctx, username)
	c.Request = c.Request.WithContext(ctx)
}

// GetUserIDFromGin retrieves user ID from Gin context
func GetUserIDFromGin(c *gin.Context) uint64 {
	if userID, exists := c.Get(GinUserIDKey); exists {
		if uid, ok := userID.(uint64); ok {
			return uid
		}
	}
	return 0
}

// GetUsernameFromGin retrieves username from Gin context
func GetUsernameFromGin(c *gin.Context) string {
	if username, exists := c.Get(GinUsernameKey); exists {
		if uname, ok := username.(string); ok {
			return uname
		}
	}
	return ""
}
