package handler

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"

	"wms/internal/pkg/context"
	bizerrors "wms/internal/pkg/errors"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// OutboundOrderHandler handles outbound order management requests
type OutboundOrderHandler struct {
	outboundOrderService *service.OutboundOrderService
}

// NewOutboundOrderHandler creates a new OutboundOrderHandler
func NewOutboundOrderHandler() *OutboundOrderHandler {
	return &OutboundOrderHandler{
		outboundOrderService: service.NewOutboundOrderService(),
	}
}

// List handles outbound order list request
// @Summary List outbound orders
// @Description Get paginated list of outbound orders with filters
// @Tags Outbound Orders
// @Accept json
// @Produce json
// @Param orderNo query string false "Order number filter (fuzzy)"
// @Param salesOrderNo query string false "Sales order number filter (fuzzy)"
// @Param customerId query int false "Customer ID filter"
// @Param status query string false "Status filter"
// @Param type query string false "Type filter (normal/direct_ship)"
// @Param startDate query string false "Start date filter (YYYY-MM-DD)"
// @Param endDate query string false "End date filter (YYYY-MM-DD)"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(10)
// @Success 200 {object} response.Response{data=response.PageData}
// @Failure 401 {object} response.Response
// @Router /api/outbound-orders [get]
func (h *OutboundOrderHandler) List(c *gin.Context) {
	var req service.OutboundOrderListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	orders, total, err := h.outboundOrderService.List(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取出库单列表失败")
		return
	}

	response.SuccessWithPage(c, orders, total, req.Page, req.PageSize)
}

// Create handles outbound order creation request
// @Summary Create outbound order
// @Description Create a new outbound order with items
// @Tags Outbound Orders
// @Accept json
// @Produce json
// @Param request body service.CreateOutboundOrderRequest true "Outbound order creation request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/outbound-orders [post]
func (h *OutboundOrderHandler) Create(c *gin.Context) {
	var req service.CreateOutboundOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的出库单信息")
		return
	}

	userID := context.GetUserID(c)
	order, err := h.outboundOrderService.Create(c.Request.Context(), &req, userID)
	if err != nil {
		if errors.Is(err, service.ErrOutboundSalesOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrOutboundOrderItemsRequired) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "创建出库单失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":      order.ID,
		"orderNo": order.OrderNo,
	})
}

// Get handles get outbound order by ID request
// @Summary Get outbound order
// @Description Get outbound order details by ID with items and pick records
// @Tags Outbound Orders
// @Accept json
// @Produce json
// @Param id path int true "Outbound Order ID"
// @Success 200 {object} response.Response{data=service.OutboundOrderDetailResponse}
// @Failure 404 {object} response.Response
// @Router /api/outbound-orders/{id} [get]
func (h *OutboundOrderHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的出库单ID")
		return
	}

	order, err := h.outboundOrderService.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrOutboundOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取出库单信息失败")
		return
	}

	response.Success(c, order)
}

// Update handles outbound order update request
// @Summary Update outbound order
// @Description Update outbound order information and items
// @Tags Outbound Orders
// @Accept json
// @Produce json
// @Param id path int true "Outbound Order ID"
// @Param request body service.UpdateOutboundOrderRequest true "Outbound order update request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/outbound-orders/{id} [put]
func (h *OutboundOrderHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的出库单ID")
		return
	}

	var req service.UpdateOutboundOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的出库单信息")
		return
	}

	userID := context.GetUserID(c)
	if err := h.outboundOrderService.Update(c.Request.Context(), id, &req, userID); err != nil {
		if errors.Is(err, service.ErrOutboundOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrOutboundOrderCannotUpdate) {
			response.Conflict(c, bizerrors.ErrOrderStatusNotAllowed, err.Error())
			return
		}
		response.InternalError(c, "更新出库单失败")
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// Delete handles outbound order deletion request
// @Summary Delete outbound order
// @Description Delete an outbound order (only if draft and no pick records)
// @Tags Outbound Orders
// @Accept json
// @Produce json
// @Param id path int true "Outbound Order ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/outbound-orders/{id} [delete]
func (h *OutboundOrderHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的出库单ID")
		return
	}

	if err := h.outboundOrderService.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrOutboundOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrOutboundOrderCannotDelete) {
			response.Conflict(c, bizerrors.ErrOrderStatusNotAllowed, err.Error())
			return
		}
		if errors.Is(err, service.ErrOutboundOrderHasPickRecords) {
			response.Conflict(c, bizerrors.ErrOrderHasOutbound, err.Error())
			return
		}
		response.InternalError(c, "删除出库单失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// Confirm handles outbound order confirmation request
// @Summary Confirm outbound order
// @Description Confirm an outbound order and generate pick tasks
// @Tags Outbound Orders
// @Accept json
// @Produce json
// @Param id path int true "Outbound Order ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/outbound-orders/{id}/confirm [post]
func (h *OutboundOrderHandler) Confirm(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的出库单ID")
		return
	}

	userID := context.GetUserID(c)
	if err := h.outboundOrderService.Confirm(c.Request.Context(), id, userID); err != nil {
		if errors.Is(err, service.ErrOutboundOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrOutboundOrderCannotConfirm) {
			response.Conflict(c, bizerrors.ErrOrderStatusNotAllowed, err.Error())
			return
		}
		response.InternalError(c, "确认出库单失败")
		return
	}

	response.SuccessWithMessage(c, "确认成功", nil)
}

// Ship handles outbound order shipment request
// @Summary Ship outbound order
// @Description Mark an outbound order as shipped
// @Tags Outbound Orders
// @Accept json
// @Produce json
// @Param id path int true "Outbound Order ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/outbound-orders/{id}/ship [post]
func (h *OutboundOrderHandler) Ship(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的出库单ID")
		return
	}

	userID := context.GetUserID(c)
	if err := h.outboundOrderService.Ship(c.Request.Context(), id, userID); err != nil {
		if errors.Is(err, service.ErrOutboundOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrOutboundOrderCannotShip) {
			response.Conflict(c, bizerrors.ErrOrderStatusNotAllowed, err.Error())
			return
		}
		if errors.Is(err, service.ErrOutboundOrderNotFullyPicked) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "出库失败")
		return
	}

	response.SuccessWithMessage(c, "出库成功", nil)
}

// BatchShip handles batch outbound order shipping request
// @Summary Batch ship outbound orders
// @Description Mark multiple outbound orders as shipped
// @Tags Outbound Orders
// @Accept json
// @Produce json
// @Param request body service.BatchShipRequest true "Batch ship request"
// @Success 200 {object} response.Response{data=service.BatchShipResponse}
// @Failure 400 {object} response.Response
// @Router /api/outbound-orders/batch-ship [post]
func (h *OutboundOrderHandler) BatchShip(c *gin.Context) {
	var req service.BatchShipRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请选择出库单")
		return
	}

	userID := context.GetUserID(c)
	result, err := h.outboundOrderService.BatchShip(c.Request.Context(), req.OrderIDs, userID)
	if err != nil {
		response.InternalError(c, "批量出库失败")
		return
	}

	if result.FailedCount > 0 {
		response.SuccessWithMessage(c, fmt.Sprintf("成功 %d 个，失败 %d 个", result.SuccessCount, result.FailedCount), result)
	} else {
		response.SuccessWithMessage(c, fmt.Sprintf("成功出库 %d 个", result.SuccessCount), result)
	}
}

// Cancel handles outbound order cancellation request
// @Summary Cancel outbound order
// @Description Cancel an outbound order
// @Tags Outbound Orders
// @Accept json
// @Produce json
// @Param id path int true "Outbound Order ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/outbound-orders/{id}/cancel [post]
func (h *OutboundOrderHandler) Cancel(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的出库单ID")
		return
	}

	userID := context.GetUserID(c)
	if err := h.outboundOrderService.Cancel(c.Request.Context(), id, userID); err != nil {
		if errors.Is(err, service.ErrOutboundOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrOutboundOrderCannotCancel) {
			response.Conflict(c, bizerrors.ErrOrderStatusNotAllowed, err.Error())
			return
		}
		response.InternalError(c, "取消出库单失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "取消成功", nil)
}

// GetPickTasks handles get pick tasks request
// @Summary Get pick tasks
// @Description Get pick tasks for an outbound order with FIFO recommendations
// @Tags Outbound Orders
// @Accept json
// @Produce json
// @Param id path int true "Outbound Order ID"
// @Success 200 {object} response.Response{data=[]service.PickTaskResponse}
// @Failure 404 {object} response.Response
// @Router /api/outbound-orders/{id}/pick-tasks [get]
func (h *OutboundOrderHandler) GetPickTasks(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的出库单ID")
		return
	}

	tasks, err := h.outboundOrderService.GetPickTasks(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrOutboundOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取拣货任务失败: "+err.Error())
		return
	}

	response.Success(c, tasks)
}

// CreateFromSalesOrder handles creating outbound order from sales order
// @Summary Create outbound order from sales order
// @Description Create a new outbound order from a sales order
// @Tags Outbound Orders
// @Accept json
// @Produce json
// @Param salesOrderId path int true "Sales Order ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/outbound-orders/from-sales-order/{salesOrderId} [post]
func (h *OutboundOrderHandler) CreateFromSalesOrder(c *gin.Context) {
	salesOrderID, err := strconv.ParseUint(c.Param("salesOrderId"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的销售订单ID")
		return
	}

	userID := context.GetUserID(c)
	order, err := h.outboundOrderService.CreateFromSalesOrder(c.Request.Context(), salesOrderID, userID)
	if err != nil {
		if errors.Is(err, service.ErrOutboundSalesOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "创建出库单失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":      order.ID,
		"orderNo": order.OrderNo,
	})
}

// GetPendingOrders handles get pending outbound orders for PDA
// @Summary Get pending outbound orders
// @Description Get pending outbound orders for PDA picking
// @Tags Outbound Orders
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=[]service.OutboundOrderListResponse}
// @Router /api/outbound-orders/pending [get]
func (h *OutboundOrderHandler) GetPendingOrders(c *gin.Context) {
	orders, err := h.outboundOrderService.GetPendingOrders(c.Request.Context())
	if err != nil {
		response.InternalError(c, "获取待拣货出库单失败")
		return
	}

	response.Success(c, orders)
}

// StartPicking handles start picking request
// @Summary Start picking
// @Description Start the picking process for an outbound order
// @Tags Outbound Orders
// @Accept json
// @Produce json
// @Param id path int true "Outbound Order ID"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/outbound-orders/{id}/start-picking [post]
func (h *OutboundOrderHandler) StartPicking(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的出库单ID")
		return
	}

	userID := context.GetUserID(c)
	if err := h.outboundOrderService.StartPicking(c.Request.Context(), id, userID); err != nil {
		if errors.Is(err, service.ErrOutboundOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "开始拣货失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "开始拣货", nil)
}

// CompletePicking handles complete picking request
// @Summary Complete picking
// @Description Complete the picking process for an outbound order
// @Tags Outbound Orders
// @Accept json
// @Produce json
// @Param id path int true "Outbound Order ID"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/outbound-orders/{id}/complete-picking [post]
func (h *OutboundOrderHandler) CompletePicking(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的出库单ID")
		return
	}

	userID := context.GetUserID(c)
	if err := h.outboundOrderService.CompletePicking(c.Request.Context(), id, userID); err != nil {
		if errors.Is(err, service.ErrOutboundOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrOutboundOrderNotFullyPicked) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "完成拣货失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "拣货完成", nil)
}

// ListPickRecords handles pick record list request
// @Summary List pick records
// @Description Get paginated list of pick records with filters
// @Tags Outbound Orders
// @Accept json
// @Produce json
// @Param outboundOrderId query int false "Outbound Order ID filter"
// @Param boxCode query string false "Box code filter (fuzzy)"
// @Param operatorId query int false "Operator ID filter"
// @Param startDate query string false "Start date filter (YYYY-MM-DD)"
// @Param endDate query string false "End date filter (YYYY-MM-DD)"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(10)
// @Success 200 {object} response.Response{data=response.PageData}
// @Failure 401 {object} response.Response
// @Router /api/pick-records [get]
func (h *OutboundOrderHandler) ListPickRecords(c *gin.Context) {
	var req service.PickRecordListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	records, total, err := h.outboundOrderService.ListPickRecords(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取拣货记录列表失败")
		return
	}

	response.SuccessWithPage(c, records, total, req.Page, req.PageSize)
}

// PartialShip handles partial outbound order shipment request
// @Summary Partial ship outbound order
// @Description Ship only the picked items and release unpicked items back to pool
// @Tags Outbound Orders
// @Accept json
// @Produce json
// @Param id path int true "Outbound Order ID"
// @Success 200 {object} response.Response{data=service.PartialShipResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/outbound-orders/{id}/partial-ship [post]
func (h *OutboundOrderHandler) PartialShip(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的出库单ID")
		return
	}

	userID := context.GetUserID(c)
	result, err := h.outboundOrderService.PartialShip(c.Request.Context(), id, userID)
	if err != nil {
		if errors.Is(err, service.ErrOutboundOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.BadRequest(c, 400, err.Error())
		return
	}

	response.SuccessWithMessage(c, result.Message, result)
}
