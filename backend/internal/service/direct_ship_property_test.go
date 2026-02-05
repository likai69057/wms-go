package service

import (
	"testing"
	"time"
	"wms/internal/model"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: warehouse-management-system, Property 15: 预分配直发数据一致性
// Validates: Requirements 6.3.6, 6.3.7, 6.3.8, 6.3.9
//
// Property: For any pre-allocated direct ship operation, the system should:
// - Create an inbound order with type "direct_ship"
// - Create an outbound order linked to the correct sales order
// - Update box code status to "picked"
// - Correctly accumulate sales order shipped quantity

// MockDirectShipSystem simulates the direct ship system for property testing
type MockDirectShipSystem struct {
	boxCodes        map[string]*MockDirectShipBoxCode
	salesOrders     map[uint64]*MockDirectShipSalesOrder
	salesOrderItems map[uint64]*MockDirectShipSalesOrderItem
	inboundOrders   map[uint64]*MockDirectShipInboundOrder
	outboundOrders  map[uint64]*MockDirectShipOutboundOrder
	nextInboundID   uint64
	nextOutboundID  uint64
}

type MockDirectShipBoxCode struct {
	Code             string
	ProductID        uint64
	Quantity         int
	Status           string
	IsPreAllocated   bool
	SalesOrderID     *uint64
	SalesOrderItemID *uint64
	InboundOrderID   *uint64
}

type MockDirectShipSalesOrder struct {
	ID     uint64
	Status string
	Items  []uint64 // Item IDs
}

type MockDirectShipSalesOrderItem struct {
	ID              uint64
	SalesOrderID    uint64
	ProductID       uint64
	Quantity        int
	ShippedQuantity int
}

type MockDirectShipInboundOrder struct {
	ID           uint64
	OrderNo      string
	Type         string
	Status       string
	SalesOrderID *uint64
}

type MockDirectShipOutboundOrder struct {
	ID           uint64
	OrderNo      string
	Type         string
	Status       string
	SalesOrderID *uint64
}

// DirectShipResult represents the result of a direct ship operation
type DirectShipResult struct {
	Success              bool
	InboundOrderID       uint64
	InboundOrderType     string
	OutboundOrderID      uint64
	OutboundOrderType    string
	OutboundSalesOrderID *uint64
	BoxCodeStatus        string
	ShippedQuantityDelta int
	ErrorMessage         string
}

func NewMockDirectShipSystem() *MockDirectShipSystem {
	return &MockDirectShipSystem{
		boxCodes:        make(map[string]*MockDirectShipBoxCode),
		salesOrders:     make(map[uint64]*MockDirectShipSalesOrder),
		salesOrderItems: make(map[uint64]*MockDirectShipSalesOrderItem),
		inboundOrders:   make(map[uint64]*MockDirectShipInboundOrder),
		outboundOrders:  make(map[uint64]*MockDirectShipOutboundOrder),
		nextInboundID:   1,
		nextOutboundID:  1,
	}
}

// CreateSalesOrder creates a sales order with items
func (m *MockDirectShipSystem) CreateSalesOrder(id uint64, itemQuantities []int) {
	order := &MockDirectShipSalesOrder{
		ID:     id,
		Status: model.SalesOrderStatusPending,
		Items:  make([]uint64, 0),
	}
	m.salesOrders[id] = order

	for i, qty := range itemQuantities {
		itemID := id*1000 + uint64(i+1)
		item := &MockDirectShipSalesOrderItem{
			ID:              itemID,
			SalesOrderID:    id,
			ProductID:       uint64(i + 1),
			Quantity:        qty,
			ShippedQuantity: 0,
		}
		m.salesOrderItems[itemID] = item
		order.Items = append(order.Items, itemID)
	}
}

// CreatePreAllocatedBoxCode creates a pre-allocated box code
func (m *MockDirectShipSystem) CreatePreAllocatedBoxCode(code string, productID uint64, quantity int, salesOrderID, salesOrderItemID uint64) {
	m.boxCodes[code] = &MockDirectShipBoxCode{
		Code:             code,
		ProductID:        productID,
		Quantity:         quantity,
		Status:           model.BoxCodeStatusPendingInbound,
		IsPreAllocated:   true,
		SalesOrderID:     &salesOrderID,
		SalesOrderItemID: &salesOrderItemID,
	}
}

// CreateNormalBoxCode creates a normal (non-pre-allocated) box code
func (m *MockDirectShipSystem) CreateNormalBoxCode(code string, productID uint64, quantity int) {
	m.boxCodes[code] = &MockDirectShipBoxCode{
		Code:           code,
		ProductID:      productID,
		Quantity:       quantity,
		Status:         model.BoxCodeStatusPendingInbound,
		IsPreAllocated: false,
	}
}

// DirectShip performs the direct ship operation
// Requirements: 6.3.6, 6.3.7, 6.3.8, 6.3.9
func (m *MockDirectShipSystem) DirectShip(boxCode string) DirectShipResult {
	box, exists := m.boxCodes[boxCode]
	if !exists {
		return DirectShipResult{Success: false, ErrorMessage: "箱码不存在"}
	}

	// Check if box code is pre-allocated
	if !box.IsPreAllocated {
		return DirectShipResult{Success: false, ErrorMessage: "箱码不是预分配状态"}
	}

	// Check box code status
	if box.Status != model.BoxCodeStatusPendingInbound {
		return DirectShipResult{Success: false, ErrorMessage: "箱码状态不正确"}
	}

	// Validate sales order exists
	if box.SalesOrderID == nil {
		return DirectShipResult{Success: false, ErrorMessage: "预分配箱码未关联销售订单"}
	}
	salesOrder, exists := m.salesOrders[*box.SalesOrderID]
	if !exists {
		return DirectShipResult{Success: false, ErrorMessage: "销售订单不存在"}
	}

	// Check sales order status
	if salesOrder.Status == model.SalesOrderStatusCancelled {
		return DirectShipResult{Success: false, ErrorMessage: "销售订单已取消"}
	}
	if salesOrder.Status == model.SalesOrderStatusCompleted {
		return DirectShipResult{Success: false, ErrorMessage: "销售订单已完成"}
	}

	// Validate sales order item exists
	if box.SalesOrderItemID == nil {
		return DirectShipResult{Success: false, ErrorMessage: "预分配箱码未关联销售订单明细"}
	}
	salesOrderItem, exists := m.salesOrderItems[*box.SalesOrderItemID]
	if !exists {
		return DirectShipResult{Success: false, ErrorMessage: "销售订单明细不存在"}
	}

	// Requirement 6.3.6: Create inbound order with type "direct_ship"
	inboundID := m.nextInboundID
	m.nextInboundID++
	inboundOrder := &MockDirectShipInboundOrder{
		ID:           inboundID,
		OrderNo:      "IN" + time.Now().Format("20060102150405") + "DS",
		Type:         model.InboundOrderTypeDirectShip,
		Status:       model.InboundOrderStatusConfirmed,
		SalesOrderID: box.SalesOrderID,
	}
	m.inboundOrders[inboundID] = inboundOrder

	// Requirement 6.3.7: Create outbound order linked to sales order
	outboundID := m.nextOutboundID
	m.nextOutboundID++
	outboundOrder := &MockDirectShipOutboundOrder{
		ID:           outboundID,
		OrderNo:      "OUT" + time.Now().Format("20060102150405") + "DS",
		Type:         model.OutboundOrderTypeDirectShip,
		Status:       model.OutboundOrderStatusCompleted,
		SalesOrderID: box.SalesOrderID,
	}
	m.outboundOrders[outboundID] = outboundOrder

	// Requirement 6.3.8: Update box code status to "picked"
	box.Status = model.BoxCodeStatusPicked
	box.InboundOrderID = &inboundID

	// Requirement 6.3.9: Update sales order shipped quantity
	shippedQtyBefore := salesOrderItem.ShippedQuantity
	salesOrderItem.ShippedQuantity += box.Quantity
	shippedQtyDelta := salesOrderItem.ShippedQuantity - shippedQtyBefore

	// Update sales order status
	m.updateSalesOrderStatus(salesOrder.ID)

	return DirectShipResult{
		Success:              true,
		InboundOrderID:       inboundID,
		InboundOrderType:     inboundOrder.Type,
		OutboundOrderID:      outboundID,
		OutboundOrderType:    outboundOrder.Type,
		OutboundSalesOrderID: outboundOrder.SalesOrderID,
		BoxCodeStatus:        box.Status,
		ShippedQuantityDelta: shippedQtyDelta,
	}
}

// updateSalesOrderStatus updates the sales order status based on shipped quantities
func (m *MockDirectShipSystem) updateSalesOrderStatus(orderID uint64) {
	order, exists := m.salesOrders[orderID]
	if !exists {
		return
	}

	totalQty := 0
	shippedQty := 0
	for _, itemID := range order.Items {
		item := m.salesOrderItems[itemID]
		if item != nil {
			totalQty += item.Quantity
			shippedQty += item.ShippedQuantity
		}
	}

	if shippedQty == 0 {
		order.Status = model.SalesOrderStatusPending
	} else if shippedQty >= totalQty {
		order.Status = model.SalesOrderStatusCompleted
	} else {
		order.Status = model.SalesOrderStatusPartial
	}
}

// GetBoxCode returns a box code by code
func (m *MockDirectShipSystem) GetBoxCode(code string) *MockDirectShipBoxCode {
	return m.boxCodes[code]
}

// GetSalesOrderItem returns a sales order item by ID
func (m *MockDirectShipSystem) GetSalesOrderItem(id uint64) *MockDirectShipSalesOrderItem {
	return m.salesOrderItems[id]
}

// GetInboundOrder returns an inbound order by ID
func (m *MockDirectShipSystem) GetInboundOrder(id uint64) *MockDirectShipInboundOrder {
	return m.inboundOrders[id]
}

// GetOutboundOrder returns an outbound order by ID
func (m *MockDirectShipSystem) GetOutboundOrder(id uint64) *MockDirectShipOutboundOrder {
	return m.outboundOrders[id]
}

// Generators for property tests

// directShipBoxCodeGen generates valid box codes for direct ship testing
func directShipBoxCodeGen() gopter.Gen {
	return gen.IntRange(1, 999999).Map(func(n int) string {
		return "DS" + padLeft(n, 6)
	})
}

// directShipQuantityGen generates valid quantities for direct ship
func directShipQuantityGen() gopter.Gen {
	return gen.IntRange(1, 500)
}

// salesOrderIDGen generates valid sales order IDs
func salesOrderIDGen() gopter.Gen {
	return gen.UInt64Range(1, 10000)
}

// TestProperty_15_DirectShip_InboundOrderTypeIsDirectShip tests that
// direct ship creates inbound order with type "direct_ship"
// Validates: Requirement 6.3.6
func TestProperty_15_DirectShip_InboundOrderTypeIsDirectShip(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	properties.Property("Direct ship creates inbound order with type direct_ship", prop.ForAll(
		func(boxCode string, productID uint64, quantity int, salesOrderID uint64) bool {
			system := NewMockDirectShipSystem()

			// Create sales order with one item
			system.CreateSalesOrder(salesOrderID, []int{quantity * 2})

			// Create pre-allocated box code
			itemID := salesOrderID*1000 + 1
			system.CreatePreAllocatedBoxCode(boxCode, productID, quantity, salesOrderID, itemID)

			// Perform direct ship
			result := system.DirectShip(boxCode)

			if !result.Success {
				return false
			}

			// Verify: Inbound order type is "direct_ship"
			return result.InboundOrderType == model.InboundOrderTypeDirectShip
		},
		directShipBoxCodeGen(),
		productIDGen(),
		directShipQuantityGen(),
		salesOrderIDGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_15_DirectShip_OutboundOrderLinkedToSalesOrder tests that
// direct ship creates outbound order linked to the correct sales order
// Validates: Requirement 6.3.7
func TestProperty_15_DirectShip_OutboundOrderLinkedToSalesOrder(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	properties.Property("Direct ship creates outbound order linked to sales order", prop.ForAll(
		func(boxCode string, productID uint64, quantity int, salesOrderID uint64) bool {
			system := NewMockDirectShipSystem()

			// Create sales order
			system.CreateSalesOrder(salesOrderID, []int{quantity * 2})

			// Create pre-allocated box code
			itemID := salesOrderID*1000 + 1
			system.CreatePreAllocatedBoxCode(boxCode, productID, quantity, salesOrderID, itemID)

			// Perform direct ship
			result := system.DirectShip(boxCode)

			if !result.Success {
				return false
			}

			// Verify: Outbound order is linked to the correct sales order
			if result.OutboundSalesOrderID == nil {
				return false
			}
			return *result.OutboundSalesOrderID == salesOrderID &&
				result.OutboundOrderType == model.OutboundOrderTypeDirectShip
		},
		directShipBoxCodeGen(),
		productIDGen(),
		directShipQuantityGen(),
		salesOrderIDGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_15_DirectShip_BoxCodeStatusUpdatedToPicked tests that
// direct ship updates box code status to "picked"
// Validates: Requirement 6.3.8
func TestProperty_15_DirectShip_BoxCodeStatusUpdatedToPicked(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	properties.Property("Direct ship updates box code status to picked", prop.ForAll(
		func(boxCode string, productID uint64, quantity int, salesOrderID uint64) bool {
			system := NewMockDirectShipSystem()

			// Create sales order
			system.CreateSalesOrder(salesOrderID, []int{quantity * 2})

			// Create pre-allocated box code
			itemID := salesOrderID*1000 + 1
			system.CreatePreAllocatedBoxCode(boxCode, productID, quantity, salesOrderID, itemID)

			// Verify initial status
			box := system.GetBoxCode(boxCode)
			if box.Status != model.BoxCodeStatusPendingInbound {
				return false
			}

			// Perform direct ship
			result := system.DirectShip(boxCode)

			if !result.Success {
				return false
			}

			// Verify: Box code status is "picked"
			return result.BoxCodeStatus == model.BoxCodeStatusPicked
		},
		directShipBoxCodeGen(),
		productIDGen(),
		directShipQuantityGen(),
		salesOrderIDGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_15_DirectShip_SalesOrderShippedQuantityUpdated tests that
// direct ship correctly updates sales order shipped quantity
// Validates: Requirement 6.3.9
func TestProperty_15_DirectShip_SalesOrderShippedQuantityUpdated(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	properties.Property("Direct ship updates sales order shipped quantity correctly", prop.ForAll(
		func(boxCode string, productID uint64, boxQuantity int, salesOrderID uint64) bool {
			system := NewMockDirectShipSystem()

			// Create sales order with larger quantity
			orderQuantity := boxQuantity * 3
			system.CreateSalesOrder(salesOrderID, []int{orderQuantity})

			// Create pre-allocated box code
			itemID := salesOrderID*1000 + 1
			system.CreatePreAllocatedBoxCode(boxCode, productID, boxQuantity, salesOrderID, itemID)

			// Get initial shipped quantity
			item := system.GetSalesOrderItem(itemID)
			initialShipped := item.ShippedQuantity

			// Perform direct ship
			result := system.DirectShip(boxCode)

			if !result.Success {
				return false
			}

			// Verify: Shipped quantity increased by box quantity
			finalShipped := item.ShippedQuantity
			return finalShipped == initialShipped+boxQuantity &&
				result.ShippedQuantityDelta == boxQuantity
		},
		directShipBoxCodeGen(),
		productIDGen(),
		directShipQuantityGen(),
		salesOrderIDGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_15_DirectShip_MultipleBoxCodesAccumulateCorrectly tests that
// multiple direct ship operations accumulate shipped quantities correctly
func TestProperty_15_DirectShip_MultipleBoxCodesAccumulateCorrectly(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	properties.Property("Multiple direct ships accumulate shipped quantities correctly", prop.ForAll(
		func(quantities []int, salesOrderID uint64) bool {
			if len(quantities) == 0 || len(quantities) > 5 {
				return true // Skip edge cases
			}

			system := NewMockDirectShipSystem()

			// Calculate total quantity needed
			totalBoxQty := 0
			for _, qty := range quantities {
				if qty > 0 && qty <= 500 {
					totalBoxQty += qty
				}
			}
			if totalBoxQty == 0 {
				return true
			}

			// Create sales order with enough quantity
			system.CreateSalesOrder(salesOrderID, []int{totalBoxQty * 2})
			itemID := salesOrderID*1000 + 1

			// Perform multiple direct ships
			expectedShipped := 0
			for i, qty := range quantities {
				if qty <= 0 || qty > 500 {
					continue
				}
				boxCode := "DS" + padLeft(i+1, 6)
				system.CreatePreAllocatedBoxCode(boxCode, uint64(i+1), qty, salesOrderID, itemID)

				result := system.DirectShip(boxCode)
				if !result.Success {
					return false
				}
				expectedShipped += qty
			}

			// Verify: Total shipped quantity equals sum of all box quantities
			item := system.GetSalesOrderItem(itemID)
			return item.ShippedQuantity == expectedShipped
		},
		gen.SliceOfN(3, gen.IntRange(1, 500)),
		salesOrderIDGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_15_DirectShip_DataConsistency tests the overall data consistency
// of direct ship operations - all four requirements together
func TestProperty_15_DirectShip_DataConsistency(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	properties.Property("Direct ship maintains data consistency across all entities", prop.ForAll(
		func(boxCode string, productID uint64, quantity int, salesOrderID uint64) bool {
			system := NewMockDirectShipSystem()

			// Create sales order
			orderQuantity := quantity * 2
			system.CreateSalesOrder(salesOrderID, []int{orderQuantity})

			// Create pre-allocated box code
			itemID := salesOrderID*1000 + 1
			system.CreatePreAllocatedBoxCode(boxCode, productID, quantity, salesOrderID, itemID)

			// Perform direct ship
			result := system.DirectShip(boxCode)

			if !result.Success {
				return false
			}

			// Verify all requirements together:
			// 6.3.6: Inbound order type is "direct_ship"
			inboundOrder := system.GetInboundOrder(result.InboundOrderID)
			if inboundOrder == nil || inboundOrder.Type != model.InboundOrderTypeDirectShip {
				return false
			}

			// 6.3.7: Outbound order linked to sales order
			outboundOrder := system.GetOutboundOrder(result.OutboundOrderID)
			if outboundOrder == nil || outboundOrder.SalesOrderID == nil ||
				*outboundOrder.SalesOrderID != salesOrderID {
				return false
			}

			// 6.3.8: Box code status is "picked"
			box := system.GetBoxCode(boxCode)
			if box == nil || box.Status != model.BoxCodeStatusPicked {
				return false
			}

			// 6.3.9: Sales order shipped quantity updated
			item := system.GetSalesOrderItem(itemID)
			if item == nil || item.ShippedQuantity != quantity {
				return false
			}

			return true
		},
		directShipBoxCodeGen(),
		productIDGen(),
		directShipQuantityGen(),
		salesOrderIDGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_15_DirectShip_RejectsNonPreAllocatedBoxCode tests that
// direct ship rejects non-pre-allocated box codes
func TestProperty_15_DirectShip_RejectsNonPreAllocatedBoxCode(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	properties.Property("Direct ship rejects non-pre-allocated box codes", prop.ForAll(
		func(boxCode string, productID uint64, quantity int) bool {
			system := NewMockDirectShipSystem()

			// Create normal (non-pre-allocated) box code
			system.CreateNormalBoxCode(boxCode, productID, quantity)

			// Attempt direct ship
			result := system.DirectShip(boxCode)

			// Should fail
			return !result.Success && result.ErrorMessage == "箱码不是预分配状态"
		},
		directShipBoxCodeGen(),
		productIDGen(),
		directShipQuantityGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_15_DirectShip_RejectsCancelledSalesOrder tests that
// direct ship rejects box codes linked to cancelled sales orders
func TestProperty_15_DirectShip_RejectsCancelledSalesOrder(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	properties.Property("Direct ship rejects cancelled sales orders", prop.ForAll(
		func(boxCode string, productID uint64, quantity int, salesOrderID uint64) bool {
			system := NewMockDirectShipSystem()

			// Create sales order and cancel it
			system.CreateSalesOrder(salesOrderID, []int{quantity * 2})
			system.salesOrders[salesOrderID].Status = model.SalesOrderStatusCancelled

			// Create pre-allocated box code
			itemID := salesOrderID*1000 + 1
			system.CreatePreAllocatedBoxCode(boxCode, productID, quantity, salesOrderID, itemID)

			// Attempt direct ship
			result := system.DirectShip(boxCode)

			// Should fail
			return !result.Success && result.ErrorMessage == "销售订单已取消"
		},
		directShipBoxCodeGen(),
		productIDGen(),
		directShipQuantityGen(),
		salesOrderIDGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_15_DirectShip_RejectsCompletedSalesOrder tests that
// direct ship rejects box codes linked to completed sales orders
func TestProperty_15_DirectShip_RejectsCompletedSalesOrder(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	properties.Property("Direct ship rejects completed sales orders", prop.ForAll(
		func(boxCode string, productID uint64, quantity int, salesOrderID uint64) bool {
			system := NewMockDirectShipSystem()

			// Create sales order and complete it
			system.CreateSalesOrder(salesOrderID, []int{quantity * 2})
			system.salesOrders[salesOrderID].Status = model.SalesOrderStatusCompleted

			// Create pre-allocated box code
			itemID := salesOrderID*1000 + 1
			system.CreatePreAllocatedBoxCode(boxCode, productID, quantity, salesOrderID, itemID)

			// Attempt direct ship
			result := system.DirectShip(boxCode)

			// Should fail
			return !result.Success && result.ErrorMessage == "销售订单已完成"
		},
		directShipBoxCodeGen(),
		productIDGen(),
		directShipQuantityGen(),
		salesOrderIDGen(),
	))

	properties.TestingRun(t)
}
