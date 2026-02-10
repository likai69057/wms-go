package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	bizerrors "wms/internal/pkg/errors"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// EquipmentHandler handles equipment management requests
type EquipmentHandler struct {
	equipmentService *service.EquipmentService
}

// NewEquipmentHandler creates a new EquipmentHandler
func NewEquipmentHandler() *EquipmentHandler {
	return &EquipmentHandler{
		equipmentService: service.NewEquipmentService(),
	}
}

// List handles equipment list request
func (h *EquipmentHandler) List(c *gin.Context) {
	var req service.EquipmentListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	equipments, total, err := h.equipmentService.List(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取设备列表失败")
		return
	}

	response.SuccessWithPage(c, equipments, total, req.Page, req.PageSize)
}

// Create handles equipment creation request
func (h *EquipmentHandler) Create(c *gin.Context) {
	var req service.CreateEquipmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的设备信息")
		return
	}

	equipment, err := h.equipmentService.Create(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrEquipmentCodeExists) {
			response.Conflict(c, bizerrors.ErrEquipmentCodeExists, err.Error())
			return
		}
		response.InternalError(c, "创建设备失败")
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":   equipment.ID,
		"code": equipment.Code,
	})
}

// Get handles get equipment by ID request
func (h *EquipmentHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的设备ID")
		return
	}

	equipment, err := h.equipmentService.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrEquipmentNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取设备信息失败")
		return
	}

	response.Success(c, equipment)
}

// Update handles equipment update request
func (h *EquipmentHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的设备ID")
		return
	}

	var req service.UpdateEquipmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的设备信息")
		return
	}

	if err := h.equipmentService.Update(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrEquipmentNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrEquipmentCodeExists) {
			response.Conflict(c, bizerrors.ErrEquipmentCodeExists, err.Error())
			return
		}
		response.InternalError(c, "更新设备失败")
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// Delete handles equipment deletion request
func (h *EquipmentHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的设备ID")
		return
	}

	if err := h.equipmentService.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrEquipmentNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrEquipmentInUse) {
			response.Conflict(c, bizerrors.ErrEquipmentInUse, err.Error())
			return
		}
		response.InternalError(c, "删除设备失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// GetOptions handles get equipment options for dropdown
func (h *EquipmentHandler) GetOptions(c *gin.Context) {
	equipmentType := c.Query("equipmentType")

	options, err := h.equipmentService.GetAllOptions(c.Request.Context(), equipmentType)
	if err != nil {
		response.InternalError(c, "获取设备选项失败")
		return
	}

	response.Success(c, options)
}

// GetMaintenanceRecords handles get maintenance records for equipment
func (h *EquipmentHandler) GetMaintenanceRecords(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的设备ID")
		return
	}

	records, err := h.equipmentService.GetMaintenanceRecords(c.Request.Context(), id)
	if err != nil {
		response.InternalError(c, "获取维护记录失败")
		return
	}

	response.Success(c, records)
}

// CreateMaintenanceRecord handles create maintenance record request
func (h *EquipmentHandler) CreateMaintenanceRecord(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的设备ID")
		return
	}

	var req service.CreateMaintenanceRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的维护记录信息")
		return
	}

	if err := h.equipmentService.CreateMaintenanceRecord(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrEquipmentNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "创建维护记录失败")
		return
	}

	response.SuccessWithMessage(c, "创建成功", nil)
}
