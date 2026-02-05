package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	bizerrors "wms/internal/pkg/errors"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// WarehouseHandler handles warehouse management requests
type WarehouseHandler struct {
	warehouseService *service.WarehouseService
}

// NewWarehouseHandler creates a new WarehouseHandler
func NewWarehouseHandler() *WarehouseHandler {
	return &WarehouseHandler{
		warehouseService: service.NewWarehouseService(),
	}
}

// List handles warehouse list request
// @Summary List warehouses
// @Description Get paginated list of warehouses with fuzzy search
// @Tags Warehouses
// @Accept json
// @Produce json
// @Param code query string false "Warehouse code filter (fuzzy)"
// @Param name query string false "Warehouse name filter (fuzzy)"
// @Param status query int false "Status filter (0: disabled, 1: enabled)"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(10)
// @Success 200 {object} response.Response{data=response.PageData}
// @Failure 401 {object} response.Response
// @Router /api/warehouses [get]
func (h *WarehouseHandler) List(c *gin.Context) {
	var req service.WarehouseListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	warehouses, total, err := h.warehouseService.List(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取仓库列表失败")
		return
	}

	response.SuccessWithPage(c, warehouses, total, req.Page, req.PageSize)
}

// Create handles warehouse creation request
// @Summary Create warehouse
// @Description Create a new warehouse
// @Tags Warehouses
// @Accept json
// @Produce json
// @Param request body service.CreateWarehouseRequest true "Warehouse creation request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/warehouses [post]
func (h *WarehouseHandler) Create(c *gin.Context) {
	var req service.CreateWarehouseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的仓库信息")
		return
	}

	warehouse, err := h.warehouseService.Create(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrWarehouseCodeExists) {
			response.Conflict(c, bizerrors.ErrWarehouseCodeExists, err.Error())
			return
		}
		response.InternalError(c, "创建仓库失败")
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":   warehouse.ID,
		"code": warehouse.Code,
	})
}

// Get handles get warehouse by ID request
// @Summary Get warehouse
// @Description Get warehouse details by ID
// @Tags Warehouses
// @Accept json
// @Produce json
// @Param id path int true "Warehouse ID"
// @Success 200 {object} response.Response{data=service.WarehouseDetailResponse}
// @Failure 404 {object} response.Response
// @Router /api/warehouses/{id} [get]
func (h *WarehouseHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的仓库ID")
		return
	}

	warehouse, err := h.warehouseService.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrWarehouseNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取仓库信息失败")
		return
	}

	response.Success(c, warehouse)
}

// Update handles warehouse update request
// @Summary Update warehouse
// @Description Update warehouse information
// @Tags Warehouses
// @Accept json
// @Produce json
// @Param id path int true "Warehouse ID"
// @Param request body service.UpdateWarehouseRequest true "Warehouse update request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/warehouses/{id} [put]
func (h *WarehouseHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的仓库ID")
		return
	}

	var req service.UpdateWarehouseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的仓库信息")
		return
	}

	if err := h.warehouseService.Update(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrWarehouseNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrWarehouseCodeExists) {
			response.Conflict(c, bizerrors.ErrWarehouseCodeExists, err.Error())
			return
		}
		response.InternalError(c, "更新仓库失败")
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// Delete handles warehouse deletion request
// @Summary Delete warehouse
// @Description Delete a warehouse (only if no locations exist)
// @Tags Warehouses
// @Accept json
// @Produce json
// @Param id path int true "Warehouse ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/warehouses/{id} [delete]
func (h *WarehouseHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的仓库ID")
		return
	}

	if err := h.warehouseService.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrWarehouseNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrWarehouseHasLocations) {
			response.Conflict(c, bizerrors.ErrWarehouseHasLocations, err.Error())
			return
		}
		response.InternalError(c, "删除仓库失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// UpdateStatus handles warehouse status update request
// @Summary Update warehouse status
// @Description Enable or disable a warehouse
// @Tags Warehouses
// @Accept json
// @Produce json
// @Param id path int true "Warehouse ID"
// @Param request body service.UpdateWarehouseStatusRequest true "Status update request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/warehouses/{id}/status [put]
func (h *WarehouseHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的仓库ID")
		return
	}

	var req service.UpdateWarehouseStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "无效的状态值")
		return
	}

	if err := h.warehouseService.UpdateStatus(c.Request.Context(), id, req.Status); err != nil {
		if errors.Is(err, service.ErrWarehouseNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "更新状态失败")
		return
	}

	message := "启用成功"
	if req.Status == 0 {
		message = "禁用成功"
	}
	response.SuccessWithMessage(c, message, nil)
}

// GetOptions handles get all warehouses for dropdown request
// @Summary Get warehouse options
// @Description Get all enabled warehouses for dropdown lists
// @Tags Warehouses
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=[]service.WarehouseOption}
// @Failure 401 {object} response.Response
// @Router /api/warehouses/options [get]
func (h *WarehouseHandler) GetOptions(c *gin.Context) {
	options, err := h.warehouseService.GetAllOptions(c.Request.Context())
	if err != nil {
		response.InternalError(c, "获取仓库选项失败")
		return
	}

	response.Success(c, options)
}
