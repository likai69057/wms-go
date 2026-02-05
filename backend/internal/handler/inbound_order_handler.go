package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	bizerrors "wms/internal/pkg/errors"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// InboundOrderHandler handles inbound order management requests
type InboundOrderHandler struct {
	inboundOrderService *service.InboundOrderService
}

// NewInboundOrderHandler creates a new InboundOrderHandler
func NewInboundOrderHandler() *InboundOrderHandler {
	return &InboundOrderHandler{
		inboundOrderService: service.NewInboundOrderService(),
	}
}

// List handles inbound order list request
// @Summary List inbound orders
// @Description Get paginated list of inbound orders with filters
// @Tags Inbound Orders
// @Accept json
// @Produce json
// @Param orderNo query string false "Order number filter (fuzzy)"
// @Param type query string false "Type filter (production/return)"
// @Param status query string false "Status filter (draft/confirmed)"
// @Param startDate query string false "Start date filter (YYYY-MM-DD)"
// @Param endDate query string false "End date filter (YYYY-MM-DD)"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(10)
// @Success 200 {object} response.Response{data=response.PageData}
// @Failure 401 {object} response.Response
// @Router /api/inbound-orders [get]
func (h *InboundOrderHandler) List(c *gin.Context) {
	var req service.InboundOrderListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	orders, total, err := h.inboundOrderService.List(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取入库单列表失败")
		return
	}

	response.SuccessWithPage(c, orders, total, req.Page, req.PageSize)
}

// Create handles inbound order creation request
// @Summary Create inbound order
// @Description Create a new inbound order with items
// @Tags Inbound Orders
// @Accept json
// @Produce json
// @Param request body service.CreateInboundOrderRequest true "Inbound order creation request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/inbound-orders [post]
func (h *InboundOrderHandler) Create(c *gin.Context) {
	var req service.CreateInboundOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的入库单信息")
		return
	}

	order, err := h.inboundOrderService.Create(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrProductNotFound) {
			response.NotFound(c, "成品不存在")
			return
		}
		if errors.Is(err, service.ErrInboundOrderItemsRequired) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		if errors.Is(err, service.ErrInvalidInboundOrderType) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "创建入库单失败")
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":      order.ID,
		"orderNo": order.OrderNo,
	})
}

// Get handles get inbound order by ID request
// @Summary Get inbound order
// @Description Get inbound order details by ID with items
// @Tags Inbound Orders
// @Accept json
// @Produce json
// @Param id path int true "Inbound Order ID"
// @Success 200 {object} response.Response{data=service.InboundOrderDetailResponse}
// @Failure 404 {object} response.Response
// @Router /api/inbound-orders/{id} [get]
func (h *InboundOrderHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的入库单ID")
		return
	}

	order, err := h.inboundOrderService.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrInboundOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取入库单信息失败")
		return
	}

	response.Success(c, order)
}

// Update handles inbound order update request
// @Summary Update inbound order
// @Description Update inbound order information and items
// @Tags Inbound Orders
// @Accept json
// @Produce json
// @Param id path int true "Inbound Order ID"
// @Param request body service.UpdateInboundOrderRequest true "Inbound order update request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/inbound-orders/{id} [put]
func (h *InboundOrderHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的入库单ID")
		return
	}

	var req service.UpdateInboundOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的入库单信息")
		return
	}

	if err := h.inboundOrderService.Update(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrInboundOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrInboundOrderCannotUpdate) {
			response.Conflict(c, bizerrors.ErrOrderStatusNotAllowed, err.Error())
			return
		}
		if errors.Is(err, service.ErrProductNotFound) {
			response.NotFound(c, "成品不存在")
			return
		}
		if errors.Is(err, service.ErrInboundOrderItemsRequired) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "更新入库单失败")
		return
	}

	response.SuccessWithMessage(c, "更新成功", nil)
}

// Delete handles inbound order deletion request
// @Summary Delete inbound order
// @Description Delete an inbound order (only if draft and no box codes)
// @Tags Inbound Orders
// @Accept json
// @Produce json
// @Param id path int true "Inbound Order ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/inbound-orders/{id} [delete]
func (h *InboundOrderHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的入库单ID")
		return
	}

	if err := h.inboundOrderService.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, service.ErrInboundOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrInboundOrderCannotDelete) {
			response.Conflict(c, bizerrors.ErrOrderStatusNotAllowed, err.Error())
			return
		}
		if errors.Is(err, service.ErrInboundOrderHasBoxCodes) {
			response.Conflict(c, bizerrors.ErrOrderHasOutbound, err.Error())
			return
		}
		response.InternalError(c, "删除入库单失败")
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// Confirm handles inbound order confirmation request
// @Summary Confirm inbound order
// @Description Confirm an inbound order and generate box codes
// @Tags Inbound Orders
// @Accept json
// @Produce json
// @Param id path int true "Inbound Order ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /api/inbound-orders/{id}/confirm [post]
func (h *InboundOrderHandler) Confirm(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的入库单ID")
		return
	}

	result, err := h.inboundOrderService.Confirm(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrInboundOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrInboundOrderAlreadyConfirmed) {
			response.Conflict(c, bizerrors.ErrOrderStatusNotAllowed, err.Error())
			return
		}
		if errors.Is(err, service.ErrInboundOrderItemsRequired) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		if errors.Is(err, service.ErrProductNotFound) {
			response.NotFound(c, "成品不存在")
			return
		}
		response.InternalError(c, "确认入库单失败")
		return
	}

	response.SuccessWithMessage(c, "确认成功，已生成箱码", gin.H{
		"boxCodes": result.BoxCodes,
	})
}

// CreateReturnInbound handles return inbound order creation request
// @Summary Create return inbound order
// @Description Create a new return inbound order with items (Requirements 6.2.1-6.2.6)
// @Tags Inbound Orders
// @Accept json
// @Produce json
// @Param request body service.CreateReturnInboundRequest true "Return inbound order creation request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/inbound-orders/return [post]
func (h *InboundOrderHandler) CreateReturnInbound(c *gin.Context) {
	var req service.CreateReturnInboundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的退货入库单信息")
		return
	}

	order, err := h.inboundOrderService.CreateReturnInbound(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrProductNotFound) {
			response.NotFound(c, "成品不存在")
			return
		}
		if errors.Is(err, service.ErrInboundOrderItemsRequired) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		if errors.Is(err, service.ErrReturnOrderNoRequired) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		if errors.Is(err, service.ErrReturnReasonRequired) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "创建退货入库单失败")
		return
	}

	response.SuccessWithMessage(c, "创建成功", gin.H{
		"id":      order.ID,
		"orderNo": order.OrderNo,
	})
}

// ListReturnInbound handles return inbound order list request
// @Summary List return inbound orders
// @Description Get paginated list of return inbound orders with filters (Requirement 6.2.6)
// @Tags Inbound Orders
// @Accept json
// @Produce json
// @Param orderNo query string false "Order number filter (fuzzy)"
// @Param relatedOrderNo query string false "Related order number filter (fuzzy)"
// @Param status query string false "Status filter (draft/confirmed)"
// @Param startDate query string false "Start date filter (YYYY-MM-DD)"
// @Param endDate query string false "End date filter (YYYY-MM-DD)"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(10)
// @Success 200 {object} response.Response{data=response.PageData}
// @Failure 401 {object} response.Response
// @Router /api/inbound-orders/return [get]
func (h *InboundOrderHandler) ListReturnInbound(c *gin.Context) {
	var req service.ReturnInboundListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	orders, total, err := h.inboundOrderService.ListReturnInbound(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取退货入库单列表失败")
		return
	}

	response.SuccessWithPage(c, orders, total, req.Page, req.PageSize)
}

// GetOriginalBoxCodeInfo handles get original box code info request for return inbound
// @Summary Get original box code info
// @Description Get original box code info for return inbound (Requirement 6.2.2)
// @Tags Inbound Orders
// @Accept json
// @Produce json
// @Param code path string true "Box code"
// @Success 200 {object} response.Response{data=service.OriginalBoxCodeInfo}
// @Failure 404 {object} response.Response
// @Router /api/inbound-orders/return/box-code/{code} [get]
func (h *InboundOrderHandler) GetOriginalBoxCodeInfo(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		response.BadRequest(c, 400, "箱码不能为空")
		return
	}

	info, err := h.inboundOrderService.GetOriginalBoxCodeInfo(c.Request.Context(), code)
	if err != nil {
		if errors.Is(err, service.ErrOriginalBoxCodeNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrProductNotFound) {
			response.NotFound(c, "成品不存在")
			return
		}
		response.InternalError(c, "获取箱码信息失败")
		return
	}

	response.Success(c, info)
}

// GetBoxCodes handles get box codes by inbound order ID request
// @Summary Get box codes
// @Description Get box codes list by inbound order ID
// @Tags Inbound Orders
// @Accept json
// @Produce json
// @Param id path int true "Inbound Order ID"
// @Success 200 {object} response.Response{data=[]service.BoxCodeResponse}
// @Failure 404 {object} response.Response
// @Router /api/inbound-orders/{id}/box-codes [get]
func (h *InboundOrderHandler) GetBoxCodes(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的入库单ID")
		return
	}

	boxCodes, err := h.inboundOrderService.GetBoxCodesByInboundOrderID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrInboundOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取箱码列表失败")
		return
	}

	response.Success(c, boxCodes)
}
