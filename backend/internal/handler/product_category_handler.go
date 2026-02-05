package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	"wms/internal/pkg/response"
	"wms/internal/service"
)

// ProductCategoryHandler handles product category management requests
type ProductCategoryHandler struct {
	categoryService *service.ProductCategoryService
}

// NewProductCategoryHandler creates a new ProductCategoryHandler
func NewProductCategoryHandler() *ProductCategoryHandler {
	return &ProductCategoryHandler{
		categoryService: service.NewProductCategoryService(),
	}
}

// List handles product category list request
func (h *ProductCategoryHandler) List(c *gin.Context) {
	categories, err := h.categoryService.List(c.Request.Context())
	if err != nil {
		response.InternalError(c, "获取类别列表失败")
		return
	}

	response.Success(c, categories)
}

// Create handles product category creation request
func (h *ProductCategoryHandler) Create(c *gin.Context) {
	var req service.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写类别名称")
		return
	}

	category, err := h.categoryService.Create(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrCategoryNameExists) {
			response.Conflict(c, 40901, err.Error())
			return
		}
		response.InternalError(c, "创建类别失败")
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":   category.ID,
		"name": category.Name,
	})
}

// Update handles product category update request
func (h *ProductCategoryHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的类别ID")
		return
	}

	var req service.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写类别名称")
		return
	}

	if err := h.categoryService.Update(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrCategoryNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrCategoryNameExists) {
			response.Conflict(c, 40901, err.Error())
			return
		}
		response.InternalError(c, "更新类别失败")
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// Delete handles product category deletion request
func (h *ProductCategoryHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的类别ID")
		return
	}

	if err := h.categoryService.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrCategoryNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrCategoryHasProducts) {
			response.Conflict(c, 40902, err.Error())
			return
		}
		response.InternalError(c, "删除类别失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}
