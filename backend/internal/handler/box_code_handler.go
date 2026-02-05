package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	ctxpkg "wms/internal/pkg/context"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// BoxCodeHandler handles box code management requests
type BoxCodeHandler struct {
	boxCodeService              *service.BoxCodeService
	inventoryReservationService *service.InventoryReservationService
}

// NewBoxCodeHandler creates a new BoxCodeHandler
func NewBoxCodeHandler() *BoxCodeHandler {
	return &BoxCodeHandler{
		boxCodeService:              service.NewBoxCodeService(),
		inventoryReservationService: service.NewInventoryReservationService(),
	}
}

// GetByCode handles get box code by code string request
// @Summary Get box code by code
// @Description Get box code details by code string
// @Tags Box Codes
// @Accept json
// @Produce json
// @Param code path string true "Box Code"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/box-codes/{code} [get]
func (h *BoxCodeHandler) GetByCode(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		response.BadRequest(c, 400, "箱码不能为空")
		return
	}

	boxCode, err := h.boxCodeService.GetByCode(c.Request.Context(), code)
	if err != nil {
		if errors.Is(err, service.ErrBoxCodeNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取箱码信息失败")
		return
	}

	response.Success(c, boxCode)
}

// GetLabelData handles get box code label data request
// @Summary Get box code label data
// @Description Get box code label data for printing
// @Tags Box Codes
// @Accept json
// @Produce json
// @Param code path string true "Box Code"
// @Success 200 {object} response.Response{data=service.BoxCodeLabelData}
// @Failure 404 {object} response.Response
// @Router /api/box-codes/{code}/label [get]
func (h *BoxCodeHandler) GetLabelData(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		response.BadRequest(c, 400, "箱码不能为空")
		return
	}

	labelData, err := h.boxCodeService.GetBoxCodeLabelDataByCode(c.Request.Context(), code)
	if err != nil {
		if errors.Is(err, service.ErrBoxCodeNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取箱码标签数据失败")
		return
	}

	response.Success(c, labelData)
}

// GetBatchLabelData handles get batch box code label data request
// @Summary Get batch box code label data
// @Description Get box code label data for all box codes in an inbound order
// @Tags Box Codes
// @Accept json
// @Produce json
// @Param inboundOrderId query int true "Inbound Order ID"
// @Success 200 {object} response.Response{data=[]service.BoxCodeLabelData}
// @Failure 400 {object} response.Response
// @Router /api/box-codes/batch-labels [get]
func (h *BoxCodeHandler) GetBatchLabelData(c *gin.Context) {
	inboundOrderIDStr := c.Query("inboundOrderId")
	if inboundOrderIDStr == "" {
		response.BadRequest(c, 400, "入库单ID不能为空")
		return
	}

	inboundOrderID, err := strconv.ParseUint(inboundOrderIDStr, 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的入库单ID")
		return
	}

	labelData, err := h.boxCodeService.GetBatchBoxCodeLabelData(c.Request.Context(), inboundOrderID)
	if err != nil {
		response.InternalError(c, "获取箱码标签数据失败")
		return
	}

	response.Success(c, labelData)
}

// ListPreAllocated handles list pre-allocated box codes request
// @Summary List pre-allocated box codes
// @Description Get a paginated list of pre-allocated box codes
// @Tags Box Codes
// @Accept json
// @Produce json
// @Param salesOrderId query int false "Sales Order ID"
// @Param salesOrderItemId query int false "Sales Order Item ID"
// @Param productId query int false "Product ID"
// @Param status query string false "Box Code Status"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(10)
// @Success 200 {object} response.Response{data=[]service.PreAllocatedBoxCodeResponse}
// @Failure 400 {object} response.Response
// @Router /api/box-codes/pre-allocated [get]
func (h *BoxCodeHandler) ListPreAllocated(c *gin.Context) {
	var req service.PreAllocatedBoxCodeListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误: "+err.Error())
		return
	}

	boxCodes, total, err := h.boxCodeService.ListPreAllocated(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取预分配箱码列表失败")
		return
	}

	response.SuccessWithTotal(c, boxCodes, total)
}

// CancelPreAllocation handles cancel pre-allocation request
// @Summary Cancel pre-allocation
// @Description Cancel the pre-allocation status of a box code
// @Tags Box Codes
// @Accept json
// @Produce json
// @Param code path string true "Box Code"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/box-codes/{code}/cancel-pre-allocate [put]
func (h *BoxCodeHandler) CancelPreAllocation(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		response.BadRequest(c, 400, "箱码不能为空")
		return
	}

	err := h.boxCodeService.CancelPreAllocation(c.Request.Context(), code)
	if err != nil {
		if errors.Is(err, service.ErrBoxCodeNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrBoxCodeNotPreAllocated) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		if errors.Is(err, service.ErrBoxCodeAlreadyShipped) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "取消预分配失败")
		return
	}

	response.Success(c, nil)
}

// GetAvailableBatchNumbers handles get available batch numbers request
// @Summary Get available batch numbers
// @Description Get available batch numbers for a product that have stock
// @Tags Box Codes
// @Accept json
// @Produce json
// @Param productId query int true "Product ID"
// @Success 200 {object} response.Response{data=[]string}
// @Failure 400 {object} response.Response
// @Router /api/box-codes/available-batches [get]
func (h *BoxCodeHandler) GetAvailableBatchNumbers(c *gin.Context) {
	productIDStr := c.Query("productId")
	if productIDStr == "" {
		response.BadRequest(c, 400, "产品ID不能为空")
		return
	}

	productID, err := strconv.ParseUint(productIDStr, 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的产品ID")
		return
	}

	batchNumbers, err := h.boxCodeService.GetAvailableBatchNumbers(c.Request.Context(), productID)
	if err != nil {
		response.InternalError(c, "获取可用批次号失败")
		return
	}

	response.Success(c, batchNumbers)
}

// GetAvailableStock handles get available stock request
// @Summary Get available stock for a product
// @Description Get available stock quantity for a product (on_shelf, not frozen, good quality, not expired)
// @Tags Box Codes
// @Accept json
// @Produce json
// @Param productId query int true "Product ID"
// @Success 200 {object} response.Response{data=int}
// @Failure 400 {object} response.Response
// @Router /api/box-codes/available-stock [get]
func (h *BoxCodeHandler) GetAvailableStock(c *gin.Context) {
	productIDStr := c.Query("productId")
	if productIDStr == "" {
		response.BadRequest(c, 400, "产品ID不能为空")
		return
	}

	productID, err := strconv.ParseUint(productIDStr, 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的产品ID")
		return
	}

	stock, err := h.boxCodeService.GetAvailableStock(c.Request.Context(), productID)
	if err != nil {
		response.InternalError(c, "获取可用库存失败")
		return
	}

	response.Success(c, stock)
}

// GetLatestPreAllocatedBatch handles get latest pre-allocated batch request
// @Summary Get latest pre-allocated batch
// @Description Get the latest batch of pre-allocated box codes for batch inbound
// @Tags Box Codes
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=service.LatestPreAllocatedBatchResponse}
// @Router /api/box-codes/latest-pre-allocated-batch [get]
func (h *BoxCodeHandler) GetLatestPreAllocatedBatch(c *gin.Context) {
	// 从context中获取当前用户ID
	userID := ctxpkg.GetUserID(c.Request.Context())
	if userID == 0 {
		response.BadRequest(c, 401, "未登录或登录已过期")
		return
	}

	result, err := h.boxCodeService.GetLatestPreAllocatedBatch(c.Request.Context(), userID)
	if err != nil {
		response.InternalError(c, "获取最近预分配批次失败")
		return
	}

	if result == nil {
		response.Success(c, nil)
		return
	}

	response.Success(c, result)
}

// ListOnShelfBoxCodes handles list on-shelf box codes request
// @Summary List on-shelf box codes
// @Description Get a paginated list of on-shelf box codes for reprinting labels
// @Tags Box Codes
// @Accept json
// @Produce json
// @Param productCode query string false "Product Code (exact match)"
// @Param productId query int false "Product ID"
// @Param batchNo query string false "Batch Number"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(20)
// @Success 200 {object} response.Response{data=[]service.OnShelfBoxCodeResponse}
// @Failure 400 {object} response.Response
// @Router /api/box-codes/on-shelf [get]
func (h *BoxCodeHandler) ListOnShelfBoxCodes(c *gin.Context) {
	var req service.OnShelfBoxCodeListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误: "+err.Error())
		return
	}

	boxCodes, total, err := h.boxCodeService.ListOnShelfBoxCodes(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取已上架箱码列表失败")
		return
	}

	response.SuccessWithTotal(c, boxCodes, total)
}

// GetBatchLabelDataByCodes handles get batch label data by codes request
// @Summary Get batch label data by codes
// @Description Get label data for multiple box codes for reprinting
// @Tags Box Codes
// @Accept json
// @Produce json
// @Param codes body []string true "Box Codes"
// @Success 200 {object} response.Response{data=[]service.BoxCodeLabelData}
// @Failure 400 {object} response.Response
// @Router /api/box-codes/batch-label-data [post]
func (h *BoxCodeHandler) GetBatchLabelDataByCodes(c *gin.Context) {
	var req struct {
		Codes []string `json:"codes" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "参数错误: "+err.Error())
		return
	}

	if len(req.Codes) == 0 {
		response.BadRequest(c, 400, "箱码列表不能为空")
		return
	}

	labelData, err := h.boxCodeService.GetBatchLabelDataByCodes(c.Request.Context(), req.Codes)
	if err != nil {
		response.InternalError(c, "获取箱码标签数据失败")
		return
	}

	response.Success(c, labelData)
}

// GetPreAllocationStockInfo handles get pre-allocation stock info request
// @Summary Get pre-allocation stock info for an order item
// @Description Get stock info for pre-allocation label printing (available stock considering reservations)
// @Tags Box Codes
// @Accept json
// @Produce json
// @Param itemId query int true "Sales Order Item ID"
// @Success 200 {object} response.Response{data=service.PreAllocationStockInfo}
// @Failure 400 {object} response.Response
// @Router /api/box-codes/pre-allocation-stock-info [get]
func (h *BoxCodeHandler) GetPreAllocationStockInfo(c *gin.Context) {
	itemIDStr := c.Query("itemId")
	if itemIDStr == "" {
		response.BadRequest(c, 400, "订单明细ID不能为空")
		return
	}

	itemID, err := strconv.ParseUint(itemIDStr, 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的订单明细ID")
		return
	}

	info, err := h.inventoryReservationService.GetPreAllocationStockInfo(c.Request.Context(), itemID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, info)
}
