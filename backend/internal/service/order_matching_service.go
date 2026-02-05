package service

import (
	"context"
	"time"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// OrderMatchingService handles order matching for scan outbound
type OrderMatchingService struct {
	db *gorm.DB
}

// NewOrderMatchingService creates a new OrderMatchingService
func NewOrderMatchingService() *OrderMatchingService {
	return &OrderMatchingService{
		db: database.GetDB(),
	}
}

// getDB returns the database instance, refreshing if needed
func (s *OrderMatchingService) getDB() *gorm.DB {
	if s.db == nil {
		s.db = database.GetDB()
	}
	return s.db
}

// MatchedOrderItem represents a matched sales order item
type MatchedOrderItem struct {
	SalesOrderID     uint64     `json:"salesOrderId"`
	SalesOrderNo     string     `json:"salesOrderNo"`
	SalesOrderItemID uint64     `json:"salesOrderItemId"`
	CustomerID       uint64     `json:"customerId"`
	CustomerName     string     `json:"customerName"`
	CustomerPO       string     `json:"customerPo"`
	ProductID        uint64     `json:"productId"`
	ProductCode      string     `json:"productCode"`
	ProductName      string     `json:"productName"`
	PendingQuantity  int        `json:"pendingQuantity"`
	DeliveryDate     *time.Time `json:"deliveryDate"`
}

// MatchResult represents the result of order matching
type MatchResult struct {
	Matched      bool               `json:"matched"`
	MatchedItems []MatchedOrderItem `json:"matchedItems"`
	Message      string             `json:"message"`
}

// MatchOrdersForProduct finds pending sales order items for a product
// Priority: 1. Delivery date (earliest first), 2. Order creation time (FIFO)
func (s *OrderMatchingService) MatchOrdersForProduct(ctx context.Context, productID uint64, quantity int) (*MatchResult, error) {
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
		WHERE soi.product_id = ?
		AND so.status IN (?, ?)
		AND so.deleted_at IS NULL
		AND (soi.quantity - soi.shipped_quantity) > 0
		ORDER BY 
			CASE WHEN soi.delivery_date IS NULL THEN 1 ELSE 0 END,
			soi.delivery_date ASC,
			so.id ASC
	`

	var items []MatchedOrderItem
	if err := db.WithContext(ctx).Raw(query,
		productID,
		model.SalesOrderStatusPending,
		model.SalesOrderStatusPartial,
	).Scan(&items).Error; err != nil {
		return nil, err
	}

	if len(items) == 0 {
		return &MatchResult{
			Matched:      false,
			MatchedItems: []MatchedOrderItem{},
			Message:      "该产品无待出库订单",
		}, nil
	}

	// Match quantity to orders (FIFO)
	matchedItems := make([]MatchedOrderItem, 0)
	remainingQty := quantity

	for _, item := range items {
		if remainingQty <= 0 {
			break
		}

		matchedItems = append(matchedItems, item)
		remainingQty -= item.PendingQuantity
	}

	return &MatchResult{
		Matched:      true,
		MatchedItems: matchedItems,
		Message:      "",
	}, nil
}

// MatchOrderForBox finds the best matching sales order item for a specific box
// Returns the first matching order (highest priority by delivery date and FIFO)
func (s *OrderMatchingService) MatchOrderForBox(ctx context.Context, productID uint64, quantity int) (*MatchedOrderItem, error) {
	result, err := s.MatchOrdersForProduct(ctx, productID, quantity)
	if err != nil {
		return nil, err
	}

	if !result.Matched || len(result.MatchedItems) == 0 {
		return nil, nil
	}

	return &result.MatchedItems[0], nil
}
