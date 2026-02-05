package service

import (
	"context"
	"time"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// PendingOutboundPoolService handles pending outbound pool operations
type PendingOutboundPoolService struct {
	db *gorm.DB
}

// NewPendingOutboundPoolService creates a new PendingOutboundPoolService
func NewPendingOutboundPoolService() *PendingOutboundPoolService {
	return &PendingOutboundPoolService{
		db: database.GetDB(),
	}
}

// getDB returns the database instance, refreshing if needed
func (s *PendingOutboundPoolService) getDB() *gorm.DB {
	if s.db == nil {
		s.db = database.GetDB()
	}
	return s.db
}

// PoolItem represents a pending outbound pool item
type PoolItem struct {
	SalesOrderID       uint64     `json:"salesOrderId"`
	SalesOrderNo       string     `json:"salesOrderNo"`
	SalesOrderItemID   uint64     `json:"salesOrderItemId"`
	CustomerID         uint64     `json:"customerId"`
	CustomerName       string     `json:"customerName"`
	CustomerPO         string     `json:"customerPo"`
	ProductID          uint64     `json:"productId"`
	ProductCode        string     `json:"productCode"`
	ProductName        string     `json:"productName"`
	ProductUnit        string     `json:"productUnit"`
	OrderQuantity      int        `json:"orderQuantity"`
	ShippedQuantity    int        `json:"shippedQuantity"`
	PendingQuantity    int        `json:"pendingQuantity"`
	AllocatedQuantity  int        `json:"allocatedQuantity"`  // 已分配到出库单的数量
	PickedQuantity     int        `json:"pickedQuantity"`     // 已拣货数量
	AvailableQuantity  int        `json:"availableQuantity"`  // 可分配数量 = 待出库 - 已分配
	StockQuantity      int        `json:"stockQuantity"`      // 实际库存（物理库存）
	ReservedQuantity   int        `json:"reservedQuantity"`   // 占用库存（为该订单明细占用的数量）
	PreAllocatedQty    int        `json:"preAllocatedQty"`    // 预分配入库数量（直发区库存）
	TotalReadyQuantity int        `json:"totalReadyQuantity"` // 总可用数量 = 占用库存 + 预分配入库
	StockStatus        string     `json:"stockStatus"`        // sufficient, insufficient, none, picked
	AllocationStatus   string     `json:"allocationStatus"`   // pending, allocated, partial
	OutboundOrderNo    string     `json:"outboundOrderNo"`    // 关联的出库单号（多个用逗号分隔）
	OutboundOrderID    uint64     `json:"outboundOrderId"`    // 关联的出库单ID（第一个）
	OutboundStatus     string     `json:"outboundStatus"`     // 出库单状态
	DeliveryDate       *time.Time `json:"deliveryDate"`
	IsUrgent           bool       `json:"isUrgent"`
}

// PoolListRequest represents the query parameters for pool list
type PoolListRequest struct {
	CustomerID       *uint64 `form:"customerId"`
	ProductID        *uint64 `form:"productId"`
	CustomerPO       string  `form:"customerPo"`
	ProductCode      string  `form:"productCode"`
	DeliveryStart    string  `form:"deliveryStart"`
	DeliveryEnd      string  `form:"deliveryEnd"`
	StockStatus      string  `form:"stockStatus"`      // all, sufficient, insufficient, none
	AllocationStatus string  `form:"allocationStatus"` // all, pending, allocated, partial
	GroupBy          string  `form:"groupBy"`          // customer, delivery_date, product
	Page             int     `form:"page,default=1"`
	PageSize         int     `form:"pageSize,default=50"`
}

// PoolSummary represents the summary of pending outbound pool
type PoolSummary struct {
	TotalItems        int `json:"totalItems"`
	TotalQuantity     int `json:"totalQuantity"`
	SufficientItems   int `json:"sufficientItems"`
	InsufficientItems int `json:"insufficientItems"`
	PendingItems      int `json:"pendingItems"`   // 待分配
	AllocatedItems    int `json:"allocatedItems"` // 已分配
	PartialItems      int `json:"partialItems"`   // 部分分配
	TotalCustomers    int `json:"totalCustomers"`
	TotalSalesOrders  int `json:"totalSalesOrders"`
}

// GetPoolItems returns the pending outbound pool items
func (s *PendingOutboundPoolService) GetPoolItems(ctx context.Context, req *PoolListRequest) ([]PoolItem, int64, error) {
	db := s.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	// Build the base query
	// Join sales_order_items with sales_orders, customers, products
	// Calculate stock quantity from box_codes
	// Calculate allocated quantity from outbound_order_items
	// Calculate reserved quantity from inventory_reservations
	// Calculate pre-allocated quantity from box_codes (直发区库存)
	query := `
		SELECT 
			so.id as sales_order_id,
			so.order_no as sales_order_no,
			soi.id as sales_order_item_id,
			so.customer_id,
			c.name as customer_name,
			COALESCE(soi.customer_po, '') as customer_po,
			soi.product_id,
			p.code as product_code,
			p.name as product_name,
			COALESCE(p.unit, '') as product_unit,
			soi.quantity as order_quantity,
			soi.shipped_quantity,
			(soi.quantity - soi.shipped_quantity) as pending_quantity,
			COALESCE(pending_out.allocated_quantity, 0) as allocated_quantity,
			COALESCE(pending_out.picked_quantity, 0) as picked_quantity,
			COALESCE(pending_out.outbound_order_no, '') as outbound_order_no,
			COALESCE(pending_out.outbound_order_id, 0) as outbound_order_id,
			COALESCE(pending_out.outbound_status, '') as outbound_status,
			COALESCE(stock.stock_quantity, 0) as stock_quantity,
			COALESCE(reserved.reserved_quantity, 0) as reserved_quantity,
			COALESCE(pre_alloc.pre_allocated_qty, 0) as pre_allocated_qty,
			soi.delivery_date
		FROM sales_order_items soi
		INNER JOIN sales_orders so ON soi.sales_order_id = so.id
		INNER JOIN customers c ON so.customer_id = c.id
		INNER JOIN products p ON soi.product_id = p.id
		LEFT JOIN (
			SELECT product_id, SUM(quantity) as stock_quantity
			FROM box_codes
			WHERE status = ? AND is_frozen = 0 AND quality_status = ?
			AND is_pre_allocated = 0
			AND (expiry_date IS NULL OR expiry_date > ?)
			GROUP BY product_id
		) stock ON soi.product_id = stock.product_id
		LEFT JOIN (
			SELECT 
				ooi.sales_order_item_id, 
				SUM(ooi.quantity) as allocated_quantity,
				SUM(ooi.picked_quantity) as picked_quantity,
				GROUP_CONCAT(DISTINCT oo.order_no ORDER BY oo.id SEPARATOR ',') as outbound_order_no,
				MIN(oo.id) as outbound_order_id,
				MAX(oo.status) as outbound_status
			FROM outbound_order_items ooi
			INNER JOIN outbound_orders oo ON ooi.outbound_order_id = oo.id
			WHERE oo.status IN (?, ?, ?, ?)
			AND oo.deleted_at IS NULL
			AND ooi.sales_order_item_id IS NOT NULL
			GROUP BY ooi.sales_order_item_id
		) pending_out ON soi.id = pending_out.sales_order_item_id
		LEFT JOIN (
			SELECT sales_order_item_id, SUM(reserved_quantity) as reserved_quantity
			FROM inventory_reservations
			WHERE deleted_at IS NULL
			GROUP BY sales_order_item_id
		) reserved ON soi.id = reserved.sales_order_item_id
		LEFT JOIN (
			SELECT sales_order_item_id, SUM(quantity) as pre_allocated_qty
			FROM box_codes
			WHERE is_pre_allocated = 1 
			AND status = ?
			AND is_frozen = 0 
			AND quality_status = ?
			AND (expiry_date IS NULL OR expiry_date > ?)
			AND sales_order_item_id IS NOT NULL
			GROUP BY sales_order_item_id
		) pre_alloc ON soi.id = pre_alloc.sales_order_item_id
		WHERE so.status IN (?, ?)
		AND so.deleted_at IS NULL
		AND (soi.quantity - soi.shipped_quantity) > 0
	`

	args := []interface{}{
		model.BoxCodeStatusOnShelf,
		model.QualityStatusGood,
		time.Now(),
		model.OutboundOrderStatusDraft,
		model.OutboundOrderStatusPending,
		model.OutboundOrderStatusPicking,
		model.OutboundOrderStatusPicked,
		model.BoxCodeStatusOnShelf,
		model.QualityStatusGood,
		time.Now(),
		model.SalesOrderStatusPending,
		model.SalesOrderStatusPartial,
	}

	// Apply filters
	if req.CustomerID != nil {
		query += " AND so.customer_id = ?"
		args = append(args, *req.CustomerID)
	}
	if req.ProductID != nil {
		query += " AND soi.product_id = ?"
		args = append(args, *req.ProductID)
	}
	if req.CustomerPO != "" {
		query += " AND soi.customer_po LIKE ?"
		args = append(args, "%"+req.CustomerPO+"%")
	}
	if req.ProductCode != "" {
		query += " AND p.code LIKE ?"
		args = append(args, "%"+req.ProductCode+"%")
	}
	if req.DeliveryStart != "" {
		query += " AND soi.delivery_date >= ?"
		args = append(args, req.DeliveryStart)
	}
	if req.DeliveryEnd != "" {
		query += " AND soi.delivery_date <= ?"
		args = append(args, req.DeliveryEnd)
	}

	// Order by delivery date (NULL last), then by sales order created time
	query += " ORDER BY CASE WHEN soi.delivery_date IS NULL THEN 1 ELSE 0 END, soi.delivery_date ASC, so.created_at ASC"

	// Execute query
	var items []PoolItem
	if err := db.WithContext(ctx).Raw(query, args...).Scan(&items).Error; err != nil {
		return nil, 0, err
	}

	// Calculate status fields and filter
	var filteredItems []PoolItem
	for i := range items {
		// Calculate available quantity (pending - allocated)
		items[i].AvailableQuantity = items[i].PendingQuantity - items[i].AllocatedQuantity
		if items[i].AvailableQuantity < 0 {
			items[i].AvailableQuantity = 0
		}

		// Calculate total ready quantity = 占用库存 + 预分配入库（直发区）
		items[i].TotalReadyQuantity = items[i].ReservedQuantity + items[i].PreAllocatedQty

		// Calculate allocation status
		if items[i].AllocatedQuantity <= 0 {
			items[i].AllocationStatus = "pending"
		} else if items[i].AllocatedQuantity >= items[i].PendingQuantity {
			items[i].AllocationStatus = "allocated"
		} else {
			items[i].AllocationStatus = "partial"
		}

		// Calculate stock status
		// 优先判断是否已拣货完成
		if items[i].PickedQuantity >= items[i].PendingQuantity {
			// 已完成拣货，库存状态为"已拣货"
			items[i].StockStatus = "picked"
		} else if items[i].PickedQuantity > 0 {
			// 部分拣货，根据剩余需求判断
			remainingNeeded := items[i].PendingQuantity - items[i].PickedQuantity
			remainingReady := items[i].TotalReadyQuantity
			if remainingReady >= remainingNeeded {
				items[i].StockStatus = "sufficient"
			} else if remainingReady > 0 {
				items[i].StockStatus = "insufficient"
			} else {
				items[i].StockStatus = "insufficient"
			}
		} else if items[i].TotalReadyQuantity <= 0 {
			// 无库存
			items[i].StockStatus = "none"
		} else if items[i].TotalReadyQuantity >= items[i].PendingQuantity {
			// 库存充足
			items[i].StockStatus = "sufficient"
		} else {
			// 库存不足
			items[i].StockStatus = "insufficient"
		}

		// Check if urgent (delivery date within 3 days)
		if items[i].DeliveryDate != nil {
			daysUntilDelivery := int(time.Until(*items[i].DeliveryDate).Hours() / 24)
			items[i].IsUrgent = daysUntilDelivery <= 3
		}

		// Filter by allocation status
		matchAllocation := req.AllocationStatus == "" || req.AllocationStatus == "all" || req.AllocationStatus == items[i].AllocationStatus

		// Filter by stock status
		// "picked" 状态在筛选 "sufficient" 时也应该被包含
		var matchStock bool
		if req.StockStatus == "" || req.StockStatus == "all" {
			matchStock = true
		} else if req.StockStatus == "sufficient" {
			// 筛选"库存充足"时，包含"已拣货"状态
			matchStock = items[i].StockStatus == "sufficient" || items[i].StockStatus == "picked"
		} else {
			matchStock = req.StockStatus == items[i].StockStatus
		}

		if matchAllocation && matchStock {
			filteredItems = append(filteredItems, items[i])
		}
	}

	total := int64(len(filteredItems))

	// Apply pagination
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 50
	}
	start := (req.Page - 1) * req.PageSize
	end := start + req.PageSize
	if start >= len(filteredItems) {
		return []PoolItem{}, total, nil
	}
	if end > len(filteredItems) {
		end = len(filteredItems)
	}

	return filteredItems[start:end], total, nil
}

// GetPoolSummary returns the summary of pending outbound pool
func (s *PendingOutboundPoolService) GetPoolSummary(ctx context.Context, req *PoolListRequest) (*PoolSummary, error) {
	items, _, err := s.GetPoolItems(ctx, &PoolListRequest{
		CustomerID:       req.CustomerID,
		ProductID:        req.ProductID,
		DeliveryStart:    req.DeliveryStart,
		DeliveryEnd:      req.DeliveryEnd,
		StockStatus:      "",    // Get all items for summary
		AllocationStatus: "all", // Get all allocation statuses
		Page:             1,
		PageSize:         100000, // Large number to get all items
	})
	if err != nil {
		return nil, err
	}

	summary := &PoolSummary{}
	customerMap := make(map[uint64]bool)
	orderMap := make(map[uint64]bool)

	for _, item := range items {
		summary.TotalItems++
		summary.TotalQuantity += item.AvailableQuantity // Use available quantity

		// Stock status counts (only for items with available quantity)
		if item.AvailableQuantity > 0 {
			if item.StockStatus == "sufficient" {
				summary.SufficientItems++
			} else {
				summary.InsufficientItems++
			}
		}

		// Allocation status counts
		switch item.AllocationStatus {
		case "pending":
			summary.PendingItems++
		case "allocated":
			summary.AllocatedItems++
		case "partial":
			summary.PartialItems++
		}

		customerMap[item.CustomerID] = true
		orderMap[item.SalesOrderID] = true
	}

	summary.TotalCustomers = len(customerMap)
	summary.TotalSalesOrders = len(orderMap)

	return summary, nil
}

// GetPoolItemsByIDs returns pool items by sales order item IDs
// Note: This returns the available quantity (pending - already allocated)
func (s *PendingOutboundPoolService) GetPoolItemsByIDs(ctx context.Context, salesOrderItemIDs []uint64) ([]PoolItem, error) {
	if len(salesOrderItemIDs) == 0 {
		return []PoolItem{}, nil
	}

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
			COALESCE(soi.customer_po, '') as customer_po,
			soi.product_id,
			p.code as product_code,
			p.name as product_name,
			COALESCE(p.unit, '') as product_unit,
			soi.quantity as order_quantity,
			soi.shipped_quantity,
			(soi.quantity - soi.shipped_quantity) as pending_quantity,
			COALESCE(pending_out.allocated_quantity, 0) as allocated_quantity,
			COALESCE(pending_out.picked_quantity, 0) as picked_quantity,
			COALESCE(stock.stock_quantity, 0) as stock_quantity,
			COALESCE(reserved.reserved_quantity, 0) as reserved_quantity,
			COALESCE(pre_alloc.pre_allocated_qty, 0) as pre_allocated_qty,
			soi.delivery_date
		FROM sales_order_items soi
		INNER JOIN sales_orders so ON soi.sales_order_id = so.id
		INNER JOIN customers c ON so.customer_id = c.id
		INNER JOIN products p ON soi.product_id = p.id
		LEFT JOIN (
			SELECT product_id, SUM(quantity) as stock_quantity
			FROM box_codes
			WHERE status = ? AND is_frozen = 0 AND quality_status = ?
			AND is_pre_allocated = 0
			AND (expiry_date IS NULL OR expiry_date > ?)
			GROUP BY product_id
		) stock ON soi.product_id = stock.product_id
		LEFT JOIN (
			SELECT ooi.sales_order_item_id, SUM(ooi.quantity) as allocated_quantity, SUM(ooi.picked_quantity) as picked_quantity
			FROM outbound_order_items ooi
			INNER JOIN outbound_orders oo ON ooi.outbound_order_id = oo.id
			WHERE oo.status IN (?, ?, ?, ?)
			AND oo.deleted_at IS NULL
			AND ooi.sales_order_item_id IS NOT NULL
			GROUP BY ooi.sales_order_item_id
		) pending_out ON soi.id = pending_out.sales_order_item_id
		LEFT JOIN (
			SELECT sales_order_item_id, SUM(reserved_quantity) as reserved_quantity
			FROM inventory_reservations
			WHERE deleted_at IS NULL
			GROUP BY sales_order_item_id
		) reserved ON soi.id = reserved.sales_order_item_id
		LEFT JOIN (
			SELECT sales_order_item_id, SUM(quantity) as pre_allocated_qty
			FROM box_codes
			WHERE is_pre_allocated = 1 
			AND status = ?
			AND is_frozen = 0 
			AND quality_status = ?
			AND (expiry_date IS NULL OR expiry_date > ?)
			AND sales_order_item_id IS NOT NULL
			GROUP BY sales_order_item_id
		) pre_alloc ON soi.id = pre_alloc.sales_order_item_id
		WHERE soi.id IN ?
		AND so.deleted_at IS NULL
	`

	var items []PoolItem
	if err := db.WithContext(ctx).Raw(query,
		model.BoxCodeStatusOnShelf,
		model.QualityStatusGood,
		time.Now(),
		model.OutboundOrderStatusDraft,
		model.OutboundOrderStatusPending,
		model.OutboundOrderStatusPicking,
		model.OutboundOrderStatusPicked,
		model.BoxCodeStatusOnShelf,
		model.QualityStatusGood,
		time.Now(),
		salesOrderItemIDs,
	).Scan(&items).Error; err != nil {
		return nil, err
	}

	// Calculate derived fields
	for i := range items {
		// Calculate available quantity
		items[i].AvailableQuantity = items[i].PendingQuantity - items[i].AllocatedQuantity
		if items[i].AvailableQuantity < 0 {
			items[i].AvailableQuantity = 0
		}

		// Calculate total ready quantity = 占用库存 + 预分配入库（直发区）
		items[i].TotalReadyQuantity = items[i].ReservedQuantity + items[i].PreAllocatedQty

		// Calculate stock status
		// 优先判断是否已拣货完成
		if items[i].PickedQuantity >= items[i].PendingQuantity {
			// 已完成拣货，库存状态为"已拣货"
			items[i].StockStatus = "picked"
		} else if items[i].PickedQuantity > 0 {
			// 部分拣货，根据剩余需求判断
			remainingNeeded := items[i].PendingQuantity - items[i].PickedQuantity
			remainingReady := items[i].TotalReadyQuantity
			if remainingReady >= remainingNeeded {
				items[i].StockStatus = "sufficient"
			} else if remainingReady > 0 {
				items[i].StockStatus = "insufficient"
			} else {
				items[i].StockStatus = "insufficient"
			}
		} else if items[i].TotalReadyQuantity <= 0 {
			// 无库存
			items[i].StockStatus = "none"
		} else if items[i].TotalReadyQuantity >= items[i].PendingQuantity {
			// 库存充足
			items[i].StockStatus = "sufficient"
		} else {
			// 库存不足
			items[i].StockStatus = "insufficient"
		}
	}

	return items, nil
}
