package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	bizerrors "wms/internal/pkg/errors"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// MaterialHandler handles material management requests
type MaterialHandler struct {
	materialService *service.MaterialService
}

// NewMaterialHandler creates a new MaterialHandler
func NewMaterialHandler() *MaterialHandler {
	return &MaterialHandler{
		materialService: service.NewMaterialService(),
	}
}

// List handles material list request
func (h *MaterialHandler) List(c *gin.Context) {
	var req service.MaterialListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	materials, total, err := h.materialService.List(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取物料列表失败")
		return
	}

	response.SuccessWithPage(c, materials, total, req.Page, req.PageSize)
}

// Create handles material creation request
func (h *MaterialHandler) Create(c *gin.Context) {
	var req service.CreateMaterialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的物料信息")
		return
	}

	material, err := h.materialService.Create(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrMaterialCodeExists) {
			response.Conflict(c, bizerrors.ErrMaterialCodeExists, err.Error())
			return
		}
		if errors.Is(err, service.ErrPaperTypeDisabled) {
			response.BadRequest(c, bizerrors.ErrPaperTypeDisabled, err.Error())
			return
		}
		if errors.Is(err, service.ErrPaperTypeNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "创建物料失败")
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":   material.ID,
		"code": material.Code,
	})
}

// Get handles get material by ID request
func (h *MaterialHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的物料ID")
		return
	}

	material, err := h.materialService.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrMaterialNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取物料信息失败")
		return
	}

	response.Success(c, material)
}

// Update handles material update request
func (h *MaterialHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的物料ID")
		return
	}

	var req service.UpdateMaterialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的物料信息")
		return
	}

	if err := h.materialService.Update(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrMaterialNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrMaterialCodeExists) {
			response.Conflict(c, bizerrors.ErrMaterialCodeExists, err.Error())
			return
		}
		if errors.Is(err, service.ErrPaperTypeDisabled) {
			response.BadRequest(c, bizerrors.ErrPaperTypeDisabled, err.Error())
			return
		}
		if errors.Is(err, service.ErrPaperTypeNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "更新物料失败")
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// Delete handles material deletion request
func (h *MaterialHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的物料ID")
		return
	}

	if err := h.materialService.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrMaterialNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrMaterialHasStock) {
			response.Conflict(c, bizerrors.ErrMaterialHasStock, err.Error())
			return
		}
		if errors.Is(err, service.ErrMaterialHasUsage) {
			response.Conflict(c, bizerrors.ErrMaterialHasUsage, err.Error())
			return
		}
		response.InternalError(c, "删除物料失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// GetOptions handles get all materials for dropdown
func (h *MaterialHandler) GetOptions(c *gin.Context) {
	materialType := c.Query("materialType")
	options, err := h.materialService.GetAllOptions(c.Request.Context(), materialType)
	if err != nil {
		response.InternalError(c, "获取物料选项失败")
		return
	}

	response.Success(c, options)
}

// GetCategories handles get all material categories
func (h *MaterialHandler) GetCategories(c *gin.Context) {
	categories, err := h.materialService.GetCategories(c.Request.Context())
	if err != nil {
		response.InternalError(c, "获取物料分类失败")
		return
	}

	response.Success(c, categories)
}

// CalculatePaperReamWeight handles paper ream weight calculation
func (h *MaterialHandler) CalculatePaperReamWeight(c *gin.Context) {
	var req struct {
		Grammage float64 `json:"grammage" binding:"required"`
		Length   float64 `json:"length" binding:"required"`
		Width    float64 `json:"width" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的纸张参数")
		return
	}

	weight := service.CalculatePaperReamWeight(req.Grammage, req.Length, req.Width)
	response.Success(c, gin.H{
		"reamWeight": weight,
		"unit":       "kg",
	})
}
