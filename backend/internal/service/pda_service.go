package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"

	"wms/internal/model"
	ctxpkg "wms/internal/pkg/context"
	"wms/internal/pkg/database"
	"wms/internal/repository"
)

var (
	// ErrLocationDisabled is returned when location is disabled
	ErrLocationDisabled = errors.New("库位已禁用")
	// ErrBoxCodeNotPendingPutaway is returned when box code is not pending putaway
	ErrBoxCodeNotPendingPutaway = errors.New("箱码不是待上架状态")
	// ErrInvalidBarcode is returned when barcode is invalid
	ErrInvalidBarcode = errors.New("无效的条码")
)

// PDAService handles PDA business logic
type PDAService struct {
	boxCodeRepo        *repository.BoxCodeRepository
	boxCodeTraceRepo   *repository.BoxCodeTraceRepository
	locationRepo       *repository.LocationRepository
	productRepo        *repository.ProductRepository
	userRepo           *repository.UserRepository
	inboundOrderRepo   *repository.InboundOrderRepository
	inboundItemRepo    *repository.InboundOrderItemRepository
	outboundOrderRepo  *repository.OutboundOrderRepository
	salesOrderRepo     *repository.SalesOrderRepository
	salesOrderItemRepo *repository.SalesOrderItemRepository
	customerRepo       *repository.CustomerRepository
	reservationService *InventoryReservationService
}

// NewPDAService creates a new PDAService
func NewPDAService() *PDAService {
	return &PDAService{
		boxCodeRepo:        repository.NewBoxCodeRepository(),
		boxCodeTraceRepo:   repository.NewBoxCodeTraceRepository(),
		locationRepo:       repository.NewLocationRepository(),
		productRepo:        repository.NewProductRepository(),
		userRepo:           repository.NewUserRepository(),
		inboundOrderRepo:   repository.NewInboundOrderRepository(),
		inboundItemRepo:    repository.NewInboundOrderItemRepository(),
		outboundOrderRepo:  repository.NewOutboundOrderRepository(),
		salesOrderRepo:     repository.NewSalesOrderRepository(),
		salesOrderItemRepo: repository.NewSalesOrderItemRepository(),
		customerRepo:       repository.NewCustomerRepository(),
		reservationService: NewInventoryReservationService(),
	}
}

// ScanLocationRequest represents the request for scanning a location barcode
type ScanLocationRequest struct {
	Barcode string `json:"barcode" binding:"required"`
}

// ScanLocationResponse represents the response for scanning a location barcode
type ScanLocationResponse struct {
	LocationID    uint64 `json:"locationId"`
	LocationCode  string `json:"locationCode"`
	WarehouseID   uint64 `json:"warehouseId"`
	WarehouseName string `json:"warehouseName"`
	Zone          string `json:"zone"`
	Row           string `json:"row"`
	Shelf         string `json:"shelf"`
	Level         string `json:"level"`
}

// ScanLocation scans a location barcode and returns location info
// Requirements: 6.1.1, 6.1.2
// Supports both barcode format (LOC:A-01-02-03) and direct code (A-01-02-03)
func (s *PDAService) ScanLocation(ctx context.Context, req *ScanLocationRequest) (*ScanLocationResponse, error) {
	barcode := req.Barcode

	// Try to find location by barcode first
	location, err := s.locationRepo.FindByBarcode(ctx, barcode)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// If not found by barcode, try adding LOC: prefix
			if !strings.HasPrefix(barcode, "LOC:") {
				location, err = s.locationRepo.FindByBarcode(ctx, "LOC:"+barcode)
				if err != nil {
					if errors.Is(err, gorm.ErrRecordNotFound) {
						return nil, ErrLocationNotFound
					}
					return nil, err
				}
			} else {
				return nil, ErrLocationNotFound
			}
		} else {
			return nil, err
		}
	}

	// Check if location is enabled
	if !location.IsEnabled() {
		return nil, ErrLocationDisabled
	}

	warehouseName := ""
	if location.Warehouse != nil {
		warehouseName = location.Warehouse.Name
	}

	return &ScanLocationResponse{
		LocationID:    location.ID,
		LocationCode:  location.Code,
		WarehouseID:   location.WarehouseID,
		WarehouseName: warehouseName,
		Zone:          location.Zone,
		Row:           location.Row,
		Shelf:         location.Shelf,
		Level:         location.Level,
	}, nil
}

// PutawayRequest represents the request for putaway operation
type PutawayRequest struct {
	LocationID uint64 `json:"locationId" binding:"required"`
	BoxCode    string `json:"boxCode" binding:"required"`
}

// PutawayResponse represents the response for putaway operation
type PutawayResponse struct {
	BoxCode       string  `json:"boxCode"`
	ProductCode   string  `json:"productCode"`
	ProductName   string  `json:"productName"`
	ProductSpec   string  `json:"productSpec"`
	Quantity      int     `json:"quantity"`
	BatchNo       string  `json:"batchNo"`
	LocationCode  string  `json:"locationCode"`
	ExpiryDate    *string `json:"expiryDate"`
	QualityStatus string  `json:"qualityStatus"`
	Message       string  `json:"message"`
}

// Putaway performs the putaway operation for a box code
// Requirements: 6.1.3-6.1.10
// Supports two modes:
// 1. pending_inbound: Auto-create inbound order (quick print mode)
// 2. pending_putaway: Normal putaway (pre-created inbound order mode)
// Also supports QR code content parsing to extract box code
func (s *PDAService) Putaway(ctx context.Context, req *PutawayRequest) (*PutawayResponse, error) {
	// Get current user ID from context
	operatorID := ctxpkg.GetUserID(ctx)

	// Try to extract box code from QR content (handles custom QR formats)
	boxCodeStr, _ := s.extractBoxCodeFromQRContent(ctx, req.BoxCode)

	// Find the box code
	boxCode, err := s.boxCodeRepo.FindByCode(ctx, boxCodeStr)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// If extracted code not found, try original input
			if boxCodeStr != req.BoxCode {
				boxCode, err = s.boxCodeRepo.FindByCode(ctx, req.BoxCode)
				if err != nil {
					if errors.Is(err, gorm.ErrRecordNotFound) {
						return nil, ErrBoxCodeNotFound
					}
					return nil, err
				}
			} else {
				return nil, ErrBoxCodeNotFound
			}
		} else {
			return nil, err
		}
	}

	// Check box code status
	if boxCode.IsOnShelf() {
		return nil, ErrBoxCodeAlreadyOnShelf
	}

	// Support both pending_inbound and pending_putaway status
	if !boxCode.IsPendingInbound() && !boxCode.IsPendingPutaway() {
		return nil, errors.New("箱码状态不正确，无法上架")
	}

	// Find the location
	location, err := s.locationRepo.FindByID(ctx, req.LocationID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrLocationNotFound
		}
		return nil, err
	}

	// Check if location is enabled
	if !location.IsEnabled() {
		return nil, ErrLocationDisabled
	}

	// Get product info
	product, err := s.productRepo.FindByID(ctx, boxCode.ProductID)
	if err != nil {
		return nil, err
	}

	// Start transaction
	db := database.GetDB()
	tx := db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Use tx.WithContext to ensure context is passed for BeforeCreate/BeforeUpdate hooks
	txWithCtx := tx.WithContext(ctx)

	// If box code is pending_inbound (quick print mode), auto-create inbound order
	if boxCode.IsPendingInbound() {
		if err := s.autoCreateInboundOrder(ctx, tx, boxCode, operatorID); err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	// Record quantity before update
	quantityBefore := 0 // Box was not on shelf before
	quantityAfter := boxCode.Quantity

	// Update box code status and location
	boxCode.Status = model.BoxCodeStatusOnShelf
	boxCode.LocationID = &req.LocationID
	if err := txWithCtx.Save(boxCode).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Create trace record
	trace := &model.BoxCodeTrace{
		BoxCode:        boxCode.Code,
		Action:         model.BoxCodeTraceActionPutaway,
		ToLocationID:   &req.LocationID,
		QuantityChange: &boxCode.Quantity,
		QuantityBefore: &quantityBefore,
		QuantityAfter:  &quantityAfter,
		OperatorID:     &operatorID,
		Remark:         "PDA扫码上架",
	}
	if err := txWithCtx.Create(trace).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// Requirements 4.1, 4.2, 4.3, 4.4: Trigger inventory reservation for non-pre-allocated box codes
	// This will allocate the newly available inventory to waiting orders by delivery date priority
	isPreAllocated := boxCode.IsPreAllocatedBox()
	if !isPreAllocated && boxCode.Quantity > 0 {
		if err := s.reservationService.ReserveOnInbound(ctx, boxCode.ProductID, boxCode.Quantity, isPreAllocated); err != nil {
			// Log the error but don't fail the putaway operation
			// The putaway is successful, just the reservation allocation failed
			fmt.Printf("Warning: Failed to allocate inventory for product %d after putaway: %v\n", boxCode.ProductID, err)
		}
	}

	// Prepare response
	var expiryDateStr *string
	if boxCode.ExpiryDate != nil {
		str := boxCode.ExpiryDate.Format("2006-01-02")
		expiryDateStr = &str
	}

	return &PutawayResponse{
		BoxCode:       boxCode.Code,
		ProductCode:   product.Code,
		ProductName:   product.Name,
		ProductSpec:   product.Spec,
		Quantity:      boxCode.Quantity,
		BatchNo:       boxCode.BatchNo,
		LocationCode:  location.Code,
		ExpiryDate:    expiryDateStr,
		QualityStatus: boxCode.QualityStatus,
		Message:       "上架成功",
	}, nil
}

// LocationPutawayStatsRequest represents the request for getting location putaway stats
type LocationPutawayStatsRequest struct {
	LocationID uint64 `form:"locationId" binding:"required"`
}

// LocationPutawayStatsResponse represents the response for location putaway stats
type LocationPutawayStatsResponse struct {
	LocationID    uint64 `json:"locationId"`
	LocationCode  string `json:"locationCode"`
	BoxCount      int64  `json:"boxCount"`
	TotalQuantity int64  `json:"totalQuantity"`
}

// GetLocationPutawayStats returns the putaway statistics for a location
// Requirements: 6.1.9
func (s *PDAService) GetLocationPutawayStats(ctx context.Context, locationID uint64) (*LocationPutawayStatsResponse, error) {
	// Find the location
	location, err := s.locationRepo.FindByID(ctx, locationID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrLocationNotFound
		}
		return nil, err
	}

	// Get box codes at this location
	db := database.GetDB()
	var stats struct {
		BoxCount      int64
		TotalQuantity int64
	}

	err = db.Model(&model.BoxCode{}).
		Select("COUNT(*) as box_count, COALESCE(SUM(quantity), 0) as total_quantity").
		Where("location_id = ? AND status = ?", locationID, model.BoxCodeStatusOnShelf).
		Scan(&stats).Error
	if err != nil {
		return nil, err
	}

	return &LocationPutawayStatsResponse{
		LocationID:    location.ID,
		LocationCode:  location.Code,
		BoxCount:      stats.BoxCount,
		TotalQuantity: stats.TotalQuantity,
	}, nil
}

// ScanBoxCodeRequest represents the request for scanning a box code
type ScanBoxCodeRequest struct {
	BoxCode string `json:"boxCode" binding:"required"`
}

// ScanBoxCodeResponse represents the response for scanning a box code
type ScanBoxCodeResponse struct {
	BoxCode          string  `json:"boxCode"`
	ProductID        uint64  `json:"productId"`
	ProductCode      string  `json:"productCode"`
	ProductName      string  `json:"productName"`
	ProductSpec      string  `json:"productSpec"`
	ProductUnit      string  `json:"productUnit"`
	Quantity         int     `json:"quantity"`
	BatchNo          string  `json:"batchNo"`
	ProductionDate   string  `json:"productionDate"`
	ExpiryDate       *string `json:"expiryDate"`
	Status           string  `json:"status"`
	QualityStatus    string  `json:"qualityStatus"`
	IsFrozen         bool    `json:"isFrozen"`
	LocationID       *uint64 `json:"locationId"`
	LocationCode     string  `json:"locationCode"`
	IsPreAllocated   bool    `json:"isPreAllocated"`
	SalesOrderID     *uint64 `json:"salesOrderId"`
	SalesOrderNo     string  `json:"salesOrderNo"`
	SalesOrderItemID *uint64 `json:"salesOrderItemId"`
	CustomerName     string  `json:"customerName"`
	CustomerPO       string  `json:"customerPo"`
}

// extractBoxCodeFromQRContent attempts to extract a valid box code from QR code content
// Supports multiple formats:
// 1. Pure box code: "BX20260120001"
// 2. Pipe-separated (box code first): "BX20260120001|ProductCode|ProductName"
// 3. Comma-separated (box code first): "BX20260120001,ProductCode,ProductName"
// 4. JSON format: {"code":"BX20260120001",...}
// 5. URL format: "...?code=BX20260120001&..."
func (s *PDAService) extractBoxCodeFromQRContent(ctx context.Context, content string) (string, error) {
	// Box code pattern: starts with BX followed by digits, or other common prefixes
	boxCodePattern := regexp.MustCompile(`\b(BX\d{10,20})\b`)

	// Try direct match first (pure box code)
	if match := boxCodePattern.FindString(content); match != "" {
		// Verify this box code exists in database
		_, err := s.boxCodeRepo.FindByCode(ctx, match)
		if err == nil {
			return match, nil
		}
	}

	// Try pipe-separated format (first segment)
	if strings.Contains(content, "|") {
		parts := strings.Split(content, "|")
		if len(parts) > 0 {
			candidate := strings.TrimSpace(parts[0])
			_, err := s.boxCodeRepo.FindByCode(ctx, candidate)
			if err == nil {
				return candidate, nil
			}
		}
	}

	// Try comma-separated format (first segment)
	if strings.Contains(content, ",") {
		parts := strings.Split(content, ",")
		if len(parts) > 0 {
			candidate := strings.TrimSpace(parts[0])
			_, err := s.boxCodeRepo.FindByCode(ctx, candidate)
			if err == nil {
				return candidate, nil
			}
		}
	}

	// Try semicolon-separated format (first segment)
	if strings.Contains(content, ";") {
		parts := strings.Split(content, ";")
		if len(parts) > 0 {
			candidate := strings.TrimSpace(parts[0])
			_, err := s.boxCodeRepo.FindByCode(ctx, candidate)
			if err == nil {
				return candidate, nil
			}
		}
	}

	// Try newline-separated format (first line)
	if strings.Contains(content, "\n") {
		parts := strings.Split(content, "\n")
		if len(parts) > 0 {
			candidate := strings.TrimSpace(parts[0])
			_, err := s.boxCodeRepo.FindByCode(ctx, candidate)
			if err == nil {
				return candidate, nil
			}
		}
	}

	// Try to find any box code pattern in the content
	matches := boxCodePattern.FindAllString(content, -1)
	for _, match := range matches {
		_, err := s.boxCodeRepo.FindByCode(ctx, match)
		if err == nil {
			return match, nil
		}
	}

	// If nothing found, return the original content (might be a valid box code itself)
	return content, nil
}

// ScanBoxCode scans a box code and returns its details
// Supports both direct box code scanning and QR code content parsing
func (s *PDAService) ScanBoxCode(ctx context.Context, req *ScanBoxCodeRequest) (*ScanBoxCodeResponse, error) {
	// Try to extract box code from QR content (handles custom QR formats)
	boxCodeStr, _ := s.extractBoxCodeFromQRContent(ctx, req.BoxCode)

	// Find the box code
	boxCode, err := s.boxCodeRepo.FindByCode(ctx, boxCodeStr)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// If extracted code not found, try original input
			if boxCodeStr != req.BoxCode {
				boxCode, err = s.boxCodeRepo.FindByCode(ctx, req.BoxCode)
				if err != nil {
					if errors.Is(err, gorm.ErrRecordNotFound) {
						return nil, ErrBoxCodeNotFound
					}
					return nil, err
				}
			} else {
				return nil, ErrBoxCodeNotFound
			}
		} else {
			return nil, err
		}
	}

	// Get product info
	product, err := s.productRepo.FindByID(ctx, boxCode.ProductID)
	if err != nil {
		return nil, err
	}

	// Get location info if available
	locationCode := ""
	if boxCode.LocationID != nil {
		location, err := s.locationRepo.FindByID(ctx, *boxCode.LocationID)
		if err == nil {
			locationCode = location.Code
		}
	}

	// Get pre-allocation info if available
	salesOrderNo := ""
	customerName := ""
	customerPO := ""
	if boxCode.IsPreAllocatedBox() && boxCode.SalesOrderID != nil {
		salesOrder, err := s.salesOrderRepo.FindByID(ctx, *boxCode.SalesOrderID)
		if err == nil {
			salesOrderNo = salesOrder.OrderNo
			// Get customer info
			customer, err := s.customerRepo.FindByID(ctx, salesOrder.CustomerID)
			if err == nil {
				customerName = customer.Name
			}
			// Get customer PO from sales order item if available
			if boxCode.SalesOrderItemID != nil {
				salesOrderItem, err := s.salesOrderItemRepo.FindByID(ctx, *boxCode.SalesOrderItemID)
				if err == nil {
					customerPO = salesOrderItem.GetEffectivePO(salesOrder.CustomerPO)
				}
			} else {
				customerPO = salesOrder.CustomerPO
			}
		}
	}

	// Prepare response
	var expiryDateStr *string
	if boxCode.ExpiryDate != nil {
		str := boxCode.ExpiryDate.Format("2006-01-02")
		expiryDateStr = &str
	}

	return &ScanBoxCodeResponse{
		BoxCode:          boxCode.Code,
		ProductID:        boxCode.ProductID,
		ProductCode:      product.Code,
		ProductName:      product.Name,
		ProductSpec:      product.Spec,
		ProductUnit:      product.Unit,
		Quantity:         boxCode.Quantity,
		BatchNo:          boxCode.BatchNo,
		ProductionDate:   boxCode.ProductionDate.Format("2006-01-02"),
		ExpiryDate:       expiryDateStr,
		Status:           boxCode.Status,
		QualityStatus:    boxCode.QualityStatus,
		IsFrozen:         boxCode.IsFrozen == 1,
		LocationID:       boxCode.LocationID,
		LocationCode:     locationCode,
		IsPreAllocated:   boxCode.IsPreAllocatedBox(),
		SalesOrderID:     boxCode.SalesOrderID,
		SalesOrderNo:     salesOrderNo,
		SalesOrderItemID: boxCode.SalesOrderItemID,
		CustomerName:     customerName,
		CustomerPO:       customerPO,
	}, nil
}

// autoCreateInboundOrder automatically creates an inbound order for quick-print box codes
func (s *PDAService) autoCreateInboundOrder(ctx context.Context, tx *gorm.DB, boxCode *model.BoxCode, operatorID uint64) error {
	// Generate inbound order number (format: RK + YYYYMMDDHHMMSS)
	orderNo := fmt.Sprintf("RK%s", time.Now().Format("20060102150405"))

	// Use tx.WithContext to ensure context is passed for BeforeCreate hook
	txWithCtx := tx.WithContext(ctx)

	// Create inbound order with CreatedBy set
	inboundOrder := &model.InboundOrder{
		OrderNo:       orderNo,
		Type:          model.InboundOrderTypeProduction,
		Status:        model.InboundOrderStatusConfirmed,
		OperatorID:    &operatorID,
		OrderDate:     boxCode.ProductionDate,
		AutoGenerated: 1,
	}
	// Set CreatedBy through BaseModel (will be used by BeforeCreate hook)
	inboundOrder.CreatedBy = operatorID
	inboundOrder.UpdatedBy = operatorID

	if err := txWithCtx.Create(inboundOrder).Error; err != nil {
		return err
	}

	// Create inbound order item
	item := &model.InboundOrderItem{
		InboundOrderID: inboundOrder.ID,
		ProductID:      boxCode.ProductID,
		BoxCount:       1,
		QuantityPerBox: boxCode.Quantity,
		TotalQuantity:  boxCode.Quantity,
		BatchNo:        boxCode.BatchNo,
		ProductionDate: boxCode.ProductionDate,
		CreatedBy:      operatorID,
	}

	if err := txWithCtx.Create(item).Error; err != nil {
		return err
	}

	// Update box code with inbound order info
	boxCode.InboundOrderID = &inboundOrder.ID
	boxCode.InboundItemID = &item.ID

	return nil
}

// DirectShipRequest represents the request for direct ship operation
type DirectShipRequest struct {
	BoxCode string `json:"boxCode" binding:"required"`
}

// DirectShipResponse represents the response for direct ship operation
type DirectShipResponse struct {
	BoxCode         string `json:"boxCode"`
	ProductCode     string `json:"productCode"`
	ProductName     string `json:"productName"`
	ProductSpec     string `json:"productSpec"`
	Quantity        int    `json:"quantity"`
	BatchNo         string `json:"batchNo"`
	SalesOrderNo    string `json:"salesOrderNo"`
	CustomerName    string `json:"customerName"`
	CustomerPO      string `json:"customerPo"`
	InboundOrderNo  string `json:"inboundOrderNo"`
	OutboundOrderNo string `json:"outboundOrderNo"`
	Message         string `json:"message"`
}

// ErrBoxCodeNotPreAllocated is returned when box code is not pre-allocated
var ErrBoxCodeNotPreAllocated = errors.New("箱码不是预分配状态")

// ErrSalesOrderItemNotFound is returned when sales order item is not found
var ErrSalesOrderItemNotFound = errors.New("销售订单明细不存在")

// ErrSalesOrderCancelled is returned when sales order is cancelled
var ErrSalesOrderCancelled = errors.New("销售订单已取消")

// ErrSalesOrderCompleted is returned when sales order is already completed
var ErrSalesOrderCompleted = errors.New("销售订单已完成")

// DirectShip performs the direct ship operation for a pre-allocated box code
// Requirements: 6.3.5, 6.3.6, 6.3.7, 6.3.8, 6.3.9
// Also supports QR code content parsing to extract box code
func (s *PDAService) DirectShip(ctx context.Context, req *DirectShipRequest) (*DirectShipResponse, error) {
	// Get current user ID from context
	operatorID := ctxpkg.GetUserID(ctx)

	// Try to extract box code from QR content (handles custom QR formats)
	boxCodeStr, _ := s.extractBoxCodeFromQRContent(ctx, req.BoxCode)

	// 1. Find the box code
	boxCode, err := s.boxCodeRepo.FindByCode(ctx, boxCodeStr)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// If extracted code not found, try original input
			if boxCodeStr != req.BoxCode {
				boxCode, err = s.boxCodeRepo.FindByCode(ctx, req.BoxCode)
				if err != nil {
					if errors.Is(err, gorm.ErrRecordNotFound) {
						return nil, ErrBoxCodeNotFound
					}
					return nil, err
				}
			} else {
				return nil, ErrBoxCodeNotFound
			}
		} else {
			return nil, err
		}
	}

	// 2. Check if box code is pre-allocated
	if !boxCode.IsPreAllocatedBox() {
		return nil, ErrBoxCodeNotPreAllocated
	}

	// 3. Check box code status - must be pending_inbound (not yet shipped)
	if !boxCode.IsPendingInbound() {
		return nil, errors.New("箱码状态不正确，无法直发出库")
	}

	// 4. Validate sales order exists and is valid
	if boxCode.SalesOrderID == nil {
		return nil, errors.New("预分配箱码未关联销售订单")
	}
	salesOrder, err := s.salesOrderRepo.FindByID(ctx, *boxCode.SalesOrderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSalesOrderNotFound
		}
		return nil, err
	}

	// 5. Check sales order status
	if salesOrder.IsCancelled() {
		return nil, ErrSalesOrderCancelled
	}
	if salesOrder.IsCompleted() {
		return nil, ErrSalesOrderCompleted
	}

	// 6. Validate sales order item exists
	if boxCode.SalesOrderItemID == nil {
		return nil, errors.New("预分配箱码未关联销售订单明细")
	}
	salesOrderItem, err := s.salesOrderItemRepo.FindByID(ctx, *boxCode.SalesOrderItemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSalesOrderItemNotFound
		}
		return nil, err
	}

	// 7. Get product info
	product, err := s.productRepo.FindByID(ctx, boxCode.ProductID)
	if err != nil {
		return nil, err
	}

	// 8. Get customer info
	customer, err := s.customerRepo.FindByID(ctx, salesOrder.CustomerID)
	if err != nil {
		return nil, fmt.Errorf("获取客户信息失败: %v", err)
	}

	// 9. Start transaction
	db := database.GetDB()
	tx := db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Use tx.WithContext to ensure context is passed for BeforeCreate hook
	txWithCtx := tx.WithContext(ctx)

	// 10. Generate inbound order number (format: IN + YYYYMMDDHHMMSS + DS for direct ship)
	inboundOrderNo := fmt.Sprintf("IN%sDS", time.Now().Format("20060102150405"))

	// 11. Create inbound order (type: direct_ship)
	inboundOrder := &model.InboundOrder{
		OrderNo:       inboundOrderNo,
		Type:          model.InboundOrderTypeDirectShip,
		Status:        model.InboundOrderStatusConfirmed,
		OperatorID:    &operatorID,
		OrderDate:     boxCode.ProductionDate,
		AutoGenerated: 1,
	}
	// Set CreatedBy through BaseModel (will be used by BeforeCreate hook)
	inboundOrder.CreatedBy = operatorID
	inboundOrder.UpdatedBy = operatorID
	if err := txWithCtx.Create(inboundOrder).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("创建入库单失败: %v", err)
	}

	// 12. Create inbound order item
	inboundItem := &model.InboundOrderItem{
		InboundOrderID: inboundOrder.ID,
		ProductID:      boxCode.ProductID,
		BoxCount:       1,
		QuantityPerBox: boxCode.Quantity,
		TotalQuantity:  boxCode.Quantity,
		BatchNo:        boxCode.BatchNo,
		ProductionDate: boxCode.ProductionDate,
		CreatedBy:      operatorID,
	}
	if err := txWithCtx.Create(inboundItem).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("创建入库单明细失败: %v", err)
	}

	// 13. Generate outbound order number (format: OUT + YYYYMMDDHHMMSS + DS for direct ship)
	outboundOrderNo := fmt.Sprintf("OUT%sDS", time.Now().Format("20060102150405"))

	// 14. Create outbound order (type: direct_ship)
	outboundOrder := &model.OutboundOrder{
		OrderNo:       outboundOrderNo,
		SalesOrderID:  boxCode.SalesOrderID,
		Type:          model.OutboundOrderTypeDirectShip,
		Status:        model.OutboundOrderStatusCompleted,
		OperatorID:    &operatorID,
		OrderDate:     time.Now(),
		AutoGenerated: 1,
	}
	// Set CreatedBy through BaseModel
	outboundOrder.CreatedBy = operatorID
	outboundOrder.UpdatedBy = operatorID
	if err := txWithCtx.Create(outboundOrder).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("创建出库单失败: %v", err)
	}

	// 15. Create outbound order item
	outboundItem := &model.OutboundOrderItem{
		OutboundOrderID: outboundOrder.ID,
		ProductID:       boxCode.ProductID,
		Quantity:        boxCode.Quantity,
		PickedQuantity:  boxCode.Quantity,
		CreatedBy:       operatorID,
		CreatedAt:       time.Now(),
	}
	if err := txWithCtx.Create(outboundItem).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("创建出库单明细失败: %v", err)
	}

	// 16. Create pick record
	pickRecord := &model.PickRecord{
		OutboundOrderID: outboundOrder.ID,
		OutboundItemID:  outboundItem.ID,
		BoxCode:         boxCode.Code,
		LocationID:      0, // No location for direct ship
		Quantity:        boxCode.Quantity,
		OperatorID:      &operatorID,
		PickedAt:        time.Now(),
	}
	if err := txWithCtx.Create(pickRecord).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("创建拣货记录失败: %v", err)
	}

	// 17. Update box code status to picked and link to inbound order
	boxCode.Status = model.BoxCodeStatusPicked
	boxCode.InboundOrderID = &inboundOrder.ID
	boxCode.InboundItemID = &inboundItem.ID
	if err := txWithCtx.Save(boxCode).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("更新箱码状态失败: %v", err)
	}

	// 18. Update sales order item shipped quantity
	newShippedQty := salesOrderItem.ShippedQuantity + boxCode.Quantity
	if err := txWithCtx.Model(&model.SalesOrderItem{}).
		Where("id = ?", salesOrderItem.ID).
		Update("shipped_quantity", newShippedQty).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("更新销售订单明细出库数量失败: %v", err)
	}

	// 19. Update sales order status based on shipped quantities
	// Get all items for this sales order to check overall status
	var allItems []model.SalesOrderItem
	if err := txWithCtx.Where("sales_order_id = ?", salesOrder.ID).Find(&allItems).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("获取销售订单明细失败: %v", err)
	}

	// Update the current item's shipped quantity in memory for status calculation
	for i := range allItems {
		if allItems[i].ID == salesOrderItem.ID {
			allItems[i].ShippedQuantity = newShippedQty
		}
	}

	// Calculate new order status
	newOrderStatus := calculateSalesOrderStatus(allItems)
	if newOrderStatus != salesOrder.Status {
		if err := txWithCtx.Model(&model.SalesOrder{}).
			Where("id = ?", salesOrder.ID).
			Update("status", newOrderStatus).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("更新销售订单状态失败: %v", err)
		}
	}

	// 20. Create trace record for direct ship
	quantityBefore := boxCode.Quantity
	quantityAfter := 0
	quantityChange := -boxCode.Quantity
	trace := &model.BoxCodeTrace{
		BoxCode:        boxCode.Code,
		Action:         model.BoxCodeTraceActionPick,
		QuantityChange: &quantityChange,
		QuantityBefore: &quantityBefore,
		QuantityAfter:  &quantityAfter,
		RelatedOrderNo: outboundOrderNo,
		OperatorID:     &operatorID,
		Remark:         fmt.Sprintf("预分配直发出库，关联销售订单: %s", salesOrder.OrderNo),
	}
	if err := txWithCtx.Create(trace).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("创建流转记录失败: %v", err)
	}

	// 21. Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// 22. Get customer PO
	customerPO := salesOrderItem.GetEffectivePO(salesOrder.CustomerPO)

	return &DirectShipResponse{
		BoxCode:         boxCode.Code,
		ProductCode:     product.Code,
		ProductName:     product.Name,
		ProductSpec:     product.Spec,
		Quantity:        boxCode.Quantity,
		BatchNo:         boxCode.BatchNo,
		SalesOrderNo:    salesOrder.OrderNo,
		CustomerName:    customer.Name,
		CustomerPO:      customerPO,
		InboundOrderNo:  inboundOrderNo,
		OutboundOrderNo: outboundOrderNo,
		Message:         "直发出库成功",
	}, nil
}

// calculateSalesOrderStatus calculates the sales order status based on item shipped quantities
func calculateSalesOrderStatus(items []model.SalesOrderItem) string {
	if len(items) == 0 {
		return model.SalesOrderStatusPending
	}

	totalQuantity := 0
	totalShipped := 0

	for _, item := range items {
		totalQuantity += item.Quantity
		totalShipped += item.ShippedQuantity
	}

	if totalShipped == 0 {
		return model.SalesOrderStatusPending
	}
	if totalShipped >= totalQuantity {
		return model.SalesOrderStatusCompleted
	}
	return model.SalesOrderStatusPartial
}

// BatchPutawayRequest represents the request for batch putaway operation
type BatchPutawayRequest struct {
	LocationID uint64   `json:"locationId" binding:"required"`
	BoxCodes   []string `json:"boxCodes" binding:"required,min=1"`
}

// BatchPutawayResponse represents the response for batch putaway operation
type BatchPutawayResponse struct {
	SuccessCount   int      `json:"successCount"`
	TotalQuantity  int      `json:"totalQuantity"`
	FailedBoxCodes []string `json:"failedBoxCodes,omitempty"`
	Message        string   `json:"message"`
}

// BatchPutaway performs batch putaway operation for multiple box codes
func (s *PDAService) BatchPutaway(ctx context.Context, req *BatchPutawayRequest) (*BatchPutawayResponse, error) {
	// Get current user ID from context
	operatorID := ctxpkg.GetUserID(ctx)

	// Find the location
	location, err := s.locationRepo.FindByID(ctx, req.LocationID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrLocationNotFound
		}
		return nil, err
	}

	// Check if location is enabled
	if !location.IsEnabled() {
		return nil, ErrLocationDisabled
	}

	// Start transaction
	db := database.GetDB()
	tx := db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Use tx.WithContext to ensure context is passed for hooks
	txWithCtx := tx.WithContext(ctx)

	successCount := 0
	totalQuantity := 0
	var failedBoxCodes []string

	// Collect all valid box codes first, separating pending_inbound from pending_putaway
	var pendingInboundBoxCodes []*model.BoxCode
	var pendingPutawayBoxCodes []*model.BoxCode

	for _, boxCodeStr := range req.BoxCodes {
		// Try to extract box code from QR content
		extractedCode, _ := s.extractBoxCodeFromQRContent(ctx, boxCodeStr)

		// Find the box code
		boxCode, err := s.boxCodeRepo.FindByCode(ctx, extractedCode)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// Try original input
				if extractedCode != boxCodeStr {
					boxCode, err = s.boxCodeRepo.FindByCode(ctx, boxCodeStr)
					if err != nil {
						failedBoxCodes = append(failedBoxCodes, boxCodeStr)
						continue
					}
				} else {
					failedBoxCodes = append(failedBoxCodes, boxCodeStr)
					continue
				}
			} else {
				failedBoxCodes = append(failedBoxCodes, boxCodeStr)
				continue
			}
		}

		// Check box code status
		if boxCode.IsOnShelf() {
			failedBoxCodes = append(failedBoxCodes, boxCodeStr)
			continue
		}

		// Categorize by status
		if boxCode.IsPendingInbound() {
			pendingInboundBoxCodes = append(pendingInboundBoxCodes, boxCode)
		} else if boxCode.IsPendingPutaway() {
			pendingPutawayBoxCodes = append(pendingPutawayBoxCodes, boxCode)
		} else {
			failedBoxCodes = append(failedBoxCodes, boxCodeStr)
		}
	}

	// Create ONE inbound order for all pending_inbound box codes
	if len(pendingInboundBoxCodes) > 0 {
		if err := s.batchAutoCreateInboundOrder(ctx, tx, pendingInboundBoxCodes, operatorID); err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("创建入库单失败: %v", err)
		}
	}

	// Process all valid box codes (both pending_inbound and pending_putaway)
	allValidBoxCodes := append(pendingInboundBoxCodes, pendingPutawayBoxCodes...)

	for _, boxCode := range allValidBoxCodes {
		// Record quantity before update
		quantityBefore := 0
		quantityAfter := boxCode.Quantity

		// Update box code status and location
		boxCode.Status = model.BoxCodeStatusOnShelf
		boxCode.LocationID = &req.LocationID
		if err := txWithCtx.Save(boxCode).Error; err != nil {
			failedBoxCodes = append(failedBoxCodes, boxCode.Code)
			continue
		}

		// Create trace record
		trace := &model.BoxCodeTrace{
			BoxCode:        boxCode.Code,
			Action:         model.BoxCodeTraceActionPutaway,
			ToLocationID:   &req.LocationID,
			QuantityChange: &boxCode.Quantity,
			QuantityBefore: &quantityBefore,
			QuantityAfter:  &quantityAfter,
			OperatorID:     &operatorID,
			Remark:         "PDA批量扫码上架",
		}
		if err := txWithCtx.Create(trace).Error; err != nil {
			failedBoxCodes = append(failedBoxCodes, boxCode.Code)
			continue
		}

		successCount++
		totalQuantity += boxCode.Quantity
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// Requirements 4.1, 4.2, 4.3, 4.4: Trigger inventory reservation for non-pre-allocated box codes
	// Aggregate quantities by product for efficient reservation allocation
	productQuantities := make(map[uint64]int)
	for _, boxCode := range allValidBoxCodes {
		if !boxCode.IsPreAllocatedBox() && boxCode.Quantity > 0 {
			productQuantities[boxCode.ProductID] += boxCode.Quantity
		}
	}

	// Allocate inventory for each product
	for productID, quantity := range productQuantities {
		if err := s.reservationService.ReserveOnInbound(ctx, productID, quantity, false); err != nil {
			// Log the error but don't fail the batch putaway operation
			fmt.Printf("Warning: Failed to allocate inventory for product %d after batch putaway: %v\n", productID, err)
		}
	}

	message := fmt.Sprintf("成功上架 %d 箱", successCount)
	if len(failedBoxCodes) > 0 {
		message = fmt.Sprintf("成功 %d 箱，失败 %d 箱", successCount, len(failedBoxCodes))
	}

	return &BatchPutawayResponse{
		SuccessCount:   successCount,
		TotalQuantity:  totalQuantity,
		FailedBoxCodes: failedBoxCodes,
		Message:        message,
	}, nil
}

// batchAutoCreateInboundOrder creates ONE inbound order for multiple box codes
// Box codes are aggregated by product (productID + batchNo + productionDate)
func (s *PDAService) batchAutoCreateInboundOrder(ctx context.Context, tx *gorm.DB, boxCodes []*model.BoxCode, operatorID uint64) error {
	if len(boxCodes) == 0 {
		return nil
	}

	// Generate inbound order number (format: RK + YYYYMMDDHHMMSS)
	orderNo := fmt.Sprintf("RK%s", time.Now().Format("20060102150405"))

	// Use tx.WithContext to ensure context is passed for BeforeCreate hook
	txWithCtx := tx.WithContext(ctx)

	// Create inbound order with CreatedBy set
	inboundOrder := &model.InboundOrder{
		OrderNo:       orderNo,
		Type:          model.InboundOrderTypeProduction,
		Status:        model.InboundOrderStatusConfirmed,
		OperatorID:    &operatorID,
		OrderDate:     boxCodes[0].ProductionDate,
		AutoGenerated: 1,
	}
	// Set CreatedBy through BaseModel (will be used by BeforeCreate hook)
	inboundOrder.CreatedBy = operatorID
	inboundOrder.UpdatedBy = operatorID

	if err := txWithCtx.Create(inboundOrder).Error; err != nil {
		return err
	}

	// Aggregate box codes by product key (productID + batchNo + productionDate)
	type productKey struct {
		ProductID      uint64
		BatchNo        string
		ProductionDate string
	}
	type aggregatedItem struct {
		ProductID      uint64
		BatchNo        string
		ProductionDate time.Time
		BoxCount       int
		TotalQuantity  int
		BoxCodes       []*model.BoxCode
	}

	itemMap := make(map[productKey]*aggregatedItem)

	for _, boxCode := range boxCodes {
		key := productKey{
			ProductID:      boxCode.ProductID,
			BatchNo:        boxCode.BatchNo,
			ProductionDate: boxCode.ProductionDate.Format("2006-01-02"),
		}

		if item, exists := itemMap[key]; exists {
			item.BoxCount++
			item.TotalQuantity += boxCode.Quantity
			item.BoxCodes = append(item.BoxCodes, boxCode)
		} else {
			itemMap[key] = &aggregatedItem{
				ProductID:      boxCode.ProductID,
				BatchNo:        boxCode.BatchNo,
				ProductionDate: boxCode.ProductionDate,
				BoxCount:       1,
				TotalQuantity:  boxCode.Quantity,
				BoxCodes:       []*model.BoxCode{boxCode},
			}
		}
	}

	// Create inbound order items and link box codes
	for _, agg := range itemMap {
		// Calculate average quantity per box
		quantityPerBox := agg.TotalQuantity / agg.BoxCount
		if agg.BoxCount > 0 && agg.TotalQuantity%agg.BoxCount != 0 {
			// If not evenly divisible, use the first box's quantity
			quantityPerBox = agg.BoxCodes[0].Quantity
		}

		item := &model.InboundOrderItem{
			InboundOrderID: inboundOrder.ID,
			ProductID:      agg.ProductID,
			BoxCount:       agg.BoxCount,
			QuantityPerBox: quantityPerBox,
			TotalQuantity:  agg.TotalQuantity,
			BatchNo:        agg.BatchNo,
			ProductionDate: agg.ProductionDate,
			CreatedBy:      operatorID,
		}

		if err := txWithCtx.Create(item).Error; err != nil {
			return err
		}

		// Update all box codes with inbound order info
		for _, boxCode := range agg.BoxCodes {
			boxCode.InboundOrderID = &inboundOrder.ID
			boxCode.InboundItemID = &item.ID
		}
	}

	return nil
}

// PickRequest represents the request for pick operation
type PickRequest struct {
	OutboundOrderID uint64 `json:"outboundOrderId" binding:"required"`
	OutboundItemID  uint64 `json:"outboundItemId" binding:"required"`
	BoxCode         string `json:"boxCode" binding:"required"`
	Quantity        int    `json:"quantity" binding:"required,min=1"`
	IsFullBox       bool   `json:"isFullBox"`
}

// PickResponse represents the response for pick operation
type PickResponse struct {
	BoxCode        string `json:"boxCode"`
	ProductCode    string `json:"productCode"`
	ProductName    string `json:"productName"`
	PickedQuantity int    `json:"pickedQuantity"`
	RemainingQty   int    `json:"remainingQty"`
	LocationCode   string `json:"locationCode"`
	Message        string `json:"message"`
}

// Pick performs the pick operation for an outbound order
// Requirements: 5.1.3
func (s *PDAService) Pick(ctx context.Context, req *PickRequest) (*PickResponse, error) {
	operatorID := ctxpkg.GetUserID(ctx)

	// Try to extract box code from QR content
	boxCodeStr, _ := s.extractBoxCodeFromQRContent(ctx, req.BoxCode)

	// Find the box code
	boxCode, err := s.boxCodeRepo.FindByCode(ctx, boxCodeStr)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if boxCodeStr != req.BoxCode {
				boxCode, err = s.boxCodeRepo.FindByCode(ctx, req.BoxCode)
				if err != nil {
					return nil, ErrBoxCodeNotFound
				}
			} else {
				return nil, ErrBoxCodeNotFound
			}
		} else {
			return nil, err
		}
	}

	// Validate box code status
	if boxCode.Status != model.BoxCodeStatusOnShelf {
		return nil, errors.New("箱码不在货架上，无法拣货")
	}
	if boxCode.IsFrozen == 1 {
		return nil, errors.New("箱码已冻结，无法拣货")
	}
	if boxCode.QualityStatus != model.QualityStatusGood {
		return nil, errors.New("箱码质量状态异常，无法拣货")
	}

	// Check expiry date
	if boxCode.ExpiryDate != nil && boxCode.ExpiryDate.Before(time.Now()) {
		return nil, errors.New("箱码已过期，无法拣货")
	}

	// Find outbound order
	outboundOrder, err := s.outboundOrderRepo.FindByIDWithItems(ctx, req.OutboundOrderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("出库单不存在")
		}
		return nil, err
	}

	// Check outbound order status
	if outboundOrder.Status != model.OutboundOrderStatusPending &&
		outboundOrder.Status != model.OutboundOrderStatusPicking {
		return nil, errors.New("出库单状态不允许拣货")
	}

	// Find outbound item
	var outboundItem *model.OutboundOrderItem
	for i := range outboundOrder.Items {
		if outboundOrder.Items[i].ID == req.OutboundItemID {
			outboundItem = &outboundOrder.Items[i]
			break
		}
	}
	if outboundItem == nil {
		return nil, errors.New("出库单明细不存在")
	}

	// Check if product matches
	if boxCode.ProductID != outboundItem.ProductID {
		return nil, errors.New("箱码成品与出库单明细不匹配")
	}

	// Calculate remaining quantity needed
	remainingNeeded := outboundItem.Quantity - outboundItem.PickedQuantity
	if remainingNeeded <= 0 {
		return nil, errors.New("该明细已完成拣货")
	}

	// Determine pick quantity
	pickQty := req.Quantity
	if req.IsFullBox {
		pickQty = boxCode.Quantity
	}
	if pickQty > boxCode.Quantity {
		return nil, errors.New("拣货数量超过箱码数量")
	}
	if pickQty > remainingNeeded {
		pickQty = remainingNeeded // Cap at remaining needed
	}

	// Get product info
	product, err := s.productRepo.FindByID(ctx, boxCode.ProductID)
	if err != nil {
		return nil, err
	}

	// Get location info
	locationCode := ""
	var locationID uint64
	if boxCode.LocationID != nil {
		locationID = *boxCode.LocationID
		if loc, err := s.locationRepo.FindByID(ctx, *boxCode.LocationID); err == nil {
			locationCode = loc.Code
		}
	}

	// Start transaction
	db := database.GetDB()
	tx := db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	txWithCtx := tx.WithContext(ctx)

	// Update outbound order status to picking if pending
	if outboundOrder.Status == model.OutboundOrderStatusPending {
		outboundOrder.Status = model.OutboundOrderStatusPicking
		outboundOrder.OperatorID = &operatorID
		outboundOrder.UpdatedBy = operatorID
		if err := txWithCtx.Save(outboundOrder).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	// Create pick record
	pickRecord := &model.PickRecord{
		OutboundOrderID: req.OutboundOrderID,
		OutboundItemID:  req.OutboundItemID,
		BoxCode:         boxCode.Code,
		LocationID:      locationID,
		Quantity:        pickQty,
		OperatorID:      &operatorID,
		PickedAt:        time.Now(),
	}
	if err := txWithCtx.Create(pickRecord).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Update outbound item picked quantity
	newPickedQty := outboundItem.PickedQuantity + pickQty
	if err := txWithCtx.Model(&model.OutboundOrderItem{}).
		Where("id = ?", outboundItem.ID).
		Update("picked_quantity", newPickedQty).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Update box code
	quantityBefore := boxCode.Quantity
	boxCode.Quantity -= pickQty
	quantityAfter := boxCode.Quantity

	if boxCode.Quantity <= 0 {
		// Full box picked - update status and clear location
		boxCode.Status = model.BoxCodeStatusPicked
		boxCode.LocationID = nil
	}

	if err := txWithCtx.Save(boxCode).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Create trace record
	quantityChange := -pickQty
	trace := &model.BoxCodeTrace{
		BoxCode:        boxCode.Code,
		Action:         model.BoxCodeTraceActionPick,
		FromLocationID: &locationID,
		QuantityChange: &quantityChange,
		QuantityBefore: &quantityBefore,
		QuantityAfter:  &quantityAfter,
		RelatedOrderNo: outboundOrder.OrderNo,
		OperatorID:     &operatorID,
		Remark:         fmt.Sprintf("PDA拣货，出库单: %s", outboundOrder.OrderNo),
	}
	if err := txWithCtx.Create(trace).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Check if all items are fully picked
	allPicked := true
	for _, item := range outboundOrder.Items {
		itemPickedQty := item.PickedQuantity
		if item.ID == outboundItem.ID {
			itemPickedQty = newPickedQty
		}
		if itemPickedQty < item.Quantity {
			allPicked = false
			break
		}
	}

	// Update order status if all picked
	if allPicked {
		if err := txWithCtx.Model(&model.OutboundOrder{}).
			Where("id = ?", outboundOrder.ID).
			Update("status", model.OutboundOrderStatusPicked).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// 拣货成功后，触发库存重新分配
	// 因为库存被拣走了，需要重新计算其他订单的库存占用
	go func() {
		ctx := context.Background()
		if err := s.reservationService.RecalculateAfterPick(ctx, product.ID); err != nil {
			// 记录错误但不影响拣货结果
			fmt.Printf("Warning: Failed to recalculate reservations after pick for product %d: %v\n", product.ID, err)
		}
	}()

	return &PickResponse{
		BoxCode:        boxCode.Code,
		ProductCode:    product.Code,
		ProductName:    product.Name,
		PickedQuantity: pickQty,
		RemainingQty:   outboundItem.Quantity - newPickedQty,
		LocationCode:   locationCode,
		Message:        "拣货成功",
	}, nil
}

// CancelPickRequest represents the request for cancel pick operation
type CancelPickRequest struct {
	PickRecordID uint64 `json:"pickRecordId" binding:"required"`
}

// CancelPickResponse represents the response for cancel pick operation
type CancelPickResponse struct {
	BoxCode  string `json:"boxCode"`
	Quantity int    `json:"quantity"`
	Message  string `json:"message"`
}

// CancelPick cancels a pick record and restores the box code
// Requirements: 5.1.4
func (s *PDAService) CancelPick(ctx context.Context, req *CancelPickRequest) (*CancelPickResponse, error) {
	operatorID := ctxpkg.GetUserID(ctx)

	db := database.GetDB()

	// Find pick record
	var pickRecord model.PickRecord
	if err := db.First(&pickRecord, req.PickRecordID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("拣货记录不存在")
		}
		return nil, err
	}

	// Find outbound order
	outboundOrder, err := s.outboundOrderRepo.FindByIDWithItems(ctx, pickRecord.OutboundOrderID)
	if err != nil {
		return nil, err
	}

	// Check outbound order status - can only cancel if picking or picked
	if outboundOrder.Status != model.OutboundOrderStatusPicking &&
		outboundOrder.Status != model.OutboundOrderStatusPicked {
		return nil, errors.New("出库单状态不允许撤销拣货")
	}

	// Find box code
	boxCode, err := s.boxCodeRepo.FindByCode(ctx, pickRecord.BoxCode)
	if err != nil {
		return nil, err
	}

	// Start transaction
	tx := db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	txWithCtx := tx.WithContext(ctx)

	// Restore box code quantity and status
	quantityBefore := boxCode.Quantity
	boxCode.Quantity += pickRecord.Quantity
	quantityAfter := boxCode.Quantity

	// Restore location if box was fully picked
	if boxCode.Status == model.BoxCodeStatusPicked {
		boxCode.Status = model.BoxCodeStatusOnShelf
		if pickRecord.LocationID > 0 {
			boxCode.LocationID = &pickRecord.LocationID
		}
	}

	if err := txWithCtx.Save(boxCode).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Update outbound item picked quantity
	var outboundItem model.OutboundOrderItem
	if err := txWithCtx.First(&outboundItem, pickRecord.OutboundItemID).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	newPickedQty := outboundItem.PickedQuantity - pickRecord.Quantity
	if newPickedQty < 0 {
		newPickedQty = 0
	}
	if err := txWithCtx.Model(&model.OutboundOrderItem{}).
		Where("id = ?", outboundItem.ID).
		Update("picked_quantity", newPickedQty).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Delete pick record
	if err := txWithCtx.Delete(&pickRecord).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Update outbound order status back to picking if it was picked
	if outboundOrder.Status == model.OutboundOrderStatusPicked {
		if err := txWithCtx.Model(&model.OutboundOrder{}).
			Where("id = ?", outboundOrder.ID).
			Update("status", model.OutboundOrderStatusPicking).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	// Create trace record
	quantityChange := pickRecord.Quantity
	trace := &model.BoxCodeTrace{
		BoxCode:        boxCode.Code,
		Action:         model.BoxCodeTraceActionCancelPick,
		ToLocationID:   boxCode.LocationID,
		QuantityChange: &quantityChange,
		QuantityBefore: &quantityBefore,
		QuantityAfter:  &quantityAfter,
		RelatedOrderNo: outboundOrder.OrderNo,
		OperatorID:     &operatorID,
		Remark:         fmt.Sprintf("撤销拣货，出库单: %s", outboundOrder.OrderNo),
	}
	if err := txWithCtx.Create(trace).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// 撤销拣货后，库存恢复了，触发库存重新分配
	go func() {
		ctx := context.Background()
		if err := s.reservationService.RecalculateAfterPick(ctx, boxCode.ProductID); err != nil {
			// 记录错误但不影响撤销结果
			fmt.Printf("Warning: Failed to recalculate reservations after cancel pick for product %d: %v\n", boxCode.ProductID, err)
		}
	}()

	return &CancelPickResponse{
		BoxCode:  boxCode.Code,
		Quantity: pickRecord.Quantity,
		Message:  "撤销拣货成功",
	}, nil
}

// WavePickRequest represents the request for wave pick operation
type WavePickRequest struct {
	WaveID         uint64 `json:"waveId" binding:"required"`
	OutboundItemID uint64 `json:"outboundItemId" binding:"required"`
	BoxCode        string `json:"boxCode" binding:"required"`
	Quantity       int    `json:"quantity" binding:"required,min=1"`
	IsFullBox      bool   `json:"isFullBox"`
}

// WavePickResponse represents the response for wave pick operation
type WavePickResponse struct {
	BoxCode        string `json:"boxCode"`
	ProductCode    string `json:"productCode"`
	ProductName    string `json:"productName"`
	PickedQuantity int    `json:"pickedQuantity"`
	RemainingQty   int    `json:"remainingQty"`
	LocationCode   string `json:"locationCode"`
	WaveProgress   string `json:"waveProgress"`
	Message        string `json:"message"`
}

// WavePick performs the pick operation for a wave
// Requirements: 8.2, 8.3
func (s *PDAService) WavePick(ctx context.Context, req *WavePickRequest) (*WavePickResponse, error) {
	operatorID := ctxpkg.GetUserID(ctx)

	// Try to extract box code from QR content
	boxCodeStr, _ := s.extractBoxCodeFromQRContent(ctx, req.BoxCode)

	// Find the box code
	boxCode, err := s.boxCodeRepo.FindByCode(ctx, boxCodeStr)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if boxCodeStr != req.BoxCode {
				boxCode, err = s.boxCodeRepo.FindByCode(ctx, req.BoxCode)
				if err != nil {
					return nil, ErrBoxCodeNotFound
				}
			} else {
				return nil, ErrBoxCodeNotFound
			}
		} else {
			return nil, err
		}
	}

	// Validate box code status
	if boxCode.Status != model.BoxCodeStatusOnShelf {
		return nil, errors.New("箱码不在货架上，无法拣货")
	}
	if boxCode.IsFrozen == 1 {
		return nil, errors.New("箱码已冻结，无法拣货")
	}
	if boxCode.QualityStatus != model.QualityStatusGood {
		return nil, errors.New("箱码质量状态异常，无法拣货")
	}

	// Check expiry date
	if boxCode.ExpiryDate != nil && boxCode.ExpiryDate.Before(time.Now()) {
		return nil, errors.New("箱码已过期，无法拣货")
	}

	// Find wave
	waveRepo := repository.NewPickWaveRepository()
	wave, err := waveRepo.FindByIDWithOrders(ctx, req.WaveID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("波次不存在")
		}
		return nil, err
	}

	// Check wave status
	if wave.Status != model.PickWaveStatusPicking {
		return nil, errors.New("波次状态不允许拣货")
	}

	// Find the outbound item and its order
	var outboundOrder *model.OutboundOrder
	var outboundItem *model.OutboundOrderItem
	for _, wo := range wave.Orders {
		order, err := s.outboundOrderRepo.FindByIDWithItems(ctx, wo.OutboundOrderID)
		if err != nil {
			continue
		}
		for i := range order.Items {
			if order.Items[i].ID == req.OutboundItemID {
				outboundOrder = order
				outboundItem = &order.Items[i]
				break
			}
		}
		if outboundItem != nil {
			break
		}
	}

	if outboundItem == nil {
		return nil, errors.New("出库单明细不存在或不属于该波次")
	}

	// Check if product matches
	if boxCode.ProductID != outboundItem.ProductID {
		return nil, errors.New("箱码成品与出库单明细不匹配")
	}

	// Calculate remaining quantity needed
	remainingNeeded := outboundItem.Quantity - outboundItem.PickedQuantity
	if remainingNeeded <= 0 {
		return nil, errors.New("该明细已完成拣货")
	}

	// Determine pick quantity
	pickQty := req.Quantity
	if req.IsFullBox {
		pickQty = boxCode.Quantity
	}
	if pickQty > boxCode.Quantity {
		return nil, errors.New("拣货数量超过箱码数量")
	}
	if pickQty > remainingNeeded {
		pickQty = remainingNeeded
	}

	// Get product info
	product, err := s.productRepo.FindByID(ctx, boxCode.ProductID)
	if err != nil {
		return nil, err
	}

	// Get location info
	locationCode := ""
	var locationID uint64
	if boxCode.LocationID != nil {
		locationID = *boxCode.LocationID
		if loc, err := s.locationRepo.FindByID(ctx, *boxCode.LocationID); err == nil {
			locationCode = loc.Code
		}
	}

	// Start transaction
	db := database.GetDB()
	tx := db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	txWithCtx := tx.WithContext(ctx)

	// Create pick record
	pickRecord := &model.PickRecord{
		OutboundOrderID: outboundOrder.ID,
		OutboundItemID:  req.OutboundItemID,
		BoxCode:         boxCode.Code,
		LocationID:      locationID,
		Quantity:        pickQty,
		OperatorID:      &operatorID,
		PickedAt:        time.Now(),
	}
	if err := txWithCtx.Create(pickRecord).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Update outbound item picked quantity
	newPickedQty := outboundItem.PickedQuantity + pickQty
	if err := txWithCtx.Model(&model.OutboundOrderItem{}).
		Where("id = ?", outboundItem.ID).
		Update("picked_quantity", newPickedQty).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Update box code
	quantityBefore := boxCode.Quantity
	boxCode.Quantity -= pickQty
	quantityAfter := boxCode.Quantity

	if boxCode.Quantity <= 0 {
		boxCode.Status = model.BoxCodeStatusPicked
		boxCode.LocationID = nil
	}

	if err := txWithCtx.Save(boxCode).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Create trace record
	quantityChange := -pickQty
	trace := &model.BoxCodeTrace{
		BoxCode:        boxCode.Code,
		Action:         model.BoxCodeTraceActionPick,
		FromLocationID: &locationID,
		QuantityChange: &quantityChange,
		QuantityBefore: &quantityBefore,
		QuantityAfter:  &quantityAfter,
		RelatedOrderNo: outboundOrder.OrderNo,
		OperatorID:     &operatorID,
		Remark:         fmt.Sprintf("波次拣货，波次: %s，出库单: %s", wave.WaveNo, outboundOrder.OrderNo),
	}
	if err := txWithCtx.Create(trace).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Update wave picked quantity
	wave.PickedQuantity += pickQty
	if err := txWithCtx.Model(&model.PickWave{}).
		Where("id = ?", wave.ID).
		Update("picked_quantity", wave.PickedQuantity).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// 拣货成功后，触发库存重新分配
	// 因为库存被拣走了，需要重新计算其他订单的库存占用
	go func() {
		ctx := context.Background()
		if err := s.reservationService.RecalculateAfterPick(ctx, product.ID); err != nil {
			// 记录错误但不影响拣货结果
			fmt.Printf("Warning: Failed to recalculate reservations after wave pick for product %d: %v\n", product.ID, err)
		}
	}()

	// Calculate wave progress
	waveProgress := "0%"
	if wave.TotalQuantity > 0 {
		progress := float64(wave.PickedQuantity) / float64(wave.TotalQuantity) * 100
		if progress >= 100 {
			waveProgress = "100%"
		} else {
			waveProgress = fmt.Sprintf("%.1f%%", progress)
		}
	}

	return &WavePickResponse{
		BoxCode:        boxCode.Code,
		ProductCode:    product.Code,
		ProductName:    product.Name,
		PickedQuantity: pickQty,
		RemainingQty:   outboundItem.Quantity - newPickedQty,
		LocationCode:   locationCode,
		WaveProgress:   waveProgress,
		Message:        "拣货成功",
	}, nil
}

// SplitRequest represents the request for split box operation
type SplitRequest struct {
	BoxCode  string `json:"boxCode" binding:"required"`
	SplitQty int    `json:"splitQty" binding:"required,min=1"`
}

// SplitResponse represents the response for split box operation
type SplitResponse struct {
	NewBoxCode string `json:"newBoxCode"`
	Message    string `json:"message"`
	// 新箱码标签数据，用于打印（复用BoxCodeService中的定义）
	LabelData *BoxCodeLabelData `json:"labelData,omitempty"`
}

// Split performs the split box operation
// Creates a new box code with the split quantity and reduces the original box quantity
func (s *PDAService) Split(ctx context.Context, req *SplitRequest) (*SplitResponse, error) {
	// Get current user ID from context
	operatorID := ctxpkg.GetUserID(ctx)

	// Try to extract box code from QR content (handles custom QR formats)
	boxCodeStr, _ := s.extractBoxCodeFromQRContent(ctx, req.BoxCode)

	// Find the original box code
	boxCode, err := s.boxCodeRepo.FindByCode(ctx, boxCodeStr)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// If extracted code not found, try original input
			if boxCodeStr != req.BoxCode {
				boxCode, err = s.boxCodeRepo.FindByCode(ctx, req.BoxCode)
				if err != nil {
					if errors.Is(err, gorm.ErrRecordNotFound) {
						return nil, ErrBoxCodeNotFound
					}
					return nil, err
				}
			} else {
				return nil, ErrBoxCodeNotFound
			}
		} else {
			return nil, err
		}
	}

	// Validate split quantity
	if req.SplitQty >= boxCode.Quantity {
		return nil, errors.New("拆出数量必须小于当前数量")
	}
	if req.SplitQty <= 0 {
		return nil, errors.New("拆出数量必须大于0")
	}

	// Check box code status - must be on_shelf to split
	if !boxCode.IsOnShelf() {
		return nil, errors.New("只有已上架的箱码才能拆箱")
	}

	// Get product info to generate new box code
	product, err := s.productRepo.FindByID(ctx, boxCode.ProductID)
	if err != nil {
		return nil, fmt.Errorf("获取产品信息失败: %v", err)
	}

	// Get max sequence for this product and batch to generate new box code
	// Format: {productCode}-{batchNo}-{4位序号}
	maxSeq, err := s.boxCodeRepo.GetMaxSequenceForBatch(ctx, product.Code, boxCode.BatchNo)
	if err != nil {
		return nil, fmt.Errorf("获取箱码序列号失败: %v", err)
	}
	newSeq := maxSeq + 1
	newBoxCodeStr := fmt.Sprintf("%s-%s-%04d", product.Code, boxCode.BatchNo, newSeq)

	// Start transaction
	db := database.GetDB()
	tx := db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	txWithCtx := tx.WithContext(ctx)

	// Create new box code with split quantity
	newBoxCode := &model.BoxCode{
		Code:             newBoxCodeStr,
		ProductID:        boxCode.ProductID,
		Quantity:         req.SplitQty,
		BatchNo:          boxCode.BatchNo,
		ProductionDate:   boxCode.ProductionDate,
		ExpiryDate:       boxCode.ExpiryDate,
		Status:           model.BoxCodeStatusOnShelf,
		QualityStatus:    boxCode.QualityStatus,
		IsFrozen:         boxCode.IsFrozen,
		LocationID:       boxCode.LocationID,
		InboundOrderID:   boxCode.InboundOrderID,
		InboundItemID:    boxCode.InboundItemID,
		SalesOrderID:     boxCode.SalesOrderID,
		SalesOrderItemID: boxCode.SalesOrderItemID,
	}
	newBoxCode.CreatedBy = operatorID
	newBoxCode.UpdatedBy = operatorID

	if err := txWithCtx.Create(newBoxCode).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("创建新箱码失败: %v", err)
	}

	// Update original box code quantity
	originalQtyBefore := boxCode.Quantity
	boxCode.Quantity -= req.SplitQty
	originalQtyAfter := boxCode.Quantity
	boxCode.UpdatedBy = operatorID

	if err := txWithCtx.Save(boxCode).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("更新原箱码数量失败: %v", err)
	}

	// Create trace record for original box (quantity reduced)
	quantityChange := -req.SplitQty
	trace1 := &model.BoxCodeTrace{
		BoxCode:        boxCode.Code,
		Action:         model.BoxCodeTraceActionSplit,
		QuantityChange: &quantityChange,
		QuantityBefore: &originalQtyBefore,
		QuantityAfter:  &originalQtyAfter,
		OperatorID:     &operatorID,
		Remark:         fmt.Sprintf("拆箱，拆出数量: %d，新箱码: %s", req.SplitQty, newBoxCodeStr),
	}
	if boxCode.LocationID != nil {
		trace1.FromLocationID = boxCode.LocationID
		trace1.ToLocationID = boxCode.LocationID
	}
	if err := txWithCtx.Create(trace1).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("创建原箱码流转记录失败: %v", err)
	}

	// Create trace record for new box (created from split)
	newQtyBefore := 0
	newQtyAfter := req.SplitQty
	trace2 := &model.BoxCodeTrace{
		BoxCode:        newBoxCodeStr,
		Action:         model.BoxCodeTraceActionSplit,
		QuantityChange: &req.SplitQty,
		QuantityBefore: &newQtyBefore,
		QuantityAfter:  &newQtyAfter,
		OperatorID:     &operatorID,
		Remark:         fmt.Sprintf("拆箱生成，来源箱码: %s", boxCode.Code),
	}
	if boxCode.LocationID != nil {
		trace2.ToLocationID = boxCode.LocationID
	}
	if err := txWithCtx.Create(trace2).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("创建新箱码流转记录失败: %v", err)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// 准备标签数据用于打印
	var expiryDateStr *string
	if boxCode.ExpiryDate != nil {
		s := boxCode.ExpiryDate.Format("2006-01-02")
		expiryDateStr = &s
	}

	// 使用BoxCodeService中定义的BoxCodeLabelData
	boxCodeService := NewBoxCodeService()
	labelData, _ := boxCodeService.GetBoxCodeLabelDataByCode(ctx, newBoxCodeStr)

	// 如果获取失败，手动构建标签数据
	if labelData == nil {
		labelData = &BoxCodeLabelData{
			Code:           newBoxCodeStr,
			ProductCode:    product.Code,
			ProductName:    product.Name,
			ProductSpec:    product.Spec,
			ProductUnit:    product.Unit,
			Quantity:       req.SplitQty,
			BatchNo:        boxCode.BatchNo,
			ProductionDate: boxCode.ProductionDate.Format("2006-01-02"),
			ExpiryDate:     expiryDateStr,
		}
	}

	return &SplitResponse{
		NewBoxCode: newBoxCodeStr,
		Message:    "拆箱成功",
		LabelData:  labelData,
	}, nil
}
