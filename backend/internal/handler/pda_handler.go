package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	"wms/internal/pkg/response"
	"wms/internal/service"
)

// PDAHandler handles PDA related requests
type PDAHandler struct {
	pdaService *service.PDAService
}

// NewPDAHandler creates a new PDAHandler
func NewPDAHandler() *PDAHandler {
	return &PDAHandler{
		pdaService: service.NewPDAService(),
	}
}

// ScanLocation handles scanning a location barcode
// @Summary Scan location barcode
// @Description Scan a location barcode and return location info
// @Tags PDA
// @Accept json
// @Produce json
// @Param request body service.ScanLocationRequest true "Scan location request"
// @Success 200 {object} response.Response{data=service.ScanLocationResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/pda/scan-location [post]
func (h *PDAHandler) ScanLocation(c *gin.Context) {
	var req service.ScanLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请求参数错误: "+err.Error())
		return
	}

	result, err := h.pdaService.ScanLocation(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrLocationNotFound) {
			response.NotFound(c, "库位不存在")
			return
		}
		if errors.Is(err, service.ErrLocationDisabled) {
			response.BadRequest(c, 10006, err.Error())
			return
		}
		response.InternalError(c, "扫描库位失败")
		return
	}

	response.Success(c, result)
}

// Putaway handles the putaway operation
// @Summary Putaway box code
// @Description Scan a box code and put it on shelf at the specified location
// @Tags PDA
// @Accept json
// @Produce json
// @Param request body service.PutawayRequest true "Putaway request"
// @Success 200 {object} response.Response{data=service.PutawayResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/pda/putaway [post]
func (h *PDAHandler) Putaway(c *gin.Context) {
	var req service.PutawayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请求参数错误: "+err.Error())
		return
	}

	result, err := h.pdaService.Putaway(c.Request.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrBoxCodeNotFound):
			response.NotFound(c, "箱码不存在")
		case errors.Is(err, service.ErrBoxCodeAlreadyOnShelf):
			response.BadRequest(c, 20002, err.Error())
		case errors.Is(err, service.ErrBoxCodeNotPendingPutaway):
			response.BadRequest(c, 20007, err.Error())
		case errors.Is(err, service.ErrLocationNotFound):
			response.NotFound(c, "库位不存在")
		case errors.Is(err, service.ErrLocationDisabled):
			response.BadRequest(c, 10006, err.Error())
		default:
			response.InternalError(c, "上架失败: "+err.Error())
		}
		return
	}

	response.Success(c, result)
}

// GetLocationPutawayStats handles getting location putaway statistics
// @Summary Get location putaway stats
// @Description Get the putaway statistics for a location
// @Tags PDA
// @Accept json
// @Produce json
// @Param locationId query int true "Location ID"
// @Success 200 {object} response.Response{data=service.LocationPutawayStatsResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/pda/putaway/stats [get]
func (h *PDAHandler) GetLocationPutawayStats(c *gin.Context) {
	locationIDStr := c.Query("locationId")
	if locationIDStr == "" {
		response.BadRequest(c, 400, "库位ID不能为空")
		return
	}

	locationID, err := strconv.ParseUint(locationIDStr, 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的库位ID")
		return
	}

	result, err := h.pdaService.GetLocationPutawayStats(c.Request.Context(), locationID)
	if err != nil {
		if errors.Is(err, service.ErrLocationNotFound) {
			response.NotFound(c, "库位不存在")
			return
		}
		response.InternalError(c, "获取统计信息失败")
		return
	}

	response.Success(c, result)
}

// ScanBoxCode handles scanning a box code
// @Summary Scan box code
// @Description Scan a box code and return its details
// @Tags PDA
// @Accept json
// @Produce json
// @Param request body service.ScanBoxCodeRequest true "Scan box code request"
// @Success 200 {object} response.Response{data=service.ScanBoxCodeResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/pda/scan-box-code [post]
func (h *PDAHandler) ScanBoxCode(c *gin.Context) {
	var req service.ScanBoxCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请求参数错误: "+err.Error())
		return
	}

	result, err := h.pdaService.ScanBoxCode(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrBoxCodeNotFound) {
			response.NotFound(c, "箱码不存在")
			return
		}
		response.InternalError(c, "扫描箱码失败")
		return
	}

	response.Success(c, result)
}

// DirectShip handles the direct ship operation for pre-allocated box codes
// @Summary Direct ship pre-allocated box code
// @Description Scan a pre-allocated box code and perform direct ship (auto-create inbound and outbound orders)
// @Tags PDA
// @Accept json
// @Produce json
// @Param request body service.DirectShipRequest true "Direct ship request"
// @Success 200 {object} response.Response{data=service.DirectShipResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/pda/direct-ship [post]
func (h *PDAHandler) DirectShip(c *gin.Context) {
	var req service.DirectShipRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请求参数错误: "+err.Error())
		return
	}

	result, err := h.pdaService.DirectShip(c.Request.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrBoxCodeNotFound):
			response.NotFound(c, "箱码不存在")
		case errors.Is(err, service.ErrBoxCodeNotPreAllocated):
			response.BadRequest(c, 20008, err.Error())
		case errors.Is(err, service.ErrSalesOrderNotFound):
			response.NotFound(c, "销售订单不存在")
		case errors.Is(err, service.ErrSalesOrderItemNotFound):
			response.NotFound(c, "销售订单明细不存在")
		case errors.Is(err, service.ErrSalesOrderCancelled):
			response.BadRequest(c, 30002, err.Error())
		case errors.Is(err, service.ErrSalesOrderCompleted):
			response.BadRequest(c, 30002, err.Error())
		default:
			response.InternalError(c, "直发出库失败: "+err.Error())
		}
		return
	}

	response.Success(c, result)
}

// BatchPutaway handles the batch putaway operation
// @Summary Batch putaway box codes
// @Description Put multiple box codes on shelf at the specified location
// @Tags PDA
// @Accept json
// @Produce json
// @Param request body service.BatchPutawayRequest true "Batch putaway request"
// @Success 200 {object} response.Response{data=service.BatchPutawayResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/pda/putaway/batch [post]
func (h *PDAHandler) BatchPutaway(c *gin.Context) {
	var req service.BatchPutawayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请求参数错误: "+err.Error())
		return
	}

	result, err := h.pdaService.BatchPutaway(c.Request.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrLocationNotFound):
			response.NotFound(c, "库位不存在")
		case errors.Is(err, service.ErrLocationDisabled):
			response.BadRequest(c, 10006, err.Error())
		default:
			response.InternalError(c, "批量上架失败: "+err.Error())
		}
		return
	}

	response.Success(c, result)
}

// Pick handles the pick operation for outbound orders
// @Summary Pick box code for outbound order
// @Description Scan a box code and pick it for an outbound order
// @Tags PDA
// @Accept json
// @Produce json
// @Param request body service.PickRequest true "Pick request"
// @Success 200 {object} response.Response{data=service.PickResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/pda/outbound/pick [post]
func (h *PDAHandler) Pick(c *gin.Context) {
	var req service.PickRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请求参数错误: "+err.Error())
		return
	}

	result, err := h.pdaService.Pick(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrBoxCodeNotFound) {
			response.NotFound(c, "箱码不存在")
			return
		}
		response.BadRequest(c, 400, err.Error())
		return
	}

	response.Success(c, result)
}

// CancelPick handles the cancel pick operation
// @Summary Cancel pick record
// @Description Cancel a pick record and restore the box code
// @Tags PDA
// @Accept json
// @Produce json
// @Param request body service.CancelPickRequest true "Cancel pick request"
// @Success 200 {object} response.Response{data=service.CancelPickResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/pda/outbound/pick/cancel [post]
func (h *PDAHandler) CancelPick(c *gin.Context) {
	var req service.CancelPickRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请求参数错误: "+err.Error())
		return
	}

	result, err := h.pdaService.CancelPick(c.Request.Context(), &req)
	if err != nil {
		response.BadRequest(c, 400, err.Error())
		return
	}

	response.Success(c, result)
}

// WavePick handles the wave pick operation
// @Summary Pick box code for wave
// @Description Scan a box code and pick it for a wave
// @Tags PDA
// @Accept json
// @Produce json
// @Param request body service.WavePickRequest true "Wave pick request"
// @Success 200 {object} response.Response{data=service.WavePickResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/pda/wave/pick [post]
func (h *PDAHandler) WavePick(c *gin.Context) {
	var req service.WavePickRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请求参数错误: "+err.Error())
		return
	}

	result, err := h.pdaService.WavePick(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrBoxCodeNotFound) {
			response.NotFound(c, "箱码不存在")
			return
		}
		response.BadRequest(c, 400, err.Error())
		return
	}

	response.Success(c, result)
}

// Split handles the split box operation
// @Summary Split box code
// @Description Split a box code into two, creating a new box with the split quantity
// @Tags PDA
// @Accept json
// @Produce json
// @Param request body service.SplitRequest true "Split request"
// @Success 200 {object} response.Response{data=service.SplitResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/pda/split [post]
func (h *PDAHandler) Split(c *gin.Context) {
	var req service.SplitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请求参数错误: "+err.Error())
		return
	}

	result, err := h.pdaService.Split(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrBoxCodeNotFound) {
			response.NotFound(c, "箱码不存在")
			return
		}
		response.BadRequest(c, 400, err.Error())
		return
	}

	response.Success(c, result)
}
