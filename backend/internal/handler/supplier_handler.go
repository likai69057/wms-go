package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	bizerrors "wms/internal/pkg/errors"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// SupplierHandler handles supplier management requests
type SupplierHandler struct {
	supplierService *service.SupplierService
}

// NewSupplierHandler creates a new SupplierHandler
func NewSupplierHandler() *SupplierHandler {
	return &SupplierHandler{
		supplierService: service.NewSupplierService(),
	}
}

// List handles supplier list request
// @Summary List suppliers
// @Description Get paginated list of suppliers with filters
// @Tags Suppliers
// @Accept json
// @Produce json
// @Param code query string false "Supplier code filter (fuzzy)"
// @Param name query string false "Supplier name filter (fuzzy)"
// @Param type query string false "Supplier type filter"
// @Param grade query string false "Supplier grade filter"
// @Param status query string false "Supplier status filter"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(10)
// @Success 200 {object} response.Response{data=response.PageData}
// @Failure 401 {object} response.Response
// @Router /api/suppliers [get]
func (h *SupplierHandler) List(c *gin.Context) {
	var req service.SupplierListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	suppliers, total, err := h.supplierService.List(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取供应商列表失败")
		return
	}

	response.SuccessWithPage(c, suppliers, total, req.Page, req.PageSize)
}

// Create handles supplier creation request
// @Summary Create supplier
// @Description Create a new supplier
// @Tags Suppliers
// @Accept json
// @Produce json
// @Param request body service.CreateSupplierRequest true "Supplier creation request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/suppliers [post]
func (h *SupplierHandler) Create(c *gin.Context) {
	var req service.CreateSupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的供应商信息")
		return
	}

	supplier, err := h.supplierService.Create(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrSupplierCodeExists) {
			response.Conflict(c, bizerrors.ErrSupplierCodeExists, err.Error())
			return
		}
		response.InternalError(c, "创建供应商失败")
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":   supplier.ID,
		"code": supplier.Code,
	})
}

// Get handles get supplier by ID request
// @Summary Get supplier
// @Description Get supplier details by ID
// @Tags Suppliers
// @Accept json
// @Produce json
// @Param id path int true "Supplier ID"
// @Success 200 {object} response.Response{data=service.SupplierDetailResponse}
// @Failure 404 {object} response.Response
// @Router /api/suppliers/{id} [get]
func (h *SupplierHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的供应商ID")
		return
	}

	supplier, err := h.supplierService.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrSupplierNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取供应商信息失败")
		return
	}

	response.Success(c, supplier)
}

// Update handles supplier update request
// @Summary Update supplier
// @Description Update supplier information
// @Tags Suppliers
// @Accept json
// @Produce json
// @Param id path int true "Supplier ID"
// @Param request body service.UpdateSupplierRequest true "Supplier update request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/suppliers/{id} [put]
func (h *SupplierHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的供应商ID")
		return
	}

	var req service.UpdateSupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的供应商信息")
		return
	}

	if err := h.supplierService.Update(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrSupplierNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrSupplierCodeExists) {
			response.Conflict(c, bizerrors.ErrSupplierCodeExists, err.Error())
			return
		}
		response.InternalError(c, "更新供应商失败")
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// Delete handles supplier deletion request
// @Summary Delete supplier
// @Description Delete a supplier (only if no purchase orders or materials exist)
// @Tags Suppliers
// @Accept json
// @Produce json
// @Param id path int true "Supplier ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/suppliers/{id} [delete]
func (h *SupplierHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的供应商ID")
		return
	}

	if err := h.supplierService.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrSupplierNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrSupplierHasPurchaseOrders) {
			response.Conflict(c, bizerrors.ErrSupplierHasPurchaseOrders, err.Error())
			return
		}
		if errors.Is(err, service.ErrSupplierHasMaterials) {
			response.Conflict(c, bizerrors.ErrSupplierHasMaterials, err.Error())
			return
		}
		response.InternalError(c, "删除供应商失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// GetStats handles get supplier purchase statistics request
// @Summary Get supplier statistics
// @Description Get purchase statistics for a supplier
// @Tags Suppliers
// @Accept json
// @Produce json
// @Param id path int true "Supplier ID"
// @Success 200 {object} response.Response{data=repository.SupplierPurchaseStats}
// @Failure 404 {object} response.Response
// @Router /api/suppliers/{id}/stats [get]
func (h *SupplierHandler) GetStats(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的供应商ID")
		return
	}

	stats, err := h.supplierService.GetPurchaseStats(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrSupplierNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取供应商统计信息失败")
		return
	}

	response.Success(c, stats)
}

// GetOptions handles get all suppliers for dropdown
// @Summary Get supplier options
// @Description Get all qualified suppliers for dropdown selection
// @Tags Suppliers
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=[]service.SupplierOption}
// @Router /api/suppliers/options [get]
func (h *SupplierHandler) GetOptions(c *gin.Context) {
	options, err := h.supplierService.GetAllOptions(c.Request.Context())
	if err != nil {
		response.InternalError(c, "获取供应商选项失败")
		return
	}

	response.Success(c, options)
}
