package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"

	"wms/internal/pkg/jwt"
)

// Feature: warehouse-management-system, Property 10: 权限访问控制
// Validates: Requirements 14.4, 14.5
//
// Property: For any user request, if the user's role doesn't include the permission
// for that function, the system should reject access and return a 403 error.

func init() {
	gin.SetMode(gin.TestMode)
}

// MockPermissionChecker is a mock implementation of PermissionChecker for testing
type MockPermissionChecker struct {
	// userPermissions maps userID to a set of permission codes
	userPermissions map[uint64]map[string]bool
}

// NewMockPermissionChecker creates a new MockPermissionChecker
func NewMockPermissionChecker() *MockPermissionChecker {
	return &MockPermissionChecker{
		userPermissions: make(map[uint64]map[string]bool),
	}
}

// SetUserPermissions sets the permissions for a user
func (m *MockPermissionChecker) SetUserPermissions(userID uint64, permissions []string) {
	m.userPermissions[userID] = make(map[string]bool)
	for _, p := range permissions {
		m.userPermissions[userID][p] = true
	}
}

// HasPermission checks if a user has a specific permission
func (m *MockPermissionChecker) HasPermission(ctx context.Context, userID uint64, permissionCode string) (bool, error) {
	if perms, ok := m.userPermissions[userID]; ok {
		return perms[permissionCode], nil
	}
	return false, nil
}

// setupTestJWTConfig initializes JWT config for testing
func setupTestJWTConfig() {
	jwt.Init(&jwt.Config{
		Secret:     "test-secret-key-for-permission-testing",
		ExpireHour: 24,
	})
}

// TestProperty_10_PermissionAccessControl tests that users without permission get 403
func TestProperty_10_PermissionAccessControl(t *testing.T) {
	setupTestJWTConfig()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Users without the required permission should receive 403 Forbidden
	properties.Property("Users without permission receive 403", prop.ForAll(
		func(userID uint64, requiredPermission string, userPermissions []string) bool {
			// Skip if userID is 0 (invalid)
			if userID == 0 {
				return true
			}

			// Skip empty permission codes
			if requiredPermission == "" {
				return true
			}

			// Check if user has the required permission
			hasPermission := false
			for _, p := range userPermissions {
				if p == requiredPermission {
					hasPermission = true
					break
				}
			}

			// Setup mock permission checker
			mockChecker := NewMockPermissionChecker()
			mockChecker.SetUserPermissions(userID, userPermissions)
			SetPermissionChecker(mockChecker)

			// Generate a valid token for the user
			token, _, err := jwt.GenerateToken(userID, "testuser", "Test User")
			if err != nil {
				return false
			}

			// Create test router with permission middleware
			router := gin.New()
			router.Use(JWTAuth())
			router.Use(RequirePermission(requiredPermission))
			router.GET("/test", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "success"})
			})

			// Make request
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			// Verify: if user has permission, should get 200; otherwise 403
			if hasPermission {
				return w.Code == http.StatusOK
			}
			return w.Code == http.StatusForbidden
		},
		gen.UInt64Range(1, 1000000),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) <= 50 }),
		gen.SliceOf(gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) <= 50 })),
	))

	properties.TestingRun(t)
}

// TestProperty_10_NoTokenReturns401 tests that requests without token get 401
func TestProperty_10_NoTokenReturns401(t *testing.T) {
	setupTestJWTConfig()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Requests without authentication token should receive 401 Unauthorized
	properties.Property("Requests without token receive 401", prop.ForAll(
		func(requiredPermission string) bool {
			// Skip empty permission codes
			if requiredPermission == "" {
				return true
			}

			// Setup mock permission checker
			mockChecker := NewMockPermissionChecker()
			SetPermissionChecker(mockChecker)

			// Create test router with permission middleware
			router := gin.New()
			router.Use(JWTAuth())
			router.Use(RequirePermission(requiredPermission))
			router.GET("/test", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "success"})
			})

			// Make request without token
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			// Should get 401 Unauthorized
			return w.Code == http.StatusUnauthorized
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) <= 50 }),
	))

	properties.TestingRun(t)
}

// TestProperty_10_PermissionGrantsAccess tests that users with permission get 200
func TestProperty_10_PermissionGrantsAccess(t *testing.T) {
	setupTestJWTConfig()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Users with the required permission should receive 200 OK
	properties.Property("Users with permission receive 200", prop.ForAll(
		func(userID uint64, requiredPermission string) bool {
			// Skip if userID is 0 (invalid)
			if userID == 0 {
				return true
			}

			// Skip empty permission codes
			if requiredPermission == "" {
				return true
			}

			// Setup mock permission checker - user HAS the required permission
			mockChecker := NewMockPermissionChecker()
			mockChecker.SetUserPermissions(userID, []string{requiredPermission})
			SetPermissionChecker(mockChecker)

			// Generate a valid token for the user
			token, _, err := jwt.GenerateToken(userID, "testuser", "Test User")
			if err != nil {
				return false
			}

			// Create test router with permission middleware
			router := gin.New()
			router.Use(JWTAuth())
			router.Use(RequirePermission(requiredPermission))
			router.GET("/test", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "success"})
			})

			// Make request
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			// Should get 200 OK
			return w.Code == http.StatusOK
		},
		gen.UInt64Range(1, 1000000),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) <= 50 }),
	))

	properties.TestingRun(t)
}

// TestProperty_10_PermissionDeniesAccess tests that users without permission get 403
func TestProperty_10_PermissionDeniesAccess(t *testing.T) {
	setupTestJWTConfig()

	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Users without the required permission should receive 403 Forbidden
	properties.Property("Users without permission receive 403", prop.ForAll(
		func(userID uint64, requiredPermission string, otherPermissions []string) bool {
			// Skip if userID is 0 (invalid)
			if userID == 0 {
				return true
			}

			// Skip empty permission codes
			if requiredPermission == "" {
				return true
			}

			// Filter out the required permission from other permissions
			filteredPermissions := make([]string, 0)
			for _, p := range otherPermissions {
				if p != requiredPermission && p != "" {
					filteredPermissions = append(filteredPermissions, p)
				}
			}

			// Setup mock permission checker - user does NOT have the required permission
			mockChecker := NewMockPermissionChecker()
			mockChecker.SetUserPermissions(userID, filteredPermissions)
			SetPermissionChecker(mockChecker)

			// Generate a valid token for the user
			token, _, err := jwt.GenerateToken(userID, "testuser", "Test User")
			if err != nil {
				return false
			}

			// Create test router with permission middleware
			router := gin.New()
			router.Use(JWTAuth())
			router.Use(RequirePermission(requiredPermission))
			router.GET("/test", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"message": "success"})
			})

			// Make request
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			// Should get 403 Forbidden
			return w.Code == http.StatusForbidden
		},
		gen.UInt64Range(1, 1000000),
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) <= 50 }),
		gen.SliceOf(gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) <= 50 })),
	))

	properties.TestingRun(t)
}
