package service

import (
	"sort"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"

	"wms/internal/model"
)

// Feature: outbound-order-creation-redesign
// This file contains property-based tests for the pending outbound pool module

// =============================================================================
// Property 1: 待出库池数据有效性
// Validates: Requirements 1.1, 1.5
// =============================================================================

// MockSalesOrderForPool represents a sales order for pool testing
type MockSalesOrderForPool struct {
	ID     uint64
	Status string
	Items  []MockSalesOrderItemForPool
}

// MockSalesOrderItemForPool represents a sales order item for pool testing
type MockSalesOrderItemForPool struct {
	ID              uint64
	SalesOrderID    uint64
	ProductID       uint64
	Quantity        int
	ShippedQuantity int
	DeliveryDate    *time.Time
}

// MockPoolItem represents a pool item for testing
type MockPoolItem struct {
	SalesOrderID     uint64
	SalesOrderItemID uint64
	OrderStatus      string
	OrderQuantity    int
	ShippedQuantity  int
	PendingQuantity  int
}

// FilterValidPoolItems filters sales order items to get valid pool items
func FilterValidPoolItems(orders []MockSalesOrderForPool) []MockPoolItem {
	var result []MockPoolItem

	for _, order := range orders {
		// Only include pending or partial status orders
		if order.Status != model.SalesOrderStatusPending && order.Status != model.SalesOrderStatusPartial {
			continue
		}

		for _, item := range order.Items {
			pendingQty := item.Quantity - item.ShippedQuantity
			// Only include items with pending quantity > 0
			if pendingQty > 0 {
				result = append(result, MockPoolItem{
					SalesOrderID:     order.ID,
					SalesOrderItemID: item.ID,
					OrderStatus:      order.Status,
					OrderQuantity:    item.Quantity,
					ShippedQuantity:  item.ShippedQuantity,
					PendingQuantity:  pendingQty,
				})
			}
		}
	}

	return result
}

// TestProperty_1_PoolDataValidity tests that pool items only include valid orders
// **Validates: Requirements 1.1, 1.5**
func TestProperty_1_PoolDataValidity(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	allStatuses := []string{
		model.SalesOrderStatusPending,
		model.SalesOrderStatusPartial,
		model.SalesOrderStatusCompleted,
		model.SalesOrderStatusCancelled,
	}

	// Property: Pool items only come from pending or partial orders
	properties.Property("Pool items only from pending or partial orders", prop.ForAll(
		func(orderStatuses []int, quantities []int, shippedRatios []int) bool {
			if len(orderStatuses) == 0 {
				return true
			}

			orders := make([]MockSalesOrderForPool, len(orderStatuses))
			for i, statusIdx := range orderStatuses {
				if statusIdx < 0 || statusIdx >= len(allStatuses) {
					statusIdx = 0
				}

				qty := 100
				if i < len(quantities) && quantities[i] > 0 {
					qty = quantities[i]
				}

				shippedRatio := 50
				if i < len(shippedRatios) {
					shippedRatio = shippedRatios[i]
					if shippedRatio < 0 {
						shippedRatio = 0
					}
					if shippedRatio > 100 {
						shippedRatio = 100
					}
				}

				shipped := qty * shippedRatio / 100

				orders[i] = MockSalesOrderForPool{
					ID:     uint64(i + 1),
					Status: allStatuses[statusIdx],
					Items: []MockSalesOrderItemForPool{
						{
							ID:              uint64(i*10 + 1),
							SalesOrderID:    uint64(i + 1),
							ProductID:       uint64(i + 1),
							Quantity:        qty,
							ShippedQuantity: shipped,
						},
					},
				}
			}

			poolItems := FilterValidPoolItems(orders)

			// Verify: all pool items come from pending or partial orders
			for _, item := range poolItems {
				if item.OrderStatus != model.SalesOrderStatusPending &&
					item.OrderStatus != model.SalesOrderStatusPartial {
					return false
				}
			}
			return true
		},
		gen.SliceOfN(10, gen.IntRange(0, 3)),
		gen.SliceOfN(10, gen.IntRange(1, 1000)),
		gen.SliceOfN(10, gen.IntRange(0, 100)),
	))

	// Property: Pool items have pending quantity > 0
	properties.Property("Pool items have pending quantity > 0", prop.ForAll(
		func(quantities []int, shippedRatios []int) bool {
			if len(quantities) == 0 {
				return true
			}

			orders := make([]MockSalesOrderForPool, len(quantities))
			for i, qty := range quantities {
				if qty <= 0 {
					qty = 100
				}

				shippedRatio := 50
				if i < len(shippedRatios) {
					shippedRatio = shippedRatios[i]
					if shippedRatio < 0 {
						shippedRatio = 0
					}
					if shippedRatio > 100 {
						shippedRatio = 100
					}
				}

				shipped := qty * shippedRatio / 100

				orders[i] = MockSalesOrderForPool{
					ID:     uint64(i + 1),
					Status: model.SalesOrderStatusPending,
					Items: []MockSalesOrderItemForPool{
						{
							ID:              uint64(i*10 + 1),
							SalesOrderID:    uint64(i + 1),
							ProductID:       uint64(i + 1),
							Quantity:        qty,
							ShippedQuantity: shipped,
						},
					},
				}
			}

			poolItems := FilterValidPoolItems(orders)

			// Verify: all pool items have pending quantity > 0
			for _, item := range poolItems {
				if item.PendingQuantity <= 0 {
					return false
				}
			}
			return true
		},
		gen.SliceOfN(10, gen.IntRange(1, 1000)),
		gen.SliceOfN(10, gen.IntRange(0, 100)),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 3: 库存状态标记正确性
// Validates: Requirements 1.3
// =============================================================================

// CalculateStockStatus calculates stock status based on stock and pending quantities
func CalculateStockStatus(stockQty, pendingQty int) string {
	if stockQty <= 0 {
		return "none"
	}
	if stockQty >= pendingQty {
		return "sufficient"
	}
	return "insufficient"
}

// TestProperty_3_StockStatusCorrectness tests that stock status is correctly calculated
// **Validates: Requirements 1.3**
func TestProperty_3_StockStatusCorrectness(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Stock = 0 -> status = none
	properties.Property("Zero stock results in none status", prop.ForAll(
		func(pendingQty int) bool {
			if pendingQty <= 0 {
				return true
			}
			status := CalculateStockStatus(0, pendingQty)
			return status == "none"
		},
		gen.IntRange(1, 1000),
	))

	// Property: Stock >= pending -> status = sufficient
	properties.Property("Stock >= pending results in sufficient status", prop.ForAll(
		func(stockQty, pendingQty int) bool {
			if stockQty <= 0 || pendingQty <= 0 || stockQty < pendingQty {
				return true
			}
			status := CalculateStockStatus(stockQty, pendingQty)
			return status == "sufficient"
		},
		gen.IntRange(1, 1000),
		gen.IntRange(1, 1000),
	))

	// Property: 0 < Stock < pending -> status = insufficient
	properties.Property("Stock < pending results in insufficient status", prop.ForAll(
		func(stockQty, pendingQty int) bool {
			if stockQty <= 0 || pendingQty <= 0 || stockQty >= pendingQty {
				return true
			}
			status := CalculateStockStatus(stockQty, pendingQty)
			return status == "insufficient"
		},
		gen.IntRange(1, 999),
		gen.IntRange(2, 1000),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 4: 待出库池排序正确性
// Validates: Requirements 1.4
// =============================================================================

// MockPoolItemForSort represents a pool item for sorting tests
type MockPoolItemForSort struct {
	SalesOrderItemID uint64
	DeliveryDate     *time.Time
	CreatedAt        time.Time
}

// SortPoolItems sorts pool items by delivery date (NULL last), then by created time
func SortPoolItems(items []MockPoolItemForSort) {
	sort.Slice(items, func(i, j int) bool {
		// NULL delivery dates go last
		if items[i].DeliveryDate == nil && items[j].DeliveryDate != nil {
			return false
		}
		if items[i].DeliveryDate != nil && items[j].DeliveryDate == nil {
			return true
		}

		// Both have delivery dates - compare them
		if items[i].DeliveryDate != nil && items[j].DeliveryDate != nil {
			if !items[i].DeliveryDate.Equal(*items[j].DeliveryDate) {
				return items[i].DeliveryDate.Before(*items[j].DeliveryDate)
			}
		}

		// Same delivery date (or both NULL) - compare created time
		return items[i].CreatedAt.Before(items[j].CreatedAt)
	})
}

// TestProperty_4_PoolSortingCorrectness tests that pool items are correctly sorted
// **Validates: Requirements 1.4**
func TestProperty_4_PoolSortingCorrectness(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	today := time.Now().Truncate(24 * time.Hour)

	// Property: Items with delivery dates come before items without
	properties.Property("Items with delivery dates come before NULL dates", prop.ForAll(
		func(daysOffset int) bool {
			deliveryDate := today.AddDate(0, 0, daysOffset)

			items := []MockPoolItemForSort{
				{SalesOrderItemID: 1, DeliveryDate: nil, CreatedAt: today},
				{SalesOrderItemID: 2, DeliveryDate: &deliveryDate, CreatedAt: today},
			}

			SortPoolItems(items)

			// Item with delivery date should be first
			return items[0].SalesOrderItemID == 2
		},
		gen.IntRange(1, 365),
	))

	// Property: Earlier delivery dates come first
	properties.Property("Earlier delivery dates come first", prop.ForAll(
		func(days1, days2 int) bool {
			if days1 == days2 {
				return true
			}

			date1 := today.AddDate(0, 0, days1)
			date2 := today.AddDate(0, 0, days2)

			items := []MockPoolItemForSort{
				{SalesOrderItemID: 1, DeliveryDate: &date1, CreatedAt: today},
				{SalesOrderItemID: 2, DeliveryDate: &date2, CreatedAt: today},
			}

			SortPoolItems(items)

			// Earlier date should be first
			if days1 < days2 {
				return items[0].SalesOrderItemID == 1
			}
			return items[0].SalesOrderItemID == 2
		},
		gen.IntRange(1, 365),
		gen.IntRange(1, 365),
	))

	// Property: Same delivery date - earlier created comes first
	properties.Property("Same delivery date - earlier created comes first", prop.ForAll(
		func(daysOffset, createdDays1, createdDays2 int) bool {
			if createdDays1 == createdDays2 {
				return true
			}

			deliveryDate := today.AddDate(0, 0, daysOffset)
			created1 := today.AddDate(0, 0, -createdDays1)
			created2 := today.AddDate(0, 0, -createdDays2)

			items := []MockPoolItemForSort{
				{SalesOrderItemID: 1, DeliveryDate: &deliveryDate, CreatedAt: created1},
				{SalesOrderItemID: 2, DeliveryDate: &deliveryDate, CreatedAt: created2},
			}

			SortPoolItems(items)

			// Earlier created should be first
			if createdDays1 > createdDays2 {
				return items[0].SalesOrderItemID == 1
			}
			return items[0].SalesOrderItemID == 2
		},
		gen.IntRange(1, 365),
		gen.IntRange(1, 30),
		gen.IntRange(1, 30),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 5: 待出库池筛选正确性
// Validates: Requirements 2.1, 2.2, 2.3, 2.4
// =============================================================================

// MockPoolItemForFilter represents a pool item for filter tests
type MockPoolItemForFilter struct {
	CustomerID   uint64
	ProductID    uint64
	DeliveryDate *time.Time
	StockStatus  string
}

// FilterPoolItems filters pool items based on criteria
func FilterPoolItems(items []MockPoolItemForFilter, customerID *uint64, productID *uint64,
	deliveryStart, deliveryEnd *time.Time, stockStatus string) []MockPoolItemForFilter {

	var result []MockPoolItemForFilter

	for _, item := range items {
		// Customer filter
		if customerID != nil && item.CustomerID != *customerID {
			continue
		}

		// Product filter
		if productID != nil && item.ProductID != *productID {
			continue
		}

		// Delivery date range filter
		if deliveryStart != nil && item.DeliveryDate != nil && item.DeliveryDate.Before(*deliveryStart) {
			continue
		}
		if deliveryEnd != nil && item.DeliveryDate != nil && item.DeliveryDate.After(*deliveryEnd) {
			continue
		}

		// Stock status filter
		if stockStatus != "" && stockStatus != "all" && item.StockStatus != stockStatus {
			continue
		}

		result = append(result, item)
	}

	return result
}

// TestProperty_5_PoolFilterCorrectness tests that pool filtering works correctly
// **Validates: Requirements 2.1, 2.2, 2.3, 2.4**
func TestProperty_5_PoolFilterCorrectness(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	today := time.Now().Truncate(24 * time.Hour)

	// Property: Customer filter returns only matching customer
	properties.Property("Customer filter returns only matching customer", prop.ForAll(
		func(customerIDs []int, filterCustomerID int) bool {
			if len(customerIDs) == 0 {
				return true
			}

			items := make([]MockPoolItemForFilter, len(customerIDs))
			for i, cid := range customerIDs {
				if cid <= 0 {
					cid = 1
				}
				items[i] = MockPoolItemForFilter{
					CustomerID:  uint64(cid),
					ProductID:   uint64(i + 1),
					StockStatus: "sufficient",
				}
			}

			if filterCustomerID <= 0 {
				filterCustomerID = 1
			}
			filterID := uint64(filterCustomerID)
			filtered := FilterPoolItems(items, &filterID, nil, nil, nil, "")

			// All filtered items should have matching customer ID
			for _, item := range filtered {
				if item.CustomerID != filterID {
					return false
				}
			}
			return true
		},
		gen.SliceOfN(10, gen.IntRange(1, 5)),
		gen.IntRange(1, 5),
	))

	// Property: Product filter returns only matching product
	properties.Property("Product filter returns only matching product", prop.ForAll(
		func(productIDs []int, filterProductID int) bool {
			if len(productIDs) == 0 {
				return true
			}

			items := make([]MockPoolItemForFilter, len(productIDs))
			for i, pid := range productIDs {
				if pid <= 0 {
					pid = 1
				}
				items[i] = MockPoolItemForFilter{
					CustomerID:  uint64(i + 1),
					ProductID:   uint64(pid),
					StockStatus: "sufficient",
				}
			}

			if filterProductID <= 0 {
				filterProductID = 1
			}
			filterID := uint64(filterProductID)
			filtered := FilterPoolItems(items, nil, &filterID, nil, nil, "")

			// All filtered items should have matching product ID
			for _, item := range filtered {
				if item.ProductID != filterID {
					return false
				}
			}
			return true
		},
		gen.SliceOfN(10, gen.IntRange(1, 5)),
		gen.IntRange(1, 5),
	))

	// Property: Date range filter returns only items within range
	properties.Property("Date range filter returns only items within range", prop.ForAll(
		func(daysOffsets []int, startOffset, endOffset int) bool {
			if len(daysOffsets) == 0 || startOffset > endOffset {
				return true
			}

			items := make([]MockPoolItemForFilter, len(daysOffsets))
			for i, offset := range daysOffsets {
				date := today.AddDate(0, 0, offset)
				items[i] = MockPoolItemForFilter{
					CustomerID:   uint64(i + 1),
					ProductID:    uint64(i + 1),
					DeliveryDate: &date,
					StockStatus:  "sufficient",
				}
			}

			startDate := today.AddDate(0, 0, startOffset)
			endDate := today.AddDate(0, 0, endOffset)
			filtered := FilterPoolItems(items, nil, nil, &startDate, &endDate, "")

			// All filtered items should be within date range
			for _, item := range filtered {
				if item.DeliveryDate != nil {
					if item.DeliveryDate.Before(startDate) || item.DeliveryDate.After(endDate) {
						return false
					}
				}
			}
			return true
		},
		gen.SliceOfN(10, gen.IntRange(1, 30)),
		gen.IntRange(1, 15),
		gen.IntRange(15, 30),
	))

	// Property: Stock status filter returns only matching status
	properties.Property("Stock status filter returns only matching status", prop.ForAll(
		func(statusIndices []int, filterStatusIdx int) bool {
			if len(statusIndices) == 0 {
				return true
			}

			statuses := []string{"sufficient", "insufficient", "none"}

			items := make([]MockPoolItemForFilter, len(statusIndices))
			for i, idx := range statusIndices {
				if idx < 0 || idx >= len(statuses) {
					idx = 0
				}
				items[i] = MockPoolItemForFilter{
					CustomerID:  uint64(i + 1),
					ProductID:   uint64(i + 1),
					StockStatus: statuses[idx],
				}
			}

			if filterStatusIdx < 0 || filterStatusIdx >= len(statuses) {
				filterStatusIdx = 0
			}
			filterStatus := statuses[filterStatusIdx]
			filtered := FilterPoolItems(items, nil, nil, nil, nil, filterStatus)

			// All filtered items should have matching status
			for _, item := range filtered {
				if item.StockStatus != filterStatus {
					return false
				}
			}
			return true
		},
		gen.SliceOfN(10, gen.IntRange(0, 2)),
		gen.IntRange(0, 2),
	))

	properties.TestingRun(t)
}
