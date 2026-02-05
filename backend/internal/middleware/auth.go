package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"wms/internal/pkg/jwt"
	"wms/internal/pkg/response"
)

const (
	// AuthorizationHeader is the header key for JWT token
	AuthorizationHeader = "Authorization"
	// BearerPrefix is the prefix for Bearer token
	BearerPrefix = "Bearer "
)

// JWTAuth is the JWT authentication middleware
// It validates the token, handles token expiration, and injects user info into context
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get Authorization header
		authHeader := c.GetHeader(AuthorizationHeader)
		if authHeader == "" {
			response.Unauthorized(c, "未提供认证令牌")
			c.Abort()
			return
		}

		// Check Bearer prefix
		if !strings.HasPrefix(authHeader, BearerPrefix) {
			response.Unauthorized(c, "认证令牌格式错误")
			c.Abort()
			return
		}

		// Extract token string
		tokenString := strings.TrimPrefix(authHeader, BearerPrefix)
		if tokenString == "" {
			response.Unauthorized(c, "认证令牌为空")
			c.Abort()
			return
		}

		// Parse and validate token
		claims, err := jwt.ParseToken(tokenString)
		if err != nil {
			switch err {
			case jwt.ErrTokenExpired:
				response.Unauthorized(c, "认证令牌已过期，请重新登录")
			case jwt.ErrTokenMalformed:
				response.Unauthorized(c, "认证令牌格式错误")
			default:
				response.Unauthorized(c, "认证令牌无效")
			}
			c.Abort()
			return
		}

		// Inject user info into context using the helper function from audit.go
		SetUserContext(c, claims.UserID, claims.Username)

		// Also store the full name for display purposes
		c.Set("user_name", claims.Name)

		c.Next()
	}
}

// OptionalJWTAuth is an optional JWT authentication middleware
// It attempts to parse the token but doesn't block the request if no token is provided
// Useful for endpoints that have different behavior for authenticated vs anonymous users
func OptionalJWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get Authorization header
		authHeader := c.GetHeader(AuthorizationHeader)
		if authHeader == "" {
			c.Next()
			return
		}

		// Check Bearer prefix
		if !strings.HasPrefix(authHeader, BearerPrefix) {
			c.Next()
			return
		}

		// Extract token string
		tokenString := strings.TrimPrefix(authHeader, BearerPrefix)
		if tokenString == "" {
			c.Next()
			return
		}

		// Parse and validate token
		claims, err := jwt.ParseToken(tokenString)
		if err != nil {
			// Token is invalid but we don't block the request
			c.Next()
			return
		}

		// Inject user info into context
		SetUserContext(c, claims.UserID, claims.Username)
		c.Set("user_name", claims.Name)

		c.Next()
	}
}

// GetUserNameFromGin retrieves user's display name from Gin context
func GetUserNameFromGin(c *gin.Context) string {
	if name, exists := c.Get("user_name"); exists {
		if n, ok := name.(string); ok {
			return n
		}
	}
	return ""
}
