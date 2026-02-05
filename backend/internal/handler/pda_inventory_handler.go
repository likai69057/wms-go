package handler

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"

	"wms/internal/pkg/context"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// PDAInventoryHandler handles PDA inventory management requests
// Requirements: 10.1-10.8
type PDAInventoryHandler struct {
	inventoryService    *service.InventoryService
	scrapService        *service.ScrapService
	transferService     *service.TransferService
	boxCodeTraceService *service.BoxCodeTraceService
	pdaService          *service.PDAService
}

// NewPDAInventoryHandler creates a new PDAInventoryHandler
func NewPDAInventoryHandler() *PDAInventoryHandler {
	return &PDAInventoryHandler{
		inventoryService:    service.NewInventoryService(),
		scrapService:        service.NewScrapService(),
		transferService:     service.NewTransferService(),
		boxCodeTraceService: service.NewBoxCodeTraceService(),
		pdaService:          service.NewPDAService(),
	}
}

// ==================== 扫码查询箱码 API (10.1) ====================

// GetBoxCodeDetail handles PDA box code detail query
// @Summary PDA scan box code to get details
// @Description Scan a box code and return its detailed information
// @Tags PDA Inventory
// @Accept json
// @Produce json
// @Param code path string true "Box code"
// @Success 200 {object} response.Response{data=service.BoxCodeDetailResponse}
// @Failure 404 {object} response.Response
// @Router /api/v1/pda/inventory/box/{code} [get]
func (h *PDAInventoryHandler) GetBoxCodeDetail(c *gin.Context) {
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

// ==================== 扫码拆箱 API (10.2) ====================

// SplitBoxCode handles PDA box code split operation
// @Summary PDA scan box code to split
// @Description Split a box code into a new box code with specified quantity
// @Tags PDA Inventory
// @Accept json
// @Produce json
// @Param request body service.InventorySplitRequest true "Split request"
// @Success 200 {object} response.Response{data=service.InventorySplitResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/pda/inventory/split [post]
func (h *PDAInventoryHandler) SplitBoxCode(c *gin.Context) {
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

// ==================== 扫码修改质量状态 API (10.3) ====================

// UpdateQualityStatus handles PDA quality status update
// @Summary PDA scan box code to update quality status
// @Description Update quality status of a box code
// @Tags PDA Inventory
// @Accept json
// @Produce json
// @Param request body service.InventoryQualityStatusRequest true "Quality status update request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/v1/pda/inventory/quality-status [post]
func (h *PDAInventoryHandler) UpdateQualityStatus(c *gin.Context) {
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

// ==================== 扫码冻结/解冻 API (10.4) ====================

// FreezeBoxCodes handles PDA freeze box codes
// @Summary PDA scan box code to freeze
// @Description Freeze one or more box codes
// @Tags PDA Inventory
// @Accept json
// @Produce json
// @Param request body service.InventoryFreezeRequest true "Freeze request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/v1/pda/inventory/freeze [post]
func (h *PDAInventoryHandler) FreezeBoxCodes(c *gin.Context) {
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

// UnfreezeBoxCodes handles PDA unfreeze box codes
// @Summary PDA scan box code to unfreeze
// @Description Unfreeze one or more box codes
// @Tags PDA Inventory
// @Accept json
// @Produce json
// @Param request body service.InventoryUnfreezeRequest true "Unfreeze request"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Router /api/v1/pda/inventory/unfreeze [post]
func (h *PDAInventoryHandler) UnfreezeBoxCodes(c *gin.Context) {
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

// ==================== 扫码报损 API (10.5) ====================

// PDAScrapRequest PDA报损请求
type PDAScrapRequest struct {
	BoxCode      string `json:"boxCode" binding:"required"`
	Reason       string `json:"reason" binding:"required"`
	ReasonDetail string `json:"reasonDetail"`
	Quantity     *int   `json:"quantity"` // 报损数量，为空或等于箱码数量时整箱报损
}

// PDAScrapResponse PDA报损响应
type PDAScrapResponse struct {
	OrderNo        string `json:"orderNo"`
	BoxCode        string `json:"boxCode"`
	ProductCode    string `json:"productCode"`
	ProductName    string `json:"productName"`
	Quantity       int    `json:"quantity"`       // 报损数量
	RemainingQty   int    `json:"remainingQty"`   // 剩余数量（部分报损时）
	NewBoxCode     string `json:"newBoxCode"`     // 新箱码（部分报损拆箱后）
	IsPartialScrap bool   `json:"isPartialScrap"` // 是否部分报损
	Message        string `json:"message"`
}

// ScrapBoxCode handles PDA scrap box code operation
// @Summary PDA scan box code to scrap
// @Description Create a scrap order for a box code and confirm it immediately. Supports partial quantity scrap.
// @Tags PDA Inventory
// @Accept json
// @Produce json
// @Param request body PDAScrapRequest true "Scrap request"
// @Success 200 {object} response.Response{data=PDAScrapResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/pda/inventory/scrap [post]
func (h *PDAInventoryHandler) ScrapBoxCode(c *gin.Context) {
	var req PDAScrapRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的报损信息")
		return
	}

	ctx := c.Request.Context()
	operatorID := context.GetUserID(c)
	operatorName := context.GetUsername(c)

	// 获取箱码信息
	boxCodeDetail, err := h.inventoryService.GetBoxCodeDetail(ctx, req.BoxCode)
	if err != nil {
		response.NotFound(c, "箱码不存在")
		return
	}

	// 检查箱码状态
	if boxCodeDetail.Status == "scrapped" {
		response.BadRequest(c, 400, "该箱码已报损")
		return
	}
	if boxCodeDetail.Status == "picked" {
		response.BadRequest(c, 400, "该箱码已出库，无法报损")
		return
	}

	// 判断是否部分报损
	isPartialScrap := false
	scrapQty := boxCodeDetail.Quantity
	remainingQty := 0
	newBoxCode := ""
	scrapBoxCode := req.BoxCode

	if req.Quantity != nil && *req.Quantity > 0 && *req.Quantity < boxCodeDetail.Quantity {
		// 部分报损：先拆箱
		isPartialScrap = true
		scrapQty = *req.Quantity
		remainingQty = boxCodeDetail.Quantity - scrapQty

		// 调用拆箱服务
		splitResp, err := h.inventoryService.SplitBoxCode(ctx, &service.InventorySplitRequest{
			BoxCode:  req.BoxCode,
			SplitQty: scrapQty,
		})
		if err != nil {
			response.InternalError(c, "拆箱失败: "+err.Error())
			return
		}
		// 拆出的新箱码用于报损
		scrapBoxCode = splitResp.NewBoxCode
		newBoxCode = splitResp.NewBoxCode
	} else if req.Quantity != nil && *req.Quantity > boxCodeDetail.Quantity {
		response.BadRequest(c, 400, "报损数量不能大于箱码数量")
		return
	}

	// 1. Create scrap order
	createReq := &service.CreateScrapOrderRequest{
		Remark:       "PDA扫码报损",
		OperatorID:   operatorID,
		OperatorName: operatorName,
	}
	createResp, err := h.scrapService.CreateScrapOrder(ctx, createReq)
	if err != nil {
		response.InternalError(c, "创建报损单失败: "+err.Error())
		return
	}

	// 2. Add scrap item (使用拆箱后的箱码或原箱码)
	addItemReq := &service.AddScrapItemRequest{
		BoxCode:      scrapBoxCode,
		Reason:       req.Reason,
		ReasonDetail: req.ReasonDetail,
	}
	if err := h.scrapService.AddScrapItem(ctx, createResp.ID, addItemReq); err != nil {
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

	// 3. Confirm scrap order
	if err := h.scrapService.ConfirmScrap(ctx, createResp.ID, operatorID); err != nil {
		response.InternalError(c, "确认报损失败: "+err.Error())
		return
	}

	// 4. Get scrap order detail for response
	detail, err := h.scrapService.GetScrapOrderDetail(ctx, createResp.ID)
	if err != nil {
		response.InternalError(c, "获取报损单详情失败: "+err.Error())
		return
	}

	// Build response
	resp := &PDAScrapResponse{
		OrderNo:        createResp.OrderNo,
		BoxCode:        scrapBoxCode,
		Quantity:       scrapQty,
		RemainingQty:   remainingQty,
		NewBoxCode:     newBoxCode,
		IsPartialScrap: isPartialScrap,
		Message:        "报损成功",
	}
	if len(detail.Items) > 0 {
		resp.ProductCode = detail.Items[0].ProductCode
		resp.ProductName = detail.Items[0].ProductName
	}

	if isPartialScrap {
		resp.Message = fmt.Sprintf("部分报损成功，报损%d，剩余%d", scrapQty, remainingQty)
	}

	response.SuccessWithMessage(c, resp.Message, resp)
}

// ==================== 扫码调拨 API (10.6) ====================

// PDATransferRequest PDA调拨请求
type PDATransferRequest struct {
	BoxCode       string `json:"boxCode" binding:"required"`
	TargetLocCode string `json:"targetLocCode" binding:"required"` // 目标库位条码
}

// PDATransferResponse PDA调拨响应
type PDATransferResponse struct {
	OrderNo       string `json:"orderNo"`
	BoxCode       string `json:"boxCode"`
	ProductCode   string `json:"productCode"`
	ProductName   string `json:"productName"`
	Quantity      int    `json:"quantity"`
	SourceLocName string `json:"sourceLocName"`
	TargetLocName string `json:"targetLocName"`
	Message       string `json:"message"`
}

// TransferBoxCode handles PDA transfer box code operation
// @Summary PDA scan box code to transfer
// @Description Create a transfer order for a box code and confirm it immediately
// @Tags PDA Inventory
// @Accept json
// @Produce json
// @Param request body PDATransferRequest true "Transfer request"
// @Success 200 {object} response.Response{data=PDATransferResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /api/v1/pda/inventory/transfer [post]
func (h *PDAInventoryHandler) TransferBoxCode(c *gin.Context) {
	var req PDATransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "请填写完整的调拨信息")
		return
	}

	ctx := c.Request.Context()
	operatorID := context.GetUserID(c)
	operatorName := context.GetUsername(c)

	// 1. Get box code detail to find source location
	boxCodeDetail, err := h.inventoryService.GetBoxCodeDetail(ctx, req.BoxCode)
	if err != nil {
		if errors.Is(err, service.ErrBoxCodeNotFound) {
			response.NotFound(c, err.Error())
			return
		}
		response.InternalError(c, "获取箱码信息失败: "+err.Error())
		return
	}

	if boxCodeDetail.LocationID == nil {
		response.BadRequest(c, 400, "箱码未上架，无法调拨")
		return
	}

	// 2. Scan target location to get target location ID
	scanLocReq := &service.ScanLocationRequest{
		Barcode: req.TargetLocCode,
	}
	targetLoc, err := h.pdaService.ScanLocation(ctx, scanLocReq)
	if err != nil {
		if errors.Is(err, service.ErrLocationNotFound) {
			response.NotFound(c, "目标库位不存在")
			return
		}
		if errors.Is(err, service.ErrLocationDisabled) {
			response.BadRequest(c, 400, "目标库位已禁用")
			return
		}
		response.InternalError(c, "扫描目标库位失败: "+err.Error())
		return
	}

	// 3. Create transfer order
	createReq := &service.CreateTransferOrderRequest{
		SourceLocID:  *boxCodeDetail.LocationID,
		TargetLocID:  targetLoc.LocationID,
		Remark:       "PDA扫码调拨",
		OperatorID:   operatorID,
		OperatorName: operatorName,
	}
	createResp, err := h.transferService.CreateTransferOrder(ctx, createReq)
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

	// 4. Add transfer item
	addItemReq := &service.AddTransferItemRequest{
		BoxCode: req.BoxCode,
	}
	if err := h.transferService.AddTransferItem(ctx, createResp.ID, addItemReq); err != nil {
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

	// 5. Confirm transfer order
	if err := h.transferService.ConfirmTransfer(ctx, createResp.ID, operatorID); err != nil {
		response.InternalError(c, "确认调拨失败: "+err.Error())
		return
	}

	// 6. Get transfer order detail for response
	detail, err := h.transferService.GetTransferOrderDetail(ctx, createResp.ID)
	if err != nil {
		response.InternalError(c, "获取调拨单详情失败: "+err.Error())
		return
	}

	// Build response
	resp := &PDATransferResponse{
		OrderNo:       createResp.OrderNo,
		BoxCode:       req.BoxCode,
		SourceLocName: detail.SourceLocName,
		TargetLocName: detail.TargetLocName,
		Message:       "调拨成功",
	}
	if len(detail.Items) > 0 {
		resp.ProductCode = detail.Items[0].ProductCode
		resp.ProductName = detail.Items[0].ProductName
		resp.Quantity = detail.Items[0].Quantity
	}

	response.SuccessWithMessage(c, "调拨成功", resp)
}

// ==================== 扫码查询追溯 API (10.7) ====================

// GetTraceByCode handles PDA trace query by box code
// @Summary PDA scan box code to get trace history
// @Description Get complete trace history of a box code
// @Tags PDA Inventory
// @Accept json
// @Produce json
// @Param code path string true "Box code"
// @Success 200 {object} response.Response{data=service.TraceByCodeResponse}
// @Failure 404 {object} response.Response
// @Router /api/v1/pda/inventory/trace/{code} [get]
func (h *PDAInventoryHandler) GetTraceByCode(c *gin.Context) {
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
