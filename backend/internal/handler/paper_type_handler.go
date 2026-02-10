package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	bizerrors "wms/internal/pkg/errors"
	"wms/internal/pkg/response"
	"wms/internal/repository"
	"wms/internal/service"
)

// PaperTypeHandler handles paper type management requests
type PaperTypeHandler struct {
	service *service.PaperTypeService
}

// NewPaperTypeHandler creates a new PaperTypeHandler
func NewPaperTypeHandler() *PaperTypeHandler {
	return &PaperTypeHandler{
		service: service.NewPaperTypeService(),
	}
}

// CreatePaperType handles POST /api/paper-types
func (h *PaperTypeHandler) CreatePaperType(c *gin.Context) {
	var req service.CreatePaperTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的纸质信息")
		return
	}

	paperType, err := h.service.CreatePaperType(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrPaperTypeCategoryNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrPaperTypeCodeExists) {
			response.Conflict(c, bizerrors.ErrPaperTypeCodeExists, err.Error())
			return
		}
		if errors.Is(err, service.ErrPaperTypeNameExists) {
			response.Conflict(c, bizerrors.ErrPaperTypeNameExists, err.Error())
			return
		}
		response.InternalError(c, "创建纸质失败")
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":   paperType.ID,
		"code": paperType.Code,
	})
}

// UpdatePaperType handles PUT /api/paper-types/:id
func (h *PaperTypeHandler) UpdatePaperType(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的纸质ID")
		return
	}

	var req service.UpdatePaperTypeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的纸质信息")
		return
	}

	if err := h.service.UpdatePaperType(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrPaperTypeNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrPaperTypeCategoryNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrPaperTypeNameExists) {
			response.Conflict(c, bizerrors.ErrPaperTypeNameExists, err.Error())
			return
		}
		response.InternalError(c, "更新纸质失败")
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// DeletePaperType handles DELETE /api/paper-types/:id
func (h *PaperTypeHandler) DeletePaperType(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的纸质ID")
		return
	}

	if err := h.service.DeletePaperType(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrPaperTypeNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrPaperTypeHasMaterials) {
			response.Conflict(c, bizerrors.ErrPaperTypeHasMaterials, err.Error())
			return
		}
		response.InternalError(c, "删除纸质失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// GetPaperType handles GET /api/paper-types/:id
func (h *PaperTypeHandler) GetPaperType(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的纸质ID")
		return
	}

	paperType, err := h.service.GetPaperType(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrPaperTypeNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取纸质信息失败")
		return
	}

	response.Success(c, paperType)
}

// ListPaperTypes handles GET /api/paper-types
func (h *PaperTypeHandler) ListPaperTypes(c *gin.Context) {
	var params repository.PaperTypeQueryParams
	if err := c.ShouldBindQuery(&params); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	result, err := h.service.ListPaperTypes(c.Request.Context(), &params)
	if err != nil {
		response.InternalError(c, "获取纸质列表失败")
		return
	}

	response.Success(c, result)
}

// GetOptions handles GET /api/paper-types/options
// Supports optional categoryId query parameter to filter by category
func (h *PaperTypeHandler) GetOptions(c *gin.Context) {
	var categoryID uint64
	if categoryIDStr := c.Query("categoryId"); categoryIDStr != "" {
		var err error
		categoryID, err = strconv.ParseUint(categoryIDStr, 10, 64)
		if err != nil {
			response.BadRequest(c, 400, "无效的分类ID")
			return
		}
	}

	options, err := h.service.GetOptions(c.Request.Context(), categoryID)
	if err != nil {
		response.InternalError(c, "获取纸质选项失败")
		return
	}

	response.Success(c, options)
}
