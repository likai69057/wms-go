package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
	"wms/internal/repository"
)

var (
	// ErrNoItemsSelected is returned when no items are selected for merge
	ErrNoItemsSelected = errors.New("请选择要出库的产品")
	// ErrQuantityExceedsStock is returned when quantity exceeds stock
	ErrQuantityExceedsStock = errors.New("出库数量超过库存数量")
	// ErrQuantityExceedsPending is returned when quantity exceeds pending quantity
	ErrQuantityExceedsPending = errors.New("出库数量超过可出数量")
)

// SmartMergeService handles smart merge operations for outbound orders
type SmartMergeService struct {
	db                 *gorm.DB
	outboundOrderRepo  *repository.OutboundOrderRepository
	salesOrderRepo     *repository.SalesOrderRepository
	salesOrderItemRepo *repository.SalesOrderItemRepository
	productRepo        *repository.ProductRepository
	customerRepo       *repository.CustomerRepository
	poolService        *PendingOutboundPoolService
}

// NewSmartMergeService creates a new SmartMergeService
func NewSmartMergeService() *SmartMergeService {
	return &SmartMergeService{
		db:                 database.GetDB(),
		outboundOrderRepo:  repository.NewOutboundOrderRepository(),
		salesOrderRepo:     repository.NewSalesOrderRepository(),
		salesOrderItemRepo: repository.NewSalesOrderItemRepository(),
		productRepo:        repository.NewProductRepository(),
		customerRepo:       repository.NewCustomerRepository(),
		poolService:        NewPendingOutboundPoolService(),
	}
}

// getDB returns the database instance, refreshing if needed
func (s *SmartMergeService) getDB() *gorm.DB {
	if s.db == nil {
		s.db = database.GetDB()
	}
	return s.db
}

// MergeItem represents an item to be merged into outbound order
type MergeItem struct {
	SalesOrderItemID uint64 `json:"salesOrderItemId" binding:"required"`
	Quantity         int    `json:"quantity" binding:"required,min=1"`
}

// MergeRequest represents the request for smart merge
type MergeRequest struct {
	Items     []MergeItem `json:"items" binding:"required,min=1"`
	OrderDate string      `json:"orderDate"`
	Remark    string      `json:"remark"`
}

// MergeResult represents the result of smart merge
type MergeResult struct {
	Success       bool           `json:"success"`
	Message       string         `json:"message"`
	Orders        []CreatedOrder `json:"orders"`
	TotalOrders   int            `json:"totalOrders"`
	TotalItems    int            `json:"totalItems"`
	TotalQuantity int            `json:"totalQuantity"`
}

// CreatedOrder represents a created outbound order
type CreatedOrder struct {
	OrderID       uint64 `json:"orderId"`
	OrderNo       string `json:"orderNo"`
	CustomerID    uint64 `json:"customerId"`
	CustomerName  string `json:"customerName"`
	ItemCount     int    `json:"itemCount"`
	TotalQuantity int    `json:"totalQuantity"`
}

// ValidateMergeItems validates the merge items
func (s *SmartMergeService) ValidateMergeItems(ctx context.Context, items []MergeItem) error {
	if len(items) == 0 {
		return ErrNoItemsSelected
	}

	// Get pool items for validation
	salesOrderItemIDs := make([]uint64, len(items))
	for i, item := range items {
		salesOrderItemIDs[i] = item.SalesOrderItemID
	}

	poolItems, err := s.poolService.GetPoolItemsByIDs(ctx, salesOrderItemIDs)
	if err != nil {
		return fmt.Errorf("获取待出库池数据失败: %v", err)
	}

	// Create a map for quick lookup
	poolItemMap := make(map[uint64]PoolItem)
	for _, pi := range poolItems {
		poolItemMap[pi.SalesOrderItemID] = pi
	}

	// Validate each item
	for _, item := range items {
		poolItem, exists := poolItemMap[item.SalesOrderItemID]
		if !exists {
			return fmt.Errorf("销售订单明细ID %d 不存在或不可出库（查询返回 %d 条记录，请求 %d 个ID）",
				item.SalesOrderItemID, len(poolItems), len(salesOrderItemIDs))
		}

		// Check quantity doesn't exceed pending quantity
		if item.Quantity > poolItem.PendingQuantity {
			return fmt.Errorf("产品 %s 出库数量(%d)超过可出数量(%d)",
				poolItem.ProductName, item.Quantity, poolItem.PendingQuantity)
		}

		// Check quantity doesn't exceed stock (warning only, not blocking)
		// This is handled in the frontend with a warning
	}

	return nil
}

// GenerateOrders generates outbound orders from merge items
func (s *SmartMergeService) GenerateOrders(ctx context.Context, req *MergeRequest, userID uint64) (*MergeResult, error) {
	if len(req.Items) == 0 {
		return nil, ErrNoItemsSelected
	}

	// Validate items first
	if err := s.ValidateMergeItems(ctx, req.Items); err != nil {
		return nil, err
	}

	// Get pool items with full info
	salesOrderItemIDs := make([]uint64, len(req.Items))
	quantityMap := make(map[uint64]int)
	for i, item := range req.Items {
		salesOrderItemIDs[i] = item.SalesOrderItemID
		quantityMap[item.SalesOrderItemID] = item.Quantity
	}

	poolItems, err := s.poolService.GetPoolItemsByIDs(ctx, salesOrderItemIDs)
	if err != nil {
		return nil, err
	}

	// Group items by customer
	customerGroups := make(map[uint64][]PoolItem)
	for _, pi := range poolItems {
		customerGroups[pi.CustomerID] = append(customerGroups[pi.CustomerID], pi)
	}

	// Parse order date
	orderDate := time.Now()
	if req.OrderDate != "" {
		if t, err := time.Parse("2006-01-02", req.OrderDate); err == nil {
			orderDate = t
		}
	}

	db := s.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	result := &MergeResult{
		Success: true,
		Message: "",
		Orders:  make([]CreatedOrder, 0),
	}

	// Track generated order numbers within this transaction to avoid duplicates
	var lastSeq int

	// Create outbound orders in transaction
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Get the current max sequence number at the start of transaction
		today := time.Now().Format("20060102")
		prefix := "CK" + today

		var maxOrderNo string
		if err := tx.Raw(`
			SELECT order_no FROM outbound_orders 
			WHERE order_no LIKE ? 
			ORDER BY order_no DESC 
			LIMIT 1 
			FOR UPDATE
		`, prefix+"%").Scan(&maxOrderNo).Error; err != nil && err != gorm.ErrRecordNotFound {
			return err
		}

		if maxOrderNo != "" && len(maxOrderNo) >= 14 {
			fmt.Sscanf(maxOrderNo[10:], "%d", &lastSeq)
		}

		for customerID, items := range customerGroups {
			// Get customer name
			customer, err := s.customerRepo.FindByID(ctx, customerID)
			if err != nil {
				return err
			}

			// Generate order number using incremented sequence
			lastSeq++
			orderNo := fmt.Sprintf("%s%04d", prefix, lastSeq)

			// Collect unique sales order IDs
			salesOrderIDSet := make(map[uint64]bool)
			for _, item := range items {
				salesOrderIDSet[item.SalesOrderID] = true
			}

			// Use the first sales order ID for backward compatibility
			var primarySalesOrderID *uint64
			for soID := range salesOrderIDSet {
				primarySalesOrderID = &soID
				break
			}

			// Create outbound order
			order := &model.OutboundOrder{
				OrderNo:      orderNo,
				SalesOrderID: primarySalesOrderID,
				Type:         model.OutboundOrderTypeNormal,
				Status:       model.OutboundOrderStatusDraft,
				OrderDate:    orderDate,
				Remark:       req.Remark,
			}
			order.CreatedBy = userID
			order.UpdatedBy = userID

			if err := tx.Create(order).Error; err != nil {
				return err
			}

			// Create outbound order items
			totalQuantity := 0
			for _, poolItem := range items {
				qty := quantityMap[poolItem.SalesOrderItemID]
				totalQuantity += qty

				orderItem := &model.OutboundOrderItem{
					OutboundOrderID:  order.ID,
					ProductID:        poolItem.ProductID,
					SalesOrderItemID: &poolItem.SalesOrderItemID,
					Quantity:         qty,
					PickedQuantity:   0,
					CreatedBy:        userID,
					CreatedAt:        time.Now(),
				}
				if err := tx.Create(orderItem).Error; err != nil {
					return err
				}
			}

			// Create outbound order sales order associations
			for soID := range salesOrderIDSet {
				assoc := &model.OutboundOrderSalesOrder{
					OutboundOrderID: order.ID,
					SalesOrderID:    soID,
					CreatedAt:       time.Now(),
				}
				if err := tx.Create(assoc).Error; err != nil {
					return err
				}
			}

			result.Orders = append(result.Orders, CreatedOrder{
				OrderID:       order.ID,
				OrderNo:       orderNo,
				CustomerID:    customerID,
				CustomerName:  customer.Name,
				ItemCount:     len(items),
				TotalQuantity: totalQuantity,
			})

			result.TotalOrders++
			result.TotalItems += len(items)
			result.TotalQuantity += totalQuantity
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}
