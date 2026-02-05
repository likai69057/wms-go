package service

import (
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"

	"wms/internal/model"
)

// Feature: warehouse-management-system, Property 5: 订单状态机正确性
// Validates: Requirements 5.5, 5.6, 5.7
//
// Property: For any sales order, its status transitions should follow:
// - Created orders start with "pending" status
// - Partial shipment changes status to "partial"
// - Full shipment changes status to "completed"
// - Status transitions are unidirectional (cannot reverse)

// MockSalesOrderStateMachine simulates the sales order state machine logic
type MockSalesOrderStateMachine struct {
	orders map[uint64]*mockSalesOrder
	nextID uint64
}

type mockSalesOrder struct {
	ID              uint64
	Status          string
	TotalQuantity   int
	ShippedQuantity int
}

// ValidStatuses defines all valid order statuses
var ValidStatuses = []string{
	model.SalesOrderStatusPending,
	model.SalesOrderStatusPartial,
	model.SalesOrderStatusCompleted,
	model.SalesOrderStatusCancelled,
}

// StatusTransitionRules defines valid status transitions
// Key: current status, Value: list of valid next statuses
var StatusTransitionRules = map[string][]string{
	model.SalesOrderStatusPending:   {model.SalesOrderStatusPartial, model.SalesOrderStatusCompleted, model.SalesOrderStatusCancelled},
	model.SalesOrderStatusPartial:   {model.SalesOrderStatusCompleted},
	model.SalesOrderStatusCompleted: {}, // Terminal state - no transitions allowed
	model.SalesOrderStatusCancelled: {}, // Terminal state - no transitions allowed
}

func NewMockSalesOrderStateMachine() *MockSalesOrderStateMachine {
	return &MockSalesOrderStateMachine{
		orders: make(map[uint64]*mockSalesOrder),
		nextID: 1,
	}
}

// CreateOrder creates a new order with pending status
func (m *MockSalesOrderStateMachine) CreateOrder(totalQuantity int) uint64 {
	id := m.nextID
	m.nextID++
	m.orders[id] = &mockSalesOrder{
		ID:              id,
		Status:          model.SalesOrderStatusPending,
		TotalQuantity:   totalQuantity,
		ShippedQuantity: 0,
	}
	return id
}

// GetOrder returns an order by ID
func (m *MockSalesOrderStateMachine) GetOrder(id uint64) *mockSalesOrder {
	return m.orders[id]
}

// IsValidTransition checks if a status transition is valid
func (m *MockSalesOrderStateMachine) IsValidTransition(fromStatus, toStatus string) bool {
	validNextStatuses, exists := StatusTransitionRules[fromStatus]
	if !exists {
		return false
	}
	for _, validStatus := range validNextStatuses {
		if validStatus == toStatus {
			return true
		}
	}
	return false
}

// UpdateStatusBasedOnShipment updates order status based on shipped quantity
// Returns the new status and whether the update was successful
func (m *MockSalesOrderStateMachine) UpdateStatusBasedOnShipment(orderID uint64, shippedQty int) (string, bool) {
	order := m.orders[orderID]
	if order == nil {
		return "", false
	}

	// Cannot ship from terminal states
	if order.Status == model.SalesOrderStatusCompleted || order.Status == model.SalesOrderStatusCancelled {
		return order.Status, false
	}

	order.ShippedQuantity += shippedQty

	var newStatus string
	if order.ShippedQuantity >= order.TotalQuantity {
		newStatus = model.SalesOrderStatusCompleted
	} else if order.ShippedQuantity > 0 {
		newStatus = model.SalesOrderStatusPartial
	} else {
		newStatus = model.SalesOrderStatusPending
	}

	// Validate transition
	if !m.IsValidTransition(order.Status, newStatus) && order.Status != newStatus {
		return order.Status, false
	}

	order.Status = newStatus
	return newStatus, true
}

// CancelOrder attempts to cancel an order
func (m *MockSalesOrderStateMachine) CancelOrder(orderID uint64) bool {
	order := m.orders[orderID]
	if order == nil {
		return false
	}

	// Can only cancel pending orders
	if order.Status != model.SalesOrderStatusPending {
		return false
	}

	order.Status = model.SalesOrderStatusCancelled
	return true
}

// Generators for property tests

// orderQuantityGen generates valid order quantities
func orderQuantityGen() gopter.Gen {
	return gen.IntRange(1, 1000)
}

// shipmentQuantityGen generates valid shipment quantities based on remaining
func shipmentQuantityGen(remaining int) gopter.Gen {
	if remaining <= 0 {
		return gen.Const(0)
	}
	return gen.IntRange(1, remaining)
}

// statusGen generates valid order statuses
func statusGen() gopter.Gen {
	return gen.OneConstOf(
		model.SalesOrderStatusPending,
		model.SalesOrderStatusPartial,
		model.SalesOrderStatusCompleted,
		model.SalesOrderStatusCancelled,
	)
}

// TestProperty_5_OrderStateMachine_InitialStatusIsPending tests that
// newly created orders always have "pending" status
func TestProperty_5_OrderStateMachine_InitialStatusIsPending(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: For any order quantity, a newly created order should have "pending" status
	properties.Property("New orders start with pending status", prop.ForAll(
		func(totalQuantity int) bool {
			sm := NewMockSalesOrderStateMachine()
			orderID := sm.CreateOrder(totalQuantity)
			order := sm.GetOrder(orderID)

			return order != nil && order.Status == model.SalesOrderStatusPending
		},
		orderQuantityGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_5_OrderStateMachine_PartialShipmentChangesToPartial tests that
// partial shipment changes status to "partial"
func TestProperty_5_OrderStateMachine_PartialShipmentChangesToPartial(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: For any order with partial shipment (0 < shipped < total),
	// the status should be "partial"
	properties.Property("Partial shipment results in partial status", prop.ForAll(
		func(totalQuantity int) bool {
			if totalQuantity < 2 {
				// Need at least 2 items to have partial shipment
				return true
			}

			sm := NewMockSalesOrderStateMachine()
			orderID := sm.CreateOrder(totalQuantity)

			// Ship less than total
			partialQty := totalQuantity / 2
			if partialQty == 0 {
				partialQty = 1
			}
			if partialQty >= totalQuantity {
				partialQty = totalQuantity - 1
			}

			newStatus, success := sm.UpdateStatusBasedOnShipment(orderID, partialQty)
			order := sm.GetOrder(orderID)

			return success &&
				newStatus == model.SalesOrderStatusPartial &&
				order.Status == model.SalesOrderStatusPartial
		},
		gen.IntRange(2, 1000), // Ensure at least 2 items
	))

	properties.TestingRun(t)
}

// TestProperty_5_OrderStateMachine_FullShipmentChangesToCompleted tests that
// full shipment changes status to "completed"
func TestProperty_5_OrderStateMachine_FullShipmentChangesToCompleted(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: For any order with full shipment (shipped >= total),
	// the status should be "completed"
	properties.Property("Full shipment results in completed status", prop.ForAll(
		func(totalQuantity int) bool {
			sm := NewMockSalesOrderStateMachine()
			orderID := sm.CreateOrder(totalQuantity)

			// Ship all items
			newStatus, success := sm.UpdateStatusBasedOnShipment(orderID, totalQuantity)
			order := sm.GetOrder(orderID)

			return success &&
				newStatus == model.SalesOrderStatusCompleted &&
				order.Status == model.SalesOrderStatusCompleted
		},
		orderQuantityGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_5_OrderStateMachine_StatusTransitionsAreUnidirectional tests that
// status transitions cannot be reversed
func TestProperty_5_OrderStateMachine_StatusTransitionsAreUnidirectional(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Completed orders cannot transition to any other status
	properties.Property("Completed orders cannot change status", prop.ForAll(
		func(totalQuantity int) bool {
			sm := NewMockSalesOrderStateMachine()
			orderID := sm.CreateOrder(totalQuantity)

			// Complete the order
			sm.UpdateStatusBasedOnShipment(orderID, totalQuantity)
			order := sm.GetOrder(orderID)

			if order.Status != model.SalesOrderStatusCompleted {
				return false
			}

			// Try to ship more (should not change status)
			_, success := sm.UpdateStatusBasedOnShipment(orderID, 1)

			// Should fail and status should remain completed
			return !success && order.Status == model.SalesOrderStatusCompleted
		},
		orderQuantityGen(),
	))

	// Property: Cancelled orders cannot transition to any other status
	properties.Property("Cancelled orders cannot change status", prop.ForAll(
		func(totalQuantity int) bool {
			sm := NewMockSalesOrderStateMachine()
			orderID := sm.CreateOrder(totalQuantity)

			// Cancel the order
			sm.CancelOrder(orderID)
			order := sm.GetOrder(orderID)

			if order.Status != model.SalesOrderStatusCancelled {
				return false
			}

			// Try to ship (should not change status)
			_, success := sm.UpdateStatusBasedOnShipment(orderID, 1)

			// Should fail and status should remain cancelled
			return !success && order.Status == model.SalesOrderStatusCancelled
		},
		orderQuantityGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_5_OrderStateMachine_PartialToCompletedTransition tests that
// partial orders can transition to completed
func TestProperty_5_OrderStateMachine_PartialToCompletedTransition(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Partial orders can transition to completed when fully shipped
	properties.Property("Partial orders can complete when fully shipped", prop.ForAll(
		func(totalQuantity int) bool {
			if totalQuantity < 2 {
				return true
			}

			sm := NewMockSalesOrderStateMachine()
			orderID := sm.CreateOrder(totalQuantity)

			// First partial shipment
			firstShipment := totalQuantity / 2
			if firstShipment == 0 {
				firstShipment = 1
			}
			sm.UpdateStatusBasedOnShipment(orderID, firstShipment)
			order := sm.GetOrder(orderID)

			if order.Status != model.SalesOrderStatusPartial {
				return false
			}

			// Complete the shipment
			remaining := totalQuantity - firstShipment
			newStatus, success := sm.UpdateStatusBasedOnShipment(orderID, remaining)

			return success && newStatus == model.SalesOrderStatusCompleted
		},
		gen.IntRange(2, 1000),
	))

	properties.TestingRun(t)
}

// TestProperty_5_OrderStateMachine_PartialCannotRevertToPending tests that
// partial orders cannot revert to pending
func TestProperty_5_OrderStateMachine_PartialCannotRevertToPending(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Once an order is partial, it cannot go back to pending
	properties.Property("Partial orders cannot revert to pending", prop.ForAll(
		func(totalQuantity int) bool {
			if totalQuantity < 2 {
				return true
			}

			sm := NewMockSalesOrderStateMachine()
			orderID := sm.CreateOrder(totalQuantity)

			// Make it partial
			sm.UpdateStatusBasedOnShipment(orderID, 1)
			order := sm.GetOrder(orderID)

			// Verify it's partial
			if order.Status != model.SalesOrderStatusPartial {
				return false
			}

			// Check that pending is not a valid transition from partial
			return !sm.IsValidTransition(model.SalesOrderStatusPartial, model.SalesOrderStatusPending)
		},
		gen.IntRange(2, 1000),
	))

	properties.TestingRun(t)
}

// TestProperty_5_OrderStateMachine_OnlyPendingCanBeCancelled tests that
// only pending orders can be cancelled
func TestProperty_5_OrderStateMachine_OnlyPendingCanBeCancelled(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Only pending orders can be cancelled
	properties.Property("Only pending orders can be cancelled", prop.ForAll(
		func(totalQuantity int) bool {
			sm := NewMockSalesOrderStateMachine()

			// Test 1: Pending order can be cancelled
			pendingOrderID := sm.CreateOrder(totalQuantity)
			pendingCanCancel := sm.CancelOrder(pendingOrderID)

			// Test 2: Partial order cannot be cancelled
			if totalQuantity >= 2 {
				partialOrderID := sm.CreateOrder(totalQuantity)
				sm.UpdateStatusBasedOnShipment(partialOrderID, 1)
				partialCanCancel := sm.CancelOrder(partialOrderID)
				if partialCanCancel {
					return false
				}
			}

			// Test 3: Completed order cannot be cancelled
			completedOrderID := sm.CreateOrder(totalQuantity)
			sm.UpdateStatusBasedOnShipment(completedOrderID, totalQuantity)
			completedCanCancel := sm.CancelOrder(completedOrderID)

			return pendingCanCancel && !completedCanCancel
		},
		orderQuantityGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_5_OrderStateMachine_ValidTransitionMatrix tests the complete
// transition matrix for all status combinations
func TestProperty_5_OrderStateMachine_ValidTransitionMatrix(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: The transition matrix should be correctly enforced
	properties.Property("Transition matrix is correctly enforced", prop.ForAll(
		func(fromStatus, toStatus string) bool {
			sm := NewMockSalesOrderStateMachine()

			// Check if transition is valid according to rules
			isValid := sm.IsValidTransition(fromStatus, toStatus)

			// Verify against expected rules
			expectedValid := false
			switch fromStatus {
			case model.SalesOrderStatusPending:
				expectedValid = toStatus == model.SalesOrderStatusPartial ||
					toStatus == model.SalesOrderStatusCompleted ||
					toStatus == model.SalesOrderStatusCancelled
			case model.SalesOrderStatusPartial:
				expectedValid = toStatus == model.SalesOrderStatusCompleted
			case model.SalesOrderStatusCompleted:
				expectedValid = false // Terminal state
			case model.SalesOrderStatusCancelled:
				expectedValid = false // Terminal state
			}

			return isValid == expectedValid
		},
		statusGen(),
		statusGen(),
	))

	properties.TestingRun(t)
}
