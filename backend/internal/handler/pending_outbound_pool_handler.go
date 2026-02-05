package handler

import (
	"github.com/gin-gonic/gin"

	"wms/internal/pkg/response"
	"wms/internal/service"
)

// PendingOutboundPoolHandler handles pending outbound pool requests
type PendingOutboundPoolHandler struct {
	poolService *service.PendingOutboundPoolService
}

// NewPendingOutboundPoolHandler creates a new PendingOutboundPoolHandler
func NewPendingOutboundPoolHandler() *PendingOutboundPoolHandler {
	return &PendingOutboundPoolHandler{
		poolService: service.NewPendingOutboundPoolService(),
	}
}

// List returns the pending outbound pool items
// @Summary Get pending outbound pool
// @Tags PendingOutboundPool
// @Accept json
// @Produce json
// @Param customerId query int false "Customer ID"
// @Param productId query int false "Product ID"
// @Param deliveryStart query string false "Delivery start date"
// @Param deliveryEnd query string false "Delivery end date"
// @Param stockStatus query string false "Stock status: all, sufficient, insufficient"
// @Param page query int false "Page number"
// @Param pageSize query int false "Page size"
// @Success 200 {object} response.Response
// @Router /api/v1/pending-outbound-pool [get]
func (h *PendingOutboundPoolHandler) List(c *gin.Context) {
	var req service.PoolListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误: "+err.Error())
		return
	}

	items, total, err := h.poolService.GetPoolItems(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "查询失败: "+err.Error())
		return
	}

	response.SuccessWithPage(c, items, total, req.Page, req.PageSize)
}

// Summary returns the summary of pending outbound pool
// @Summary Get pending outbound pool summary
// @Tags PendingOutboundPool
// @Accept json
// @Produce json
// @Param customerId query int false "Customer ID"
// @Param productId query int false "Product ID"
// @Param deliveryStart query string false "Delivery start date"
// @Param deliveryEnd query string false "Delivery end date"
// @Success 200 {object} response.Response
// @Router /api/v1/pending-outbound-pool/summary [get]
func (h *PendingOutboundPoolHandler) Summary(c *gin.Context) {
	var req service.PoolListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误: "+err.Error())
		return
	}

	summary, err := h.poolService.GetPoolSummary(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "查询失败: "+err.Error())
		return
	}

	response.Success(c, summary)
}
