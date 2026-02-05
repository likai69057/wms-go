package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	bizerrors "wms/internal/pkg/errors"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// SalesOrderHandler handles sales order management requests
type SalesOrderHandler struct {
	salesOrderService *service.SalesOrderService
}

// NewSalesOrderHandler creates a new SalesOrderHandler
func NewSalesOrderHandler() *SalesOrderHandler {
	return &SalesOrderHandler{
		salesOrderService: service.NewSalesOrderService(),
	}
}

// List handles sales order list request
// @Summary List sales orders
// @Description Get paginated list of sales orders with filters
// @Tags Sales Orders
// @Accept json
// @Produce json
// @Param orderNo query string false "Order number filter (fuzzy)"
// @Param customerId query int false "Customer ID filter"
// @Param status query string false "Status filter (pending/partial/completed/cancelled)"
// @Param startDate query string false "Start date filter (YYYY-MM-DD)"
// @Param endDate query string false "End date filter (YYYY-MM-DD)"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(10)
// @Success 200 {object} response.Response{data=response.PageData}
// @Failure 401 {object} response.Response
// @Router /api/sales-orders [get]
func (h *SalesOrderHandler) List(c *gin.Context) {
	var req service.SalesOrderListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	orders, total, err := h.salesOrderService.List(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取销售订单列表失败")
		return
	}

	response.SuccessWithPage(c, orders, total, req.Page, req.PageSize)
}

// Create handles sales order creation request
// @Summary Create sales order
// @Description Create a new sales order with items
// @Tags Sales Orders
// @Accept json
// @Produce json
// @Param request body service.CreateSalesOrderRequest true "Sales order creation request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/sales-orders [post]
func (h *SalesOrderHandler) Create(c *gin.Context) {
	var req service.CreateSalesOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的订单信息")
		return
	}

	order, err := h.salesOrderService.Create(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrCustomerNotFound) {
			response.NotFound(c, "客户不存在")
			return
		}
		if errors.Is(err, service.ErrProductNotFound) {
			response.NotFound(c, "成品不存在")
			return
		}
		if errors.Is(err, service.ErrSalesOrderItemsRequired) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "创建销售订单失败")
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":      order.ID,
		"orderNo": order.OrderNo,
	})
}

// Get handles get sales order by ID request
// @Summary Get sales order
// @Description Get sales order details by ID with items
// @Tags Sales Orders
// @Accept json
// @Produce json
// @Param id path int true "Sales Order ID"
// @Success 200 {object} response.Response{data=service.SalesOrderDetailResponse}
// @Failure 404 {object} response.Response
// @Router /api/sales-orders/{id} [get]
func (h *SalesOrderHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的订单ID")
		return
	}

	order, err := h.salesOrderService.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrSalesOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取销售订单信息失败")
		return
	}

	response.Success(c, order)
}

// Update handles sales order update request
// @Summary Update sales order
// @Description Update sales order information and items
// @Tags Sales Orders
// @Accept json
// @Produce json
// @Param id path int true "Sales Order ID"
// @Param request body service.UpdateSalesOrderRequest true "Sales order update request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/sales-orders/{id} [put]
func (h *SalesOrderHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的订单ID")
		return
	}

	var req service.UpdateSalesOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的订单信息")
		return
	}

	if err := h.salesOrderService.Update(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrSalesOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrSalesOrderCannotUpdate) {
			response.Conflict(c, bizerrors.ErrOrderStatusNotAllowed, err.Error())
			return
		}
		if errors.Is(err, service.ErrCustomerNotFound) {
			response.NotFound(c, "客户不存在")
			return
		}
		if errors.Is(err, service.ErrProductNotFound) {
			response.NotFound(c, "成品不存在")
			return
		}
		if errors.Is(err, service.ErrSalesOrderItemsRequired) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "更新销售订单失败")
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// Delete handles sales order deletion request
// @Summary Delete sales order
// @Description Delete a sales order (only if pending and no outbound records)
// @Tags Sales Orders
// @Accept json
// @Produce json
// @Param id path int true "Sales Order ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/sales-orders/{id} [delete]
func (h *SalesOrderHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的订单ID")
		return
	}

	if err := h.salesOrderService.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrSalesOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrSalesOrderCannotDelete) {
			response.Conflict(c, bizerrors.ErrOrderStatusNotAllowed, err.Error())
			return
		}
		if errors.Is(err, service.ErrSalesOrderHasOutbound) {
			response.Conflict(c, bizerrors.ErrOrderHasOutbound, err.Error())
			return
		}
		response.InternalError(c, "删除销售订单失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// Cancel handles sales order cancellation request
// @Summary Cancel sales order
// @Description Cancel a pending sales order
// @Tags Sales Orders
// @Accept json
// @Produce json
// @Param id path int true "Sales Order ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/sales-orders/{id}/cancel [post]
func (h *SalesOrderHandler) Cancel(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的订单ID")
		return
	}

	if err := h.salesOrderService.CancelOrder(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrSalesOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.Conflict(c, bizerrors.ErrOrderStatusNotAllowed, err.Error())
		return
	}

	response.SuccessWithMessage(c, "取消成功", nil)
}

// DownloadTemplate handles download import template request
// @Summary Download import template
// @Description Download Excel template for sales order import
// @Tags Sales Orders
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Success 200 {file} file
// @Router /api/sales-orders/template [get]
func (h *SalesOrderHandler) DownloadTemplate(c *gin.Context) {
	data, filename, err := h.salesOrderService.GenerateTemplate(c.Request.Context())
	if err != nil {
		response.InternalError(c, "生成模板失败")
		return
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

// Import handles sales order import request
// @Summary Import sales orders
// @Description Import sales orders from Excel file
// @Tags Sales Orders
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "Excel file"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/sales-orders/import [post]
func (h *SalesOrderHandler) Import(c *gin.Context) {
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

	result, err := h.salesOrderService.Import(c.Request.Context(), src)
	if err != nil {
		response.BadRequest(c, 400, err.Error())
		return
	}

	response.SuccessWithMessage(c, "导入完成", result)
}

// Export handles sales order export request
// @Summary Export sales orders
// @Description Export sales orders to Excel file with optional filters
// @Tags Sales Orders
// @Param orderNo query string false "订单号"
// @Param customerPo query string false "客户PO"
// @Param customerId query int false "客户ID"
// @Param status query string false "状态"
// @Param startDate query string false "开始日期"
// @Param endDate query string false "结束日期"
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Success 200 {file} file
// @Router /api/sales-orders/export [get]
func (h *SalesOrderHandler) Export(c *gin.Context) {
	var req service.SalesOrderListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		// 忽略绑定错误，使用默认值导出全部
	}

	data, filename, err := h.salesOrderService.Export(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "导出失败")
		return
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

// SearchItems handles search sales order items by product code
// @Summary Search sales order items by product code
// @Description Search pending sales order items by product code for pre-allocation
// @Tags Sales Orders
// @Accept json
// @Produce json
// @Param productCode query string true "Product code to search"
// @Success 200 {object} response.Response{data=[]service.SalesOrderItemSearchResult}
// @Router /api/sales-orders/items/search [get]
func (h *SalesOrderHandler) SearchItems(c *gin.Context) {
	productCode := c.Query("productCode")
	if productCode == "" {
		response.BadRequest(c, 400, "请输入产品编码")
		return
	}

	items, err := h.salesOrderService.SearchItemsByProductCode(c.Request.Context(), productCode)
	if err != nil {
		response.InternalError(c, "搜索订单明细失败")
		return
	}

	response.Success(c, items)
}
