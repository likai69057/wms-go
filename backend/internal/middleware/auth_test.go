package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"wms/internal/pkg/jwt"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func setupJWTConfig() {
	jwt.Init(&jwt.Config{
		Secret:     "test-secret-key-for-testing",
		ExpireHour: 24,
	})
}

func TestJWTAuth_NoToken(t *testing.T) {
	setupJWTConfig()

	router := gin.New()
	router.Use(JWTAuth())
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "未提供认证令牌")
}

func TestJWTAuth_InvalidFormat(t *testing.T) {
	setupJWTConfig()

	router := gin.New()
	router.Use(JWTAuth())
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "InvalidToken")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "认证令牌格式错误")
}

func TestJWTAuth_EmptyBearerToken(t *testing.T) {
	setupJWTConfig()

	router := gin.New()
	router.Use(JWTAuth())
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer ")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "认证令牌为空")
}

func TestJWTAuth_InvalidToken(t *testing.T) {
	setupJWTConfig()

	router := gin.New()
	router.Use(JWTAuth())
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer invalid.token.here")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestJWTAuth_ValidToken(t *testing.T) {
	setupJWTConfig()

	// Generate a valid token
	token, _, err := jwt.GenerateToken(1, "testuser", "Test User")
	assert.NoError(t, err)

	var capturedUserID uint64
	var capturedUsername string
	var capturedName string

	router := gin.New()
	router.Use(JWTAuth())
	router.GET("/test", func(c *gin.Context) {
		capturedUserID = GetUserIDFromGin(c)
		capturedUsername = GetUsernameFromGin(c)
		capturedName = GetUserNameFromGin(c)
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, uint64(1), capturedUserID)
	assert.Equal(t, "testuser", capturedUsername)
	assert.Equal(t, "Test User", capturedName)
}

func TestOptionalJWTAuth_NoToken(t *testing.T) {
	setupJWTConfig()

	router := gin.New()
	router.Use(OptionalJWTAuth())
	router.GET("/test", func(c *gin.Context) {
		userID := GetUserIDFromGin(c)
		c.JSON(http.StatusOK, gin.H{"userId": userID})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"userId":0`)
}

func TestOptionalJWTAuth_ValidToken(t *testing.T) {
	setupJWTConfig()

	// Generate a valid token
	token, _, err := jwt.GenerateToken(42, "optuser", "Optional User")
	assert.NoError(t, err)

	var capturedUserID uint64

	router := gin.New()
	router.Use(OptionalJWTAuth())
	router.GET("/test", func(c *gin.Context) {
		capturedUserID = GetUserIDFromGin(c)
		c.JSON(http.StatusOK, gin.H{"userId": capturedUserID})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, uint64(42), capturedUserID)
}

func TestOptionalJWTAuth_InvalidToken(t *testing.T) {
	setupJWTConfig()

	router := gin.New()
	router.Use(OptionalJWTAuth())
	router.GET("/test", func(c *gin.Context) {
		userID := GetUserIDFromGin(c)
		c.JSON(http.StatusOK, gin.H{"userId": userID})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer invalid.token")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	// Should still succeed but with no user info
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"userId":0`)
}
