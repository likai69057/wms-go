package handler

import (
	"github.com/gin-gonic/gin"

	pkgctx "wms/internal/pkg/context"
	"wms/internal/pkg/response"
	"wms/internal/service"
)

// SmartMergeHandler handles smart merge requests
type SmartMergeHandler struct {
	mergeService *service.SmartMergeService
}

// NewSmartMergeHandler creates a new SmartMergeHandler
func NewSmartMergeHandler() *SmartMergeHandler {
	return &SmartMergeHandler{
		mergeService: service.NewSmartMergeService(),
	}
}

// ValidateResult represents the validation result
type ValidateResult struct {
	Valid         bool     `json:"valid"`
	Errors        []string `json:"errors,omitempty"`
	CustomerCount int      `json:"customerCount"`
	TotalQuantity int      `json:"totalQuantity"`
}

// Validate validates merge items
// @Summary Validate merge items
// @Tags SmartMerge
// @Accept json
// @Produce json
// @Param request body service.MergeRequest true "Merge request"
// @Success 200 {object} response.Response
// @Router /api/v1/outbound-orders/smart-merge/validate [post]
func (h *SmartMergeHandler) Validate(c *gin.Context) {
	var req service.MergeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "参数错误: "+err.Error())
		return
	}

	result := ValidateResult{
		Valid:  true,
		Errors: []string{},
	}

	// Calculate customer count and total quantity
	customerSet := make(map[uint64]bool)
	totalQuantity := 0

	// Get pool items for validation
	salesOrderItemIDs := make([]uint64, len(req.Items))
	quantityMap := make(map[uint64]int)
	for i, item := range req.Items {
		salesOrderItemIDs[i] = item.SalesOrderItemID
		quantityMap[item.SalesOrderItemID] = item.Quantity
		totalQuantity += item.Quantity
	}

	poolService := service.NewPendingOutboundPoolService()
	poolItems, err := poolService.GetPoolItemsByIDs(c.Request.Context(), salesOrderItemIDs)
	if err != nil {
		response.InternalError(c, "查询失败: "+err.Error())
		return
	}

	for _, pi := range poolItems {
		customerSet[pi.CustomerID] = true
	}

	result.CustomerCount = len(customerSet)
	result.TotalQuantity = totalQuantity

	if err := h.mergeService.ValidateMergeItems(c.Request.Context(), req.Items); err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, err.Error())
	}

	response.Success(c, result)
}

// Generate generates outbound orders from merge items
// @Summary Generate outbound orders from merge items
// @Tags SmartMerge
// @Accept json
// @Produce json
// @Param request body service.MergeRequest true "Merge request"
// @Success 200 {object} response.Response
// @Router /api/v1/outbound-orders/smart-merge [post]
func (h *SmartMergeHandler) Generate(c *gin.Context) {
	var req service.MergeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, 400, "参数错误: "+err.Error())
		return
	}

	userID := pkgctx.GetUserID(c)

	result, err := h.mergeService.GenerateOrders(c.Request.Context(), &req, userID)
	if err != nil {
		response.BadRequest(c, 400, err.Error())
		return
	}

	response.Success(c, result)
}
