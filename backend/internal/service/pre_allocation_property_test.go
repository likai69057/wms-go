package service

import (
	"testing"
	"time"
	"wms/internal/model"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: warehouse-management-system, Property 16: 预分配状态约束
// Validates: Requirements 6.3.2, 6.3.3, 6.3.11, 6.3.12
//
// Property: For any pre-allocated box code:
// - Must be linked to a valid sales order ID and item ID
// - The linked sales order item product must match the box code product
// - After cancelling pre-allocation, sales order link fields should be cleared

// MockPreAllocationSystem simulates the pre-allocation system for property testing
type MockPreAllocationSystem struct {
	boxCodes        map[string]*MockPreAllocBoxCode
	salesOrders     map[uint64]*MockPreAllocSalesOrder
	salesOrderItems map[uint64]*MockPreAllocSalesOrderItem
	products        map[uint64]*MockPreAllocProduct
}

type MockPreAllocBoxCode struct {
	Code             string
	ProductID        uint64
	Quantity         int
	Status           string
	IsPreAllocated   bool
	SalesOrderID     *uint64
	SalesOrderItemID *uint64
}

type MockPreAllocSalesOrder struct {
	ID     uint64
	Status string
	Items  []uint64 // Item IDs
}

type MockPreAllocSalesOrderItem struct {
	ID           uint64
	SalesOrderID uint64
	ProductID    uint64
	Quantity     int
}

type MockPreAllocProduct struct {
	ID   uint64
	Code string
	Name string
}

// PreAllocationResult represents the result of a pre-allocation operation
type PreAllocationResult struct {
	Success      bool
	ErrorMessage string
}

// CancelPreAllocationResult represents the result of cancelling pre-allocation
type CancelPreAllocationResult struct {
	Success      bool
	ErrorMessage string
}

func NewMockPreAllocationSystem() *MockPreAllocationSystem {
	return &MockPreAllocationSystem{
		boxCodes:        make(map[string]*MockPreAllocBoxCode),
		salesOrders:     make(map[uint64]*MockPreAllocSalesOrder),
		salesOrderItems: make(map[uint64]*MockPreAllocSalesOrderItem),
		products:        make(map[uint64]*MockPreAllocProduct),
	}
}

// CreateProduct creates a product
func (m *MockPreAllocationSystem) CreateProduct(id uint64, code, name string) {
	m.products[id] = &MockPreAllocProduct{
		ID:   id,
		Code: code,
		Name: name,
	}
}

// CreateSalesOrder creates a sales order with items
func (m *MockPreAllocationSystem) CreateSalesOrder(id uint64, items []MockPreAllocSalesOrderItem) {
	order := &MockPreAllocSalesOrder{
		ID:     id,
		Status: model.SalesOrderStatusPending,
		Items:  make([]uint64, 0),
	}
	m.salesOrders[id] = order

	for _, item := range items {
		item.SalesOrderID = id
		m.salesOrderItems[item.ID] = &item
		order.Items = append(order.Items, item.ID)
	}
}

// CreateNormalBoxCode creates a normal (non-pre-allocated) box code
func (m *MockPreAllocationSystem) CreateNormalBoxCode(code string, productID uint64, quantity int) {
	m.boxCodes[code] = &MockPreAllocBoxCode{
		Code:           code,
		ProductID:      productID,
		Quantity:       quantity,
		Status:         model.BoxCodeStatusPendingInbound,
		IsPreAllocated: false,
	}
}

// SetPreAllocation sets pre-allocation for a box code
// Requirements: 6.3.2, 6.3.3
func (m *MockPreAllocationSystem) SetPreAllocation(boxCode string, salesOrderID, salesOrderItemID uint64) PreAllocationResult {
	box, exists := m.boxCodes[boxCode]
	if !exists {
		return PreAllocationResult{Success: false, ErrorMessage: "箱码不存在"}
	}

	// Check if box code is already pre-allocated
	if box.IsPreAllocated {
		return PreAllocationResult{Success: false, ErrorMessage: "箱码已经是预分配状态"}
	}

	// Check if box code status allows pre-allocation
	if box.Status != model.BoxCodeStatusPendingInbound {
		return PreAllocationResult{Success: false, ErrorMessage: "箱码状态不允许预分配"}
	}

	// Validate sales order exists
	salesOrder, exists := m.salesOrders[salesOrderID]
	if !exists {
		return PreAllocationResult{Success: false, ErrorMessage: "销售订单不存在"}
	}

	// Check sales order status
	if salesOrder.Status == model.SalesOrderStatusCancelled {
		return PreAllocationResult{Success: false, ErrorMessage: "销售订单已取消"}
	}
	if salesOrder.Status == model.SalesOrderStatusCompleted {
		return PreAllocationResult{Success: false, ErrorMessage: "销售订单已完成"}
	}

	// Validate sales order item exists
	salesOrderItem, exists := m.salesOrderItems[salesOrderItemID]
	if !exists {
		return PreAllocationResult{Success: false, ErrorMessage: "销售订单明细不存在"}
	}

	// Requirement 6.3.2: Validate item belongs to the sales order
	if salesOrderItem.SalesOrderID != salesOrderID {
		return PreAllocationResult{Success: false, ErrorMessage: "销售订单明细不属于该销售订单"}
	}

	// Requirement 6.3.3: Validate product matches
	if salesOrderItem.ProductID != box.ProductID {
		return PreAllocationResult{Success: false, ErrorMessage: "箱码成品与销售订单明细成品不一致"}
	}

	// Set pre-allocation
	box.IsPreAllocated = true
	box.SalesOrderID = &salesOrderID
	box.SalesOrderItemID = &salesOrderItemID

	return PreAllocationResult{Success: true}
}

// CancelPreAllocation cancels pre-allocation for a box code
// Requirements: 6.3.11, 6.3.12
func (m *MockPreAllocationSystem) CancelPreAllocation(boxCode string) CancelPreAllocationResult {
	box, exists := m.boxCodes[boxCode]
	if !exists {
		return CancelPreAllocationResult{Success: false, ErrorMessage: "箱码不存在"}
	}

	// Check if box code is pre-allocated
	if !box.IsPreAllocated {
		return CancelPreAllocationResult{Success: false, ErrorMessage: "箱码不是预分配状态"}
	}

	// Requirement 6.3.11: Can only cancel if not yet shipped (picked)
	if box.Status == model.BoxCodeStatusPicked {
		return CancelPreAllocationResult{Success: false, ErrorMessage: "箱码已出库，无法取消预分配"}
	}

	// Requirement 6.3.12: Clear pre-allocation fields
	box.IsPreAllocated = false
	box.SalesOrderID = nil
	box.SalesOrderItemID = nil

	return CancelPreAllocationResult{Success: true}
}

// GetBoxCode returns a box code by code
func (m *MockPreAllocationSystem) GetBoxCode(code string) *MockPreAllocBoxCode {
	return m.boxCodes[code]
}

// GetSalesOrderItem returns a sales order item by ID
func (m *MockPreAllocationSystem) GetSalesOrderItem(id uint64) *MockPreAllocSalesOrderItem {
	return m.salesOrderItems[id]
}

// Generators for property tests

// preAllocBoxCodeGen generates valid box codes for pre-allocation testing
func preAllocBoxCodeGen() gopter.Gen {
	return gen.IntRange(1, 999999).Map(func(n int) string {
		return "PA" + padLeft(n, 6)
	})
}

// preAllocQuantityGen generates valid quantities
func preAllocQuantityGen() gopter.Gen {
	return gen.IntRange(1, 500)
}

// preAllocSalesOrderIDGen generates valid sales order IDs
func preAllocSalesOrderIDGen() gopter.Gen {
	return gen.UInt64Range(1, 10000)
}

// preAllocProductIDGen generates valid product IDs
func preAllocProductIDGen() gopter.Gen {
	return gen.UInt64Range(1, 1000)
}

// TestProperty_16_PreAllocation_MustLinkValidSalesOrder tests that
// pre-allocated box codes must be linked to a valid sales order ID
// Validates: Requirement 6.3.3
func TestProperty_16_PreAllocation_MustLinkValidSalesOrder(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	properties.Property("Pre-allocated box code must link to valid sales order", prop.ForAll(
		func(boxCode string, productID uint64, quantity int, salesOrderID uint64) bool {
			system := NewMockPreAllocationSystem()

			// Create product
			system.CreateProduct(productID, "PRD"+padLeft(int(productID), 4), "Product "+padLeft(int(productID), 4))

			// Create sales order with matching product
			items := []MockPreAllocSalesOrderItem{
				{ID: salesOrderID*1000 + 1, ProductID: productID, Quantity: quantity * 2},
			}
			system.CreateSalesOrder(salesOrderID, items)

			// Create normal box code
			system.CreateNormalBoxCode(boxCode, productID, quantity)

			// Set pre-allocation
			itemID := salesOrderID*1000 + 1
			result := system.SetPreAllocation(boxCode, salesOrderID, itemID)

			if !result.Success {
				return false
			}

			// Verify: Box code must have valid sales order ID
			box := system.GetBoxCode(boxCode)
			if box == nil || !box.IsPreAllocated {
				return false
			}
			if box.SalesOrderID == nil || *box.SalesOrderID != salesOrderID {
				return false
			}

			return true
		},
		preAllocBoxCodeGen(),
		preAllocProductIDGen(),
		preAllocQuantityGen(),
		preAllocSalesOrderIDGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_16_PreAllocation_MustLinkValidSalesOrderItem tests that
// pre-allocated box codes must be linked to a valid sales order item ID
// Validates: Requirement 6.3.2, 6.3.3
func TestProperty_16_PreAllocation_MustLinkValidSalesOrderItem(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	properties.Property("Pre-allocated box code must link to valid sales order item", prop.ForAll(
		func(boxCode string, productID uint64, quantity int, salesOrderID uint64) bool {
			system := NewMockPreAllocationSystem()

			// Create product
			system.CreateProduct(productID, "PRD"+padLeft(int(productID), 4), "Product "+padLeft(int(productID), 4))

			// Create sales order with matching product
			itemID := salesOrderID*1000 + 1
			items := []MockPreAllocSalesOrderItem{
				{ID: itemID, ProductID: productID, Quantity: quantity * 2},
			}
			system.CreateSalesOrder(salesOrderID, items)

			// Create normal box code
			system.CreateNormalBoxCode(boxCode, productID, quantity)

			// Set pre-allocation
			result := system.SetPreAllocation(boxCode, salesOrderID, itemID)

			if !result.Success {
				return false
			}

			// Verify: Box code must have valid sales order item ID
			box := system.GetBoxCode(boxCode)
			if box == nil || !box.IsPreAllocated {
				return false
			}
			if box.SalesOrderItemID == nil || *box.SalesOrderItemID != itemID {
				return false
			}

			return true
		},
		preAllocBoxCodeGen(),
		preAllocProductIDGen(),
		preAllocQuantityGen(),
		preAllocSalesOrderIDGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_16_PreAllocation_ProductMustMatch tests that
// the linked sales order item product must match the box code product
// Validates: Requirement 6.3.2, 6.3.3
func TestProperty_16_PreAllocation_ProductMustMatch(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	properties.Property("Pre-allocation rejects mismatched products", prop.ForAll(
		func(boxCode string, boxProductID, itemProductID uint64, quantity int, salesOrderID uint64) bool {
			// Ensure products are different
			if boxProductID == itemProductID {
				itemProductID = boxProductID + 1
			}

			system := NewMockPreAllocationSystem()

			// Create products
			system.CreateProduct(boxProductID, "PRD"+padLeft(int(boxProductID), 4), "Product "+padLeft(int(boxProductID), 4))
			system.CreateProduct(itemProductID, "PRD"+padLeft(int(itemProductID), 4), "Product "+padLeft(int(itemProductID), 4))

			// Create sales order with DIFFERENT product than box code
			itemID := salesOrderID*1000 + 1
			items := []MockPreAllocSalesOrderItem{
				{ID: itemID, ProductID: itemProductID, Quantity: quantity * 2},
			}
			system.CreateSalesOrder(salesOrderID, items)

			// Create box code with different product
			system.CreateNormalBoxCode(boxCode, boxProductID, quantity)

			// Attempt pre-allocation - should fail due to product mismatch
			result := system.SetPreAllocation(boxCode, salesOrderID, itemID)

			// Should fail with product mismatch error
			return !result.Success && result.ErrorMessage == "箱码成品与销售订单明细成品不一致"
		},
		preAllocBoxCodeGen(),
		preAllocProductIDGen(),
		preAllocProductIDGen(),
		preAllocQuantityGen(),
		preAllocSalesOrderIDGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_16_PreAllocation_MatchingProductSucceeds tests that
// pre-allocation succeeds when products match
// Validates: Requirement 6.3.2, 6.3.3
func TestProperty_16_PreAllocation_MatchingProductSucceeds(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	properties.Property("Pre-allocation succeeds when products match", prop.ForAll(
		func(boxCode string, productID uint64, quantity int, salesOrderID uint64) bool {
			system := NewMockPreAllocationSystem()

			// Create product
			system.CreateProduct(productID, "PRD"+padLeft(int(productID), 4), "Product "+padLeft(int(productID), 4))

			// Create sales order with SAME product as box code
			itemID := salesOrderID*1000 + 1
			items := []MockPreAllocSalesOrderItem{
				{ID: itemID, ProductID: productID, Quantity: quantity * 2},
			}
			system.CreateSalesOrder(salesOrderID, items)

			// Create box code with same product
			system.CreateNormalBoxCode(boxCode, productID, quantity)

			// Attempt pre-allocation - should succeed
			result := system.SetPreAllocation(boxCode, salesOrderID, itemID)

			if !result.Success {
				return false
			}

			// Verify box code is pre-allocated with correct links
			box := system.GetBoxCode(boxCode)
			if box == nil {
				return false
			}

			// Verify product match
			item := system.GetSalesOrderItem(itemID)
			if item == nil {
				return false
			}

			return box.IsPreAllocated &&
				box.ProductID == item.ProductID &&
				box.SalesOrderID != nil && *box.SalesOrderID == salesOrderID &&
				box.SalesOrderItemID != nil && *box.SalesOrderItemID == itemID
		},
		preAllocBoxCodeGen(),
		preAllocProductIDGen(),
		preAllocQuantityGen(),
		preAllocSalesOrderIDGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_16_CancelPreAllocation_ClearsFields tests that
// cancelling pre-allocation clears the sales order link fields
// Validates: Requirement 6.3.11, 6.3.12
func TestProperty_16_CancelPreAllocation_ClearsFields(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	properties.Property("Cancel pre-allocation clears sales order link fields", prop.ForAll(
		func(boxCode string, productID uint64, quantity int, salesOrderID uint64) bool {
			system := NewMockPreAllocationSystem()

			// Create product
			system.CreateProduct(productID, "PRD"+padLeft(int(productID), 4), "Product "+padLeft(int(productID), 4))

			// Create sales order
			itemID := salesOrderID*1000 + 1
			items := []MockPreAllocSalesOrderItem{
				{ID: itemID, ProductID: productID, Quantity: quantity * 2},
			}
			system.CreateSalesOrder(salesOrderID, items)

			// Create and pre-allocate box code
			system.CreateNormalBoxCode(boxCode, productID, quantity)
			preAllocResult := system.SetPreAllocation(boxCode, salesOrderID, itemID)
			if !preAllocResult.Success {
				return false
			}

			// Verify pre-allocation was set
			box := system.GetBoxCode(boxCode)
			if !box.IsPreAllocated || box.SalesOrderID == nil || box.SalesOrderItemID == nil {
				return false
			}

			// Cancel pre-allocation
			cancelResult := system.CancelPreAllocation(boxCode)
			if !cancelResult.Success {
				return false
			}

			// Verify: All pre-allocation fields are cleared
			box = system.GetBoxCode(boxCode)
			return !box.IsPreAllocated &&
				box.SalesOrderID == nil &&
				box.SalesOrderItemID == nil
		},
		preAllocBoxCodeGen(),
		preAllocProductIDGen(),
		preAllocQuantityGen(),
		preAllocSalesOrderIDGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_16_CancelPreAllocation_OnlyUnshippedAllowed tests that
// pre-allocation can only be cancelled for unshipped box codes
// Validates: Requirement 6.3.11
func TestProperty_16_CancelPreAllocation_OnlyUnshippedAllowed(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	properties.Property("Cancel pre-allocation rejected for shipped box codes", prop.ForAll(
		func(boxCode string, productID uint64, quantity int, salesOrderID uint64) bool {
			system := NewMockPreAllocationSystem()

			// Create product
			system.CreateProduct(productID, "PRD"+padLeft(int(productID), 4), "Product "+padLeft(int(productID), 4))

			// Create sales order
			itemID := salesOrderID*1000 + 1
			items := []MockPreAllocSalesOrderItem{
				{ID: itemID, ProductID: productID, Quantity: quantity * 2},
			}
			system.CreateSalesOrder(salesOrderID, items)

			// Create and pre-allocate box code
			system.CreateNormalBoxCode(boxCode, productID, quantity)
			preAllocResult := system.SetPreAllocation(boxCode, salesOrderID, itemID)
			if !preAllocResult.Success {
				return false
			}

			// Simulate box code being shipped (picked)
			box := system.GetBoxCode(boxCode)
			box.Status = model.BoxCodeStatusPicked

			// Attempt to cancel pre-allocation - should fail
			cancelResult := system.CancelPreAllocation(boxCode)

			// Should fail with shipped error
			return !cancelResult.Success && cancelResult.ErrorMessage == "箱码已出库，无法取消预分配"
		},
		preAllocBoxCodeGen(),
		preAllocProductIDGen(),
		preAllocQuantityGen(),
		preAllocSalesOrderIDGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_16_CancelPreAllocation_UnshippedSucceeds tests that
// pre-allocation can be cancelled for unshipped box codes
// Validates: Requirement 6.3.11, 6.3.12
func TestProperty_16_CancelPreAllocation_UnshippedSucceeds(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	properties.Property("Cancel pre-allocation succeeds for unshipped box codes", prop.ForAll(
		func(boxCode string, productID uint64, quantity int, salesOrderID uint64) bool {
			system := NewMockPreAllocationSystem()

			// Create product
			system.CreateProduct(productID, "PRD"+padLeft(int(productID), 4), "Product "+padLeft(int(productID), 4))

			// Create sales order
			itemID := salesOrderID*1000 + 1
			items := []MockPreAllocSalesOrderItem{
				{ID: itemID, ProductID: productID, Quantity: quantity * 2},
			}
			system.CreateSalesOrder(salesOrderID, items)

			// Create and pre-allocate box code
			system.CreateNormalBoxCode(boxCode, productID, quantity)
			preAllocResult := system.SetPreAllocation(boxCode, salesOrderID, itemID)
			if !preAllocResult.Success {
				return false
			}

			// Box code is still pending_inbound (not shipped)
			box := system.GetBoxCode(boxCode)
			if box.Status != model.BoxCodeStatusPendingInbound {
				return false
			}

			// Cancel pre-allocation - should succeed
			cancelResult := system.CancelPreAllocation(boxCode)

			return cancelResult.Success
		},
		preAllocBoxCodeGen(),
		preAllocProductIDGen(),
		preAllocQuantityGen(),
		preAllocSalesOrderIDGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_16_PreAllocation_RejectsInvalidSalesOrder tests that
// pre-allocation rejects invalid sales order IDs
// Validates: Requirement 6.3.3
func TestProperty_16_PreAllocation_RejectsInvalidSalesOrder(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	properties.Property("Pre-allocation rejects invalid sales order", prop.ForAll(
		func(boxCode string, productID uint64, quantity int, salesOrderID, invalidSalesOrderID uint64) bool {
			// Ensure IDs are different
			if salesOrderID == invalidSalesOrderID {
				invalidSalesOrderID = salesOrderID + 1
			}

			system := NewMockPreAllocationSystem()

			// Create product
			system.CreateProduct(productID, "PRD"+padLeft(int(productID), 4), "Product "+padLeft(int(productID), 4))

			// Create sales order (but we'll use a different ID)
			itemID := salesOrderID*1000 + 1
			items := []MockPreAllocSalesOrderItem{
				{ID: itemID, ProductID: productID, Quantity: quantity * 2},
			}
			system.CreateSalesOrder(salesOrderID, items)

			// Create box code
			system.CreateNormalBoxCode(boxCode, productID, quantity)

			// Attempt pre-allocation with non-existent sales order ID
			result := system.SetPreAllocation(boxCode, invalidSalesOrderID, itemID)

			// Should fail
			return !result.Success && result.ErrorMessage == "销售订单不存在"
		},
		preAllocBoxCodeGen(),
		preAllocProductIDGen(),
		preAllocQuantityGen(),
		preAllocSalesOrderIDGen(),
		preAllocSalesOrderIDGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_16_PreAllocation_RejectsInvalidSalesOrderItem tests that
// pre-allocation rejects invalid sales order item IDs
// Validates: Requirement 6.3.2
func TestProperty_16_PreAllocation_RejectsInvalidSalesOrderItem(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	properties.Property("Pre-allocation rejects invalid sales order item", prop.ForAll(
		func(boxCode string, productID uint64, quantity int, salesOrderID uint64) bool {
			system := NewMockPreAllocationSystem()

			// Create product
			system.CreateProduct(productID, "PRD"+padLeft(int(productID), 4), "Product "+padLeft(int(productID), 4))

			// Create sales order
			itemID := salesOrderID*1000 + 1
			items := []MockPreAllocSalesOrderItem{
				{ID: itemID, ProductID: productID, Quantity: quantity * 2},
			}
			system.CreateSalesOrder(salesOrderID, items)

			// Create box code
			system.CreateNormalBoxCode(boxCode, productID, quantity)

			// Attempt pre-allocation with non-existent item ID
			invalidItemID := itemID + 999
			result := system.SetPreAllocation(boxCode, salesOrderID, invalidItemID)

			// Should fail
			return !result.Success && result.ErrorMessage == "销售订单明细不存在"
		},
		preAllocBoxCodeGen(),
		preAllocProductIDGen(),
		preAllocQuantityGen(),
		preAllocSalesOrderIDGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_16_PreAllocation_ItemMustBelongToOrder tests that
// the sales order item must belong to the specified sales order
// Validates: Requirement 6.3.2
func TestProperty_16_PreAllocation_ItemMustBelongToOrder(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	properties.Property("Pre-allocation rejects item not belonging to order", prop.ForAll(
		func(boxCode string, productID uint64, quantity int, salesOrderID1, salesOrderID2 uint64) bool {
			// Ensure order IDs are different
			if salesOrderID1 == salesOrderID2 {
				salesOrderID2 = salesOrderID1 + 1
			}

			system := NewMockPreAllocationSystem()

			// Create product
			system.CreateProduct(productID, "PRD"+padLeft(int(productID), 4), "Product "+padLeft(int(productID), 4))

			// Create two sales orders
			itemID1 := salesOrderID1*1000 + 1
			items1 := []MockPreAllocSalesOrderItem{
				{ID: itemID1, ProductID: productID, Quantity: quantity * 2},
			}
			system.CreateSalesOrder(salesOrderID1, items1)

			itemID2 := salesOrderID2*1000 + 1
			items2 := []MockPreAllocSalesOrderItem{
				{ID: itemID2, ProductID: productID, Quantity: quantity * 2},
			}
			system.CreateSalesOrder(salesOrderID2, items2)

			// Create box code
			system.CreateNormalBoxCode(boxCode, productID, quantity)

			// Attempt pre-allocation with item from different order
			result := system.SetPreAllocation(boxCode, salesOrderID1, itemID2)

			// Should fail because item belongs to order 2, not order 1
			return !result.Success && result.ErrorMessage == "销售订单明细不属于该销售订单"
		},
		preAllocBoxCodeGen(),
		preAllocProductIDGen(),
		preAllocQuantityGen(),
		preAllocSalesOrderIDGen(),
		preAllocSalesOrderIDGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_16_PreAllocation_StateConstraintConsistency tests the overall
// consistency of pre-allocation state constraints
func TestProperty_16_PreAllocation_StateConstraintConsistency(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	properties.Property("Pre-allocation state constraints are consistent", prop.ForAll(
		func(boxCode string, productID uint64, quantity int, salesOrderID uint64) bool {
			system := NewMockPreAllocationSystem()

			// Create product
			system.CreateProduct(productID, "PRD"+padLeft(int(productID), 4), "Product "+padLeft(int(productID), 4))

			// Create sales order with matching product
			itemID := salesOrderID*1000 + 1
			items := []MockPreAllocSalesOrderItem{
				{ID: itemID, ProductID: productID, Quantity: quantity * 2},
			}
			system.CreateSalesOrder(salesOrderID, items)

			// Create normal box code
			system.CreateNormalBoxCode(boxCode, productID, quantity)

			// Initial state: not pre-allocated
			box := system.GetBoxCode(boxCode)
			if box.IsPreAllocated || box.SalesOrderID != nil || box.SalesOrderItemID != nil {
				return false
			}

			// Set pre-allocation
			preAllocResult := system.SetPreAllocation(boxCode, salesOrderID, itemID)
			if !preAllocResult.Success {
				return false
			}

			// After pre-allocation: all fields must be set correctly
			box = system.GetBoxCode(boxCode)
			if !box.IsPreAllocated {
				return false
			}
			if box.SalesOrderID == nil || *box.SalesOrderID != salesOrderID {
				return false
			}
			if box.SalesOrderItemID == nil || *box.SalesOrderItemID != itemID {
				return false
			}

			// Product must match
			item := system.GetSalesOrderItem(itemID)
			if box.ProductID != item.ProductID {
				return false
			}

			// Cancel pre-allocation
			cancelResult := system.CancelPreAllocation(boxCode)
			if !cancelResult.Success {
				return false
			}

			// After cancellation: all fields must be cleared
			box = system.GetBoxCode(boxCode)
			return !box.IsPreAllocated &&
				box.SalesOrderID == nil &&
				box.SalesOrderItemID == nil
		},
		preAllocBoxCodeGen(),
		preAllocProductIDGen(),
		preAllocQuantityGen(),
		preAllocSalesOrderIDGen(),
	))

	properties.TestingRun(t)
}
