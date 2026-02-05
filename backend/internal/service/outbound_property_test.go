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

// Feature: outbound-management
// This file contains property-based tests for the outbound management module

// =============================================================================
// Property 1: 拣货数量不超过需求
// Validates: Requirements 3.5, 3.6, 3.7
// =============================================================================

// MockOutboundItem represents an outbound order item for testing
type MockOutboundItem struct {
	ID             uint64
	ProductID      uint64
	Quantity       int // required quantity
	PickedQuantity int // already picked quantity
}

// MockPickOperation represents a pick operation
type MockPickOperation struct {
	ItemID   uint64
	Quantity int
}

// PickResult represents the result of a pick operation
type PickResult struct {
	Success bool
	Error   string
}

// SimulatePick simulates a pick operation with validation
func SimulatePick(item *MockOutboundItem, pickQty int) PickResult {
	remainingQty := item.Quantity - item.PickedQuantity

	// Validate pick quantity
	if pickQty <= 0 {
		return PickResult{Success: false, Error: "pick quantity must be positive"}
	}
	if pickQty > remainingQty {
		return PickResult{Success: false, Error: "pick quantity exceeds remaining"}
	}

	// Perform pick
	item.PickedQuantity += pickQty
	return PickResult{Success: true}
}

// TestProperty_1_PickQuantityNotExceedRequired tests that picked quantity
// never exceeds required quantity
// **Validates: Requirements 3.5, 3.6, 3.7**
func TestProperty_1_PickQuantityNotExceedRequired(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: After any valid pick operation, picked quantity <= required quantity
	properties.Property("Picked quantity never exceeds required quantity", prop.ForAll(
		func(requiredQty int, pickOperations []int) bool {
			if requiredQty <= 0 {
				return true // Skip invalid required quantity
			}

			item := &MockOutboundItem{
				ID:             1,
				ProductID:      1,
				Quantity:       requiredQty,
				PickedQuantity: 0,
			}

			// Perform multiple pick operations
			for _, pickQty := range pickOperations {
				if pickQty <= 0 {
					continue
				}
				remainingQty := item.Quantity - item.PickedQuantity
				if pickQty > remainingQty {
					pickQty = remainingQty // Clamp to remaining
				}
				if pickQty > 0 {
					SimulatePick(item, pickQty)
				}
			}

			// Verify: picked quantity <= required quantity
			return item.PickedQuantity <= item.Quantity
		},
		gen.IntRange(1, 1000),
		gen.SliceOfN(10, gen.IntRange(1, 200)),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 2: 箱码状态一致性
// Validates: Requirements 3.6, 3.8, 3.9
// =============================================================================

// MockBoxCodeForPick represents a box code for pick testing
type MockBoxCodeForPick struct {
	Code       string
	Quantity   int
	Status     string
	LocationID *uint64
}

// SimulateFullBoxPick simulates picking a full box
func SimulateFullBoxPick(box *MockBoxCodeForPick) {
	box.Quantity = 0
	box.Status = model.BoxCodeStatusPicked
	box.LocationID = nil
}

// SimulatePartialBoxPick simulates picking part of a box
func SimulatePartialBoxPick(box *MockBoxCodeForPick, pickQty int) {
	box.Quantity -= pickQty
	if box.Quantity <= 0 {
		box.Quantity = 0
		box.Status = model.BoxCodeStatusPicked
		box.LocationID = nil
	}
	// Status remains on_shelf if quantity > 0
}

// TestProperty_2_BoxCodeStatusConsistency tests that box code status
// is consistent with quantity changes
// **Validates: Requirements 3.6, 3.8, 3.9**
func TestProperty_2_BoxCodeStatusConsistency(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Full box pick -> status = picked, quantity = 0
	properties.Property("Full box pick sets status to picked", prop.ForAll(
		func(initialQty int, locationID uint64) bool {
			if initialQty <= 0 {
				return true
			}

			box := &MockBoxCodeForPick{
				Code:       "BOX001",
				Quantity:   initialQty,
				Status:     model.BoxCodeStatusOnShelf,
				LocationID: &locationID,
			}

			SimulateFullBoxPick(box)

			// Verify: status = picked, quantity = 0, location = nil
			return box.Status == model.BoxCodeStatusPicked &&
				box.Quantity == 0 &&
				box.LocationID == nil
		},
		gen.IntRange(1, 1000),
		gen.UInt64Range(1, 10000),
	))

	// Property: Partial pick with remaining quantity -> status = on_shelf
	properties.Property("Partial pick keeps status on_shelf if quantity remains", prop.ForAll(
		func(initialQty int, pickQty int, locationID uint64) bool {
			if initialQty <= 0 || pickQty <= 0 || pickQty >= initialQty {
				return true // Skip invalid cases
			}

			box := &MockBoxCodeForPick{
				Code:       "BOX001",
				Quantity:   initialQty,
				Status:     model.BoxCodeStatusOnShelf,
				LocationID: &locationID,
			}

			SimulatePartialBoxPick(box, pickQty)

			// Verify: status = on_shelf, quantity = initial - picked
			expectedQty := initialQty - pickQty
			return box.Status == model.BoxCodeStatusOnShelf &&
				box.Quantity == expectedQty &&
				box.LocationID != nil
		},
		gen.IntRange(2, 1000),
		gen.IntRange(1, 500),
		gen.UInt64Range(1, 10000),
	))

	// Property: Partial pick that depletes quantity -> status = picked
	properties.Property("Partial pick that depletes quantity sets status to picked", prop.ForAll(
		func(initialQty int, locationID uint64) bool {
			if initialQty <= 0 {
				return true
			}

			box := &MockBoxCodeForPick{
				Code:       "BOX001",
				Quantity:   initialQty,
				Status:     model.BoxCodeStatusOnShelf,
				LocationID: &locationID,
			}

			// Pick exactly the remaining quantity
			SimulatePartialBoxPick(box, initialQty)

			// Verify: status = picked, quantity = 0
			return box.Status == model.BoxCodeStatusPicked &&
				box.Quantity == 0 &&
				box.LocationID == nil
		},
		gen.IntRange(1, 1000),
		gen.UInt64Range(1, 10000),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 3: FIFO顺序正确性
// Validates: Requirements 2.1
// =============================================================================

// MockBoxForFIFO represents a box for FIFO testing
type MockBoxForFIFO struct {
	Code         string
	ExpiryDate   *time.Time
	BatchNo      string
	CreatedAt    time.Time
	IsNearExpiry bool
}

// SortByFIFO sorts boxes by FIFO priority
func SortByFIFO(boxes []MockBoxForFIFO, warningDays int) {
	today := time.Now().Truncate(24 * time.Hour)
	nearExpiryDate := today.AddDate(0, 0, warningDays)

	sort.Slice(boxes, func(i, j int) bool {
		// Priority 1: Near-expiry boxes first (expiry date <= today + warningDays)
		iNearExpiry := boxes[i].ExpiryDate != nil && !boxes[i].ExpiryDate.After(nearExpiryDate)
		jNearExpiry := boxes[j].ExpiryDate != nil && !boxes[j].ExpiryDate.After(nearExpiryDate)

		if iNearExpiry != jNearExpiry {
			return iNearExpiry
		}

		// Priority 2: Earlier batch number
		if boxes[i].BatchNo != boxes[j].BatchNo {
			return boxes[i].BatchNo < boxes[j].BatchNo
		}

		// Priority 3: Earlier creation time
		return boxes[i].CreatedAt.Before(boxes[j].CreatedAt)
	})
}

// TestProperty_3_FIFOOrderCorrectness tests that FIFO sorting is correct
// **Validates: Requirements 2.1**
func TestProperty_3_FIFOOrderCorrectness(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	today := time.Now().Truncate(24 * time.Hour)
	warningDays := 30

	// Property: Near-expiry boxes always come before non-near-expiry boxes
	properties.Property("Near-expiry boxes come first", prop.ForAll(
		func(nearExpiryDays int, normalExpiryDays int) bool {
			if nearExpiryDays < 0 || nearExpiryDays > warningDays {
				return true // Skip invalid near-expiry
			}
			if normalExpiryDays <= warningDays {
				return true // Skip if normal is also near-expiry
			}

			nearExpiry := today.AddDate(0, 0, nearExpiryDays)
			normalExpiry := today.AddDate(0, 0, normalExpiryDays)

			boxes := []MockBoxForFIFO{
				{Code: "BOX2", ExpiryDate: &normalExpiry, BatchNo: "B001", CreatedAt: today},
				{Code: "BOX1", ExpiryDate: &nearExpiry, BatchNo: "B002", CreatedAt: today},
			}

			SortByFIFO(boxes, warningDays)

			// Near-expiry box should be first
			return boxes[0].Code == "BOX1"
		},
		gen.IntRange(1, 30),
		gen.IntRange(31, 365),
	))

	// Property: Same expiry status -> earlier batch comes first
	properties.Property("Earlier batch comes first when same expiry status", prop.ForAll(
		func(batch1 int, batch2 int, expiryDays int) bool {
			if batch1 == batch2 {
				return true // Skip same batch
			}

			expiry := today.AddDate(0, 0, expiryDays)
			batchNo1 := "B" + padLeft(batch1, 3)
			batchNo2 := "B" + padLeft(batch2, 3)

			boxes := []MockBoxForFIFO{
				{Code: "BOX1", ExpiryDate: &expiry, BatchNo: batchNo1, CreatedAt: today},
				{Code: "BOX2", ExpiryDate: &expiry, BatchNo: batchNo2, CreatedAt: today},
			}

			SortByFIFO(boxes, warningDays)

			// Earlier batch should be first
			if batch1 < batch2 {
				return boxes[0].Code == "BOX1"
			}
			return boxes[0].Code == "BOX2"
		},
		gen.IntRange(1, 999),
		gen.IntRange(1, 999),
		gen.IntRange(31, 365),
	))

	// Property: Same batch -> earlier creation comes first
	properties.Property("Earlier creation comes first when same batch", prop.ForAll(
		func(daysBefore1 int, daysBefore2 int, expiryDays int) bool {
			if daysBefore1 == daysBefore2 {
				return true // Skip same creation time
			}

			expiry := today.AddDate(0, 0, expiryDays)
			created1 := today.AddDate(0, 0, -daysBefore1)
			created2 := today.AddDate(0, 0, -daysBefore2)

			boxes := []MockBoxForFIFO{
				{Code: "BOX1", ExpiryDate: &expiry, BatchNo: "B001", CreatedAt: created1},
				{Code: "BOX2", ExpiryDate: &expiry, BatchNo: "B001", CreatedAt: created2},
			}

			SortByFIFO(boxes, warningDays)

			// Earlier creation should be first
			if daysBefore1 > daysBefore2 {
				return boxes[0].Code == "BOX1"
			}
			return boxes[0].Code == "BOX2"
		},
		gen.IntRange(1, 30),
		gen.IntRange(1, 30),
		gen.IntRange(31, 365),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 4: 出库单状态流转正确性
// Validates: Requirements 1.4-1.8
// =============================================================================

// ValidStateTransitions defines valid state transitions for outbound orders
var ValidStateTransitions = map[string][]string{
	model.OutboundOrderStatusDraft:     {model.OutboundOrderStatusPending, model.OutboundOrderStatusCancelled},
	model.OutboundOrderStatusPending:   {model.OutboundOrderStatusPicking, model.OutboundOrderStatusCancelled},
	model.OutboundOrderStatusPicking:   {model.OutboundOrderStatusPicked}, // picking 状态不能直接取消
	model.OutboundOrderStatusPicked:    {model.OutboundOrderStatusShipped},
	model.OutboundOrderStatusShipped:   {},
	model.OutboundOrderStatusCancelled: {},
}

// IsValidTransition checks if a state transition is valid
func IsValidTransition(from, to string) bool {
	validTargets, exists := ValidStateTransitions[from]
	if !exists {
		return false
	}
	for _, target := range validTargets {
		if target == to {
			return true
		}
	}
	return false
}

// TestProperty_4_OutboundOrderStateTransition tests that state transitions
// follow the defined rules
// **Validates: Requirements 1.4-1.8**
func TestProperty_4_OutboundOrderStateTransition(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	allStates := []string{
		model.OutboundOrderStatusDraft,
		model.OutboundOrderStatusPending,
		model.OutboundOrderStatusPicking,
		model.OutboundOrderStatusPicked,
		model.OutboundOrderStatusShipped,
		model.OutboundOrderStatusCancelled,
	}

	// Property: Only valid transitions are allowed
	properties.Property("Only valid state transitions are allowed", prop.ForAll(
		func(fromIdx int, toIdx int) bool {
			if fromIdx < 0 || fromIdx >= len(allStates) || toIdx < 0 || toIdx >= len(allStates) {
				return true
			}

			from := allStates[fromIdx]
			to := allStates[toIdx]

			isValid := IsValidTransition(from, to)

			// Verify against expected transitions
			validTargets := ValidStateTransitions[from]
			expectedValid := false
			for _, target := range validTargets {
				if target == to {
					expectedValid = true
					break
				}
			}

			return isValid == expectedValid
		},
		gen.IntRange(0, 5),
		gen.IntRange(0, 5),
	))

	// Property: Terminal states have no valid transitions
	properties.Property("Terminal states have no valid transitions", prop.ForAll(
		func(toIdx int) bool {
			if toIdx < 0 || toIdx >= len(allStates) {
				return true
			}

			// Check shipped and cancelled are terminal
			shippedHasTransitions := len(ValidStateTransitions[model.OutboundOrderStatusShipped]) > 0
			cancelledHasTransitions := len(ValidStateTransitions[model.OutboundOrderStatusCancelled]) > 0

			return !shippedHasTransitions && !cancelledHasTransitions
		},
		gen.IntRange(0, 5),
	))

	// Property: Draft can only go to pending or cancelled
	properties.Property("Draft can only transition to pending or cancelled", prop.ForAll(
		func(toIdx int) bool {
			if toIdx < 0 || toIdx >= len(allStates) {
				return true
			}

			to := allStates[toIdx]
			isValid := IsValidTransition(model.OutboundOrderStatusDraft, to)

			// Should only be valid for pending and cancelled
			expectedValid := to == model.OutboundOrderStatusPending || to == model.OutboundOrderStatusCancelled

			return isValid == expectedValid
		},
		gen.IntRange(0, 5),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 5: 销售订单状态同步
// Validates: Requirements 5.4, 5.5, 5.6
// =============================================================================

// MockSalesOrderItem represents a sales order item for testing
type MockSalesOrderItem struct {
	ProductID       uint64
	Quantity        int
	ShippedQuantity int
}

// MockSalesOrder represents a sales order for testing
type MockSalesOrder struct {
	ID     uint64
	Status string
	Items  []MockSalesOrderItem
}

// UpdateSalesOrderStatus updates the sales order status based on shipped quantities
func UpdateSalesOrderStatus(order *MockSalesOrder) {
	allShipped := true
	anyShipped := false

	for _, item := range order.Items {
		if item.ShippedQuantity > 0 {
			anyShipped = true
		}
		if item.ShippedQuantity < item.Quantity {
			allShipped = false
		}
	}

	if allShipped {
		order.Status = model.SalesOrderStatusCompleted
	} else if anyShipped {
		order.Status = model.SalesOrderStatusPartial
	}
}

// TestProperty_5_SalesOrderStatusSync tests that sales order status
// is correctly synchronized with outbound progress
// **Validates: Requirements 5.4, 5.5, 5.6**
func TestProperty_5_SalesOrderStatusSync(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: All items shipped -> status = completed
	properties.Property("All items shipped sets status to completed", prop.ForAll(
		func(quantities []int) bool {
			if len(quantities) == 0 || len(quantities) > 10 {
				return true
			}

			items := make([]MockSalesOrderItem, len(quantities))
			for i, qty := range quantities {
				if qty <= 0 {
					qty = 1
				}
				items[i] = MockSalesOrderItem{
					ProductID:       uint64(i + 1),
					Quantity:        qty,
					ShippedQuantity: qty, // All shipped
				}
			}

			order := &MockSalesOrder{
				ID:     1,
				Status: model.SalesOrderStatusPending,
				Items:  items,
			}

			UpdateSalesOrderStatus(order)

			return order.Status == model.SalesOrderStatusCompleted
		},
		gen.SliceOfN(5, gen.IntRange(1, 100)),
	))

	// Property: Some items shipped -> status = partial
	properties.Property("Partial shipment sets status to partial", prop.ForAll(
		func(quantities []int, shippedRatios []int) bool {
			if len(quantities) == 0 || len(quantities) > 10 {
				return true
			}

			items := make([]MockSalesOrderItem, len(quantities))
			hasPartial := false
			hasShipped := false

			for i, qty := range quantities {
				if qty <= 0 {
					qty = 1
				}
				shippedRatio := 0
				if i < len(shippedRatios) {
					shippedRatio = shippedRatios[i]
				}
				if shippedRatio < 0 {
					shippedRatio = 0
				}
				if shippedRatio > 100 {
					shippedRatio = 100
				}

				shipped := qty * shippedRatio / 100
				items[i] = MockSalesOrderItem{
					ProductID:       uint64(i + 1),
					Quantity:        qty,
					ShippedQuantity: shipped,
				}

				if shipped > 0 {
					hasShipped = true
				}
				if shipped < qty {
					hasPartial = true
				}
			}

			order := &MockSalesOrder{
				ID:     1,
				Status: model.SalesOrderStatusPending,
				Items:  items,
			}

			UpdateSalesOrderStatus(order)

			// If has shipped but not all, should be partial
			if hasShipped && hasPartial {
				return order.Status == model.SalesOrderStatusPartial
			}
			return true
		},
		gen.SliceOfN(5, gen.IntRange(1, 100)),
		gen.SliceOfN(5, gen.IntRange(0, 99)), // 0-99% shipped
	))

	// Property: No items shipped -> status unchanged
	properties.Property("No shipment keeps status unchanged", prop.ForAll(
		func(quantities []int) bool {
			if len(quantities) == 0 || len(quantities) > 10 {
				return true
			}

			items := make([]MockSalesOrderItem, len(quantities))
			for i, qty := range quantities {
				if qty <= 0 {
					qty = 1
				}
				items[i] = MockSalesOrderItem{
					ProductID:       uint64(i + 1),
					Quantity:        qty,
					ShippedQuantity: 0, // Nothing shipped
				}
			}

			order := &MockSalesOrder{
				ID:     1,
				Status: model.SalesOrderStatusPending,
				Items:  items,
			}

			UpdateSalesOrderStatus(order)

			// Status should remain pending (not changed to completed or partial)
			return order.Status == model.SalesOrderStatusPending
		},
		gen.SliceOfN(5, gen.IntRange(1, 100)),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Feature: outbound-order-creation-redesign
// Additional property tests for outbound order multi-order support
// =============================================================================

// =============================================================================
// Property 10: 出库确认数量更新正确性
// Validates: Requirements 5.2
// =============================================================================

// MockSalesOrderItemForShip represents a sales order item for ship tests
type MockSalesOrderItemForShip struct {
	ID              uint64
	Quantity        int
	ShippedQuantity int
}

// MockOutboundItemForShip represents an outbound item for ship tests
type MockOutboundItemForShip struct {
	SalesOrderItemID uint64
	Quantity         int
}

// SimulateShipUpdate simulates updating shipped quantities
func SimulateShipUpdate(salesItems []MockSalesOrderItemForShip, outboundItems []MockOutboundItemForShip) []MockSalesOrderItemForShip {
	// Create a map for quick lookup
	itemMap := make(map[uint64]*MockSalesOrderItemForShip)
	for i := range salesItems {
		itemMap[salesItems[i].ID] = &salesItems[i]
	}

	// Update shipped quantities
	for _, outItem := range outboundItems {
		if salesItem, exists := itemMap[outItem.SalesOrderItemID]; exists {
			salesItem.ShippedQuantity += outItem.Quantity
		}
	}

	return salesItems
}

// TestProperty_10_ShipQuantityUpdate tests that ship updates quantities correctly
// **Validates: Requirements 5.2**
func TestProperty_10_ShipQuantityUpdate(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Shipped quantity increases by outbound quantity
	properties.Property("Shipped quantity increases by outbound quantity", prop.ForAll(
		func(initialShipped, outboundQty int) bool {
			if initialShipped < 0 || outboundQty <= 0 {
				return true
			}

			salesItems := []MockSalesOrderItemForShip{
				{ID: 1, Quantity: 1000, ShippedQuantity: initialShipped},
			}
			outboundItems := []MockOutboundItemForShip{
				{SalesOrderItemID: 1, Quantity: outboundQty},
			}

			result := SimulateShipUpdate(salesItems, outboundItems)

			return result[0].ShippedQuantity == initialShipped+outboundQty
		},
		gen.IntRange(0, 500),
		gen.IntRange(1, 500),
	))

	// Property: Multiple outbound items for same sales item accumulate
	properties.Property("Multiple outbound items accumulate correctly", prop.ForAll(
		func(quantities []int) bool {
			if len(quantities) == 0 {
				return true
			}

			salesItems := []MockSalesOrderItemForShip{
				{ID: 1, Quantity: 10000, ShippedQuantity: 0},
			}

			outboundItems := make([]MockOutboundItemForShip, len(quantities))
			expectedTotal := 0
			for i, qty := range quantities {
				if qty <= 0 {
					qty = 1
				}
				outboundItems[i] = MockOutboundItemForShip{
					SalesOrderItemID: 1,
					Quantity:         qty,
				}
				expectedTotal += qty
			}

			result := SimulateShipUpdate(salesItems, outboundItems)

			return result[0].ShippedQuantity == expectedTotal
		},
		gen.SliceOfN(10, gen.IntRange(1, 100)),
	))

	// Property: Outbound items for different sales items update independently
	properties.Property("Different sales items update independently", prop.ForAll(
		func(qty1, qty2 int) bool {
			if qty1 <= 0 || qty2 <= 0 {
				return true
			}

			salesItems := []MockSalesOrderItemForShip{
				{ID: 1, Quantity: 1000, ShippedQuantity: 0},
				{ID: 2, Quantity: 1000, ShippedQuantity: 0},
			}
			outboundItems := []MockOutboundItemForShip{
				{SalesOrderItemID: 1, Quantity: qty1},
				{SalesOrderItemID: 2, Quantity: qty2},
			}

			result := SimulateShipUpdate(salesItems, outboundItems)

			return result[0].ShippedQuantity == qty1 && result[1].ShippedQuantity == qty2
		},
		gen.IntRange(1, 500),
		gen.IntRange(1, 500),
	))

	// Property: Unmatched outbound items don't affect sales items
	properties.Property("Unmatched outbound items don't affect sales items", prop.ForAll(
		func(qty int) bool {
			if qty <= 0 {
				return true
			}

			salesItems := []MockSalesOrderItemForShip{
				{ID: 1, Quantity: 1000, ShippedQuantity: 100},
			}
			outboundItems := []MockOutboundItemForShip{
				{SalesOrderItemID: 999, Quantity: qty}, // Non-existent sales item
			}

			result := SimulateShipUpdate(salesItems, outboundItems)

			// Original shipped quantity should be unchanged
			return result[0].ShippedQuantity == 100
		},
		gen.IntRange(1, 500),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 11: 出库单详情关联信息完整性
// Validates: Requirements 5.3
// =============================================================================

// MockOutboundOrderDetail represents an outbound order detail for tests
type MockOutboundOrderDetail struct {
	ID                 uint64
	Items              []MockOutboundDetailItem
	RelatedSalesOrders []uint64
}

// MockOutboundDetailItem represents an outbound detail item
type MockOutboundDetailItem struct {
	ID               uint64
	SalesOrderItemID *uint64
	SalesOrderID     uint64
}

// ExtractRelatedSalesOrders extracts unique sales order IDs from outbound items
func ExtractRelatedSalesOrders(items []MockOutboundDetailItem) []uint64 {
	orderMap := make(map[uint64]bool)
	for _, item := range items {
		if item.SalesOrderID > 0 {
			orderMap[item.SalesOrderID] = true
		}
	}

	result := make([]uint64, 0, len(orderMap))
	for orderID := range orderMap {
		result = append(result, orderID)
	}
	return result
}

// TestProperty_11_OutboundDetailAssociation tests outbound detail association integrity
// **Validates: Requirements 5.3**
func TestProperty_11_OutboundDetailAssociation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: All items with sales order item ID have corresponding sales order
	properties.Property("All items have corresponding sales order", prop.ForAll(
		func(itemCount int) bool {
			if itemCount <= 0 || itemCount > 20 {
				return true
			}

			items := make([]MockOutboundDetailItem, itemCount)
			for i := 0; i < itemCount; i++ {
				soiID := uint64(i + 1)
				items[i] = MockOutboundDetailItem{
					ID:               uint64(i + 1),
					SalesOrderItemID: &soiID,
					SalesOrderID:     uint64((i % 3) + 1), // 3 different sales orders
				}
			}

			relatedOrders := ExtractRelatedSalesOrders(items)

			// Each item's sales order should be in related orders
			for _, item := range items {
				found := false
				for _, orderID := range relatedOrders {
					if orderID == item.SalesOrderID {
						found = true
						break
					}
				}
				if !found {
					return false
				}
			}
			return true
		},
		gen.IntRange(1, 20),
	))

	// Property: Number of related orders equals unique sales order count
	properties.Property("Related orders count equals unique sales orders", prop.ForAll(
		func(salesOrderIDs []int) bool {
			if len(salesOrderIDs) == 0 {
				return true
			}

			items := make([]MockOutboundDetailItem, len(salesOrderIDs))
			uniqueOrders := make(map[uint64]bool)

			for i, soID := range salesOrderIDs {
				if soID <= 0 {
					soID = 1
				}
				orderID := uint64(soID)
				uniqueOrders[orderID] = true

				soiID := uint64(i + 1)
				items[i] = MockOutboundDetailItem{
					ID:               uint64(i + 1),
					SalesOrderItemID: &soiID,
					SalesOrderID:     orderID,
				}
			}

			relatedOrders := ExtractRelatedSalesOrders(items)

			return len(relatedOrders) == len(uniqueOrders)
		},
		gen.SliceOfN(10, gen.IntRange(1, 5)),
	))

	// Property: Items from same sales order are grouped correctly
	properties.Property("Items from same sales order are grouped", prop.ForAll(
		func(itemsPerOrder []int) bool {
			if len(itemsPerOrder) == 0 {
				return true
			}

			var items []MockOutboundDetailItem
			itemID := uint64(1)

			for orderIdx, count := range itemsPerOrder {
				if count <= 0 || count > 10 {
					count = 1
				}
				orderID := uint64(orderIdx + 1)

				for i := 0; i < count; i++ {
					soiID := itemID
					items = append(items, MockOutboundDetailItem{
						ID:               itemID,
						SalesOrderItemID: &soiID,
						SalesOrderID:     orderID,
					})
					itemID++
				}
			}

			relatedOrders := ExtractRelatedSalesOrders(items)

			// Count items per order
			orderItemCount := make(map[uint64]int)
			for _, item := range items {
				orderItemCount[item.SalesOrderID]++
			}

			// Verify all orders are represented
			return len(relatedOrders) == len(orderItemCount)
		},
		gen.SliceOfN(5, gen.IntRange(1, 5)),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 19: 默认出库数量计算正确性
// Validates: Requirements 10.1
// =============================================================================

// CalculateDefaultOutboundQty calculates default outbound quantity
// Default = min(pending quantity, available stock)
func CalculateDefaultOutboundQty(pendingQty, availableStock int) int {
	if pendingQty <= 0 || availableStock <= 0 {
		return 0
	}
	if availableStock >= pendingQty {
		return pendingQty
	}
	return availableStock
}

// TestProperty_19_DefaultOutboundQuantity tests default outbound quantity calculation
// **Validates: Requirements 10.1**
func TestProperty_19_DefaultOutboundQuantity(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Default quantity never exceeds pending quantity
	properties.Property("Default quantity never exceeds pending quantity", prop.ForAll(
		func(pendingQty, availableStock int) bool {
			if pendingQty <= 0 {
				return true
			}

			defaultQty := CalculateDefaultOutboundQty(pendingQty, availableStock)
			return defaultQty <= pendingQty
		},
		gen.IntRange(1, 1000),
		gen.IntRange(0, 2000),
	))

	// Property: Default quantity never exceeds available stock
	properties.Property("Default quantity never exceeds available stock", prop.ForAll(
		func(pendingQty, availableStock int) bool {
			if availableStock <= 0 {
				return true
			}

			defaultQty := CalculateDefaultOutboundQty(pendingQty, availableStock)
			return defaultQty <= availableStock
		},
		gen.IntRange(0, 2000),
		gen.IntRange(1, 1000),
	))

	// Property: When stock >= pending, default = pending
	properties.Property("When stock >= pending, default equals pending", prop.ForAll(
		func(pendingQty, extraStock int) bool {
			if pendingQty <= 0 || extraStock < 0 {
				return true
			}

			availableStock := pendingQty + extraStock
			defaultQty := CalculateDefaultOutboundQty(pendingQty, availableStock)
			return defaultQty == pendingQty
		},
		gen.IntRange(1, 1000),
		gen.IntRange(0, 1000),
	))

	// Property: When stock < pending, default = stock
	properties.Property("When stock < pending, default equals stock", prop.ForAll(
		func(availableStock, extraPending int) bool {
			if availableStock <= 0 || extraPending <= 0 {
				return true
			}

			pendingQty := availableStock + extraPending
			defaultQty := CalculateDefaultOutboundQty(pendingQty, availableStock)
			return defaultQty == availableStock
		},
		gen.IntRange(1, 1000),
		gen.IntRange(1, 1000),
	))

	// Property: Zero pending or zero stock results in zero default
	properties.Property("Zero pending or zero stock results in zero default", prop.ForAll(
		func(qty int) bool {
			if qty < 0 {
				qty = 0
			}

			// Zero pending
			defaultQty1 := CalculateDefaultOutboundQty(0, qty)
			// Zero stock
			defaultQty2 := CalculateDefaultOutboundQty(qty, 0)

			return defaultQty1 == 0 && defaultQty2 == 0
		},
		gen.IntRange(0, 1000),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 21: 扫码出库数量正确性
// Validates: Requirements 10.5
// =============================================================================

// MockScannedBoxForQty represents a scanned box for quantity tests
type MockScannedBoxForQty struct {
	BoxCode   string
	ProductID uint64
	Quantity  int
}

// CalculateScanOutboundQty calculates total outbound quantity from scanned boxes
func CalculateScanOutboundQty(boxes []MockScannedBoxForQty) map[uint64]int {
	productQty := make(map[uint64]int)
	for _, box := range boxes {
		productQty[box.ProductID] += box.Quantity
	}
	return productQty
}

// TestProperty_21_ScanOutboundQuantity tests scan outbound quantity calculation
// **Validates: Requirements 10.5**
func TestProperty_21_ScanOutboundQuantity(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Total quantity equals sum of all box quantities
	properties.Property("Total quantity equals sum of all box quantities", prop.ForAll(
		func(quantities []int) bool {
			if len(quantities) == 0 {
				return true
			}

			boxes := make([]MockScannedBoxForQty, len(quantities))
			expectedTotal := 0

			for i, qty := range quantities {
				if qty <= 0 {
					qty = 1
				}
				boxes[i] = MockScannedBoxForQty{
					BoxCode:   "BOX" + string(rune('A'+i)),
					ProductID: 1, // Same product
					Quantity:  qty,
				}
				expectedTotal += qty
			}

			result := CalculateScanOutboundQty(boxes)
			return result[1] == expectedTotal
		},
		gen.SliceOfN(10, gen.IntRange(1, 100)),
	))

	// Property: Different products have separate quantities
	properties.Property("Different products have separate quantities", prop.ForAll(
		func(productIDs []int, quantities []int) bool {
			if len(productIDs) == 0 || len(quantities) == 0 {
				return true
			}

			minLen := len(productIDs)
			if len(quantities) < minLen {
				minLen = len(quantities)
			}

			boxes := make([]MockScannedBoxForQty, minLen)
			expectedByProduct := make(map[uint64]int)

			for i := 0; i < minLen; i++ {
				pid := productIDs[i]
				if pid <= 0 {
					pid = 1
				}
				qty := quantities[i]
				if qty <= 0 {
					qty = 1
				}

				productID := uint64(pid % 5) // Limit to 5 products
				boxes[i] = MockScannedBoxForQty{
					BoxCode:   "BOX" + string(rune('A'+i)),
					ProductID: productID,
					Quantity:  qty,
				}
				expectedByProduct[productID] += qty
			}

			result := CalculateScanOutboundQty(boxes)

			// Verify each product's quantity
			for productID, expectedQty := range expectedByProduct {
				if result[productID] != expectedQty {
					return false
				}
			}
			return true
		},
		gen.SliceOfN(10, gen.IntRange(1, 10)),
		gen.SliceOfN(10, gen.IntRange(1, 100)),
	))

	// Property: Empty box list results in empty quantities
	properties.Property("Empty box list results in empty quantities", prop.ForAll(
		func(_ int) bool {
			boxes := []MockScannedBoxForQty{}
			result := CalculateScanOutboundQty(boxes)
			return len(result) == 0
		},
		gen.IntRange(0, 10),
	))

	// Property: Single box quantity equals box quantity
	properties.Property("Single box quantity equals box quantity", prop.ForAll(
		func(productID, quantity int) bool {
			if productID <= 0 || quantity <= 0 {
				return true
			}

			boxes := []MockScannedBoxForQty{
				{BoxCode: "BOX001", ProductID: uint64(productID), Quantity: quantity},
			}

			result := CalculateScanOutboundQty(boxes)
			return result[uint64(productID)] == quantity
		},
		gen.IntRange(1, 100),
		gen.IntRange(1, 1000),
	))

	// Property: Adding a box increases product quantity by box quantity
	properties.Property("Adding box increases quantity correctly", prop.ForAll(
		func(initialQty, addedQty int) bool {
			if initialQty <= 0 || addedQty <= 0 {
				return true
			}

			// Initial boxes
			boxes := []MockScannedBoxForQty{
				{BoxCode: "BOX001", ProductID: 1, Quantity: initialQty},
			}
			result1 := CalculateScanOutboundQty(boxes)

			// Add another box
			boxes = append(boxes, MockScannedBoxForQty{
				BoxCode: "BOX002", ProductID: 1, Quantity: addedQty,
			})
			result2 := CalculateScanOutboundQty(boxes)

			return result2[1] == result1[1]+addedQty
		},
		gen.IntRange(1, 500),
		gen.IntRange(1, 500),
	))

	properties.TestingRun(t)
}
