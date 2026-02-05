package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	bizerrors "wms/internal/pkg/errors"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// ProductHandler handles product management requests
type ProductHandler struct {
	productService *service.ProductService
}

// NewProductHandler creates a new ProductHandler
func NewProductHandler() *ProductHandler {
	return &ProductHandler{
		productService: service.NewProductService(),
	}
}

// List handles product list request
// @Summary List products
// @Description Get paginated list of products with fuzzy search
// @Tags Products
// @Accept json
// @Produce json
// @Param code query string false "Product code filter (fuzzy)"
// @Param name query string false "Product name filter (fuzzy)"
// @Param status query int false "Status filter (0: disabled, 1: enabled)"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(10)
// @Success 200 {object} response.Response{data=response.PageData}
// @Failure 401 {object} response.Response
// @Router /api/products [get]
func (h *ProductHandler) List(c *gin.Context) {
	var req service.ProductListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	products, total, err := h.productService.List(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取成品列表失败")
		return
	}

	response.SuccessWithPage(c, products, total, req.Page, req.PageSize)
}

// Create handles product creation request
// @Summary Create product
// @Description Create a new product
// @Tags Products
// @Accept json
// @Produce json
// @Param request body service.CreateProductRequest true "Product creation request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/products [post]
func (h *ProductHandler) Create(c *gin.Context) {
	var req service.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的成品信息")
		return
	}

	product, err := h.productService.Create(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrProductCodeExists) {
			response.Conflict(c, bizerrors.ErrProductCodeExists, err.Error())
			return
		}
		response.InternalError(c, "创建成品失败")
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":   product.ID,
		"code": product.Code,
	})
}

// Get handles get product by ID request
// @Summary Get product
// @Description Get product details by ID
// @Tags Products
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Success 200 {object} response.Response{data=service.ProductDetailResponse}
// @Failure 404 {object} response.Response
// @Router /api/products/{id} [get]
func (h *ProductHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的成品ID")
		return
	}

	product, err := h.productService.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrProductNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取成品信息失败")
		return
	}

	response.Success(c, product)
}

// Update handles product update request
// @Summary Update product
// @Description Update product information
// @Tags Products
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Param request body service.UpdateProductRequest true "Product update request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/products/{id} [put]
func (h *ProductHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的成品ID")
		return
	}

	var req service.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的成品信息")
		return
	}

	if err := h.productService.Update(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrProductNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrProductCodeExists) {
			response.Conflict(c, bizerrors.ErrProductCodeExists, err.Error())
			return
		}
		response.InternalError(c, "更新成品失败")
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// Delete handles product deletion request
// @Summary Delete product
// @Description Delete a product (only if no stock exists)
// @Tags Products
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/products/{id} [delete]
func (h *ProductHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的成品ID")
		return
	}

	if err := h.productService.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrProductNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrProductHasStock) {
			response.Conflict(c, bizerrors.ErrProductHasStock, err.Error())
			return
		}
		response.InternalError(c, "删除成品失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// UpdateStatus handles product status update request
// @Summary Update product status
// @Description Enable or disable a product
// @Tags Products
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Param request body service.UpdateProductStatusRequest true "Status update request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/products/{id}/status [put]
func (h *ProductHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的成品ID")
		return
	}

	var req service.UpdateProductStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "无效的状态值")
		return
	}

	if err := h.productService.UpdateStatus(c.Request.Context(), id, req.Status); err != nil {
		if errors.Is(err, service.ErrProductNotFound) {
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

// DownloadTemplate handles download import template request
// @Summary Download import template
// @Description Download Excel template for product import
// @Tags Products
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Success 200 {file} file
// @Router /api/products/template [get]
func (h *ProductHandler) DownloadTemplate(c *gin.Context) {
	data, filename, err := h.productService.GenerateTemplate(c.Request.Context())
	if err != nil {
		response.InternalError(c, "生成模板失败")
		return
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

// Export handles product export request
// @Summary Export products
// @Description Export products to Excel file
// @Tags Products
// @Accept json
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param ids query string false "Product IDs (comma separated), empty for all"
// @Success 200 {file} file
// @Router /api/products/export [get]
func (h *ProductHandler) Export(c *gin.Context) {
	idsStr := c.Query("ids")
	var ids []uint64
	if idsStr != "" {
		for _, idStr := range splitString(idsStr, ",") {
			if id, err := strconv.ParseUint(idStr, 10, 64); err == nil {
				ids = append(ids, id)
			}
		}
	}

	data, filename, err := h.productService.Export(c.Request.Context(), ids)
	if err != nil {
		response.InternalError(c, "导出失败")
		return
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

// Import handles product import request
// @Summary Import products
// @Description Import products from Excel file
// @Tags Products
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "Excel file"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/products/import [post]
func (h *ProductHandler) Import(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, 400, "请上传文件")
		return
	}

	// Open the uploaded file
	src, err := file.Open()
	if err != nil {
		response.BadRequest(c, 400, "无法读取文件")
		return
	}
	defer src.Close()

	result, err := h.productService.Import(c.Request.Context(), src)
	if err != nil {
		response.BadRequest(c, 400, err.Error())
		return
	}

	response.SuccessWithMessage(c, "导入完成", result)
}

// BatchUpdate handles batch update products request
// @Summary Batch update products
// @Description Batch update products from Excel file by product code
// @Tags Products
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "Excel file"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/products/batch-update [post]
func (h *ProductHandler) BatchUpdate(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, 400, "请上传文件")
		return
	}

	// Open the uploaded file
	src, err := file.Open()
	if err != nil {
		response.BadRequest(c, 400, "无法读取文件")
		return
	}
	defer src.Close()

	result, err := h.productService.BatchUpdate(c.Request.Context(), src)
	if err != nil {
		response.BadRequest(c, 400, err.Error())
		return
	}

	response.SuccessWithMessage(c, "批量修改完成", result)
}

// splitString splits a string by separator
func splitString(s, sep string) []string {
	if s == "" {
		return nil
	}
	var result []string
	start := 0
	for i := 0; i < len(s); i++ {
		if string(s[i]) == sep {
			if i > start {
				result = append(result, s[start:i])
			}
			start = i + 1
		}
	}
	if start < len(s) {
		result = append(result, s[start:])
	}
	return result
}
