package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
	"wms/internal/repository"
)

var (
	// ErrSessionNotFound is returned when scan session is not found
	ErrSessionNotFound = errors.New("扫码会话不存在或已过期")
	// ErrSessionNotActive is returned when session is not active
	ErrSessionNotActive = errors.New("扫码会话已结束")
	// ErrBoxCodeAlreadyScanned is returned when box code is already scanned
	ErrBoxCodeAlreadyScanned = errors.New("箱码已扫描")
	// ErrNoBoxesScanned is returned when no boxes are scanned
	ErrNoBoxesScanned = errors.New("请先扫描箱码")
	// ErrNoMatchingOrder is returned when no matching order is found
	ErrNoMatchingOrder = errors.New("该产品无待出库订单")
)

// ScanSessionService handles scan session operations
type ScanSessionService struct {
	db              *gorm.DB
	boxCodeRepo     *repository.BoxCodeRepository
	productRepo     *repository.ProductRepository
	locationRepo    *repository.LocationRepository
	matchingService *OrderMatchingService
	mergeService    *SmartMergeService
}

// NewScanSessionService creates a new ScanSessionService
func NewScanSessionService() *ScanSessionService {
	return &ScanSessionService{
		db:              database.GetDB(),
		boxCodeRepo:     repository.NewBoxCodeRepository(),
		productRepo:     repository.NewProductRepository(),
		locationRepo:    repository.NewLocationRepository(),
		matchingService: NewOrderMatchingService(),
		mergeService:    NewSmartMergeService(),
	}
}

// getDB returns the database instance, refreshing if needed
func (s *ScanSessionService) getDB() *gorm.DB {
	if s.db == nil {
		s.db = database.GetDB()
	}
	return s.db
}

// ScannedBoxInfo represents info about a scanned box
type ScannedBoxInfo struct {
	BoxCode      string            `json:"boxCode"`
	ProductID    uint64            `json:"productId"`
	ProductCode  string            `json:"productCode"`
	ProductName  string            `json:"productName"`
	Quantity     int               `json:"quantity"`
	LocationID   uint64            `json:"locationId"`
	LocationCode string            `json:"locationCode"`
	BatchNo      string            `json:"batchNo"`
	ScannedAt    time.Time         `json:"scannedAt"`
	MatchedOrder *MatchedOrderItem `json:"matchedOrder,omitempty"`
}

// ScanSessionInfo represents scan session info
type ScanSessionInfo struct {
	SessionID     string           `json:"sessionId"`
	OperatorID    uint64           `json:"operatorId"`
	Status        string           `json:"status"`
	StartedAt     time.Time        `json:"startedAt"`
	ScannedBoxes  []ScannedBoxInfo `json:"scannedBoxes"`
	TotalBoxes    int              `json:"totalBoxes"`
	TotalQuantity int              `json:"totalQuantity"`
}

// ScanResult represents the result of scanning a box
type ScanResult struct {
	Success      bool              `json:"success"`
	Message      string            `json:"message"`
	ScannedBox   *ScannedBoxInfo   `json:"scannedBox,omitempty"`
	MatchedOrder *MatchedOrderItem `json:"matchedOrder,omitempty"`
}

// CreateSession creates a new scan session
func (s *ScanSessionService) CreateSession(ctx context.Context, operatorID uint64) (*ScanSessionInfo, error) {
	db := s.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	// Generate short session ID
	bytes := make([]byte, 4)
	rand.Read(bytes)
	sessionID := hex.EncodeToString(bytes)
	now := time.Now()

	session := &model.ScanSession{
		SessionID:  sessionID,
		OperatorID: operatorID,
		Status:     model.ScanSessionStatusActive,
		StartedAt:  now,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := db.WithContext(ctx).Create(session).Error; err != nil {
		return nil, err
	}

	return &ScanSessionInfo{
		SessionID:     sessionID,
		OperatorID:    operatorID,
		Status:        model.ScanSessionStatusActive,
		StartedAt:     now,
		ScannedBoxes:  []ScannedBoxInfo{},
		TotalBoxes:    0,
		TotalQuantity: 0,
	}, nil
}

// GetSession returns session info
func (s *ScanSessionService) GetSession(ctx context.Context, sessionID string) (*ScanSessionInfo, error) {
	db := s.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	var session model.ScanSession
	if err := db.WithContext(ctx).Where("session_id = ?", sessionID).First(&session).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}

	// Get session items
	var items []model.ScanSessionItem
	if err := db.WithContext(ctx).Where("session_id = ?", sessionID).Find(&items).Error; err != nil {
		return nil, err
	}

	// Build scanned boxes info
	scannedBoxes := make([]ScannedBoxInfo, 0, len(items))
	totalQuantity := 0

	for _, item := range items {
		// Get product info
		product, _ := s.productRepo.FindByID(ctx, item.ProductID)
		productCode := ""
		productName := ""
		if product != nil {
			productCode = product.Code
			productName = product.Name
		}

		// Get box code info for location
		boxCode, _ := s.boxCodeRepo.FindByCode(ctx, item.BoxCode)
		locationCode := ""
		batchNo := ""
		var locationID uint64
		if boxCode != nil {
			if boxCode.LocationID != nil {
				locationID = *boxCode.LocationID
				if loc, err := s.locationRepo.FindByID(ctx, *boxCode.LocationID); err == nil {
					locationCode = loc.Code
				}
			}
			batchNo = boxCode.BatchNo
		}

		// Get matched order info
		var matchedOrder *MatchedOrderItem
		if item.MatchedSalesOrderItemID != nil {
			matchedOrder, _ = s.getMatchedOrderInfo(ctx, *item.MatchedSalesOrderItemID)
		}

		scannedBoxes = append(scannedBoxes, ScannedBoxInfo{
			BoxCode:      item.BoxCode,
			ProductID:    item.ProductID,
			ProductCode:  productCode,
			ProductName:  productName,
			Quantity:     item.Quantity,
			LocationID:   locationID,
			LocationCode: locationCode,
			BatchNo:      batchNo,
			ScannedAt:    item.ScannedAt,
			MatchedOrder: matchedOrder,
		})
		totalQuantity += item.Quantity
	}

	return &ScanSessionInfo{
		SessionID:     session.SessionID,
		OperatorID:    session.OperatorID,
		Status:        session.Status,
		StartedAt:     session.StartedAt,
		ScannedBoxes:  scannedBoxes,
		TotalBoxes:    len(scannedBoxes),
		TotalQuantity: totalQuantity,
	}, nil
}

// getMatchedOrderInfo gets matched order info by sales order item ID
func (s *ScanSessionService) getMatchedOrderInfo(ctx context.Context, salesOrderItemID uint64) (*MatchedOrderItem, error) {
	db := s.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	query := `
		SELECT 
			so.id as sales_order_id,
			so.order_no as sales_order_no,
			soi.id as sales_order_item_id,
			so.customer_id,
			c.name as customer_name,
			COALESCE(soi.customer_po, so.customer_po, '') as customer_po,
			soi.product_id,
			p.code as product_code,
			p.name as product_name,
			(soi.quantity - soi.shipped_quantity) as pending_quantity,
			soi.delivery_date
		FROM sales_order_items soi
		INNER JOIN sales_orders so ON soi.sales_order_id = so.id
		INNER JOIN customers c ON so.customer_id = c.id
		INNER JOIN products p ON soi.product_id = p.id
		WHERE soi.id = ?
	`

	var item MatchedOrderItem
	if err := db.WithContext(ctx).Raw(query, salesOrderItemID).Scan(&item).Error; err != nil {
		return nil, err
	}

	return &item, nil
}

// ScanBox scans a box code and adds it to the session
func (s *ScanSessionService) ScanBox(ctx context.Context, sessionID string, boxCodeStr string) (*ScanResult, error) {
	db := s.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	// Check session exists and is active
	var session model.ScanSession
	if err := db.WithContext(ctx).Where("session_id = ?", sessionID).First(&session).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}

	if !session.IsActive() {
		return nil, ErrSessionNotActive
	}

	// Check if box code already scanned in this session
	var existingCount int64
	if err := db.WithContext(ctx).Model(&model.ScanSessionItem{}).
		Where("session_id = ? AND box_code = ?", sessionID, boxCodeStr).
		Count(&existingCount).Error; err != nil {
		return nil, err
	}
	if existingCount > 0 {
		return &ScanResult{
			Success: false,
			Message: "箱码已扫描",
		}, nil
	}

	// Get box code info
	boxCode, err := s.boxCodeRepo.FindByCode(ctx, boxCodeStr)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &ScanResult{
				Success: false,
				Message: "箱码不存在",
			}, nil
		}
		return nil, err
	}

	// Validate box code status
	if boxCode.Status != model.BoxCodeStatusOnShelf {
		return &ScanResult{
			Success: false,
			Message: fmt.Sprintf("箱码状态不是在架，当前状态: %s", boxCode.Status),
		}, nil
	}

	if boxCode.IsFrozen == 1 {
		return &ScanResult{
			Success: false,
			Message: "箱码已冻结，无法出库",
		}, nil
	}

	if boxCode.QualityStatus != model.QualityStatusGood {
		return &ScanResult{
			Success: false,
			Message: fmt.Sprintf("箱码质量状态异常: %s", boxCode.QualityStatus),
		}, nil
	}

	if boxCode.ExpiryDate != nil && boxCode.ExpiryDate.Before(time.Now()) {
		return &ScanResult{
			Success: false,
			Message: "箱码已过期，无法出库",
		}, nil
	}

	// Get already scanned quantities for this product in this session
	// This is used to find the next available order that hasn't been fully allocated
	scannedQtyByItem, err := s.getScannedQuantitiesByItem(ctx, sessionID, boxCode.ProductID)
	if err != nil {
		return nil, err
	}

	// Match order for this product, considering already scanned quantities
	matchedOrder, err := s.matchOrderWithScannedQty(ctx, boxCode.ProductID, boxCode.Quantity, scannedQtyByItem)
	if err != nil {
		return nil, err
	}

	if matchedOrder == nil {
		return &ScanResult{
			Success: false,
			Message: "该产品无待出库订单，或所有订单已扫描足够数量",
		}, nil
	}

	// Get product info
	product, _ := s.productRepo.FindByID(ctx, boxCode.ProductID)
	productCode := ""
	productName := ""
	if product != nil {
		productCode = product.Code
		productName = product.Name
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

	// Add to session
	now := time.Now()
	sessionItem := &model.ScanSessionItem{
		SessionID:               sessionID,
		BoxCode:                 boxCodeStr,
		ProductID:               boxCode.ProductID,
		Quantity:                boxCode.Quantity,
		MatchedSalesOrderItemID: &matchedOrder.SalesOrderItemID,
		ScannedAt:               now,
	}

	if err := db.WithContext(ctx).Create(sessionItem).Error; err != nil {
		return nil, err
	}

	return &ScanResult{
		Success: true,
		Message: "扫描成功",
		ScannedBox: &ScannedBoxInfo{
			BoxCode:      boxCodeStr,
			ProductID:    boxCode.ProductID,
			ProductCode:  productCode,
			ProductName:  productName,
			Quantity:     boxCode.Quantity,
			LocationID:   locationID,
			LocationCode: locationCode,
			BatchNo:      boxCode.BatchNo,
			ScannedAt:    now,
			MatchedOrder: matchedOrder,
		},
		MatchedOrder: matchedOrder,
	}, nil
}

// getScannedQuantitiesByItem gets the total scanned quantity for each sales order item in the session
func (s *ScanSessionService) getScannedQuantitiesByItem(ctx context.Context, sessionID string, productID uint64) (map[uint64]int, error) {
	db := s.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	var results []struct {
		MatchedSalesOrderItemID uint64 `gorm:"column:matched_sales_order_item_id"`
		TotalQuantity           int    `gorm:"column:total_quantity"`
	}

	err := db.WithContext(ctx).
		Table("scan_session_items").
		Select("matched_sales_order_item_id, SUM(quantity) as total_quantity").
		Where("session_id = ? AND product_id = ? AND matched_sales_order_item_id IS NOT NULL", sessionID, productID).
		Group("matched_sales_order_item_id").
		Scan(&results).Error

	if err != nil {
		return nil, err
	}

	scannedQty := make(map[uint64]int)
	for _, r := range results {
		scannedQty[r.MatchedSalesOrderItemID] = r.TotalQuantity
	}
	return scannedQty, nil
}

// matchOrderWithScannedQty finds the best matching order considering already scanned quantities
func (s *ScanSessionService) matchOrderWithScannedQty(ctx context.Context, productID uint64, boxQuantity int, scannedQtyByItem map[uint64]int) (*MatchedOrderItem, error) {
	// Get all pending orders for this product
	result, err := s.matchingService.MatchOrdersForProduct(ctx, productID, 999999) // Get all orders
	if err != nil {
		return nil, err
	}

	if !result.Matched || len(result.MatchedItems) == 0 {
		return nil, nil
	}

	// Find the first order that still needs more quantity
	for _, item := range result.MatchedItems {
		scannedQty := scannedQtyByItem[item.SalesOrderItemID]
		remainingNeed := item.PendingQuantity - scannedQty

		// If this order still needs more, match to it
		if remainingNeed > 0 {
			return &item, nil
		}
	}

	// All orders have been fully scanned
	return nil, nil
}

// RemoveBox removes a scanned box from the session
func (s *ScanSessionService) RemoveBox(ctx context.Context, sessionID string, boxCodeStr string) error {
	db := s.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}

	// Check session exists and is active
	var session model.ScanSession
	if err := db.WithContext(ctx).Where("session_id = ?", sessionID).First(&session).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrSessionNotFound
		}
		return err
	}

	if !session.IsActive() {
		return ErrSessionNotActive
	}

	// Delete the item
	result := db.WithContext(ctx).Where("session_id = ? AND box_code = ?", sessionID, boxCodeStr).
		Delete(&model.ScanSessionItem{})
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("箱码不在当前会话中")
	}

	return nil
}

// CloseSession closes a scan session
func (s *ScanSessionService) CloseSession(ctx context.Context, sessionID string) error {
	db := s.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}

	now := time.Now()
	result := db.WithContext(ctx).Model(&model.ScanSession{}).
		Where("session_id = ?", sessionID).
		Updates(map[string]interface{}{
			"status":       model.ScanSessionStatusCancelled,
			"completed_at": now,
			"updated_at":   now,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return ErrSessionNotFound
	}

	return nil
}

// GenerateOrders generates outbound orders from scanned boxes
// This method creates outbound orders, auto-completes picking, and ships them
func (s *ScanSessionService) GenerateOrders(ctx context.Context, sessionID string, userID uint64) (*MergeResult, error) {
	db := s.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	// Check session exists and is active
	var session model.ScanSession
	if err := db.WithContext(ctx).Where("session_id = ?", sessionID).First(&session).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}

	if !session.IsActive() {
		return nil, ErrSessionNotActive
	}

	// Get session items with box code info
	var items []model.ScanSessionItem
	if err := db.WithContext(ctx).Where("session_id = ?", sessionID).Find(&items).Error; err != nil {
		return nil, err
	}

	if len(items) == 0 {
		return nil, ErrNoBoxesScanned
	}

	// Group items by matched sales order item and sum quantities
	// Key: salesOrderItemID, Value: total quantity
	itemQuantities := make(map[uint64]int)
	for _, item := range items {
		if item.MatchedSalesOrderItemID != nil {
			itemQuantities[*item.MatchedSalesOrderItemID] += item.Quantity
		} else {
			fmt.Printf("Warning: Session item %s has no matched sales order item ID\n", item.BoxCode)
		}
	}

	if len(itemQuantities) == 0 {
		return nil, fmt.Errorf("没有匹配到销售订单的箱码，请确保扫描的箱码对应的产品有待出库订单")
	}

	// Build merge items
	mergeItems := make([]MergeItem, 0, len(itemQuantities))
	for salesOrderItemID, quantity := range itemQuantities {
		mergeItems = append(mergeItems, MergeItem{
			SalesOrderItemID: salesOrderItemID,
			Quantity:         quantity,
		})
	}

	// Use smart merge service to generate orders
	result, err := s.mergeService.GenerateOrders(ctx, &MergeRequest{
		Items: mergeItems,
	}, userID)
	if err != nil {
		return nil, err
	}

	// Auto-complete picking and shipping for each generated order
	now := time.Now()
	for _, createdOrder := range result.Orders {
		if err := s.autoCompleteOrder(ctx, db, createdOrder.OrderID, items, userID, now); err != nil {
			// Log error but continue with other orders
			fmt.Printf("Failed to auto-complete order %d: %v\n", createdOrder.OrderID, err)
		}
	}

	// Mark session as completed
	if err := db.WithContext(ctx).Model(&model.ScanSession{}).
		Where("session_id = ?", sessionID).
		Updates(map[string]interface{}{
			"status":       model.ScanSessionStatusCompleted,
			"completed_at": now,
			"updated_at":   now,
		}).Error; err != nil {
		// Log error but don't fail the operation
		fmt.Printf("Failed to update session status: %v\n", err)
	}

	return result, nil
}

// autoCompleteOrder auto-completes picking and ships an outbound order
func (s *ScanSessionService) autoCompleteOrder(ctx context.Context, db *gorm.DB, orderID uint64, sessionItems []model.ScanSessionItem, userID uint64, now time.Time) error {
	// Start transaction
	tx := db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Get outbound order with items
	var order model.OutboundOrder
	if err := tx.Preload("Items").First(&order, orderID).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Build a map of sales_order_item_id -> outbound_order_item for this order
	itemMap := make(map[uint64]*model.OutboundOrderItem)
	for i := range order.Items {
		if order.Items[i].SalesOrderItemID != nil {
			itemMap[*order.Items[i].SalesOrderItemID] = &order.Items[i]
		}
	}

	// Create pick records and update picked quantities
	for _, sessionItem := range sessionItems {
		if sessionItem.MatchedSalesOrderItemID == nil {
			continue
		}

		outboundItem, exists := itemMap[*sessionItem.MatchedSalesOrderItemID]
		if !exists {
			continue
		}

		// Get box code info for location
		boxCode, err := s.boxCodeRepo.FindByCode(ctx, sessionItem.BoxCode)
		if err != nil {
			continue
		}

		var locationID uint64
		if boxCode.LocationID != nil {
			locationID = *boxCode.LocationID
		}

		// Create pick record
		pickRecord := &model.PickRecord{
			OutboundOrderID: orderID,
			OutboundItemID:  outboundItem.ID,
			BoxCode:         sessionItem.BoxCode,
			LocationID:      locationID,
			Quantity:        sessionItem.Quantity,
			OperatorID:      &userID,
			PickedAt:        now,
		}
		if err := tx.Create(pickRecord).Error; err != nil {
			tx.Rollback()
			return err
		}

		// Update outbound item picked quantity
		if err := tx.Model(&model.OutboundOrderItem{}).
			Where("id = ?", outboundItem.ID).
			Update("picked_quantity", gorm.Expr("picked_quantity + ?", sessionItem.Quantity)).Error; err != nil {
			tx.Rollback()
			return err
		}

		// Update box code status to picked and bind to sales order
		// Get sales_order_id from sales_order_item
		var salesOrderID uint64
		if sessionItem.MatchedSalesOrderItemID != nil {
			if err := tx.Model(&model.SalesOrderItem{}).
				Where("id = ?", *sessionItem.MatchedSalesOrderItemID).
				Pluck("sales_order_id", &salesOrderID).Error; err != nil {
				// Log error but continue
				salesOrderID = 0
			}
		}

		updateFields := map[string]interface{}{
			"status": model.BoxCodeStatusPicked,
		}
		if salesOrderID > 0 {
			updateFields["sales_order_id"] = salesOrderID
		}
		if sessionItem.MatchedSalesOrderItemID != nil {
			updateFields["sales_order_item_id"] = *sessionItem.MatchedSalesOrderItemID
		}

		if err := tx.Model(&model.BoxCode{}).
			Where("code = ?", sessionItem.BoxCode).
			Updates(updateFields).Error; err != nil {
			tx.Rollback()
			return err
		}

		// Update sales order item shipped quantity
		if err := tx.Exec(
			"UPDATE sales_order_items SET shipped_quantity = shipped_quantity + ? WHERE id = ?",
			sessionItem.Quantity, *sessionItem.MatchedSalesOrderItemID,
		).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	// Update outbound order status to shipped
	if err := tx.Model(&model.OutboundOrder{}).
		Where("id = ?", orderID).
		Updates(map[string]interface{}{
			"status":       model.OutboundOrderStatusShipped,
			"confirmed_at": now,
			"shipped_at":   now,
			"updated_by":   userID,
		}).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return err
	}

	// Update related sales order statuses (outside transaction)
	s.updateRelatedSalesOrderStatuses(ctx, order.Items)

	return nil
}

// updateRelatedSalesOrderStatuses updates sales order statuses after shipping
func (s *ScanSessionService) updateRelatedSalesOrderStatuses(ctx context.Context, items []model.OutboundOrderItem) {
	db := s.getDB()
	if db == nil {
		return
	}

	// Get unique sales order IDs
	salesOrderIDs := make(map[uint64]bool)
	for _, item := range items {
		if item.SalesOrderItemID != nil {
			var salesOrderID uint64
			if err := db.WithContext(ctx).Model(&model.SalesOrderItem{}).
				Where("id = ?", *item.SalesOrderItemID).
				Pluck("sales_order_id", &salesOrderID).Error; err == nil && salesOrderID > 0 {
				salesOrderIDs[salesOrderID] = true
			}
		}
	}

	// Update each sales order status
	for salesOrderID := range salesOrderIDs {
		s.updateSalesOrderStatus(ctx, salesOrderID)
	}
}

// updateSalesOrderStatus updates a sales order status based on shipped quantities
func (s *ScanSessionService) updateSalesOrderStatus(ctx context.Context, salesOrderID uint64) {
	db := s.getDB()
	if db == nil {
		return
	}

	// Get all items for this sales order
	var items []model.SalesOrderItem
	if err := db.WithContext(ctx).Where("sales_order_id = ?", salesOrderID).Find(&items).Error; err != nil {
		return
	}

	// Check if all items are fully shipped
	allShipped := true
	anyShipped := false

	for _, item := range items {
		if item.ShippedQuantity > 0 {
			anyShipped = true
		}
		if item.ShippedQuantity < item.Quantity {
			allShipped = false
		}
	}

	// Update status
	var newStatus string
	if allShipped {
		newStatus = model.SalesOrderStatusCompleted
	} else if anyShipped {
		newStatus = model.SalesOrderStatusPartial
	} else {
		return // No change needed
	}

	db.WithContext(ctx).Model(&model.SalesOrder{}).
		Where("id = ?", salesOrderID).
		Update("status", newStatus)
}
