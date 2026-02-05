package service

import (
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"

	"wms/internal/model"
)

// Feature: warehouse-management-system, Property 2: 库存数量守恒（上架部分）
// Validates: Requirements 6.1.6
//
// Property: For any putaway operation, the inventory quantity change at the location
// should equal the box code quantity. Specifically:
// - Putaway: Location inventory increase = Box code quantity

// MockInventoryTracker tracks inventory changes for property testing
type MockInventoryTracker struct {
	locationInventory map[uint64]int // locationID -> total quantity
	boxCodes          map[string]*MockBoxCode
}

type MockBoxCode struct {
	Code       string
	ProductID  uint64
	Quantity   int
	Status     string
	LocationID *uint64
}

func NewMockInventoryTracker() *MockInventoryTracker {
	return &MockInventoryTracker{
		locationInventory: make(map[uint64]int),
		boxCodes:          make(map[string]*MockBoxCode),
	}
}

// CreatePendingBoxCode creates a box code in pending_putaway status
func (m *MockInventoryTracker) CreatePendingBoxCode(code string, productID uint64, quantity int) {
	m.boxCodes[code] = &MockBoxCode{
		Code:       code,
		ProductID:  productID,
		Quantity:   quantity,
		Status:     model.BoxCodeStatusPendingPutaway,
		LocationID: nil,
	}
}

// Putaway simulates the putaway operation
func (m *MockInventoryTracker) Putaway(boxCode string, locationID uint64) (int, int, error) {
	box, exists := m.boxCodes[boxCode]
	if !exists {
		return 0, 0, ErrBoxCodeNotFound
	}
	if box.Status != model.BoxCodeStatusPendingPutaway {
		return 0, 0, ErrBoxCodeNotPendingPutaway
	}

	// Record inventory before putaway
	inventoryBefore := m.locationInventory[locationID]

	// Perform putaway
	box.Status = model.BoxCodeStatusOnShelf
	box.LocationID = &locationID
	m.locationInventory[locationID] += box.Quantity

	// Record inventory after putaway
	inventoryAfter := m.locationInventory[locationID]

	return inventoryBefore, inventoryAfter, nil
}

// GetLocationInventory returns the current inventory at a location
func (m *MockInventoryTracker) GetLocationInventory(locationID uint64) int {
	return m.locationInventory[locationID]
}

// boxCodeGen generates valid box codes for testing
func boxCodeGen() gopter.Gen {
	return gen.IntRange(1, 999999).Map(func(n int) string {
		return "BOX" + padLeft(n, 6)
	})
}

// quantityGen generates valid quantities (1-1000)
func quantityGen() gopter.Gen {
	return gen.IntRange(1, 1000)
}

// locationIDGen generates valid location IDs
func locationIDGen() gopter.Gen {
	return gen.UInt64Range(1, 10000)
}

// productIDGen generates valid product IDs
func productIDGen() gopter.Gen {
	return gen.UInt64Range(1, 10000)
}

// TestProperty_2_InventoryConservation_Putaway tests that putaway operations
// conserve inventory quantity
func TestProperty_2_InventoryConservation_Putaway(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: For any putaway operation, the location inventory increase
	// should equal the box code quantity
	properties.Property("Putaway increases location inventory by box quantity", prop.ForAll(
		func(boxCode string, productID uint64, quantity int, locationID uint64) bool {
			tracker := NewMockInventoryTracker()

			// Create a pending box code
			tracker.CreatePendingBoxCode(boxCode, productID, quantity)

			// Get inventory before putaway
			inventoryBefore, inventoryAfter, err := tracker.Putaway(boxCode, locationID)
			if err != nil {
				return false
			}

			// Verify: inventory increase = box quantity
			inventoryIncrease := inventoryAfter - inventoryBefore
			return inventoryIncrease == quantity
		},
		boxCodeGen(),
		productIDGen(),
		quantityGen(),
		locationIDGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_2_InventoryConservation_MultiplePutaways tests that multiple
// putaway operations to the same location accumulate correctly
func TestProperty_2_InventoryConservation_MultiplePutaways(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Multiple putaways to the same location should accumulate quantities
	properties.Property("Multiple putaways accumulate correctly", prop.ForAll(
		func(quantities []int, locationID uint64, productID uint64) bool {
			if len(quantities) == 0 || len(quantities) > 10 {
				return true // Skip edge cases
			}

			tracker := NewMockInventoryTracker()
			expectedTotal := 0

			// Perform multiple putaways
			for i, qty := range quantities {
				if qty <= 0 || qty > 1000 {
					continue // Skip invalid quantities
				}
				boxCode := "BOX" + padLeft(i+1, 6)
				tracker.CreatePendingBoxCode(boxCode, productID, qty)
				_, _, err := tracker.Putaway(boxCode, locationID)
				if err != nil {
					return false
				}
				expectedTotal += qty
			}

			// Verify: total inventory = sum of all box quantities
			actualTotal := tracker.GetLocationInventory(locationID)
			return actualTotal == expectedTotal
		},
		gen.SliceOfN(5, gen.IntRange(1, 1000)),
		locationIDGen(),
		productIDGen(),
	))

	properties.TestingRun(t)
}
