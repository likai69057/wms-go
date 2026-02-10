package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	bizerrors "wms/internal/pkg/errors"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// MaterialCategoryHandler handles material category management requests
type MaterialCategoryHandler struct {
	categoryService *service.MaterialCategoryService
}

// NewMaterialCategoryHandler creates a new MaterialCategoryHandler
func NewMaterialCategoryHandler() *MaterialCategoryHandler {
	return &MaterialCategoryHandler{
		categoryService: service.NewMaterialCategoryService(),
	}
}

// GetTree handles GET /api/material-categories/tree
// Retrieves the complete category tree structure
// Supports optional keyword filtering by code or name
// Validates: Requirements 9.1
func (h *MaterialCategoryHandler) GetTree(c *gin.Context) {
	keyword := c.Query("keyword")

	tree, err := h.categoryService.GetTree(c.Request.Context(), keyword)
	if err != nil {
		response.InternalError(c, "获取类别树失败")
		return
	}

	response.Success(c, tree)
}

// GetChildren handles GET /api/material-categories/:id/children
// Retrieves direct children of a specified category
// If id is 0, returns root categories
// Validates: Requirements 9.2
func (h *MaterialCategoryHandler) GetChildren(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的类别ID")
		return
	}

	children, err := h.categoryService.GetChildren(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrMaterialCategoryNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取子类别失败")
		return
	}

	response.Success(c, children)
}

// GetCategory handles GET /api/material-categories/:id
// Retrieves a single category by ID
func (h *MaterialCategoryHandler) GetCategory(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的类别ID")
		return
	}

	category, err := h.categoryService.GetCategory(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrMaterialCategoryNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取类别信息失败")
		return
	}

	response.Success(c, category)
}

// CreateCategory handles POST /api/material-categories
// Creates a new material category
// Validates: Requirements 9.3
func (h *MaterialCategoryHandler) CreateCategory(c *gin.Context) {
	var req service.CreateMaterialCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的类别信息")
		return
	}

	category, err := h.categoryService.CreateCategory(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrMaterialCategoryCodeExists) {
			response.Conflict(c, bizerrors.ErrMaterialCategoryCodeExists, err.Error())
			return
		}
		if errors.Is(err, service.ErrMaterialCategoryParentNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrMaterialCategoryInvalidPricing) {
			response.BadRequest(c, bizerrors.ErrMaterialCategoryInvalidPricing, err.Error())
			return
		}
		response.InternalError(c, "创建类别失败")
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":   category.ID,
		"code": category.Code,
		"name": category.Name,
	})
}

// UpdateCategory handles PUT /api/material-categories/:id
// Updates an existing material category
// Note: Code field is immutable and cannot be changed
// Validates: Requirements 9.4
func (h *MaterialCategoryHandler) UpdateCategory(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的类别ID")
		return
	}

	var req service.UpdateMaterialCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的类别信息")
		return
	}

	if err := h.categoryService.UpdateCategory(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrMaterialCategoryNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrMaterialCategoryInvalidPricing) {
			response.BadRequest(c, bizerrors.ErrMaterialCategoryInvalidPricing, err.Error())
			return
		}
		response.InternalError(c, "更新类别失败")
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// DeleteCategory handles DELETE /api/material-categories/:id
// Deletes a material category
// Validates that category has no children and no associated materials
// Validates: Requirements 9.5
func (h *MaterialCategoryHandler) DeleteCategory(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的类别ID")
		return
	}

	if err := h.categoryService.DeleteCategory(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrMaterialCategoryNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrMaterialCategoryHasChildren) {
			response.Conflict(c, bizerrors.ErrMaterialCategoryHasChildren, err.Error())
			return
		}
		if errors.Is(err, service.ErrMaterialCategoryHasMaterials) {
			response.Conflict(c, bizerrors.ErrMaterialCategoryHasMaterials, err.Error())
			return
		}
		response.InternalError(c, "删除类别失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// MoveCategory handles PUT /api/material-categories/:id/move
// Moves a category to a new position (drag and drop)
// Updates parent_id, level, path, and sort_order as needed
// Validates: Requirements 9.6
func (h *MaterialCategoryHandler) MoveCategory(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的类别ID")
		return
	}

	var req service.MoveMaterialCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写移动目标信息")
		return
	}

	if err := h.categoryService.MoveCategory(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrMaterialCategoryNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrMaterialCategoryParentNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrMaterialCategoryCircularRef) {
			response.BadRequest(c, bizerrors.ErrMaterialCategoryCircularRef, err.Error())
			return
		}
		response.InternalError(c, "移动类别失败")
		return
	}

	response.SuccessWithMessage(c, "移动成功", nil)
}

// GetOptions handles GET /api/material-categories/options
// Retrieves category options for dropdown menus
// Supports optional enabledOnly query parameter to filter only enabled categories
// Validates: Requirements 9.7
func (h *MaterialCategoryHandler) GetOptions(c *gin.Context) {
	enabledOnlyStr := c.DefaultQuery("enabledOnly", "true")
	enabledOnly := enabledOnlyStr == "true" || enabledOnlyStr == "1"

	options, err := h.categoryService.GetOptions(c.Request.Context(), enabledOnly)
	if err != nil {
		response.InternalError(c, "获取类别选项失败")
		return
	}

	response.Success(c, options)
}

// ToggleStatus handles PUT /api/material-categories/:id/status
// Toggles the status of a category between enabled and disabled
// When disabling: automatically disables all descendant categories
// When enabling: validates that all ancestor categories are enabled first
func (h *MaterialCategoryHandler) ToggleStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的类别ID")
		return
	}

	if err := h.categoryService.ToggleStatus(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrMaterialCategoryNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrMaterialCategoryParentDisabled) {
			response.BadRequest(c, bizerrors.ErrMaterialCategoryParentDisabled, err.Error())
			return
		}
		response.InternalError(c, "切换状态失败")
		return
	}

	response.SuccessWithMessage(c, "状态切换成功", nil)
}
