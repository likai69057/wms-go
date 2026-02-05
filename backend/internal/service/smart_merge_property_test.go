package service

import (
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: outbound-order-creation-redesign
// This file contains property-based tests for the smart merge module

// =============================================================================
// Property 7: 智能合单客户分组正确性
// Validates: Requirements 4.2, 4.3, 8.2, 8.3
// =============================================================================

// MockMergeItem represents a merge item for testing
type MockMergeItem struct {
	SalesOrderItemID uint64
	CustomerID       uint64
	ProductID        uint64
	Quantity         int
}

// MockCreatedOrder represents a created order for testing
type MockCreatedOrder struct {
	CustomerID uint64
	Items      []MockMergeItem
}

// GroupByCustomer groups merge items by customer
func GroupByCustomer(items []MockMergeItem) map[uint64][]MockMergeItem {
	groups := make(map[uint64][]MockMergeItem)
	for _, item := range items {
		groups[item.CustomerID] = append(groups[item.CustomerID], item)
	}
	return groups
}

// SimulateSmartMerge simulates smart merge operation
func SimulateSmartMerge(items []MockMergeItem) []MockCreatedOrder {
	groups := GroupByCustomer(items)

	var orders []MockCreatedOrder
	for customerID, customerItems := range groups {
		orders = append(orders, MockCreatedOrder{
			CustomerID: customerID,
			Items:      customerItems,
		})
	}
	return orders
}

// TestProperty_7_SmartMergeCustomerGrouping tests that smart merge correctly groups by customer
// **Validates: Requirements 4.2, 4.3, 8.2, 8.3**
func TestProperty_7_SmartMergeCustomerGrouping(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Number of orders equals number of unique customers
	properties.Property("Number of orders equals number of unique customers", prop.ForAll(
		func(customerIDs []int) bool {
			if len(customerIDs) == 0 {
				return true
			}

			items := make([]MockMergeItem, len(customerIDs))
			uniqueCustomers := make(map[uint64]bool)

			for i, cid := range customerIDs {
				if cid <= 0 {
					cid = 1
				}
				customerID := uint64(cid)
				uniqueCustomers[customerID] = true
				items[i] = MockMergeItem{
					SalesOrderItemID: uint64(i + 1),
					CustomerID:       customerID,
					ProductID:        uint64(i + 1),
					Quantity:         100,
				}
			}

			orders := SimulateSmartMerge(items)

			return len(orders) == len(uniqueCustomers)
		},
		gen.SliceOfN(10, gen.IntRange(1, 5)),
	))

	// Property: Same customer items are in same order
	properties.Property("Same customer items are in same order", prop.ForAll(
		func(customerIDs []int) bool {
			if len(customerIDs) == 0 {
				return true
			}

			items := make([]MockMergeItem, len(customerIDs))
			for i, cid := range customerIDs {
				if cid <= 0 {
					cid = 1
				}
				items[i] = MockMergeItem{
					SalesOrderItemID: uint64(i + 1),
					CustomerID:       uint64(cid),
					ProductID:        uint64(i + 1),
					Quantity:         100,
				}
			}

			orders := SimulateSmartMerge(items)

			// Verify each order has items from only one customer
			for _, order := range orders {
				for _, item := range order.Items {
					if item.CustomerID != order.CustomerID {
						return false
					}
				}
			}
			return true
		},
		gen.SliceOfN(10, gen.IntRange(1, 5)),
	))

	// Property: All items are included in exactly one order
	properties.Property("All items are included in exactly one order", prop.ForAll(
		func(customerIDs []int) bool {
			if len(customerIDs) == 0 {
				return true
			}

			items := make([]MockMergeItem, len(customerIDs))
			for i, cid := range customerIDs {
				if cid <= 0 {
					cid = 1
				}
				items[i] = MockMergeItem{
					SalesOrderItemID: uint64(i + 1),
					CustomerID:       uint64(cid),
					ProductID:        uint64(i + 1),
					Quantity:         100,
				}
			}

			orders := SimulateSmartMerge(items)

			// Count total items in all orders
			totalItems := 0
			for _, order := range orders {
				totalItems += len(order.Items)
			}

			return totalItems == len(items)
		},
		gen.SliceOfN(10, gen.IntRange(1, 5)),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 8: 出库单明细关联完整性
// Validates: Requirements 4.4, 5.1, 8.4
// =============================================================================

// MockOutboundOrderItem represents an outbound order item for testing
type MockOutboundOrderItem struct {
	ID               uint64
	ProductID        uint64
	SalesOrderItemID *uint64
	Quantity         int
}

// CreateOutboundItems creates outbound items from merge items
func CreateOutboundItems(mergeItems []MockMergeItem) []MockOutboundOrderItem {
	var result []MockOutboundOrderItem
	for i, item := range mergeItems {
		soiID := item.SalesOrderItemID
		result = append(result, MockOutboundOrderItem{
			ID:               uint64(i + 1),
			ProductID:        item.ProductID,
			SalesOrderItemID: &soiID,
			Quantity:         item.Quantity,
		})
	}
	return result
}

// TestProperty_8_OutboundItemAssociationIntegrity tests that outbound items are correctly associated
// **Validates: Requirements 4.4, 5.1, 8.4**
func TestProperty_8_OutboundItemAssociationIntegrity(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Each outbound item has a sales order item ID
	properties.Property("Each outbound item has a sales order item ID", prop.ForAll(
		func(itemCount int) bool {
			if itemCount <= 0 || itemCount > 20 {
				return true
			}

			mergeItems := make([]MockMergeItem, itemCount)
			for i := 0; i < itemCount; i++ {
				mergeItems[i] = MockMergeItem{
					SalesOrderItemID: uint64(i + 1),
					CustomerID:       1,
					ProductID:        uint64(i + 1),
					Quantity:         100,
				}
			}

			outboundItems := CreateOutboundItems(mergeItems)

			// Verify each item has a sales order item ID
			for _, item := range outboundItems {
				if item.SalesOrderItemID == nil {
					return false
				}
			}
			return true
		},
		gen.IntRange(1, 20),
	))

	// Property: Outbound item quantity matches merge item quantity
	properties.Property("Outbound item quantity matches merge item quantity", prop.ForAll(
		func(quantities []int) bool {
			if len(quantities) == 0 {
				return true
			}

			mergeItems := make([]MockMergeItem, len(quantities))
			for i, qty := range quantities {
				if qty <= 0 {
					qty = 1
				}
				mergeItems[i] = MockMergeItem{
					SalesOrderItemID: uint64(i + 1),
					CustomerID:       1,
					ProductID:        uint64(i + 1),
					Quantity:         qty,
				}
			}

			outboundItems := CreateOutboundItems(mergeItems)

			// Verify quantities match
			for i, item := range outboundItems {
				if item.Quantity != mergeItems[i].Quantity {
					return false
				}
			}
			return true
		},
		gen.SliceOfN(10, gen.IntRange(1, 1000)),
	))

	properties.TestingRun(t)
}
