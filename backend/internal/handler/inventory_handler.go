package handler

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"

	"wms/internal/pkg/context"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// InventoryHandler handles inventory management requests
type InventoryHandler struct {
	inventoryService    *service.InventoryService
	scrapService        *service.ScrapService
	transferService     *service.TransferService
	boxCodeTraceService *service.BoxCodeTraceService
	warningService      *service.WarningService
}

// NewInventoryHandler creates a new InventoryHandler
func NewInventoryHandler() *InventoryHandler {
	return &InventoryHandler{
		inventoryService:    service.NewInventoryService(),
		scrapService:        service.NewScrapService(),
		transferService:     service.NewTransferService(),
		boxCodeTraceService: service.NewBoxCodeTraceService(),
		warningService:      service.NewWarningService(),
	}
}

// ==================== 库存查询 API (10.1) ====================

// QueryStock handles stock query request
// @Summary Query stock
// @Description Get paginated list of stock with multi-dimensional filters
// @Tags Inventory
// @Accept json
// @Produce json
// @Param productCode query string false "Product code filter (fuzzy)"
// @Param productName query string false "Product name filter (fuzzy)"
// @Param warehouseId query int false "Warehouse ID filter"
// @Param locationId query int false "Location ID filter"
// @Param batchNo query string false "Batch number filter"
// @Param qualityStatus query string false "Quality status filter"
// @Param status query string false "Box code status filter"
// @Param isFrozen query int false "Is frozen filter (0/1)"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(20)
// @Success 200 {object} response.Response{data=service.StockQueryResponse}
// @Failure 401 {object} response.Response
// @Router /api/v1/inventory/stock [get]
func (h *InventoryHandler) QueryStock(c *gin.Context) {
	var req service.InventoryStockQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	result, err := h.inventoryService.QueryStock(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "查询库存失败: "+err.Error())
		return
	}

	response.Success(c, result)
}

// ExportStock handles stock export request
// @Summary Export stock to Excel
// @Description Export stock data to Excel file
// @Tags Inventory
// @Accept json
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param productCode query string false "Product code filter (fuzzy)"
// @Param productName query string false "Product name filter (fuzzy)"
// @Param warehouseId query int false "Warehouse ID filter"
// @Param locationId query int false "Location ID filter"
// @Param qualityStatus query string false "Quality status filter"
// @Param status query string false "Box code status filter"
// @Param isFrozen query int false "Is frozen filter (0/1)"
// @Param includeZeroStock query bool false "Include zero stock products"
// @Success 200 {file} file
// @Failure 401 {object} response.Response
// @Router /api/v1/inventory/stock/export [get]
func (h *InventoryHandler) ExportStock(c *gin.Context) {
	var req service.InventoryStockQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	f, err := h.inventoryService.ExportStock(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "导出库存失败: "+err.Error())
		return
	}

	// 设置响应头
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=stock_export.xlsx")

	// 写入响应
	if err := f.Write(c.Writer); err != nil {
		response.InternalError(c, "写入文件失败: "+err.Error())
		return
	}
}

// GetBoxCodeDetail handles box code detail request
// @Summary Get box code detail
// @Description Get detailed information of a box code
// @Tags Inventory
// @Accept json
// @Produce json
// @Param code path string true "Box code"
// @Success 200 {object} response.Response{data=service.BoxCodeDetailResponse}
// @Failure 404 {object} response.Response
// @Router /api/v1/inventory/box/{code} [get]
func (h *InventoryHandler) GetBoxCodeDetail(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		response.BadRequest(c, 400, "箱码不能为空")
		return
	}

	result, err := h.inventoryService.GetBoxCodeDetail(c.Request.Context(), code)
	if err != nil {
		if errors.Is(err, service.ErrBoxCodeNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取箱码详情失败: "+err.Error())
		return
	}

	response.Success(c, result)
}

// GetLocationBoxCodes handles location box codes list request
// @Summary Get location box codes
// @Description Get list of box codes in a location
// @Tags Inventory
// @Accept json
// @Produce json
// @Param locationId query int true "Location ID"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(20)
// @Success 200 {object} response.Response{data=response.PageData}
// @Failure 400 {object} response.Response
// @Router /api/v1/inventory/location/box-codes [get]
func (h *InventoryHandler) GetLocationBoxCodes(c *gin.Context) {
	var req service.LocationBoxCodesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "请指定库位ID")
		return
	}

	list, total, err := h.inventoryService.GetLocationBoxCodes(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取库位箱码列表失败: "+err.Error())
		return
	}

	response.SuccessWithPage(c, list, total, req.Page, req.PageSize)
}

// GetProductBoxCodes handles product box codes list request
// @Summary Get product box codes
// @Description Get list of box codes for a product
// @Tags Inventory
// @Accept json
// @Produce json
// @Param productId query int true "Product ID"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(20)
// @Success 200 {object} response.Response{data=response.PageData}
// @Failure 400 {object} response.Response
// @Router /api/v1/inventory/product/box-codes [get]
func (h *InventoryHandler) GetProductBoxCodes(c *gin.Context) {
	var req service.ProductBoxCodesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "请指定产品ID")
		return
	}

	list, total, err := h.inventoryService.GetProductBoxCodes(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取产品箱码列表失败: "+err.Error())
		return
	}

	response.SuccessWithPage(c, list, total, req.Page, req.PageSize)
}

// ==================== 效期管理 API (10.2) ====================

// GetExpiryWarning handles expiry warning query request
// @Summary Get expiry warning list
// @Description Get list of box codes that are about to expire
// @Tags Inventory
// @Accept json
// @Produce json
// @Param warningDays query int false "Warning days" default(30)
// @Param minDays query int false "Minimum days to expiry"
// @Param maxDays query int false "Maximum days to expiry"
// @Param productId query int false "Product ID filter"
// @Param warehouseId query int false "Warehouse ID filter"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(20)
// @Success 200 {object} response.Response{data=service.ExpiryListResponse}
// @Failure 401 {object} response.Response
// @Router /api/v1/inventory/expiry/warning [get]
func (h *InventoryHandler) GetExpiryWarning(c *gin.Context) {
	var req service.InventoryExpiryQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	result, err := h.inventoryService.GetExpiryWarning(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "查询临期成品失败: "+err.Error())
		return
	}

	response.Success(c, result)
}

// GetExpiredList handles expired list query request
// @Summary Get expired list
// @Description Get list of box codes that have expired
// @Tags Inventory
// @Accept json
// @Produce json
// @Param productId query int false "Product ID filter"
// @Param warehouseId query int false "Warehouse ID filter"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(20)
// @Success 200 {object} response.Response{data=service.ExpiryListResponse}
// @Failure 401 {object} response.Response
// @Router /api/v1/inventory/expiry/expired [get]
func (h *InventoryHandler) GetExpiredList(c *gin.Context) {
	var req service.InventoryExpiryQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	result, err := h.inventoryService.GetExpiredList(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "查询过期成品失败: "+err.Error())
		return
	}

	response.Success(c, result)
}

// ==================== 冻结/解冻 API (10.3) ====================

// FreezeBoxCodes handles freeze box codes request
// @Summary Freeze box codes
// @Description Freeze one or more box codes
// @Tags Inventory
// @Accept json
// @Produce json
// @Param request body service.InventoryFreezeRequest true "Freeze request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/v1/inventory/freeze [post]
func (h *InventoryHandler) FreezeBoxCodes(c *gin.Context) {
	var req service.InventoryFreezeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的冻结信息")
		return
	}

	// Set operator info from context
	req.OperatorID = context.GetUserID(c)
	req.OperatorName = context.GetUsername(c)

	if err := h.inventoryService.FreezeBoxCodes(c.Request.Context(), &req); err != nil {
		if errors.Is(err, service.ErrBoxCodesRequired) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		if errors.Is(err, service.ErrFreezeReasonRequired) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		if errors.Is(err, service.ErrBoxCodeAlreadyFrozen) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "冻结失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "冻结成功", nil)
}

// UnfreezeBoxCodes handles unfreeze box codes request
// @Summary Unfreeze box codes
// @Description Unfreeze one or more box codes
// @Tags Inventory
// @Accept json
// @Produce json
// @Param request body service.InventoryUnfreezeRequest true "Unfreeze request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/v1/inventory/unfreeze [post]
func (h *InventoryHandler) UnfreezeBoxCodes(c *gin.Context) {
	var req service.InventoryUnfreezeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的解冻信息")
		return
	}

	// Set operator info from context
	req.OperatorID = context.GetUserID(c)
	req.OperatorName = context.GetUsername(c)

	if err := h.inventoryService.UnfreezeBoxCodes(c.Request.Context(), &req); err != nil {
		if errors.Is(err, service.ErrBoxCodesRequired) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		if errors.Is(err, service.ErrBoxCodeNotFrozen) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "解冻失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "解冻成功", nil)
}

// GetFreezeHistory handles freeze history query request
// @Summary Get freeze history
// @Description Get freeze/unfreeze history of a box code
// @Tags Inventory
// @Accept json
// @Produce json
// @Param code path string true "Box code"
// @Success 200 {object} response.Response{data=[]model.FreezeRecord}
// @Failure 400 {object} response.Response
// @Router /api/v1/inventory/freeze/history/{code} [get]
func (h *InventoryHandler) GetFreezeHistory(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		response.BadRequest(c, 400, "箱码不能为空")
		return
	}

	records, err := h.inventoryService.GetFreezeHistory(c.Request.Context(), code)
	if err != nil {
		response.InternalError(c, "获取冻结历史失败: "+err.Error())
		return
	}

	response.Success(c, records)
}

// ==================== 质量状态 API (10.4) ====================

// UpdateQualityStatus handles quality status update request
// @Summary Update quality status
// @Description Update quality status of one or more box codes
// @Tags Inventory
// @Accept json
// @Produce json
// @Param request body service.InventoryQualityStatusRequest true "Quality status update request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/v1/inventory/quality-status [post]
func (h *InventoryHandler) UpdateQualityStatus(c *gin.Context) {
	var req service.InventoryQualityStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的质量状态信息")
		return
	}

	// Set operator info from context
	req.OperatorID = context.GetUserID(c)
	req.OperatorName = context.GetUsername(c)

	if err := h.inventoryService.UpdateQualityStatus(c.Request.Context(), &req); err != nil {
		if errors.Is(err, service.ErrBoxCodesRequired) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		if errors.Is(err, service.ErrQualityReasonRequired) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		if errors.Is(err, service.ErrInvalidQualityStatus) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "修改质量状态失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "修改成功", nil)
}

// GetQualityChangeHistory handles quality change history query request
// @Summary Get quality change history
// @Description Get quality status change history of a box code
// @Tags Inventory
// @Accept json
// @Produce json
// @Param code path string true "Box code"
// @Success 200 {object} response.Response{data=[]model.QualityChangeRecord}
// @Failure 400 {object} response.Response
// @Router /api/v1/inventory/quality-status/history/{code} [get]
func (h *InventoryHandler) GetQualityChangeHistory(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		response.BadRequest(c, 400, "箱码不能为空")
		return
	}

	records, err := h.inventoryService.GetQualityChangeHistory(c.Request.Context(), code)
	if err != nil {
		response.InternalError(c, "获取质量变更历史失败: "+err.Error())
		return
	}

	response.Success(c, records)
}

// ==================== 拆箱 API (10.5) ====================

// SplitBoxCode handles box code split request
// @Summary Split box code
// @Description Split a box code into a new box code with specified quantity
// @Tags Inventory
// @Accept json
// @Produce json
// @Param request body service.InventorySplitRequest true "Split request"
// @Success 200 {object} response.Response{data=service.InventorySplitResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/inventory/split [post]
func (h *InventoryHandler) SplitBoxCode(c *gin.Context) {
	var req service.InventorySplitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的拆箱信息")
		return
	}

	// Set operator info from context
	req.OperatorID = context.GetUserID(c)
	req.OperatorName = context.GetUsername(c)

	result, err := h.inventoryService.SplitBoxCode(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrBoxCodeNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrSplitQuantityInvalid) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		if errors.Is(err, service.ErrSplitQuantityExceedsStock) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		if errors.Is(err, service.ErrBoxCodeScrapped) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		if errors.Is(err, service.ErrBoxCodePicked) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "拆箱失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "拆箱成功", result)
}

// ==================== 报损管理 API (10.6) ====================

// CreateScrapOrder handles scrap order creation request
// @Summary Create scrap order
// @Description Create a new scrap order
// @Tags Inventory
// @Accept json
// @Produce json
// @Param request body service.CreateScrapOrderRequest true "Scrap order creation request"
// @Success 200 {object} response.Response{data=service.CreateScrapOrderResponse}
// @Failure 400 {object} response.Response
// @Router /api/v1/inventory/scrap [post]
func (h *InventoryHandler) CreateScrapOrder(c *gin.Context) {
	var req service.CreateScrapOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	// Set operator info from context
	req.OperatorID = context.GetUserID(c)
	req.OperatorName = context.GetUsername(c)

	result, err := h.scrapService.CreateScrapOrder(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "创建报损单失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "创建成功", result)
}

// AddScrapItem handles add scrap item request
// @Summary Add scrap item
// @Description Add a box code to scrap order
// @Tags Inventory
// @Accept json
// @Produce json
// @Param id path int true "Scrap Order ID"
// @Param request body service.AddScrapItemRequest true "Add scrap item request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/inventory/scrap/{id}/item [post]
func (h *InventoryHandler) AddScrapItem(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的报损单ID")
		return
	}

	var req service.AddScrapItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的报损明细信息")
		return
	}

	if err := h.scrapService.AddScrapItem(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrScrapOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrScrapOrderAlreadyConfirmed) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		if errors.Is(err, service.ErrBoxCodeNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrInvalidScrapReason) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		if errors.Is(err, service.ErrBoxCodeAlreadyInScrap) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "添加报损明细失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "添加成功", nil)
}

// ConfirmScrap handles scrap order confirmation request
// @Summary Confirm scrap order
// @Description Confirm a scrap order and update box code status
// @Tags Inventory
// @Accept json
// @Produce json
// @Param id path int true "Scrap Order ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/inventory/scrap/{id}/confirm [post]
func (h *InventoryHandler) ConfirmScrap(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的报损单ID")
		return
	}

	operatorID := context.GetUserID(c)
	if err := h.scrapService.ConfirmScrap(c.Request.Context(), id, operatorID); err != nil {
		if errors.Is(err, service.ErrScrapOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrScrapOrderAlreadyConfirmed) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "确认报损失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "确认成功", nil)
}

// ListScrapOrders handles scrap order list request
// @Summary List scrap orders
// @Description Get paginated list of scrap orders with filters
// @Tags Inventory
// @Accept json
// @Produce json
// @Param orderNo query string false "Order number filter"
// @Param status query string false "Status filter"
// @Param reason query string false "Reason filter"
// @Param startDate query string false "Start date filter (YYYY-MM-DD)"
// @Param endDate query string false "End date filter (YYYY-MM-DD)"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(20)
// @Success 200 {object} response.Response{data=service.ScrapOrderListResponse}
// @Failure 401 {object} response.Response
// @Router /api/v1/inventory/scrap [get]
func (h *InventoryHandler) ListScrapOrders(c *gin.Context) {
	var req service.ScrapOrderQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	result, err := h.scrapService.ListScrapOrders(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取报损单列表失败: "+err.Error())
		return
	}

	response.Success(c, result)
}

// GetScrapOrderDetail handles scrap order detail request
// @Summary Get scrap order detail
// @Description Get detailed information of a scrap order
// @Tags Inventory
// @Accept json
// @Produce json
// @Param id path int true "Scrap Order ID"
// @Success 200 {object} response.Response{data=service.ScrapOrderDetailResponse}
// @Failure 404 {object} response.Response
// @Router /api/v1/inventory/scrap/{id} [get]
func (h *InventoryHandler) GetScrapOrderDetail(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的报损单ID")
		return
	}

	result, err := h.scrapService.GetScrapOrderDetail(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrScrapOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取报损单详情失败: "+err.Error())
		return
	}

	response.Success(c, result)
}

// ==================== 调拨管理 API (10.7) ====================

// CreateTransferOrder handles transfer order creation request
// @Summary Create transfer order
// @Description Create a new transfer order
// @Tags Inventory
// @Accept json
// @Produce json
// @Param request body service.CreateTransferOrderRequest true "Transfer order creation request"
// @Success 200 {object} response.Response{data=service.CreateTransferOrderResponse}
// @Failure 400 {object} response.Response
// @Router /api/v1/inventory/transfer [post]
func (h *InventoryHandler) CreateTransferOrder(c *gin.Context) {
	var req service.CreateTransferOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的调拨单信息")
		return
	}

	// Set operator info from context
	req.OperatorID = context.GetUserID(c)
	req.OperatorName = context.GetUsername(c)

	result, err := h.transferService.CreateTransferOrder(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, service.ErrSameSourceAndTarget) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		if errors.Is(err, service.ErrSourceLocationNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrTargetLocationNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "创建调拨单失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "创建成功", result)
}

// AddTransferItem handles add transfer item request
// @Summary Add transfer item
// @Description Add a box code to transfer order
// @Tags Inventory
// @Accept json
// @Produce json
// @Param id path int true "Transfer Order ID"
// @Param request body service.AddTransferItemRequest true "Add transfer item request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/inventory/transfer/{id}/item [post]
func (h *InventoryHandler) AddTransferItem(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的调拨单ID")
		return
	}

	var req service.AddTransferItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的调拨明细信息")
		return
	}

	if err := h.transferService.AddTransferItem(c.Request.Context(), id, &req); err != nil {
		if errors.Is(err, service.ErrTransferOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrTransferOrderAlreadyConfirmed) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		if errors.Is(err, service.ErrBoxCodeNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrBoxCodeNotInSourceLocation) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		if errors.Is(err, service.ErrBoxCodeAlreadyInTransfer) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "添加调拨明细失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "添加成功", nil)
}

// ConfirmTransfer handles transfer order confirmation request
// @Summary Confirm transfer order
// @Description Confirm a transfer order and update box code locations
// @Tags Inventory
// @Accept json
// @Produce json
// @Param id path int true "Transfer Order ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/inventory/transfer/{id}/confirm [post]
func (h *InventoryHandler) ConfirmTransfer(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的调拨单ID")
		return
	}

	operatorID := context.GetUserID(c)
	if err := h.transferService.ConfirmTransfer(c.Request.Context(), id, operatorID); err != nil {
		if errors.Is(err, service.ErrTransferOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		if errors.Is(err, service.ErrTransferOrderAlreadyConfirmed) {
			response.BadRequest(c, 400, err.Error())
			return
		}
		response.InternalError(c, "确认调拨失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "确认成功", nil)
}

// ListTransferOrders handles transfer order list request
// @Summary List transfer orders
// @Description Get paginated list of transfer orders with filters
// @Tags Inventory
// @Accept json
// @Produce json
// @Param orderNo query string false "Order number filter"
// @Param status query string false "Status filter"
// @Param sourceLocId query int false "Source location ID filter"
// @Param targetLocId query int false "Target location ID filter"
// @Param startDate query string false "Start date filter (YYYY-MM-DD)"
// @Param endDate query string false "End date filter (YYYY-MM-DD)"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(20)
// @Success 200 {object} response.Response{data=service.TransferOrderListResponse}
// @Failure 401 {object} response.Response
// @Router /api/v1/inventory/transfer [get]
func (h *InventoryHandler) ListTransferOrders(c *gin.Context) {
	var req service.TransferOrderQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	result, err := h.transferService.ListTransferOrders(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取调拨单列表失败: "+err.Error())
		return
	}

	response.Success(c, result)
}

// GetTransferOrderDetail handles transfer order detail request
// @Summary Get transfer order detail
// @Description Get detailed information of a transfer order
// @Tags Inventory
// @Accept json
// @Produce json
// @Param id path int true "Transfer Order ID"
// @Success 200 {object} response.Response{data=service.TransferOrderDetailResponse}
// @Failure 404 {object} response.Response
// @Router /api/v1/inventory/transfer/{id} [get]
func (h *InventoryHandler) GetTransferOrderDetail(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, 400, "无效的调拨单ID")
		return
	}

	result, err := h.transferService.GetTransferOrderDetail(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrTransferOrderNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取调拨单详情失败: "+err.Error())
		return
	}

	response.Success(c, result)
}

// ==================== 箱码追溯 API (10.8) ====================

// GetTraceByCode handles trace by code request
// @Summary Get trace by code
// @Description Get complete trace history of a box code
// @Tags Inventory
// @Accept json
// @Produce json
// @Param code path string true "Box code"
// @Success 200 {object} response.Response{data=service.TraceByCodeResponse}
// @Failure 404 {object} response.Response
// @Router /api/v1/inventory/trace/{code} [get]
func (h *InventoryHandler) GetTraceByCode(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		response.BadRequest(c, 400, "箱码不能为空")
		return
	}

	result, err := h.boxCodeTraceService.GetTraceByCode(c.Request.Context(), code)
	if err != nil {
		response.InternalError(c, "获取追溯记录失败: "+err.Error())
		return
	}

	response.Success(c, result)
}

// GetTraceByBatch handles trace by batch request
// @Summary Get trace by batch
// @Description Get trace history of all box codes in a batch
// @Tags Inventory
// @Accept json
// @Produce json
// @Param batchNo path string true "Batch number"
// @Success 200 {object} response.Response{data=service.TraceByBatchResponse}
// @Failure 400 {object} response.Response
// @Router /api/v1/inventory/trace/batch/{batchNo} [get]
func (h *InventoryHandler) GetTraceByBatch(c *gin.Context) {
	batchNo := c.Param("batchNo")
	if batchNo == "" {
		response.BadRequest(c, 400, "批次号不能为空")
		return
	}

	result, err := h.boxCodeTraceService.GetTraceByBatch(c.Request.Context(), batchNo)
	if err != nil {
		response.InternalError(c, "获取批次追溯记录失败: "+err.Error())
		return
	}

	response.Success(c, result)
}

// ExportTraceReport handles trace report export request
// @Summary Export trace report
// @Description Export trace report to Excel
// @Tags Inventory
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param code path string true "Box code"
// @Success 200 {file} file
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/inventory/trace/{code}/export [get]
func (h *InventoryHandler) ExportTraceReport(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		response.BadRequest(c, 400, "箱码不能为空")
		return
	}

	data, err := h.boxCodeTraceService.ExportTraceReport(c.Request.Context(), code)
	if err != nil {
		response.InternalError(c, "导出追溯报告失败: "+err.Error())
		return
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=trace_report_"+code+".xlsx")
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

// ==================== 库存预警 API (10.9) ====================

// GetStockWarning handles stock warning list request
// @Summary Get stock warning list
// @Description Get list of products with stock warnings
// @Tags Inventory
// @Accept json
// @Produce json
// @Param warningType query string false "Warning type (low/high/all)" default(all)
// @Param productCode query string false "Product code filter (fuzzy)"
// @Param productName query string false "Product name filter (fuzzy)"
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(20)
// @Success 200 {object} response.Response{data=service.StockWarningResponse}
// @Failure 401 {object} response.Response
// @Router /api/v1/inventory/warning [get]
func (h *InventoryHandler) GetStockWarning(c *gin.Context) {
	var req service.StockWarningRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	result, err := h.warningService.GetStockWarning(c.Request.Context(), &req)
	if err != nil {
		response.InternalError(c, "获取库存预警列表失败: "+err.Error())
		return
	}

	response.Success(c, result)
}

// GetWarningStats handles warning stats request
// @Summary Get warning stats
// @Description Get warning statistics
// @Tags Inventory
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=service.WarningStatsResponse}
// @Failure 401 {object} response.Response
// @Router /api/v1/inventory/warning/stats [get]
func (h *InventoryHandler) GetWarningStats(c *gin.Context) {
	result, err := h.warningService.GetWarningStats(c.Request.Context())
	if err != nil {
		response.InternalError(c, "获取预警统计失败: "+err.Error())
		return
	}

	response.Success(c, result)
}

// SetSafetyStock handles set safety stock request
// @Summary Set safety stock
// @Description Set safety stock limits for a product
// @Tags Inventory
// @Accept json
// @Produce json
// @Param request body service.SetSafetyStockRequest true "Set safety stock request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/inventory/warning/safety [post]
func (h *InventoryHandler) SetSafetyStock(c *gin.Context) {
	var req service.SetSafetyStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的安全库存信息")
		return
	}

	if err := h.warningService.SetSafetyStock(c.Request.Context(), &req); err != nil {
		response.InternalError(c, "设置安全库存失败: "+err.Error())
		return
	}

	response.SuccessWithMessage(c, "设置成功", nil)
}

// ExportWarningReport handles warning report export request
// @Summary Export warning report
// @Description Export warning report to Excel
// @Tags Inventory
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Success 200 {file} file
// @Failure 500 {object} response.Response
// @Router /api/v1/inventory/warning/export [get]
func (h *InventoryHandler) ExportWarningReport(c *gin.Context) {
	data, err := h.warningService.ExportWarningReport(c.Request.Context())
	if err != nil {
		response.InternalError(c, "导出预警报表失败: "+err.Error())
		return
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=stock_warning_report.xlsx")
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

// ExportExpiryReport handles expiry report export request
// @Summary Export expiry report
// @Description Export expiry report (warning or expired) to Excel
// @Tags Inventory
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param type query string true "Report type (warning/expired)"
// @Param warningDays query int false "Warning days" default(30)
// @Param minDays query int false "Minimum days to expiry"
// @Param maxDays query int false "Maximum days to expiry"
// @Param productId query int false "Product ID filter"
// @Param warehouseId query int false "Warehouse ID filter"
// @Success 200 {file} file
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/v1/inventory/expiry/export [get]
func (h *InventoryHandler) ExportExpiryReport(c *gin.Context) {
	reportType := c.Query("type")
	if reportType != "warning" && reportType != "expired" {
		response.BadRequest(c, 400, "无效的报表类型，请指定 warning 或 expired")
		return
	}

	var req service.InventoryExpiryQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, 400, "参数错误")
		return
	}

	// Set large page size to get all data for export
	req.Page = 1
	req.PageSize = 10000

	var result *service.ExpiryListResponse
	var err error

	if reportType == "warning" {
		result, err = h.inventoryService.GetExpiryWarning(c.Request.Context(), &req)
	} else {
		result, err = h.inventoryService.GetExpiredList(c.Request.Context(), &req)
	}

	if err != nil {
		response.InternalError(c, "获取效期数据失败: "+err.Error())
		return
	}

	// Generate Excel file
	data, err := h.inventoryService.ExportExpiryReport(result.List, reportType)
	if err != nil {
		response.InternalError(c, "生成报表失败: "+err.Error())
		return
	}

	filename := "expiry_warning_report.xlsx"
	if reportType == "expired" {
		filename = "expired_report.xlsx"
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}
