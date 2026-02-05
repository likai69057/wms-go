package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	"wms/internal/pkg/response"
	"wms/internal/service"
)

// OperationLogHandler handles operation log requests
type OperationLogHandler struct {
	logService *service.OperationLogService
}

// NewOperationLogHandler creates a new OperationLogHandler
func NewOperationLogHandler() *OperationLogHandler {
	return &OperationLogHandler{
		logService: service.NewOperationLogService(),
	}
}

// List handles operation log list request
// @Summary List operation logs
// @Description Get paginated list of operation logs
// @Tags OperationLogs
// @Accept json
// @Produce json
// @Param userId query int false "User ID filter"
// @Param username query string false "Username filter"
// @Param operationType query string false "Operation type filter"
// @Param startTime query string false "Start time filter (format: 2006-01-02 15:04:05)"
// @Param endTime query string false "End time filter (format: 2006-01-02 15:04:05)"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(10)
// @Success 200 {object} response.Response{data=response.PageData}
// @Failure 401 {object} response.Response
// @Router /api/operation-logs [get]
func (h *OperationLogHandler) List(c *gin.Context) {
	var req service.OperationLogListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	logs, total, err := h.logService.List(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取操作日志列表失败")
		return
	}

	response.SuccessWithPage(c, logs, total, req.Page, req.PageSize)
}

// Get handles get operation log by ID request
// @Summary Get operation log
// @Description Get operation log details by ID
// @Tags OperationLogs
// @Accept json
// @Produce json
// @Param id path int true "Operation Log ID"
// @Success 200 {object} response.Response{data=service.OperationLogDetailResponse}
// @Failure 404 {object} response.Response
// @Router /api/operation-logs/{id} [get]
func (h *OperationLogHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的日志ID")
		return
	}

	log, err := h.logService.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrOperationLogNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取操作日志详情失败")
		return
	}

	response.Success(c, log)
}

// GetOperationTypes handles get operation types request
// @Summary Get operation types
// @Description Get all available operation types
// @Tags OperationLogs
// @Accept json
// @Produce json
// @Success 200 {object} response.Response
// @Router /api/operation-logs/types [get]
func (h *OperationLogHandler) GetOperationTypes(c *gin.Context) {
	types := h.logService.GetOperationTypes()
	response.Success(c, types)
}
