package service

import (
	"sort"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: outbound-order-creation-redesign
// This file contains property-based tests for the order matching module

// =============================================================================
// Property 14: 订单匹配优先级正确性
// Validates: Requirements 7.2, 7.3
// =============================================================================

// MockOrderForMatching represents an order for matching tests
type MockOrderForMatching struct {
	SalesOrderItemID uint64
	ProductID        uint64
	PendingQuantity  int
	DeliveryDate     *time.Time
	CreatedAt        time.Time
}

// SortOrdersByPriority sorts orders by delivery date (NULL last), then by created time (FIFO)
func SortOrdersByPriority(orders []MockOrderForMatching) {
	sort.Slice(orders, func(i, j int) bool {
		// NULL delivery dates go last
		if orders[i].DeliveryDate == nil && orders[j].DeliveryDate != nil {
			return false
		}
		if orders[i].DeliveryDate != nil && orders[j].DeliveryDate == nil {
			return true
		}

		// Both have delivery dates - compare them
		if orders[i].DeliveryDate != nil && orders[j].DeliveryDate != nil {
			if !orders[i].DeliveryDate.Equal(*orders[j].DeliveryDate) {
				return orders[i].DeliveryDate.Before(*orders[j].DeliveryDate)
			}
		}

		// Same delivery date (or both NULL) - compare created time (FIFO)
		return orders[i].CreatedAt.Before(orders[j].CreatedAt)
	})
}

// MatchOrdersForQuantity matches orders to fulfill a quantity using priority order
func MatchOrdersForQuantity(orders []MockOrderForMatching, quantity int) []MockOrderForMatching {
	// Sort by priority first
	sorted := make([]MockOrderForMatching, len(orders))
	copy(sorted, orders)
	SortOrdersByPriority(sorted)

	// Match orders until quantity is fulfilled
	var matched []MockOrderForMatching
	remaining := quantity

	for _, order := range sorted {
		if remaining <= 0 {
			break
		}
		matched = append(matched, order)
		remaining -= order.PendingQuantity
	}

	return matched
}

// TestProperty_14_OrderMatchingPriority tests that order matching follows correct priority
// **Validates: Requirements 7.2, 7.3**
func TestProperty_14_OrderMatchingPriority(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	today := time.Now().Truncate(24 * time.Hour)

	// Property: Orders with delivery dates come before orders without
	properties.Property("Orders with delivery dates matched before NULL dates", prop.ForAll(
		func(daysOffset int) bool {
			deliveryDate := today.AddDate(0, 0, daysOffset)

			orders := []MockOrderForMatching{
				{SalesOrderItemID: 1, ProductID: 1, PendingQuantity: 100, DeliveryDate: nil, CreatedAt: today},
				{SalesOrderItemID: 2, ProductID: 1, PendingQuantity: 100, DeliveryDate: &deliveryDate, CreatedAt: today},
			}

			matched := MatchOrdersForQuantity(orders, 100)

			// Order with delivery date should be matched first
			if len(matched) == 0 {
				return false
			}
			return matched[0].SalesOrderItemID == 2
		},
		gen.IntRange(1, 365),
	))

	// Property: Earlier delivery dates are matched first
	properties.Property("Earlier delivery dates matched first", prop.ForAll(
		func(days1, days2 int) bool {
			if days1 == days2 {
				return true
			}

			date1 := today.AddDate(0, 0, days1)
			date2 := today.AddDate(0, 0, days2)

			orders := []MockOrderForMatching{
				{SalesOrderItemID: 1, ProductID: 1, PendingQuantity: 100, DeliveryDate: &date1, CreatedAt: today},
				{SalesOrderItemID: 2, ProductID: 1, PendingQuantity: 100, DeliveryDate: &date2, CreatedAt: today},
			}

			matched := MatchOrdersForQuantity(orders, 100)

			if len(matched) == 0 {
				return false
			}

			// Earlier date should be matched first
			if days1 < days2 {
				return matched[0].SalesOrderItemID == 1
			}
			return matched[0].SalesOrderItemID == 2
		},
		gen.IntRange(1, 365),
		gen.IntRange(1, 365),
	))

	// Property: Same delivery date - FIFO by created time
	properties.Property("Same delivery date uses FIFO by created time", prop.ForAll(
		func(daysOffset, createdDays1, createdDays2 int) bool {
			if createdDays1 == createdDays2 {
				return true
			}

			deliveryDate := today.AddDate(0, 0, daysOffset)
			created1 := today.AddDate(0, 0, -createdDays1)
			created2 := today.AddDate(0, 0, -createdDays2)

			orders := []MockOrderForMatching{
				{SalesOrderItemID: 1, ProductID: 1, PendingQuantity: 100, DeliveryDate: &deliveryDate, CreatedAt: created1},
				{SalesOrderItemID: 2, ProductID: 1, PendingQuantity: 100, DeliveryDate: &deliveryDate, CreatedAt: created2},
			}

			matched := MatchOrdersForQuantity(orders, 100)

			if len(matched) == 0 {
				return false
			}

			// Earlier created should be matched first (FIFO)
			if createdDays1 > createdDays2 {
				return matched[0].SalesOrderItemID == 1
			}
			return matched[0].SalesOrderItemID == 2
		},
		gen.IntRange(1, 365),
		gen.IntRange(1, 30),
		gen.IntRange(1, 30),
	))

	// Property: Matching stops when quantity is fulfilled
	properties.Property("Matching includes enough orders to fulfill quantity", prop.ForAll(
		func(orderCount, quantityPerOrder, requestedQty int) bool {
			if orderCount <= 0 || orderCount > 10 || quantityPerOrder <= 0 || requestedQty <= 0 {
				return true
			}

			orders := make([]MockOrderForMatching, orderCount)
			for i := 0; i < orderCount; i++ {
				date := today.AddDate(0, 0, i)
				orders[i] = MockOrderForMatching{
					SalesOrderItemID: uint64(i + 1),
					ProductID:        1,
					PendingQuantity:  quantityPerOrder,
					DeliveryDate:     &date,
					CreatedAt:        today.Add(time.Duration(i) * time.Hour),
				}
			}

			matched := MatchOrdersForQuantity(orders, requestedQty)

			// Calculate total matched quantity
			totalMatched := 0
			for _, m := range matched {
				totalMatched += m.PendingQuantity
			}

			// If we have enough orders, matched quantity should be >= requested
			totalAvailable := orderCount * quantityPerOrder
			if totalAvailable >= requestedQty {
				return totalMatched >= requestedQty
			}
			// If not enough orders, we should match all available
			return totalMatched == totalAvailable
		},
		gen.IntRange(1, 10),
		gen.IntRange(10, 100),
		gen.IntRange(1, 500),
	))

	// Property: Matched orders maintain priority order
	properties.Property("Matched orders maintain priority order", prop.ForAll(
		func(orderCount int) bool {
			if orderCount <= 1 || orderCount > 10 {
				return true
			}

			orders := make([]MockOrderForMatching, orderCount)
			for i := 0; i < orderCount; i++ {
				date := today.AddDate(0, 0, i)
				orders[i] = MockOrderForMatching{
					SalesOrderItemID: uint64(i + 1),
					ProductID:        1,
					PendingQuantity:  100,
					DeliveryDate:     &date,
					CreatedAt:        today.Add(time.Duration(i) * time.Hour),
				}
			}

			// Request enough to match all orders
			matched := MatchOrdersForQuantity(orders, orderCount*100)

			// Verify matched orders are in priority order
			for i := 1; i < len(matched); i++ {
				prev := matched[i-1]
				curr := matched[i]

				// Check priority: earlier delivery date should come first
				if prev.DeliveryDate != nil && curr.DeliveryDate != nil {
					if prev.DeliveryDate.After(*curr.DeliveryDate) {
						return false
					}
					if prev.DeliveryDate.Equal(*curr.DeliveryDate) && prev.CreatedAt.After(curr.CreatedAt) {
						return false
					}
				}
			}
			return true
		},
		gen.IntRange(2, 10),
	))

	properties.TestingRun(t)
}
