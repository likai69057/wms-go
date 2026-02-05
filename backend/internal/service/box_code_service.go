package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"wms/internal/model"
	"wms/internal/repository"

	"gorm.io/gorm"
)

var (
	// ErrBoxCodeNotFound is returned when box code is not found
	ErrBoxCodeNotFound = errors.New("箱码不存在")
	// ErrBoxCodeExists is returned when box code already exists
	ErrBoxCodeExists = errors.New("箱码已存在")
	// ErrBoxCodeAlreadyOnShelf is returned when box code is already on shelf
	ErrBoxCodeAlreadyOnShelf = errors.New("箱码已上架")
	// ErrBoxCodeNotOnShelf is returned when box code is not on shelf
	ErrBoxCodeNotOnShelf = errors.New("箱码未上架")
	// ErrBoxCodeFrozen is returned when box code is frozen
	ErrBoxCodeFrozen = errors.New("箱码已冻结")
	// ErrBoxCodeExpired is returned when box code is expired
	ErrBoxCodeExpired = errors.New("箱码已过期")
	// ErrBoxCodeQualityAbnormal is returned when box code quality is abnormal
	ErrBoxCodeQualityAbnormal = errors.New("箱码质量状态异常")
	// ErrInsufficientQuantity is returned when quantity is insufficient
	ErrInsufficientQuantity = errors.New("库存不足")
)

// BoxCodeService handles box code business logic
type BoxCodeService struct {
	boxCodeRepo *repository.BoxCodeRepository
	productRepo *repository.ProductRepository
}

// NewBoxCodeService creates a new BoxCodeService
func NewBoxCodeService() *BoxCodeService {
	return &BoxCodeService{
		boxCodeRepo: repository.NewBoxCodeRepository(),
		productRepo: repository.NewProductRepository(),
	}
}

// GenerateBoxCodeRequest represents the request for generating box codes
type GenerateBoxCodeRequest struct {
	ProductID      uint64    // 成品ID
	ProductCode    string    // 成品编码
	BatchNo        string    // 批次号
	BoxCount       int       // 箱数（包含尾数箱）
	QuantityPerBox int       // 每箱数量
	TailQuantity   int       // 尾数数量（最后一箱的数量，0表示无尾数）
	ProductionDate time.Time // 生产日期
	ShelfLifeDays  *int      // 保质期天数
	InboundOrderID uint64    // 入库单ID
	InboundItemID  uint64    // 入库明细ID
	QualityStatus  string    // 质量状态 (默认为 good)
	LocationID     *uint64   // 入库库位ID
}

// GeneratedBoxCode represents a generated box code with label data
type GeneratedBoxCode struct {
	Code           string  `json:"code"`           // 箱码
	ProductID      uint64  `json:"productId"`      // 成品ID
	ProductCode    string  `json:"productCode"`    // 成品编码
	ProductName    string  `json:"productName"`    // 成品名称
	ProductSpec    string  `json:"productSpec"`    // 成品规格
	BatchNo        string  `json:"batchNo"`        // 批次号
	Quantity       int     `json:"quantity"`       // 数量
	ProductionDate string  `json:"productionDate"` // 生产日期
	ExpiryDate     *string `json:"expiryDate"`     // 过期日期
	QualityStatus  string  `json:"qualityStatus"`  // 质量状态
}

// BoxCodeLabelData represents the data for printing a box code label
type BoxCodeLabelData struct {
	Code           string  `json:"code"`           // 箱码（用于生成条码）
	ProductCode    string  `json:"productCode"`    // 成品编码
	ProductName    string  `json:"productName"`    // 成品名称
	ProductSpec    string  `json:"productSpec"`    // 成品规格
	ProductUnit    string  `json:"productUnit"`    // 成品单位
	Quantity       int     `json:"quantity"`       // 数量
	BatchNo        string  `json:"batchNo"`        // 批次号
	ProductionDate string  `json:"productionDate"` // 生产日期
	ExpiryDate     *string `json:"expiryDate"`     // 过期日期
}

// GenerateBoxCode generates a single box code string
// Format: {productCode}-{batchNo}-{sequence}
// Example: PRD001-20240115-0001
func (s *BoxCodeService) GenerateBoxCode(productCode string, batchNo string, sequence int) string {
	return fmt.Sprintf("%s-%s-%04d", productCode, batchNo, sequence)
}

// CalculateExpiryDate calculates the expiry date based on production date and shelf life
func (s *BoxCodeService) CalculateExpiryDate(productionDate time.Time, shelfLifeDays *int) *time.Time {
	if shelfLifeDays == nil || *shelfLifeDays <= 0 {
		return nil
	}
	expiryDate := productionDate.AddDate(0, 0, *shelfLifeDays)
	return &expiryDate
}

// GenerateBoxCodes generates box codes for an inbound order item
func (s *BoxCodeService) GenerateBoxCodes(ctx context.Context, req *GenerateBoxCodeRequest) ([]GeneratedBoxCode, error) {
	// Get the current max sequence for this product and batch
	maxSeq, err := s.boxCodeRepo.GetMaxSequenceForBatch(ctx, req.ProductCode, req.BatchNo)
	if err != nil {
		return nil, fmt.Errorf("获取箱码序列号失败: %w", err)
	}

	// Calculate expiry date
	expiryDate := s.CalculateExpiryDate(req.ProductionDate, req.ShelfLifeDays)

	// Set default quality status
	qualityStatus := req.QualityStatus
	if qualityStatus == "" {
		qualityStatus = model.QualityStatusGood
	}

	// Generate box codes
	boxCodes := make([]model.BoxCode, req.BoxCount)
	generatedCodes := make([]GeneratedBoxCode, req.BoxCount)

	// Determine initial status based on whether location is specified
	initialStatus := model.BoxCodeStatusPendingPutaway
	if req.LocationID != nil {
		initialStatus = model.BoxCodeStatusOnShelf
	}

	for i := 0; i < req.BoxCount; i++ {
		seq := maxSeq + i + 1
		code := s.GenerateBoxCode(req.ProductCode, req.BatchNo, seq)

		inboundOrderID := req.InboundOrderID
		inboundItemID := req.InboundItemID

		// Determine quantity for this box
		// If this is the last box and there's a tail quantity, use tail quantity
		quantity := req.QuantityPerBox
		if req.TailQuantity > 0 && i == req.BoxCount-1 {
			quantity = req.TailQuantity
		}

		boxCodes[i] = model.BoxCode{
			Code:            code,
			ProductID:       req.ProductID,
			BatchNo:         req.BatchNo,
			Quantity:        quantity,
			InitialQuantity: quantity,
			InboundOrderID:  &inboundOrderID,
			InboundItemID:   &inboundItemID,
			ProductionDate:  req.ProductionDate,
			ExpiryDate:      expiryDate,
			Status:          initialStatus,
			QualityStatus:   qualityStatus,
			IsFrozen:        0,
			LocationID:      req.LocationID,
		}

		var expiryDateStr *string
		if expiryDate != nil {
			s := expiryDate.Format("2006-01-02")
			expiryDateStr = &s
		}

		generatedCodes[i] = GeneratedBoxCode{
			Code:           code,
			ProductID:      req.ProductID,
			ProductCode:    req.ProductCode,
			BatchNo:        req.BatchNo,
			Quantity:       quantity,
			ProductionDate: req.ProductionDate.Format("2006-01-02"),
			ExpiryDate:     expiryDateStr,
			QualityStatus:  qualityStatus,
		}
	}

	// Batch create box codes
	if err := s.boxCodeRepo.BatchCreate(ctx, boxCodes); err != nil {
		return nil, fmt.Errorf("创建箱码失败: %w", err)
	}

	return generatedCodes, nil
}

// GetBoxCodeLabelData generates label data for printing
func (s *BoxCodeService) GetBoxCodeLabelData(ctx context.Context, boxCodeID uint64) (*BoxCodeLabelData, error) {
	boxCode, err := s.boxCodeRepo.FindByID(ctx, boxCodeID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrBoxCodeNotFound
		}
		return nil, err
	}

	// Get product info
	product, err := s.productRepo.FindByID(ctx, boxCode.ProductID)
	if err != nil {
		return nil, fmt.Errorf("获取成品信息失败: %w", err)
	}

	var expiryDateStr *string
	if boxCode.ExpiryDate != nil {
		s := boxCode.ExpiryDate.Format("2006-01-02")
		expiryDateStr = &s
	}

	return &BoxCodeLabelData{
		Code:           boxCode.Code,
		ProductCode:    product.Code,
		ProductName:    product.Name,
		ProductSpec:    product.Spec,
		ProductUnit:    product.Unit,
		Quantity:       boxCode.Quantity,
		BatchNo:        boxCode.BatchNo,
		ProductionDate: boxCode.ProductionDate.Format("2006-01-02"),
		ExpiryDate:     expiryDateStr,
	}, nil
}

// GetBoxCodeLabelDataByCode generates label data for printing by box code string
func (s *BoxCodeService) GetBoxCodeLabelDataByCode(ctx context.Context, code string) (*BoxCodeLabelData, error) {
	boxCode, err := s.boxCodeRepo.FindByCode(ctx, code)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrBoxCodeNotFound
		}
		return nil, err
	}

	// Get product info
	product, err := s.productRepo.FindByID(ctx, boxCode.ProductID)
	if err != nil {
		return nil, fmt.Errorf("获取成品信息失败: %w", err)
	}

	var expiryDateStr *string
	if boxCode.ExpiryDate != nil {
		s := boxCode.ExpiryDate.Format("2006-01-02")
		expiryDateStr = &s
	}

	return &BoxCodeLabelData{
		Code:           boxCode.Code,
		ProductCode:    product.Code,
		ProductName:    product.Name,
		ProductSpec:    product.Spec,
		ProductUnit:    product.Unit,
		Quantity:       boxCode.Quantity,
		BatchNo:        boxCode.BatchNo,
		ProductionDate: boxCode.ProductionDate.Format("2006-01-02"),
		ExpiryDate:     expiryDateStr,
	}, nil
}

// GetBatchBoxCodeLabelData generates label data for multiple box codes
func (s *BoxCodeService) GetBatchBoxCodeLabelData(ctx context.Context, inboundOrderID uint64) ([]BoxCodeLabelData, error) {
	boxCodes, err := s.boxCodeRepo.FindByInboundOrderID(ctx, inboundOrderID)
	if err != nil {
		return nil, err
	}

	if len(boxCodes) == 0 {
		return []BoxCodeLabelData{}, nil
	}

	// Collect product IDs
	productIDs := make(map[uint64]bool)
	for _, bc := range boxCodes {
		productIDs[bc.ProductID] = true
	}

	// Get products
	productIDList := make([]uint64, 0, len(productIDs))
	for id := range productIDs {
		productIDList = append(productIDList, id)
	}
	products, err := s.productRepo.GetByIDs(ctx, productIDList)
	if err != nil {
		return nil, err
	}

	productMap := make(map[uint64]*model.Product)
	for i := range products {
		productMap[products[i].ID] = &products[i]
	}

	// Generate label data
	labelData := make([]BoxCodeLabelData, len(boxCodes))
	for i, bc := range boxCodes {
		product := productMap[bc.ProductID]

		var expiryDateStr *string
		if bc.ExpiryDate != nil {
			s := bc.ExpiryDate.Format("2006-01-02")
			expiryDateStr = &s
		}

		labelData[i] = BoxCodeLabelData{
			Code:           bc.Code,
			ProductCode:    product.Code,
			ProductName:    product.Name,
			ProductSpec:    product.Spec,
			ProductUnit:    product.Unit,
			Quantity:       bc.Quantity,
			BatchNo:        bc.BatchNo,
			ProductionDate: bc.ProductionDate.Format("2006-01-02"),
			ExpiryDate:     expiryDateStr,
		}
	}

	return labelData, nil
}

// GetByID returns a box code by ID
func (s *BoxCodeService) GetByID(ctx context.Context, id uint64) (*model.BoxCode, error) {
	boxCode, err := s.boxCodeRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrBoxCodeNotFound
		}
		return nil, err
	}
	return boxCode, nil
}

// GetByCode returns a box code by its code string
func (s *BoxCodeService) GetByCode(ctx context.Context, code string) (*model.BoxCode, error) {
	boxCode, err := s.boxCodeRepo.FindByCode(ctx, code)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrBoxCodeNotFound
		}
		return nil, err
	}
	return boxCode, nil
}

// ValidateBoxCodeFormat validates the format of a box code
// Format: {productCode}-{batchNo}-{sequence}
// Example: PRD001-20240115-0001
func (s *BoxCodeService) ValidateBoxCodeFormat(code string) bool {
	// Minimum length check: at least "X-YYYYMMDD-0001" = 16 characters
	if len(code) < 16 {
		return false
	}

	// Count hyphens - should have at least 2
	hyphenCount := 0
	for _, c := range code {
		if c == '-' {
			hyphenCount++
		}
	}
	if hyphenCount < 2 {
		return false
	}

	// Check that the last 4 characters are digits (sequence)
	seqPart := code[len(code)-4:]
	for _, c := range seqPart {
		if c < '0' || c > '9' {
			return false
		}
	}

	return true
}

// ParseBoxCode parses a box code string into its components
// Returns productCode, batchNo, sequence
func (s *BoxCodeService) ParseBoxCode(code string) (productCode string, batchNo string, sequence int, err error) {
	if !s.ValidateBoxCodeFormat(code) {
		return "", "", 0, errors.New("无效的箱码格式")
	}

	// Extract sequence (last 4 digits)
	seqPart := code[len(code)-4:]
	fmt.Sscanf(seqPart, "%d", &sequence)

	// Remove sequence and trailing hyphen
	remaining := code[:len(code)-5]

	// Find the last hyphen to separate batch number
	lastHyphen := -1
	for i := len(remaining) - 1; i >= 0; i-- {
		if remaining[i] == '-' {
			lastHyphen = i
			break
		}
	}

	if lastHyphen == -1 {
		return "", "", 0, errors.New("无效的箱码格式")
	}

	productCode = remaining[:lastHyphen]
	batchNo = remaining[lastHyphen+1:]

	return productCode, batchNo, sequence, nil
}

// GetByInboundOrderID returns all box codes for an inbound order
func (s *BoxCodeService) GetByInboundOrderID(ctx context.Context, inboundOrderID uint64) ([]model.BoxCode, error) {
	boxCodes, err := s.boxCodeRepo.FindByInboundOrderID(ctx, inboundOrderID)
	if err != nil {
		return nil, err
	}
	return boxCodes, nil
}

// PreAllocatedBoxCodeListRequest represents the request for listing pre-allocated box codes
type PreAllocatedBoxCodeListRequest struct {
	SalesOrderID     *uint64 `form:"salesOrderId"`
	SalesOrderItemID *uint64 `form:"salesOrderItemId"`
	ProductID        *uint64 `form:"productId"`
	Status           string  `form:"status"`
	Page             int     `form:"page,default=1"`
	PageSize         int     `form:"pageSize,default=10"`
}

// PreAllocatedBoxCodeResponse represents a pre-allocated box code in the list response
type PreAllocatedBoxCodeResponse struct {
	ID               uint64  `json:"id"`
	Code             string  `json:"code"`
	ProductID        uint64  `json:"productId"`
	ProductCode      string  `json:"productCode"`
	ProductName      string  `json:"productName"`
	ProductSpec      string  `json:"productSpec"`
	BatchNo          string  `json:"batchNo"`
	Quantity         int     `json:"quantity"`
	ProductionDate   string  `json:"productionDate"`
	ExpiryDate       *string `json:"expiryDate"`
	Status           string  `json:"status"`
	StatusText       string  `json:"statusText"`
	SalesOrderID     uint64  `json:"salesOrderId"`
	SalesOrderNo     string  `json:"salesOrderNo"`
	SalesOrderItemID uint64  `json:"salesOrderItemId"`
	CustomerName     string  `json:"customerName"`
	CustomerPO       string  `json:"customerPo"`
	CreatedAt        string  `json:"createdAt"`
}

// ListPreAllocated returns a paginated list of pre-allocated box codes
// Requirements: 6.3.10
func (s *BoxCodeService) ListPreAllocated(ctx context.Context, req *PreAllocatedBoxCodeListRequest) ([]PreAllocatedBoxCodeResponse, int64, error) {
	// Validate pagination
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}

	query := &repository.PreAllocatedBoxCodeListQuery{
		SalesOrderID:     req.SalesOrderID,
		SalesOrderItemID: req.SalesOrderItemID,
		ProductID:        req.ProductID,
		Status:           req.Status,
		Page:             req.Page,
		PageSize:         req.PageSize,
	}

	boxCodes, total, err := s.boxCodeRepo.ListPreAllocated(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	if len(boxCodes) == 0 {
		return []PreAllocatedBoxCodeResponse{}, 0, nil
	}

	// Collect product IDs and sales order IDs for batch query
	productIDs := make(map[uint64]bool)
	salesOrderIDs := make(map[uint64]bool)
	for _, bc := range boxCodes {
		productIDs[bc.ProductID] = true
		if bc.SalesOrderID != nil {
			salesOrderIDs[*bc.SalesOrderID] = true
		}
	}

	// Batch query products
	productIDList := make([]uint64, 0, len(productIDs))
	for id := range productIDs {
		productIDList = append(productIDList, id)
	}
	products, err := s.productRepo.GetByIDs(ctx, productIDList)
	if err != nil {
		return nil, 0, err
	}
	productMap := make(map[uint64]*model.Product)
	for i := range products {
		productMap[products[i].ID] = &products[i]
	}

	// Batch query sales orders (we need to get order info including customer)
	salesOrderRepo := repository.NewSalesOrderRepository()
	customerRepo := repository.NewCustomerRepository()
	salesOrderItemRepo := repository.NewSalesOrderItemRepository()

	salesOrderMap := make(map[uint64]*model.SalesOrder)
	customerMap := make(map[uint64]*model.Customer)
	salesOrderItemMap := make(map[uint64]*model.SalesOrderItem)

	for orderID := range salesOrderIDs {
		order, err := salesOrderRepo.FindByID(ctx, orderID)
		if err == nil {
			salesOrderMap[orderID] = order
			// Get customer info
			if _, ok := customerMap[order.CustomerID]; !ok {
				customer, err := customerRepo.FindByID(ctx, order.CustomerID)
				if err == nil {
					customerMap[order.CustomerID] = customer
				}
			}
		}
	}

	// Get sales order items
	for _, bc := range boxCodes {
		if bc.SalesOrderItemID != nil {
			if _, ok := salesOrderItemMap[*bc.SalesOrderItemID]; !ok {
				item, err := salesOrderItemRepo.FindByID(ctx, *bc.SalesOrderItemID)
				if err == nil {
					salesOrderItemMap[*bc.SalesOrderItemID] = item
				}
			}
		}
	}

	// Convert to response
	result := make([]PreAllocatedBoxCodeResponse, len(boxCodes))
	for i, bc := range boxCodes {
		resp := PreAllocatedBoxCodeResponse{
			ID:             bc.ID,
			Code:           bc.Code,
			ProductID:      bc.ProductID,
			BatchNo:        bc.BatchNo,
			Quantity:       bc.Quantity,
			ProductionDate: bc.ProductionDate.Format("2006-01-02"),
			Status:         bc.Status,
			StatusText:     getBoxCodeStatusText(bc.Status),
			CreatedAt:      bc.CreatedAt.Format("2006-01-02 15:04:05"),
		}

		if bc.ExpiryDate != nil {
			s := bc.ExpiryDate.Format("2006-01-02")
			resp.ExpiryDate = &s
		}

		// Add product info
		if product, ok := productMap[bc.ProductID]; ok {
			resp.ProductCode = product.Code
			resp.ProductName = product.Name
			resp.ProductSpec = product.Spec
		}

		// Add sales order info
		if bc.SalesOrderID != nil {
			resp.SalesOrderID = *bc.SalesOrderID
			if order, ok := salesOrderMap[*bc.SalesOrderID]; ok {
				resp.SalesOrderNo = order.OrderNo
				// Get customer info
				if customer, ok := customerMap[order.CustomerID]; ok {
					resp.CustomerName = customer.Name
				}
				// Get customer PO (prefer item PO, fallback to order PO)
				resp.CustomerPO = order.CustomerPO
				if bc.SalesOrderItemID != nil {
					if item, ok := salesOrderItemMap[*bc.SalesOrderItemID]; ok {
						if item.CustomerPO != "" {
							resp.CustomerPO = item.CustomerPO
						}
					}
				}
			}
		}

		if bc.SalesOrderItemID != nil {
			resp.SalesOrderItemID = *bc.SalesOrderItemID
		}

		result[i] = resp
	}

	return result, total, nil
}

var (
	// ErrBoxCodeAlreadyShipped is returned when box code is already shipped
	ErrBoxCodeAlreadyShipped = errors.New("箱码已出库，无法取消预分配")
)

// CancelPreAllocation cancels the pre-allocation status of a box code
// Requirements: 6.3.11, 6.3.12
func (s *BoxCodeService) CancelPreAllocation(ctx context.Context, code string) error {
	// Get box code
	boxCode, err := s.boxCodeRepo.FindByCode(ctx, code)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrBoxCodeNotFound
		}
		return err
	}

	// Check if box code is pre-allocated
	if !boxCode.IsPreAllocatedBox() {
		return ErrBoxCodeNotPreAllocated
	}

	// Check if box code can be cancelled (not yet shipped)
	if !boxCode.CanCancelPreAllocation() {
		return ErrBoxCodeAlreadyShipped
	}

	// Cancel pre-allocation
	return s.boxCodeRepo.CancelPreAllocation(ctx, code)
}

// AvailableBatchResponse represents a batch number with available stock
type AvailableBatchResponse struct {
	BatchNo  string `json:"batchNo"`
	Quantity int    `json:"quantity"`
}

// GetAvailableBatchNumbers returns available batch numbers for a product
func (s *BoxCodeService) GetAvailableBatchNumbers(ctx context.Context, productID uint64) ([]string, error) {
	return s.boxCodeRepo.GetAvailableBatchNumbers(ctx, productID)
}

// GetAvailableStock returns available stock quantity for a product
func (s *BoxCodeService) GetAvailableStock(ctx context.Context, productID uint64) (int, error) {
	return s.boxCodeRepo.GetAvailableStockByProductID(ctx, productID)
}

// LatestPreAllocatedBatchResponse represents the response for latest pre-allocated batch
type LatestPreAllocatedBatchResponse struct {
	BoxCodes      []PreAllocatedBoxCodeResponse `json:"boxCodes"`
	SalesOrderID  uint64                        `json:"salesOrderId"`
	SalesOrderNo  string                        `json:"salesOrderNo"`
	CustomerName  string                        `json:"customerName"`
	CustomerPO    string                        `json:"customerPo"`
	ProductID     uint64                        `json:"productId"`
	ProductCode   string                        `json:"productCode"`
	ProductName   string                        `json:"productName"`
	TotalQuantity int                           `json:"totalQuantity"`
	BoxCount      int                           `json:"boxCount"`
	CreatedAt     string                        `json:"createdAt"`
}

// GetLatestPreAllocatedBatch returns the latest batch of pre-allocated box codes
// This is used to automatically show the most recent batch for batch inbound
// Only returns box codes created by the current user
func (s *BoxCodeService) GetLatestPreAllocatedBatch(ctx context.Context, userID uint64) (*LatestPreAllocatedBatchResponse, error) {
	boxCodes, err := s.boxCodeRepo.GetLatestPreAllocatedBatch(ctx, userID)
	if err != nil {
		return nil, err
	}

	if len(boxCodes) == 0 {
		return nil, nil
	}

	// Collect product IDs and sales order IDs
	productIDs := make(map[uint64]bool)
	salesOrderIDs := make(map[uint64]bool)
	for _, bc := range boxCodes {
		productIDs[bc.ProductID] = true
		if bc.SalesOrderID != nil {
			salesOrderIDs[*bc.SalesOrderID] = true
		}
	}

	// Batch query products
	productIDList := make([]uint64, 0, len(productIDs))
	for id := range productIDs {
		productIDList = append(productIDList, id)
	}
	products, err := s.productRepo.GetByIDs(ctx, productIDList)
	if err != nil {
		return nil, err
	}
	productMap := make(map[uint64]*model.Product)
	for i := range products {
		productMap[products[i].ID] = &products[i]
	}

	// Batch query sales orders
	salesOrderRepo := repository.NewSalesOrderRepository()
	customerRepo := repository.NewCustomerRepository()
	salesOrderItemRepo := repository.NewSalesOrderItemRepository()

	salesOrderMap := make(map[uint64]*model.SalesOrder)
	customerMap := make(map[uint64]*model.Customer)
	salesOrderItemMap := make(map[uint64]*model.SalesOrderItem)

	for orderID := range salesOrderIDs {
		order, err := salesOrderRepo.FindByID(ctx, orderID)
		if err == nil {
			salesOrderMap[orderID] = order
			if _, ok := customerMap[order.CustomerID]; !ok {
				customer, err := customerRepo.FindByID(ctx, order.CustomerID)
				if err == nil {
					customerMap[order.CustomerID] = customer
				}
			}
		}
	}

	// Get sales order items
	for _, bc := range boxCodes {
		if bc.SalesOrderItemID != nil {
			if _, ok := salesOrderItemMap[*bc.SalesOrderItemID]; !ok {
				item, err := salesOrderItemRepo.FindByID(ctx, *bc.SalesOrderItemID)
				if err == nil {
					salesOrderItemMap[*bc.SalesOrderItemID] = item
				}
			}
		}
	}

	// Build response
	result := &LatestPreAllocatedBatchResponse{
		BoxCodes:  make([]PreAllocatedBoxCodeResponse, len(boxCodes)),
		BoxCount:  len(boxCodes),
		CreatedAt: boxCodes[0].CreatedAt.Format("2006-01-02 15:04:05"),
	}

	totalQuantity := 0
	for i, bc := range boxCodes {
		totalQuantity += bc.Quantity

		resp := PreAllocatedBoxCodeResponse{
			ID:             bc.ID,
			Code:           bc.Code,
			ProductID:      bc.ProductID,
			BatchNo:        bc.BatchNo,
			Quantity:       bc.Quantity,
			ProductionDate: bc.ProductionDate.Format("2006-01-02"),
			Status:         bc.Status,
			StatusText:     getBoxCodeStatusText(bc.Status),
			CreatedAt:      bc.CreatedAt.Format("2006-01-02 15:04:05"),
		}

		if bc.ExpiryDate != nil {
			s := bc.ExpiryDate.Format("2006-01-02")
			resp.ExpiryDate = &s
		}

		// Add product info
		if product, ok := productMap[bc.ProductID]; ok {
			resp.ProductCode = product.Code
			resp.ProductName = product.Name
			resp.ProductSpec = product.Spec
			// Set batch-level info from first box code
			if i == 0 {
				result.ProductID = bc.ProductID
				result.ProductCode = product.Code
				result.ProductName = product.Name
			}
		}

		// Add sales order info
		if bc.SalesOrderID != nil {
			resp.SalesOrderID = *bc.SalesOrderID
			if order, ok := salesOrderMap[*bc.SalesOrderID]; ok {
				resp.SalesOrderNo = order.OrderNo
				if customer, ok := customerMap[order.CustomerID]; ok {
					resp.CustomerName = customer.Name
				}
				resp.CustomerPO = order.CustomerPO
				if bc.SalesOrderItemID != nil {
					if item, ok := salesOrderItemMap[*bc.SalesOrderItemID]; ok {
						if item.CustomerPO != "" {
							resp.CustomerPO = item.CustomerPO
						}
					}
				}
				// Set batch-level info from first box code
				if i == 0 {
					result.SalesOrderID = *bc.SalesOrderID
					result.SalesOrderNo = order.OrderNo
					result.CustomerPO = resp.CustomerPO
					if customer, ok := customerMap[order.CustomerID]; ok {
						result.CustomerName = customer.Name
					}
				}
			}
		}

		if bc.SalesOrderItemID != nil {
			resp.SalesOrderItemID = *bc.SalesOrderItemID
		}

		result.BoxCodes[i] = resp
	}

	result.TotalQuantity = totalQuantity

	return result, nil
}

// OnShelfBoxCodeListRequest 已上架箱码列表请求
type OnShelfBoxCodeListRequest struct {
	ProductCode string `form:"productCode"` // 产品编码（模糊搜索）
	ProductID   uint64 `form:"productId"`   // 产品ID（精确搜索）
	BatchNo     string `form:"batchNo"`     // 批次号
	Page        int    `form:"page,default=1"`
	PageSize    int    `form:"pageSize,default=20"`
}

// OnShelfBoxCodeResponse 已上架箱码响应
type OnShelfBoxCodeResponse struct {
	ID             uint64  `json:"id"`
	Code           string  `json:"code"`
	ProductID      uint64  `json:"productId"`
	ProductCode    string  `json:"productCode"`
	ProductName    string  `json:"productName"`
	ProductSpec    string  `json:"productSpec"`
	ProductUnit    string  `json:"productUnit"`
	BatchNo        string  `json:"batchNo"`
	Quantity       int     `json:"quantity"`
	ProductionDate string  `json:"productionDate"`
	ExpiryDate     *string `json:"expiryDate"`
	LocationCode   string  `json:"locationCode"`
	CreatedAt      string  `json:"createdAt"`
}

// ListOnShelfBoxCodes 获取已上架箱码列表（用于重新打印标签）
func (s *BoxCodeService) ListOnShelfBoxCodes(ctx context.Context, req *OnShelfBoxCodeListRequest) ([]OnShelfBoxCodeResponse, int64, error) {
	// 验证分页参数
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 20
	}

	// 如果提供了产品编码，先查找产品ID
	var productID *uint64
	if req.ProductCode != "" {
		// 先尝试精确匹配
		product, err := s.productRepo.FindByCode(ctx, req.ProductCode)
		if err == nil {
			productID = &product.ID
			fmt.Printf("[ListOnShelfBoxCodes] 精确匹配成功: productCode=%s, productID=%d\n", req.ProductCode, product.ID)
		} else {
			fmt.Printf("[ListOnShelfBoxCodes] 精确匹配失败: productCode=%s, err=%v\n", req.ProductCode, err)
			// 精确匹配失败，尝试模糊搜索
			status := int8(1) // 只搜索启用的产品
			products, total, err := s.productRepo.List(ctx, &repository.ProductListQuery{
				Code:     req.ProductCode,
				Status:   &status,
				Page:     1,
				PageSize: 10,
			})
			fmt.Printf("[ListOnShelfBoxCodes] 模糊搜索结果: productCode=%s, total=%d, err=%v\n", req.ProductCode, total, err)
			if err != nil {
				return nil, 0, err
			}
			if len(products) == 0 {
				fmt.Printf("[ListOnShelfBoxCodes] 未找到匹配的产品: productCode=%s\n", req.ProductCode)
				return []OnShelfBoxCodeResponse{}, 0, nil
			}
			// 使用第一个匹配的产品
			productID = &products[0].ID
			fmt.Printf("[ListOnShelfBoxCodes] 使用模糊匹配的第一个产品: productCode=%s, productID=%d\n", products[0].Code, products[0].ID)
		}
	} else if req.ProductID > 0 {
		productID = &req.ProductID
	}

	// 如果没有指定产品，返回空
	if productID == nil {
		fmt.Printf("[ListOnShelfBoxCodes] 未指定产品ID，返回空\n")
		return []OnShelfBoxCodeResponse{}, 0, nil
	}

	fmt.Printf("[ListOnShelfBoxCodes] 查询箱码: productID=%d, batchNo=%s, status=%s\n", *productID, req.BatchNo, model.BoxCodeStatusOnShelf)

	// 构建查询
	query := &repository.BoxCodeListQuery{
		ProductID: productID,
		BatchNo:   req.BatchNo,
		Status:    model.BoxCodeStatusOnShelf, // 只查询已上架的
		Page:      req.Page,
		PageSize:  req.PageSize,
	}

	boxCodes, total, err := s.boxCodeRepo.List(ctx, query)
	if err != nil {
		fmt.Printf("[ListOnShelfBoxCodes] 查询箱码失败: err=%v\n", err)
		return nil, 0, err
	}

	fmt.Printf("[ListOnShelfBoxCodes] 查询箱码结果: total=%d, count=%d\n", total, len(boxCodes))

	if len(boxCodes) == 0 {
		return []OnShelfBoxCodeResponse{}, 0, nil
	}

	// 收集产品ID和库位ID
	productIDs := make(map[uint64]bool)
	locationIDs := make(map[uint64]bool)
	for _, bc := range boxCodes {
		productIDs[bc.ProductID] = true
		if bc.LocationID != nil {
			locationIDs[*bc.LocationID] = true
		}
	}

	// 批量查询产品
	productIDList := make([]uint64, 0, len(productIDs))
	for id := range productIDs {
		productIDList = append(productIDList, id)
	}
	products, err := s.productRepo.GetByIDs(ctx, productIDList)
	if err != nil {
		return nil, 0, err
	}
	productMap := make(map[uint64]*model.Product)
	for i := range products {
		productMap[products[i].ID] = &products[i]
	}

	// 批量查询库位
	locationRepo := repository.NewLocationRepository()
	locationMap := make(map[uint64]*model.Location)
	for locID := range locationIDs {
		loc, err := locationRepo.FindByID(ctx, locID)
		if err == nil {
			locationMap[locID] = loc
		}
	}

	// 构建响应
	result := make([]OnShelfBoxCodeResponse, len(boxCodes))
	for i, bc := range boxCodes {
		resp := OnShelfBoxCodeResponse{
			ID:             bc.ID,
			Code:           bc.Code,
			ProductID:      bc.ProductID,
			BatchNo:        bc.BatchNo,
			Quantity:       bc.Quantity,
			ProductionDate: bc.ProductionDate.Format("2006-01-02"),
			CreatedAt:      bc.CreatedAt.Format("2006-01-02 15:04:05"),
		}

		if bc.ExpiryDate != nil {
			s := bc.ExpiryDate.Format("2006-01-02")
			resp.ExpiryDate = &s
		}

		// 添加产品信息
		if product, ok := productMap[bc.ProductID]; ok {
			resp.ProductCode = product.Code
			resp.ProductName = product.Name
			resp.ProductSpec = product.Spec
			resp.ProductUnit = product.Unit
		}

		// 添加库位信息
		if bc.LocationID != nil {
			if loc, ok := locationMap[*bc.LocationID]; ok {
				resp.LocationCode = loc.Code
			}
		}

		result[i] = resp
	}

	return result, total, nil
}

// GetBatchLabelDataByCodes 批量获取箱码标签数据（用于重新打印）
func (s *BoxCodeService) GetBatchLabelDataByCodes(ctx context.Context, codes []string) ([]BoxCodeLabelData, error) {
	if len(codes) == 0 {
		return []BoxCodeLabelData{}, nil
	}

	result := make([]BoxCodeLabelData, 0, len(codes))
	for _, code := range codes {
		labelData, err := s.GetBoxCodeLabelDataByCode(ctx, code)
		if err != nil {
			continue // 跳过不存在的箱码
		}
		result = append(result, *labelData)
	}

	return result, nil
}
