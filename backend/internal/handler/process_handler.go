package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	bizerrors "wms/internal/pkg/errors"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// ProcessHandler handles process management requests
type ProcessHandler struct {
	processService *service.ProcessService
}

// NewProcessHandler creates a new ProcessHandler
func NewProcessHandler() *ProcessHandler {
	return &ProcessHandler{
		processService: service.NewProcessService(),
	}
}

// List handles process list request
func (h *ProcessHandler) List(c *gin.Context) {
	var req service.ProcessListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	processes, total, err := h.processService.List(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取工序列表失败")
		return
	}

	response.SuccessWithPage(c, processes, total, req.Page, req.PageSize)
}

// Create handles process creation request
func (h *ProcessHandler) Create(c *gin.Context) {
	var req service.CreateProcessRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的工序信息")
		return
	}

	process, err := h.processService.Create(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrProcessCodeExists) {
			response.Conflict(c, bizerrors.ErrProcessCodeExists, err.Error())
			return
		}
		response.InternalError(c, "创建工序失败")
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":   process.ID,
		"code": process.Code,
	})
}

// Get handles get process by ID request
func (h *ProcessHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的工序ID")
		return
	}

	process, err := h.processService.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrProcessNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取工序信息失败")
		return
	}

	response.Success(c, process)
}

// Update handles process update request
func (h *ProcessHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的工序ID")
		return
	}

	var req service.UpdateProcessRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的工序信息")
		return
	}

	if err := h.processService.Update(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrProcessNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrProcessCodeExists) {
			response.Conflict(c, bizerrors.ErrProcessCodeExists, err.Error())
			return
		}
		response.InternalError(c, "更新工序失败")
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// Delete handles process deletion request
func (h *ProcessHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的工序ID")
		return
	}

	if err := h.processService.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrProcessNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrProcessInUse) {
			response.Conflict(c, bizerrors.ErrProcessInUse, err.Error())
			return
		}
		response.InternalError(c, "删除工序失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// GetOptions handles get all processes for dropdown
func (h *ProcessHandler) GetOptions(c *gin.Context) {
	options, err := h.processService.GetAllOptions(c.Request.Context())
	if err != nil {
		response.InternalError(c, "获取工序选项失败")
		return
	}

	response.Success(c, options)
}
