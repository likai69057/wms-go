package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"wms/internal/model"
	"wms/internal/repository"
)

// responseWriter wraps gin.ResponseWriter to capture response code and body
type responseWriter struct {
	gin.ResponseWriter
	statusCode int
	body       *bytes.Buffer
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	rw.body.Write(b)
	return rw.ResponseWriter.Write(b)
}

// OperationLogConfig holds configuration for operation log middleware
type OperationLogConfig struct {
	// SkipPaths are paths that should not be logged
	SkipPaths []string
	// SkipMethods are HTTP methods that should not be logged
	SkipMethods []string
}

// DefaultOperationLogConfig returns default configuration
func DefaultOperationLogConfig() *OperationLogConfig {
	return &OperationLogConfig{
		SkipPaths: []string{
			"/health",
			"/api/operation-logs",
		},
		SkipMethods: []string{
			"GET", // Skip GET requests to avoid logging query operations
		},
	}
}

// OperationLog middleware records user operations to the database
// Requirements: 15.1-15.4
func OperationLog(config *OperationLogConfig) gin.HandlerFunc {
	if config == nil {
		config = DefaultOperationLogConfig()
	}

	logRepo := repository.NewOperationLogRepository()

	return func(c *gin.Context) {
		// Check if path should be skipped
		path := c.Request.URL.Path
		for _, skipPath := range config.SkipPaths {
			if strings.HasPrefix(path, skipPath) {
				c.Next()
				return
			}
		}

		// Check if method should be skipped
		method := c.Request.Method
		for _, skipMethod := range config.SkipMethods {
			if method == skipMethod {
				c.Next()
				return
			}
		}

		// Record start time
		startTime := time.Now()

		// Read request body
		var requestParams string
		if c.Request.Body != nil && method != "GET" {
			bodyBytes, _ := io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

			// Mask sensitive fields
			requestParams = maskSensitiveData(string(bodyBytes))
		} else if method == "GET" {
			requestParams = c.Request.URL.RawQuery
		}

		// Wrap response writer to capture status code and body
		rw := &responseWriter{ResponseWriter: c.Writer, statusCode: 200, body: &bytes.Buffer{}}
		c.Writer = rw

		// Process request
		c.Next()

		// Calculate duration
		duration := int(time.Since(startTime).Milliseconds())

		// Get user info from context
		userID := GetUserIDFromGin(c)
		username := GetUsernameFromGin(c)

		// Special handling for login: extract user info from response
		if strings.Contains(path, "/auth/login") && rw.statusCode == 200 {
			loginUserID, loginUsername := extractLoginUserInfo(rw.body.Bytes())
			if loginUserID > 0 {
				userID = loginUserID
				username = loginUsername
			}
		}

		// Determine operation type based on method and path
		operationType := determineOperationType(method, path)

		// Generate operation content
		operationContent := generateOperationContent(method, path, c.Params)

		// Create operation log
		log := &model.OperationLog{
			UserID:           userID,
			Username:         username,
			OperationType:    operationType,
			OperationContent: operationContent,
			IPAddress:        c.ClientIP(),
			UserAgent:        c.Request.UserAgent(),
			RequestURL:       path,
			RequestMethod:    method,
			RequestParams:    requestParams,
			ResponseCode:     rw.statusCode,
			Duration:         duration,
		}

		// Save log asynchronously to avoid blocking the response
		go func(log *model.OperationLog) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = logRepo.Create(ctx, log)
		}(log)
	}
}

// determineOperationType determines the operation type based on HTTP method and path
func determineOperationType(method, path string) string {
	// Check for specific paths first
	if strings.Contains(path, "/auth/login") {
		return model.OperationTypeLogin
	}
	if strings.Contains(path, "/auth/logout") {
		return model.OperationTypeLogout
	}
	if strings.Contains(path, "/pda/putaway") {
		return model.OperationTypePutaway
	}
	if strings.Contains(path, "/pda/pick") {
		return model.OperationTypePick
	}
	if strings.Contains(path, "/pda/transfer") {
		return model.OperationTypeTransfer
	}
	if strings.Contains(path, "/pda/split") {
		return model.OperationTypeSplit
	}
	if strings.Contains(path, "/pda/inventory") {
		return model.OperationTypeInventory
	}
	if strings.Contains(path, "/inbound") {
		return model.OperationTypeInbound
	}
	if strings.Contains(path, "/outbound") {
		return model.OperationTypeOutbound
	}
	if strings.Contains(path, "/scrap") {
		return model.OperationTypeScrap
	}
	if strings.Contains(path, "/adjustment") {
		return model.OperationTypeAdjustment
	}
	if strings.Contains(path, "/freeze") {
		return model.OperationTypeFreeze
	}
	if strings.Contains(path, "/quality") {
		return model.OperationTypeQualityChange
	}

	// Default based on HTTP method
	switch method {
	case "POST":
		return model.OperationTypeCreate
	case "PUT", "PATCH":
		return model.OperationTypeUpdate
	case "DELETE":
		return model.OperationTypeDelete
	default:
		return method
	}
}

// generateOperationContent generates a human-readable operation description
func generateOperationContent(method, path string, params gin.Params) string {
	// Extract resource type from path
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 2 {
		return path
	}

	resource := getResourceName(parts[1])

	// Get ID if present
	var id string
	for _, p := range params {
		if p.Key == "id" || p.Key == "code" {
			id = p.Value
			break
		}
	}

	switch method {
	case "GET":
		if id != "" {
			return "查看" + resource + "详情: " + id
		}
		return "查询" + resource + "列表"
	case "POST":
		if strings.Contains(path, "/login") {
			return "用户登录"
		}
		if strings.Contains(path, "/logout") {
			return "用户登出"
		}
		return "创建" + resource
	case "PUT", "PATCH":
		if strings.Contains(path, "/status") {
			return "更新" + resource + "状态: " + id
		}
		if strings.Contains(path, "/password") {
			return "重置密码: " + id
		}
		return "更新" + resource + ": " + id
	case "DELETE":
		return "删除" + resource + ": " + id
	default:
		return method + " " + path
	}
}

// getResourceName returns Chinese name for resource
func getResourceName(resource string) string {
	resourceNames := map[string]string{
		"users":           "用户",
		"roles":           "角色",
		"permissions":     "权限",
		"products":        "成品",
		"warehouses":      "仓库",
		"locations":       "库位",
		"customers":       "客户",
		"sales-orders":    "销售订单",
		"inbound-orders":  "入库单",
		"outbound-orders": "出库单",
		"box-codes":       "箱码",
		"inventory":       "库存",
		"transfer":        "调拨",
		"scrap":           "报损",
		"auth":            "认证",
	}

	if name, ok := resourceNames[resource]; ok {
		return name
	}
	return resource
}

// maskSensitiveData masks sensitive fields in request body
func maskSensitiveData(body string) string {
	if body == "" {
		return body
	}

	// Try to parse as JSON
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(body), &data); err != nil {
		return body
	}

	// Mask sensitive fields
	sensitiveFields := []string{"password", "newPassword", "oldPassword", "token"}
	for _, field := range sensitiveFields {
		if _, ok := data[field]; ok {
			data[field] = "******"
		}
	}

	// Convert back to JSON
	masked, err := json.Marshal(data)
	if err != nil {
		return body
	}

	return string(masked)
}

// extractLoginUserInfo extracts user ID and username from login response
func extractLoginUserInfo(responseBody []byte) (uint64, string) {
	if len(responseBody) == 0 {
		return 0, ""
	}

	// Parse the response JSON
	// Expected format: {"code":200,"message":"success","data":{"token":"...","user":{"id":1,"username":"admin",...}}}
	var response struct {
		Code int `json:"code"`
		Data struct {
			User struct {
				ID       uint64 `json:"id"`
				Username string `json:"username"`
			} `json:"user"`
		} `json:"data"`
	}

	if err := json.Unmarshal(responseBody, &response); err != nil {
		return 0, ""
	}

	if response.Code != 200 {
		return 0, ""
	}

	return response.Data.User.ID, response.Data.User.Username
}
