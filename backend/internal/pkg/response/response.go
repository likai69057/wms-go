package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response represents the unified API response format
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// Success sends a successful response
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "success",
		Data:    data,
	})
}

// SuccessWithMessage sends a successful response with custom message
func SuccessWithMessage(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: message,
		Data:    data,
	})
}

// Error sends an error response
func Error(c *gin.Context, httpCode int, bizCode int, message string) {
	c.JSON(httpCode, Response{
		Code:    bizCode,
		Message: message,
		Data:    nil,
	})
}

// BadRequest sends a 400 error response
func BadRequest(c *gin.Context, bizCode int, message string) {
	Error(c, http.StatusBadRequest, bizCode, message)
}

// Unauthorized sends a 401 error response
func Unauthorized(c *gin.Context, message string) {
	Error(c, http.StatusUnauthorized, 401, message)
}

// Forbidden sends a 403 error response
func Forbidden(c *gin.Context, message string) {
	Error(c, http.StatusForbidden, 403, message)
}

// NotFound sends a 404 error response
func NotFound(c *gin.Context, message string) {
	Error(c, http.StatusNotFound, 404, message)
}

// Conflict sends a 409 error response
func Conflict(c *gin.Context, bizCode int, message string) {
	Error(c, http.StatusConflict, bizCode, message)
}

// InternalError sends a 500 error response
func InternalError(c *gin.Context, message string) {
	Error(c, http.StatusInternalServerError, 500, message)
}

// PageData represents paginated data
type PageData struct {
	List     interface{} `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"pageSize"`
}

// SuccessWithPage sends a successful response with pagination
func SuccessWithPage(c *gin.Context, list interface{}, total int64, page, pageSize int) {
	Success(c, PageData{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

// ListData represents list data with total count
type ListData struct {
	List  interface{} `json:"list"`
	Total int64       `json:"total"`
}

// SuccessWithTotal sends a successful response with total count
func SuccessWithTotal(c *gin.Context, list interface{}, total int64) {
	Success(c, ListData{
		List:  list,
		Total: total,
	})
}
