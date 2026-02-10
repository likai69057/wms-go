package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	bizerrors "wms/internal/pkg/errors"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// UnitHandler handles unit management requests
type UnitHandler struct {
	unitService *service.UnitService
}

// NewUnitHandler creates a new UnitHandler
func NewUnitHandler() *UnitHandler {
	return &UnitHandler{
		unitService: service.NewUnitService(),
	}
}

// List handles unit list request
func (h *UnitHandler) List(c *gin.Context) {
	units, err := h.unitService.List(c.Request.Context())
	if err != nil {
		response.InternalError(c, "获取单位列表失败")
		return
	}

	response.Success(c, units)
}

// GetOptions handles unit options request for dropdown selection
func (h *UnitHandler) GetOptions(c *gin.Context) {
	options, err := h.unitService.GetOptions(c.Request.Context())
	if err != nil {
		response.InternalError(c, "获取单位选项失败")
		return
	}

	response.Success(c, options)
}

// Create handles unit creation request
func (h *UnitHandler) Create(c *gin.Context) {
	var req service.CreateUnitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的单位信息")
		return
	}

	unit, err := h.unitService.Create(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrUnitCodeExists) {
			response.Conflict(c, bizerrors.ErrUnitCodeExists, err.Error())
			return
		}
		response.InternalError(c, "创建单位失败")
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":   unit.ID,
		"code": unit.Code,
	})
}

// Get handles get unit by ID request
func (h *UnitHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的单位ID")
		return
	}

	unit, err := h.unitService.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrUnitNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取单位信息失败")
		return
	}

	response.Success(c, unit)
}

// Update handles unit update request
func (h *UnitHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的单位ID")
		return
	}

	var req service.UpdateUnitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的单位信息")
		return
	}

	if err := h.unitService.Update(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrUnitNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrUnitCodeExists) {
			response.Conflict(c, bizerrors.ErrUnitCodeExists, err.Error())
			return
		}
		response.InternalError(c, "更新单位失败")
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// Delete handles unit deletion request
func (h *UnitHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的单位ID")
		return
	}

	if err := h.unitService.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrUnitNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrUnitInUse) {
			response.Conflict(c, bizerrors.ErrUnitInUse, err.Error())
			return
		}
		response.InternalError(c, "删除单位失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// ListConversions handles list unit conversions request
func (h *UnitHandler) ListConversions(c *gin.Context) {
	conversions, err := h.unitService.ListConversions(c.Request.Context())
	if err != nil {
		response.InternalError(c, "获取单位换算列表失败")
		return
	}

	response.Success(c, conversions)
}

// CreateConversion handles create unit conversion request
func (h *UnitHandler) CreateConversion(c *gin.Context) {
	var req service.CreateConversionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的换算信息")
		return
	}

	conversion, err := h.unitService.CreateConversion(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "创建单位换算失败")
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id": conversion.ID,
	})
}

// Convert handles unit conversion request
func (h *UnitHandler) Convert(c *gin.Context) {
	var req struct {
		Quantity   float64 `json:"quantity" binding:"required"`
		FromUnitID uint64  `json:"fromUnitId" binding:"required"`
		ToUnitID   uint64  `json:"toUnitId" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的换算参数")
		return
	}

	result, err := h.unitService.Convert(c.Request.Context(), req.Quantity, req.FromUnitID, req.ToUnitID)
	if err != nil {
		response.BadRequest(c, 400, err.Error())
		return
	}

	response.Success(c, gin.H{
		"result": result,
	})
}
