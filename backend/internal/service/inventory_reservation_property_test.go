package service

import (
	"reflect"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"

	"wms/internal/model"
)

// Feature: inventory-reservation, Property 1: 库存信息计算正确性
// **Validates: Requirements 1.1, 1.2, 1.3, 1.4, 1.5**
//
// For any 销售订单明细，查询返回的库存占用信息应满足：
// - 占用库存数量等于该明细在inventory_reservations表中的reserved_quantity
// - 实际库存数量等于该产品所有非预分配的on_shelf状态箱码的quantity之和
// - 待生产数量等于max(0, 订单数量 - 占用库存 - 已出库数量)

// TestProperty_1_PendingProductionCalculation tests that pending production is calculated correctly
// **Validates: Requirements 1.3, 1.4**
func TestProperty_1_PendingProductionCalculation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: pending = max(0, orderQty - reservedQty - shippedQty)
	properties.Property("Pending production equals max(0, orderQty - reservedQty - shippedQty)", prop.ForAll(
		func(orderQty, reservedQty, shippedQty int) bool {
			pending := CalculatePendingProductionForTest(orderQty, reservedQty, shippedQty)

			expected := orderQty - reservedQty - shippedQty
			if expected < 0 {
				expected = 0
			}

			return pending == expected
		},
		gen.IntRange(0, 10000), // orderQty
		gen.IntRange(0, 10000), // reservedQty
		gen.IntRange(0, 10000), // shippedQty
	))

	properties.TestingRun(t)
}

// TestProperty_1_PendingProductionNonNegative tests that pending production is never negative
// **Validates: Requirements 1.4**
func TestProperty_1_PendingProductionNonNegative(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: pending production is always >= 0
	properties.Property("Pending production is never negative", prop.ForAll(
		func(orderQty, reservedQty, shippedQty int) bool {
			pending := CalculatePendingProductionForTest(orderQty, reservedQty, shippedQty)
			return pending >= 0
		},
		gen.IntRange(0, 10000),
		gen.IntRange(0, 10000),
		gen.IntRange(0, 10000),
	))

	properties.TestingRun(t)
}

// TestProperty_1_ReservationInfoConsistency tests that reservation info fields are consistent
// **Validates: Requirements 1.1, 1.2, 1.3**
func TestProperty_1_ReservationInfoConsistency(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: ReservationInfo fields are internally consistent
	properties.Property("ReservationInfo fields are consistent", prop.ForAll(
		func(orderQty, reservedQty, availableStock, shippedQty int) bool {
			info := CalculateReservationInfoForTest(orderQty, reservedQty, availableStock, shippedQty)

			// Verify all fields are set correctly
			if info.OrderQuantity != orderQty {
				return false
			}
			if info.ReservedQuantity != reservedQty {
				return false
			}
			if info.AvailableStock != availableStock {
				return false
			}
			if info.ShippedQuantity != shippedQty {
				return false
			}

			// Verify pending production calculation
			expectedPending := orderQty - reservedQty - shippedQty
			if expectedPending < 0 {
				expectedPending = 0
			}
			if info.PendingProduction != expectedPending {
				return false
			}

			return true
		},
		gen.IntRange(0, 10000),
		gen.IntRange(0, 10000),
		gen.IntRange(0, 10000),
		gen.IntRange(0, 10000),
	))

	properties.TestingRun(t)
}

// TestProperty_1_GeneralPoolQuantityCalculation tests that general pool quantity is calculated correctly
// **Validates: Requirements 1.5**
func TestProperty_1_GeneralPoolQuantityCalculation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Generator for box codes
	boxCodeGen := func() gopter.Gen {
		return gen.Struct(reflect.TypeOf(TestableBoxCode{}), map[string]gopter.Gen{
			"ProductID":      gen.UInt64Range(1, 10),
			"Quantity":       gen.IntRange(-10, 100),
			"Status":         gen.OneConstOf(model.BoxCodeStatusOnShelf, model.BoxCodeStatusPendingInbound, model.BoxCodeStatusPicked),
			"IsPreAllocated": gen.Bool(),
			"IsFrozen":       gen.Bool(),
			"QualityStatus":  gen.OneConstOf(model.QualityStatusGood, model.QualityStatusDefective, model.QualityStatusPendingCheck),
		})
	}

	// Property: General pool only includes valid box codes
	properties.Property("General pool only includes on_shelf, non-pre-allocated, not frozen, good quality box codes", prop.ForAll(
		func(boxCodes []TestableBoxCode, productID uint64) bool {
			calculatedTotal := CalculateGeneralPoolQuantityForTest(boxCodes, productID)

			// Manually calculate expected total
			expectedTotal := 0
			for _, bc := range boxCodes {
				if bc.ProductID != productID {
					continue
				}
				if bc.Status != model.BoxCodeStatusOnShelf {
					continue
				}
				if bc.IsPreAllocated {
					continue
				}
				if bc.IsFrozen {
					continue
				}
				if bc.QualityStatus != model.QualityStatusGood {
					continue
				}
				if bc.Quantity <= 0 {
					continue
				}
				expectedTotal += bc.Quantity
			}

			return calculatedTotal == expectedTotal
		},
		gen.SliceOfN(10, boxCodeGen()),
		gen.UInt64Range(1, 10),
	))

	properties.TestingRun(t)
}

// TestProperty_1_GeneralPoolExcludesPreAllocated tests that pre-allocated box codes are excluded
// **Validates: Requirements 1.5**
func TestProperty_1_GeneralPoolExcludesPreAllocated(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Pre-allocated box codes are never included in general pool
	properties.Property("Pre-allocated box codes are excluded from general pool", prop.ForAll(
		func(quantity int, productID uint64) bool {
			// Create a single pre-allocated box code
			boxCodes := []TestableBoxCode{
				{
					ProductID:      productID,
					Quantity:       quantity,
					Status:         model.BoxCodeStatusOnShelf,
					IsPreAllocated: true,
					IsFrozen:       false,
					QualityStatus:  model.QualityStatusGood,
				},
			}

			total := CalculateGeneralPoolQuantityForTest(boxCodes, productID)
			return total == 0 // Pre-allocated should not be counted
		},
		gen.IntRange(1, 1000),
		gen.UInt64Range(1, 100),
	))

	properties.TestingRun(t)
}

// TestProperty_1_GeneralPoolExcludesNonOnShelf tests that non-on_shelf box codes are excluded
// **Validates: Requirements 1.5**
func TestProperty_1_GeneralPoolExcludesNonOnShelf(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Non-on_shelf box codes are never included in general pool
	properties.Property("Non-on_shelf box codes are excluded from general pool", prop.ForAll(
		func(quantity int, productID uint64, status string) bool {
			if status == model.BoxCodeStatusOnShelf {
				return true // Skip on_shelf status
			}

			boxCodes := []TestableBoxCode{
				{
					ProductID:      productID,
					Quantity:       quantity,
					Status:         status,
					IsPreAllocated: false,
					IsFrozen:       false,
					QualityStatus:  model.QualityStatusGood,
				},
			}

			total := CalculateGeneralPoolQuantityForTest(boxCodes, productID)
			return total == 0 // Non-on_shelf should not be counted
		},
		gen.IntRange(1, 1000),
		gen.UInt64Range(1, 100),
		gen.OneConstOf(model.BoxCodeStatusPendingInbound, model.BoxCodeStatusPicked),
	))

	properties.TestingRun(t)
}

// Feature: inventory-reservation, Property 2: 交期优先级排序
// **Validates: Requirements 2.1, 2.2, 2.3**
//
// For any 一组需要占用同一产品库存的订单明细，库存分配顺序应满足：
// - 交期早的订单明细优先于交期晚的
// - 交期相同时，创建时间早的优先
// - 无交期的订单明细排在所有有交期的订单之后

// TestProperty_2_DeliveryPrioritySorting_EarlierDateFirst tests that items with earlier delivery dates come first
// **Validates: Requirements 2.1**
func TestProperty_2_DeliveryPrioritySorting_EarlierDateFirst(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: After sorting, items with earlier delivery dates come before items with later dates
	properties.Property("Earlier delivery dates come first", prop.ForAll(
		func(dayOffset1, dayOffset2 int) bool {
			baseDate := time.Now()
			date1 := baseDate.AddDate(0, 0, dayOffset1)
			date2 := baseDate.AddDate(0, 0, dayOffset2)

			items := []model.SalesOrderItemWithReservation{
				{
					SalesOrderItem: model.SalesOrderItem{
						ID:           1,
						DeliveryDate: &date1,
						CreatedAt:    baseDate,
					},
				},
				{
					SalesOrderItem: model.SalesOrderItem{
						ID:           2,
						DeliveryDate: &date2,
						CreatedAt:    baseDate,
					},
				},
			}

			SortItemsByDeliveryPriorityForTest(items)

			// After sorting, the item with earlier date should come first
			if date1.Before(date2) {
				return items[0].ID == 1 && items[1].ID == 2
			} else if date2.Before(date1) {
				return items[0].ID == 2 && items[1].ID == 1
			}
			// Same date - order by creation time (both same, so order preserved)
			return true
		},
		gen.IntRange(-365, 365),
		gen.IntRange(-365, 365),
	))

	properties.TestingRun(t)
}

// TestProperty_2_DeliveryPrioritySorting_SameDateByCreationTime tests that items with same delivery date are sorted by creation time
// **Validates: Requirements 2.2**
func TestProperty_2_DeliveryPrioritySorting_SameDateByCreationTime(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Items with same delivery date are sorted by creation time
	properties.Property("Same delivery date sorted by creation time", prop.ForAll(
		func(hourOffset1, hourOffset2 int) bool {
			deliveryDate := time.Now().AddDate(0, 0, 30)
			baseTime := time.Now()
			createdAt1 := baseTime.Add(time.Duration(hourOffset1) * time.Hour)
			createdAt2 := baseTime.Add(time.Duration(hourOffset2) * time.Hour)

			items := []model.SalesOrderItemWithReservation{
				{
					SalesOrderItem: model.SalesOrderItem{
						ID:           1,
						DeliveryDate: &deliveryDate,
						CreatedAt:    createdAt1,
					},
				},
				{
					SalesOrderItem: model.SalesOrderItem{
						ID:           2,
						DeliveryDate: &deliveryDate,
						CreatedAt:    createdAt2,
					},
				},
			}

			SortItemsByDeliveryPriorityForTest(items)

			// After sorting, the item created earlier should come first
			if createdAt1.Before(createdAt2) {
				return items[0].ID == 1 && items[1].ID == 2
			} else if createdAt2.Before(createdAt1) {
				return items[0].ID == 2 && items[1].ID == 1
			}
			// Same creation time - order preserved
			return true
		},
		gen.IntRange(-100, 100),
		gen.IntRange(-100, 100),
	))

	properties.TestingRun(t)
}

// TestProperty_2_DeliveryPrioritySorting_NullDateLast tests that items without delivery date come last
// **Validates: Requirements 2.3**
func TestProperty_2_DeliveryPrioritySorting_NullDateLast(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Items without delivery date always come after items with delivery date
	properties.Property("Null delivery dates come last", prop.ForAll(
		func(dayOffset int) bool {
			deliveryDate := time.Now().AddDate(0, 0, dayOffset)
			baseTime := time.Now()

			items := []model.SalesOrderItemWithReservation{
				{
					SalesOrderItem: model.SalesOrderItem{
						ID:           1,
						DeliveryDate: nil, // No delivery date
						CreatedAt:    baseTime,
					},
				},
				{
					SalesOrderItem: model.SalesOrderItem{
						ID:           2,
						DeliveryDate: &deliveryDate,           // Has delivery date
						CreatedAt:    baseTime.Add(time.Hour), // Created later
					},
				},
			}

			SortItemsByDeliveryPriorityForTest(items)

			// Item with delivery date should come first, regardless of creation time
			return items[0].ID == 2 && items[1].ID == 1
		},
		gen.IntRange(-365, 365),
	))

	properties.TestingRun(t)
}

// TestProperty_2_DeliveryPrioritySorting_NullDatesOrderedByCreationTime tests that items without delivery date are sorted by creation time
// **Validates: Requirements 2.3**
func TestProperty_2_DeliveryPrioritySorting_NullDatesOrderedByCreationTime(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Items without delivery date are sorted by creation time among themselves
	properties.Property("Null delivery dates sorted by creation time", prop.ForAll(
		func(hourOffset1, hourOffset2 int) bool {
			baseTime := time.Now()
			createdAt1 := baseTime.Add(time.Duration(hourOffset1) * time.Hour)
			createdAt2 := baseTime.Add(time.Duration(hourOffset2) * time.Hour)

			items := []model.SalesOrderItemWithReservation{
				{
					SalesOrderItem: model.SalesOrderItem{
						ID:           1,
						DeliveryDate: nil,
						CreatedAt:    createdAt1,
					},
				},
				{
					SalesOrderItem: model.SalesOrderItem{
						ID:           2,
						DeliveryDate: nil,
						CreatedAt:    createdAt2,
					},
				},
			}

			SortItemsByDeliveryPriorityForTest(items)

			// After sorting, the item created earlier should come first
			if createdAt1.Before(createdAt2) {
				return items[0].ID == 1 && items[1].ID == 2
			} else if createdAt2.Before(createdAt1) {
				return items[0].ID == 2 && items[1].ID == 1
			}
			// Same creation time - order preserved
			return true
		},
		gen.IntRange(-100, 100),
		gen.IntRange(-100, 100),
	))

	properties.TestingRun(t)
}

// TestProperty_2_DeliveryPrioritySorting_MixedItems tests sorting with a mix of items with and without delivery dates
// **Validates: Requirements 2.1, 2.2, 2.3**
func TestProperty_2_DeliveryPrioritySorting_MixedItems(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: After sorting, all items with delivery dates come before items without
	properties.Property("Items with dates come before items without dates", prop.ForAll(
		func(numWithDate, numWithoutDate int) bool {
			if numWithDate == 0 && numWithoutDate == 0 {
				return true
			}

			items := make([]model.SalesOrderItemWithReservation, 0, numWithDate+numWithoutDate)
			baseTime := time.Now()

			// Add items with delivery dates
			for i := 0; i < numWithDate; i++ {
				date := baseTime.AddDate(0, 0, i+1)
				items = append(items, model.SalesOrderItemWithReservation{
					SalesOrderItem: model.SalesOrderItem{
						ID:           uint64(i + 1),
						DeliveryDate: &date,
						CreatedAt:    baseTime.Add(time.Duration(i) * time.Hour),
					},
				})
			}

			// Add items without delivery dates
			for i := 0; i < numWithoutDate; i++ {
				items = append(items, model.SalesOrderItemWithReservation{
					SalesOrderItem: model.SalesOrderItem{
						ID:           uint64(numWithDate + i + 1),
						DeliveryDate: nil,
						CreatedAt:    baseTime.Add(time.Duration(i) * time.Hour),
					},
				})
			}

			SortItemsByDeliveryPriorityForTest(items)

			// Verify: all items with dates come before items without dates
			foundNullDate := false
			for _, item := range items {
				if item.DeliveryDate == nil {
					foundNullDate = true
				} else if foundNullDate {
					// Found an item with date after an item without date - invalid
					return false
				}
			}

			return true
		},
		gen.IntRange(0, 10),
		gen.IntRange(0, 10),
	))

	properties.TestingRun(t)
}

// TestProperty_2_DeliveryPrioritySorting_Stability tests that sorting is stable for equal elements
// **Validates: Requirements 2.1, 2.2, 2.3**
func TestProperty_2_DeliveryPrioritySorting_Stability(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Sorting maintains relative order for items with same priority
	properties.Property("Sorting is deterministic", prop.ForAll(
		func(seed int64) bool {
			baseTime := time.Now()
			date1 := baseTime.AddDate(0, 0, 10)
			date2 := baseTime.AddDate(0, 0, 20)

			// Create items in specific order
			items1 := []model.SalesOrderItemWithReservation{
				{SalesOrderItem: model.SalesOrderItem{ID: 1, DeliveryDate: &date2, CreatedAt: baseTime}},
				{SalesOrderItem: model.SalesOrderItem{ID: 2, DeliveryDate: &date1, CreatedAt: baseTime}},
				{SalesOrderItem: model.SalesOrderItem{ID: 3, DeliveryDate: nil, CreatedAt: baseTime}},
			}

			items2 := []model.SalesOrderItemWithReservation{
				{SalesOrderItem: model.SalesOrderItem{ID: 1, DeliveryDate: &date2, CreatedAt: baseTime}},
				{SalesOrderItem: model.SalesOrderItem{ID: 2, DeliveryDate: &date1, CreatedAt: baseTime}},
				{SalesOrderItem: model.SalesOrderItem{ID: 3, DeliveryDate: nil, CreatedAt: baseTime}},
			}

			SortItemsByDeliveryPriorityForTest(items1)
			SortItemsByDeliveryPriorityForTest(items2)

			// Both should produce the same order
			for i := range items1 {
				if items1[i].ID != items2[i].ID {
					return false
				}
			}

			// Expected order: date1 (ID=2), date2 (ID=1), nil (ID=3)
			return items1[0].ID == 2 && items1[1].ID == 1 && items1[2].ID == 3
		},
		gen.Int64(),
	))

	properties.TestingRun(t)
}

// Feature: inventory-reservation, Property 3: 占用不超过可用库存（不变量）
// **Validates: Requirements 2.4, 7.3**
//
// For any 产品，所有订单明细对该产品的占用数量之和不应超过该产品的通用库存池数量。

// TestProperty_3_TotalAllocationNeverExceedsAvailableStock tests that total allocation never exceeds available stock
// **Validates: Requirements 2.4, 7.3**
func TestProperty_3_TotalAllocationNeverExceedsAvailableStock(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Sum of all allocations <= available stock
	properties.Property("Total allocation never exceeds available stock", prop.ForAll(
		func(numItems int, availableStock int, quantities []int) bool {
			if numItems == 0 || len(quantities) == 0 {
				return true
			}

			// Create items with the given quantities
			baseTime := time.Now()
			items := make([]model.SalesOrderItemWithReservation, 0, numItems)
			for i := 0; i < numItems && i < len(quantities); i++ {
				deliveryDate := baseTime.AddDate(0, 0, i+1)
				items = append(items, model.SalesOrderItemWithReservation{
					SalesOrderItem: model.SalesOrderItem{
						ID:              uint64(i + 1),
						ProductID:       1,
						Quantity:        quantities[i],
						ShippedQuantity: 0,
						DeliveryDate:    &deliveryDate,
						CreatedAt:       baseTime.Add(time.Duration(i) * time.Hour),
					},
					ReservedQuantity: 0,
				})
			}

			results := AllocateInventoryForTest(items, availableStock)

			// Calculate total allocation
			totalAllocated := 0
			for _, r := range results {
				totalAllocated += r.AllocatedQty
			}

			// Invariant: total allocation must not exceed available stock
			return totalAllocated <= availableStock
		},
		gen.IntRange(1, 20),
		gen.IntRange(0, 10000),
		gen.SliceOfN(20, gen.IntRange(0, 1000)),
	))

	properties.TestingRun(t)
}

// TestProperty_3_AllocationNeverNegative tests that individual allocations are never negative
// **Validates: Requirements 2.4, 7.3**
func TestProperty_3_AllocationNeverNegative(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Each allocation is >= 0
	properties.Property("Individual allocations are never negative", prop.ForAll(
		func(numItems int, availableStock int, quantities []int) bool {
			if numItems == 0 || len(quantities) == 0 {
				return true
			}

			baseTime := time.Now()
			items := make([]model.SalesOrderItemWithReservation, 0, numItems)
			for i := 0; i < numItems && i < len(quantities); i++ {
				deliveryDate := baseTime.AddDate(0, 0, i+1)
				items = append(items, model.SalesOrderItemWithReservation{
					SalesOrderItem: model.SalesOrderItem{
						ID:              uint64(i + 1),
						ProductID:       1,
						Quantity:        quantities[i],
						ShippedQuantity: 0,
						DeliveryDate:    &deliveryDate,
						CreatedAt:       baseTime.Add(time.Duration(i) * time.Hour),
					},
					ReservedQuantity: 0,
				})
			}

			results := AllocateInventoryForTest(items, availableStock)

			// Check each allocation is non-negative
			for _, r := range results {
				if r.AllocatedQty < 0 {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 20),
		gen.IntRange(0, 10000),
		gen.SliceOfN(20, gen.IntRange(0, 1000)),
	))

	properties.TestingRun(t)
}

// TestProperty_3_ZeroStockMeansZeroAllocation tests that zero available stock results in zero allocation
// **Validates: Requirements 2.4, 7.3**
func TestProperty_3_ZeroStockMeansZeroAllocation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: When available stock is 0, all allocations are 0
	properties.Property("Zero stock means zero allocation", prop.ForAll(
		func(numItems int, quantities []int) bool {
			if numItems == 0 || len(quantities) == 0 {
				return true
			}

			baseTime := time.Now()
			items := make([]model.SalesOrderItemWithReservation, 0, numItems)
			for i := 0; i < numItems && i < len(quantities); i++ {
				deliveryDate := baseTime.AddDate(0, 0, i+1)
				items = append(items, model.SalesOrderItemWithReservation{
					SalesOrderItem: model.SalesOrderItem{
						ID:              uint64(i + 1),
						ProductID:       1,
						Quantity:        quantities[i],
						ShippedQuantity: 0,
						DeliveryDate:    &deliveryDate,
						CreatedAt:       baseTime.Add(time.Duration(i) * time.Hour),
					},
					ReservedQuantity: 0,
				})
			}

			results := AllocateInventoryForTest(items, 0) // Zero available stock

			// All allocations should be 0
			for _, r := range results {
				if r.AllocatedQty != 0 {
					return false
				}
			}

			return true
		},
		gen.IntRange(1, 20),
		gen.SliceOfN(20, gen.IntRange(1, 1000)),
	))

	properties.TestingRun(t)
}

// Feature: inventory-reservation, Property 4: 库存分配数量正确性
// **Validates: Requirements 3.1, 3.2, 3.3**
//
// For any 新创建的订单明细：
// - 如果可用库存 >= 需求数量，则占用数量 = 需求数量
// - 如果可用库存 < 需求数量，则占用数量 = 可用库存

// TestProperty_4_SufficientStockFullAllocation tests that sufficient stock results in full allocation
// **Validates: Requirements 3.1, 3.2**
func TestProperty_4_SufficientStockFullAllocation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: When available stock >= needed quantity, allocation = needed quantity
	properties.Property("Sufficient stock results in full allocation", prop.ForAll(
		func(neededQty int, extraStock int) bool {
			if neededQty < 0 {
				neededQty = 0
			}
			if extraStock < 0 {
				extraStock = 0
			}

			availableStock := neededQty + extraStock // Ensure sufficient stock

			baseTime := time.Now()
			deliveryDate := baseTime.AddDate(0, 0, 10)
			items := []model.SalesOrderItemWithReservation{
				{
					SalesOrderItem: model.SalesOrderItem{
						ID:              1,
						ProductID:       1,
						Quantity:        neededQty,
						ShippedQuantity: 0,
						DeliveryDate:    &deliveryDate,
						CreatedAt:       baseTime,
					},
					ReservedQuantity: 0,
				},
			}

			results := AllocateInventoryForTest(items, availableStock)

			if len(results) != 1 {
				return false
			}

			// When stock is sufficient, allocation should equal needed quantity
			return results[0].AllocatedQty == neededQty
		},
		gen.IntRange(0, 5000),
		gen.IntRange(0, 5000),
	))

	properties.TestingRun(t)
}

// TestProperty_4_InsufficientStockPartialAllocation tests that insufficient stock results in partial allocation
// **Validates: Requirements 3.3**
func TestProperty_4_InsufficientStockPartialAllocation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: When available stock < needed quantity, allocation = available stock
	properties.Property("Insufficient stock results in partial allocation equal to available stock", prop.ForAll(
		func(availableStock int, extraNeeded int) bool {
			if availableStock < 0 {
				availableStock = 0
			}
			if extraNeeded <= 0 {
				extraNeeded = 1
			}

			neededQty := availableStock + extraNeeded // Ensure insufficient stock

			baseTime := time.Now()
			deliveryDate := baseTime.AddDate(0, 0, 10)
			items := []model.SalesOrderItemWithReservation{
				{
					SalesOrderItem: model.SalesOrderItem{
						ID:              1,
						ProductID:       1,
						Quantity:        neededQty,
						ShippedQuantity: 0,
						DeliveryDate:    &deliveryDate,
						CreatedAt:       baseTime,
					},
					ReservedQuantity: 0,
				},
			}

			results := AllocateInventoryForTest(items, availableStock)

			if len(results) != 1 {
				return false
			}

			// When stock is insufficient, allocation should equal available stock
			return results[0].AllocatedQty == availableStock
		},
		gen.IntRange(0, 5000),
		gen.IntRange(1, 5000),
	))

	properties.TestingRun(t)
}

// TestProperty_4_AllocationNeverExceedsNeeded tests that allocation never exceeds needed quantity
// **Validates: Requirements 3.1, 3.2, 3.3**
func TestProperty_4_AllocationNeverExceedsNeeded(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Allocation is always <= needed quantity (order qty - shipped qty)
	properties.Property("Allocation never exceeds needed quantity", prop.ForAll(
		func(orderQty int, shippedQty int, availableStock int) bool {
			if orderQty < 0 {
				orderQty = 0
			}
			if shippedQty < 0 {
				shippedQty = 0
			}
			if availableStock < 0 {
				availableStock = 0
			}

			baseTime := time.Now()
			deliveryDate := baseTime.AddDate(0, 0, 10)
			items := []model.SalesOrderItemWithReservation{
				{
					SalesOrderItem: model.SalesOrderItem{
						ID:              1,
						ProductID:       1,
						Quantity:        orderQty,
						ShippedQuantity: shippedQty,
						DeliveryDate:    &deliveryDate,
						CreatedAt:       baseTime,
					},
					ReservedQuantity: 0,
				},
			}

			results := AllocateInventoryForTest(items, availableStock)

			if len(results) != 1 {
				return false
			}

			// Calculate needed quantity
			neededQty := orderQty - shippedQty
			if neededQty < 0 {
				neededQty = 0
			}

			// Allocation should never exceed needed quantity
			return results[0].AllocatedQty <= neededQty
		},
		gen.IntRange(0, 5000),
		gen.IntRange(0, 5000),
		gen.IntRange(0, 10000),
	))

	properties.TestingRun(t)
}

// TestProperty_4_AllocationEqualsMinOfStockAndNeeded tests that allocation equals min(available, needed)
// **Validates: Requirements 3.1, 3.2, 3.3**
func TestProperty_4_AllocationEqualsMinOfStockAndNeeded(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Allocation = min(available stock, needed quantity)
	properties.Property("Allocation equals min of available stock and needed quantity", prop.ForAll(
		func(orderQty int, shippedQty int, availableStock int) bool {
			if orderQty < 0 {
				orderQty = 0
			}
			if shippedQty < 0 {
				shippedQty = 0
			}
			if availableStock < 0 {
				availableStock = 0
			}

			baseTime := time.Now()
			deliveryDate := baseTime.AddDate(0, 0, 10)
			items := []model.SalesOrderItemWithReservation{
				{
					SalesOrderItem: model.SalesOrderItem{
						ID:              1,
						ProductID:       1,
						Quantity:        orderQty,
						ShippedQuantity: shippedQty,
						DeliveryDate:    &deliveryDate,
						CreatedAt:       baseTime,
					},
					ReservedQuantity: 0,
				},
			}

			results := AllocateInventoryForTest(items, availableStock)

			if len(results) != 1 {
				return false
			}

			// Calculate needed quantity
			neededQty := orderQty - shippedQty
			if neededQty < 0 {
				neededQty = 0
			}

			// Expected allocation is min(available, needed)
			expectedAllocation := availableStock
			if neededQty < expectedAllocation {
				expectedAllocation = neededQty
			}

			return results[0].AllocatedQty == expectedAllocation
		},
		gen.IntRange(0, 5000),
		gen.IntRange(0, 5000),
		gen.IntRange(0, 10000),
	))

	properties.TestingRun(t)
}

// TestProperty_4_MultipleItemsAllocationCorrectness tests allocation correctness for multiple items
// **Validates: Requirements 3.1, 3.2, 3.3**
func TestProperty_4_MultipleItemsAllocationCorrectness(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: For multiple items, each allocation is correct given remaining stock
	properties.Property("Multiple items allocation follows priority order correctly", prop.ForAll(
		func(numItems int, availableStock int, quantities []int) bool {
			if numItems <= 0 || len(quantities) == 0 {
				return true
			}
			if availableStock < 0 {
				availableStock = 0
			}

			// Create items with different delivery dates (earlier dates = higher priority)
			baseTime := time.Now()
			items := make([]model.SalesOrderItemWithReservation, 0, numItems)
			for i := 0; i < numItems && i < len(quantities); i++ {
				qty := quantities[i]
				if qty < 0 {
					qty = 0
				}
				deliveryDate := baseTime.AddDate(0, 0, i+1) // Later items have later dates
				items = append(items, model.SalesOrderItemWithReservation{
					SalesOrderItem: model.SalesOrderItem{
						ID:              uint64(i + 1),
						ProductID:       1,
						Quantity:        qty,
						ShippedQuantity: 0,
						DeliveryDate:    &deliveryDate,
						CreatedAt:       baseTime.Add(time.Duration(i) * time.Hour),
					},
					ReservedQuantity: 0,
				})
			}

			results := AllocateInventoryForTest(items, availableStock)

			// Verify allocation correctness
			remainingStock := availableStock
			for _, r := range results {
				neededQty := r.RequestedQty
				expectedAllocation := remainingStock
				if neededQty < expectedAllocation {
					expectedAllocation = neededQty
				}

				if r.AllocatedQty != expectedAllocation {
					return false
				}

				remainingStock -= r.AllocatedQty
			}

			return true
		},
		gen.IntRange(1, 10),
		gen.IntRange(0, 5000),
		gen.SliceOfN(10, gen.IntRange(0, 1000)),
	))

	properties.TestingRun(t)
}

// Feature: inventory-reservation, Property 5: 优先级抢占正确性
// **Validates: Requirements 3.4**
//
// For any 新创建的订单明细，如果其交期早于已有订单，系统重新分配后：
// - 新订单应优先获得库存
// - 所有订单的占用总量不变（等于可用库存）
// - 分配顺序符合交期优先级规则

// TestProperty_5_PriorityPreemption_NewOrderWithEarlierDateGetsPriority tests that new orders with earlier delivery dates get priority
// **Validates: Requirements 3.4**
func TestProperty_5_PriorityPreemption_NewOrderWithEarlierDateGetsPriority(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: When a new order has an earlier delivery date than existing orders,
	// it should get priority in allocation
	properties.Property("New order with earlier delivery date gets priority", prop.ForAll(
		func(existingQty int, newQty int, availableStock int) bool {
			if existingQty < 0 {
				existingQty = 0
			}
			if newQty < 0 {
				newQty = 0
			}
			if availableStock < 0 {
				availableStock = 0
			}

			baseTime := time.Now()
			// Existing order has later delivery date
			existingDeliveryDate := baseTime.AddDate(0, 0, 30)
			// New order has earlier delivery date
			newDeliveryDate := baseTime.AddDate(0, 0, 10)

			// Simulate existing order that already has some reservation
			existingReserved := existingQty
			if existingReserved > availableStock {
				existingReserved = availableStock
			}

			// Create items: existing order (later date) + new order (earlier date)
			items := []model.SalesOrderItemWithReservation{
				{
					SalesOrderItem: model.SalesOrderItem{
						ID:              1, // Existing order
						ProductID:       1,
						Quantity:        existingQty,
						ShippedQuantity: 0,
						DeliveryDate:    &existingDeliveryDate,
						CreatedAt:       baseTime,
					},
					ReservedQuantity: existingReserved, // Already has reservation
				},
				{
					SalesOrderItem: model.SalesOrderItem{
						ID:              2, // New order
						ProductID:       1,
						Quantity:        newQty,
						ShippedQuantity: 0,
						DeliveryDate:    &newDeliveryDate,
						CreatedAt:       baseTime.Add(time.Hour), // Created later but has earlier delivery
					},
					ReservedQuantity: 0, // New order has no reservation yet
				},
			}

			results := AllocateInventoryForTest(items, availableStock)

			// Find allocations for each order
			var newOrderAllocation, existingOrderAllocation int
			for _, r := range results {
				if r.ItemID == 2 {
					newOrderAllocation = r.AllocatedQty
				} else if r.ItemID == 1 {
					existingOrderAllocation = r.AllocatedQty
				}
			}

			// New order should get priority - it should get min(newQty, availableStock)
			expectedNewAllocation := newQty
			if expectedNewAllocation > availableStock {
				expectedNewAllocation = availableStock
			}

			// Existing order gets remaining stock
			remainingStock := availableStock - expectedNewAllocation
			expectedExistingAllocation := existingQty
			if expectedExistingAllocation > remainingStock {
				expectedExistingAllocation = remainingStock
			}

			return newOrderAllocation == expectedNewAllocation &&
				existingOrderAllocation == expectedExistingAllocation
		},
		gen.IntRange(0, 1000),
		gen.IntRange(0, 1000),
		gen.IntRange(0, 2000),
	))

	properties.TestingRun(t)
}

// TestProperty_5_PriorityPreemption_TotalAllocationUnchanged tests that total allocation remains unchanged after preemption
// **Validates: Requirements 3.4**
func TestProperty_5_PriorityPreemption_TotalAllocationUnchanged(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: After reallocation with a new order, total allocation should equal
	// min(total needed, available stock)
	properties.Property("Total allocation equals min of total needed and available stock", prop.ForAll(
		func(numExisting int, newQty int, availableStock int, existingQuantities []int) bool {
			if numExisting < 0 || len(existingQuantities) == 0 {
				return true
			}
			if newQty < 0 {
				newQty = 0
			}
			if availableStock < 0 {
				availableStock = 0
			}

			baseTime := time.Now()
			items := make([]model.SalesOrderItemWithReservation, 0, numExisting+1)

			// Add existing orders with later delivery dates
			totalNeeded := 0
			for i := 0; i < numExisting && i < len(existingQuantities); i++ {
				qty := existingQuantities[i]
				if qty < 0 {
					qty = 0
				}
				totalNeeded += qty
				deliveryDate := baseTime.AddDate(0, 0, 20+i) // Later dates
				items = append(items, model.SalesOrderItemWithReservation{
					SalesOrderItem: model.SalesOrderItem{
						ID:              uint64(i + 1),
						ProductID:       1,
						Quantity:        qty,
						ShippedQuantity: 0,
						DeliveryDate:    &deliveryDate,
						CreatedAt:       baseTime.Add(time.Duration(i) * time.Hour),
					},
					ReservedQuantity: 0,
				})
			}

			// Add new order with earlier delivery date
			newDeliveryDate := baseTime.AddDate(0, 0, 5) // Earlier date
			items = append(items, model.SalesOrderItemWithReservation{
				SalesOrderItem: model.SalesOrderItem{
					ID:              uint64(numExisting + 1),
					ProductID:       1,
					Quantity:        newQty,
					ShippedQuantity: 0,
					DeliveryDate:    &newDeliveryDate,
					CreatedAt:       baseTime.Add(time.Duration(numExisting) * time.Hour),
				},
				ReservedQuantity: 0,
			})
			totalNeeded += newQty

			results := AllocateInventoryForTest(items, availableStock)

			// Calculate total allocation
			totalAllocated := 0
			for _, r := range results {
				totalAllocated += r.AllocatedQty
			}

			// Total allocation should equal min(total needed, available stock)
			expectedTotal := totalNeeded
			if expectedTotal > availableStock {
				expectedTotal = availableStock
			}

			return totalAllocated == expectedTotal
		},
		gen.IntRange(1, 5),
		gen.IntRange(0, 1000),
		gen.IntRange(0, 3000),
		gen.SliceOfN(5, gen.IntRange(0, 500)),
	))

	properties.TestingRun(t)
}

// TestProperty_5_PriorityPreemption_AllocationFollowsDeliveryPriority tests that allocation follows delivery date priority
// **Validates: Requirements 3.4**
func TestProperty_5_PriorityPreemption_AllocationFollowsDeliveryPriority(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: After reallocation, items with earlier delivery dates should be
	// fully satisfied before items with later dates (when stock is limited)
	properties.Property("Allocation follows delivery date priority order", prop.ForAll(
		func(numItems int, availableStock int, quantities []int, dayOffsets []int) bool {
			if numItems <= 1 || len(quantities) == 0 || len(dayOffsets) == 0 {
				return true
			}
			if availableStock < 0 {
				availableStock = 0
			}

			baseTime := time.Now()
			items := make([]model.SalesOrderItemWithReservation, 0, numItems)

			for i := 0; i < numItems && i < len(quantities) && i < len(dayOffsets); i++ {
				qty := quantities[i]
				if qty < 0 {
					qty = 0
				}
				dayOffset := dayOffsets[i]
				if dayOffset < 1 {
					dayOffset = 1
				}
				deliveryDate := baseTime.AddDate(0, 0, dayOffset)
				items = append(items, model.SalesOrderItemWithReservation{
					SalesOrderItem: model.SalesOrderItem{
						ID:              uint64(i + 1),
						ProductID:       1,
						Quantity:        qty,
						ShippedQuantity: 0,
						DeliveryDate:    &deliveryDate,
						CreatedAt:       baseTime.Add(time.Duration(i) * time.Hour),
					},
					ReservedQuantity: 0,
				})
			}

			results := AllocateInventoryForTest(items, availableStock)

			// Build a map of item ID to allocation
			allocationMap := make(map[uint64]int)
			for _, r := range results {
				allocationMap[r.ItemID] = r.AllocatedQty
			}

			// Sort items by delivery priority to verify allocation order
			sortedItems := make([]model.SalesOrderItemWithReservation, len(items))
			copy(sortedItems, items)
			SortItemsByDeliveryPriorityForTest(sortedItems)

			// Verify: if an item with later priority has allocation,
			// all items with earlier priority should be fully satisfied
			for i := 0; i < len(sortedItems); i++ {
				currentItem := sortedItems[i]
				currentAllocation := allocationMap[currentItem.ID]
				currentNeeded := currentItem.Quantity - currentItem.ShippedQuantity
				if currentNeeded < 0 {
					currentNeeded = 0
				}

				// If current item is not fully satisfied
				if currentAllocation < currentNeeded {
					// All later items should have zero allocation
					for j := i + 1; j < len(sortedItems); j++ {
						laterItem := sortedItems[j]
						laterAllocation := allocationMap[laterItem.ID]
						if laterAllocation > 0 {
							// Later item has allocation but earlier item is not satisfied
							return false
						}
					}
				}
			}

			return true
		},
		gen.IntRange(2, 8),
		gen.IntRange(0, 2000),
		gen.SliceOfN(8, gen.IntRange(0, 500)),
		gen.SliceOfN(8, gen.IntRange(1, 60)),
	))

	properties.TestingRun(t)
}

// TestProperty_5_PriorityPreemption_ExistingOrderLosesStockToHigherPriority tests that existing orders lose stock to higher priority new orders
// **Validates: Requirements 3.4**
func TestProperty_5_PriorityPreemption_ExistingOrderLosesStockToHigherPriority(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: When a new order with earlier delivery date is added,
	// existing orders with later dates may lose their reserved stock
	properties.Property("Existing order loses stock to higher priority new order", prop.ForAll(
		func(existingQty int, newQty int) bool {
			// Use fixed available stock that's less than total needed
			availableStock := 100
			if existingQty < 0 {
				existingQty = 0
			}
			if newQty < 0 {
				newQty = 0
			}

			// Ensure we have a scenario where preemption matters
			if existingQty == 0 || newQty == 0 {
				return true
			}

			baseTime := time.Now()
			// Existing order has later delivery date
			existingDeliveryDate := baseTime.AddDate(0, 0, 30)
			// New order has earlier delivery date
			newDeliveryDate := baseTime.AddDate(0, 0, 10)

			// Before: existing order has full allocation
			existingReserved := existingQty
			if existingReserved > availableStock {
				existingReserved = availableStock
			}

			// Create items for reallocation
			items := []model.SalesOrderItemWithReservation{
				{
					SalesOrderItem: model.SalesOrderItem{
						ID:              1, // Existing order
						ProductID:       1,
						Quantity:        existingQty,
						ShippedQuantity: 0,
						DeliveryDate:    &existingDeliveryDate,
						CreatedAt:       baseTime,
					},
					ReservedQuantity: existingReserved,
				},
				{
					SalesOrderItem: model.SalesOrderItem{
						ID:              2, // New order with higher priority
						ProductID:       1,
						Quantity:        newQty,
						ShippedQuantity: 0,
						DeliveryDate:    &newDeliveryDate,
						CreatedAt:       baseTime.Add(time.Hour),
					},
					ReservedQuantity: 0,
				},
			}

			results := AllocateInventoryForTest(items, availableStock)

			// Find allocations
			var newAllocation, existingAllocation int
			for _, r := range results {
				if r.ItemID == 2 {
					newAllocation = r.AllocatedQty
				} else if r.ItemID == 1 {
					existingAllocation = r.AllocatedQty
				}
			}

			// New order should get priority
			expectedNewAllocation := newQty
			if expectedNewAllocation > availableStock {
				expectedNewAllocation = availableStock
			}

			// If new order needs more than available, existing order should lose stock
			if newQty >= availableStock {
				// New order takes all stock, existing gets nothing
				return newAllocation == availableStock && existingAllocation == 0
			}

			// New order gets what it needs, existing gets the rest
			remainingForExisting := availableStock - expectedNewAllocation
			expectedExistingAllocation := existingQty
			if expectedExistingAllocation > remainingForExisting {
				expectedExistingAllocation = remainingForExisting
			}

			return newAllocation == expectedNewAllocation &&
				existingAllocation == expectedExistingAllocation
		},
		gen.IntRange(50, 200),
		gen.IntRange(50, 200),
	))

	properties.TestingRun(t)
}

// TestProperty_5_PriorityPreemption_NoPreemptionWhenSufficientStock tests that no preemption occurs when stock is sufficient
// **Validates: Requirements 3.4**
func TestProperty_5_PriorityPreemption_NoPreemptionWhenSufficientStock(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: When available stock is sufficient for all orders,
	// all orders should be fully satisfied regardless of priority
	properties.Property("No preemption needed when stock is sufficient", prop.ForAll(
		func(existingQty int, newQty int, extraStock int) bool {
			if existingQty < 0 {
				existingQty = 0
			}
			if newQty < 0 {
				newQty = 0
			}
			if extraStock < 0 {
				extraStock = 0
			}

			// Ensure sufficient stock
			availableStock := existingQty + newQty + extraStock

			baseTime := time.Now()
			existingDeliveryDate := baseTime.AddDate(0, 0, 30)
			newDeliveryDate := baseTime.AddDate(0, 0, 10)

			items := []model.SalesOrderItemWithReservation{
				{
					SalesOrderItem: model.SalesOrderItem{
						ID:              1,
						ProductID:       1,
						Quantity:        existingQty,
						ShippedQuantity: 0,
						DeliveryDate:    &existingDeliveryDate,
						CreatedAt:       baseTime,
					},
					ReservedQuantity: existingQty, // Fully reserved
				},
				{
					SalesOrderItem: model.SalesOrderItem{
						ID:              2,
						ProductID:       1,
						Quantity:        newQty,
						ShippedQuantity: 0,
						DeliveryDate:    &newDeliveryDate,
						CreatedAt:       baseTime.Add(time.Hour),
					},
					ReservedQuantity: 0,
				},
			}

			results := AllocateInventoryForTest(items, availableStock)

			// Both orders should be fully satisfied
			for _, r := range results {
				if r.AllocatedQty != r.RequestedQty {
					return false
				}
			}

			return true
		},
		gen.IntRange(0, 1000),
		gen.IntRange(0, 1000),
		gen.IntRange(0, 500),
	))

	properties.TestingRun(t)
}

// Feature: inventory-reservation, Property 6: 入库触发分配
// **Validates: Requirements 4.1, 4.2, 4.3, 4.4**
//
// For any 普通入库（非预分配）的箱码上架操作：
// - 如果存在等待库存的订单明细，新入库的库存应按交期优先级分配
// - 预分配箱码上架不触发通用库存分配
// - 只有状态变为on_shelf时才触发分配

// TestProperty_6_InboundTrigger_PreAllocatedDoesNotTrigger tests that pre-allocated box codes don't trigger allocation
// **Validates: Requirements 4.3**
func TestProperty_6_InboundTrigger_PreAllocatedDoesNotTrigger(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Pre-allocated box codes should not trigger general pool allocation
	properties.Property("Pre-allocated inbound does not trigger allocation", prop.ForAll(
		func(inboundQty int, numPendingItems int, pendingQuantities []int) bool {
			if inboundQty < 0 {
				inboundQty = 0
			}
			if numPendingItems <= 0 || len(pendingQuantities) == 0 {
				return true
			}

			// Create pending items
			baseTime := time.Now()
			pendingItems := make([]model.SalesOrderItemWithReservation, 0, numPendingItems)
			for i := 0; i < numPendingItems && i < len(pendingQuantities); i++ {
				qty := pendingQuantities[i]
				if qty < 0 {
					qty = 0
				}
				deliveryDate := baseTime.AddDate(0, 0, i+1)
				pendingItems = append(pendingItems, model.SalesOrderItemWithReservation{
					SalesOrderItem: model.SalesOrderItem{
						ID:              uint64(i + 1),
						ProductID:       1,
						Quantity:        qty,
						ShippedQuantity: 0,
						DeliveryDate:    &deliveryDate,
						CreatedAt:       baseTime.Add(time.Duration(i) * time.Hour),
					},
					ReservedQuantity: 0,
				})
			}

			// Pre-allocated inbound should return nil (no allocation)
			results := ReserveOnInboundForTest(pendingItems, 0, inboundQty, true)

			return results == nil
		},
		gen.IntRange(1, 1000),
		gen.IntRange(1, 10),
		gen.SliceOfN(10, gen.IntRange(1, 500)),
	))

	properties.TestingRun(t)
}

// TestProperty_6_InboundTrigger_ZeroQuantityDoesNotTrigger tests that zero quantity inbound doesn't trigger allocation
// **Validates: Requirements 4.4**
func TestProperty_6_InboundTrigger_ZeroQuantityDoesNotTrigger(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Zero or negative quantity inbound should not trigger allocation
	properties.Property("Zero quantity inbound does not trigger allocation", prop.ForAll(
		func(inboundQty int, numPendingItems int, pendingQuantities []int) bool {
			if inboundQty > 0 {
				inboundQty = -inboundQty // Make it zero or negative
			}
			if numPendingItems <= 0 || len(pendingQuantities) == 0 {
				return true
			}

			// Create pending items
			baseTime := time.Now()
			pendingItems := make([]model.SalesOrderItemWithReservation, 0, numPendingItems)
			for i := 0; i < numPendingItems && i < len(pendingQuantities); i++ {
				qty := pendingQuantities[i]
				if qty < 0 {
					qty = 0
				}
				deliveryDate := baseTime.AddDate(0, 0, i+1)
				pendingItems = append(pendingItems, model.SalesOrderItemWithReservation{
					SalesOrderItem: model.SalesOrderItem{
						ID:              uint64(i + 1),
						ProductID:       1,
						Quantity:        qty,
						ShippedQuantity: 0,
						DeliveryDate:    &deliveryDate,
						CreatedAt:       baseTime.Add(time.Duration(i) * time.Hour),
					},
					ReservedQuantity: 0,
				})
			}

			// Zero/negative quantity inbound should return nil
			results := ReserveOnInboundForTest(pendingItems, 100, inboundQty, false)

			return results == nil
		},
		gen.IntRange(-100, 0),
		gen.IntRange(1, 10),
		gen.SliceOfN(10, gen.IntRange(1, 500)),
	))

	properties.TestingRun(t)
}

// TestProperty_6_InboundTrigger_NoPendingItemsNoAllocation tests that no pending items means no allocation
// **Validates: Requirements 4.1**
func TestProperty_6_InboundTrigger_NoPendingItemsNoAllocation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: When there are no pending items, no allocation should occur
	properties.Property("No pending items means no allocation", prop.ForAll(
		func(inboundQty int, currentStock int) bool {
			if inboundQty < 0 {
				inboundQty = 0
			}
			if currentStock < 0 {
				currentStock = 0
			}

			// Empty pending items
			pendingItems := []model.SalesOrderItemWithReservation{}

			results := ReserveOnInboundForTest(pendingItems, currentStock, inboundQty, false)

			return results == nil
		},
		gen.IntRange(1, 1000),
		gen.IntRange(0, 1000),
	))

	properties.TestingRun(t)
}

// TestProperty_6_InboundTrigger_AllocatesByDeliveryPriority tests that allocation follows delivery date priority
// **Validates: Requirements 4.2**
func TestProperty_6_InboundTrigger_AllocatesByDeliveryPriority(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: New inbound stock should be allocated by delivery date priority
	properties.Property("Inbound allocation follows delivery date priority", prop.ForAll(
		func(inboundQty int, numPendingItems int, pendingQuantities []int, dayOffsets []int) bool {
			if inboundQty <= 0 {
				return true
			}
			if numPendingItems <= 1 || len(pendingQuantities) == 0 || len(dayOffsets) == 0 {
				return true
			}

			// Create pending items with different delivery dates
			baseTime := time.Now()
			pendingItems := make([]model.SalesOrderItemWithReservation, 0, numPendingItems)
			for i := 0; i < numPendingItems && i < len(pendingQuantities) && i < len(dayOffsets); i++ {
				qty := pendingQuantities[i]
				if qty <= 0 {
					qty = 1
				}
				dayOffset := dayOffsets[i]
				if dayOffset < 1 {
					dayOffset = 1
				}
				deliveryDate := baseTime.AddDate(0, 0, dayOffset)
				pendingItems = append(pendingItems, model.SalesOrderItemWithReservation{
					SalesOrderItem: model.SalesOrderItem{
						ID:              uint64(i + 1),
						ProductID:       1,
						Quantity:        qty,
						ShippedQuantity: 0,
						DeliveryDate:    &deliveryDate,
						CreatedAt:       baseTime.Add(time.Duration(i) * time.Hour),
					},
					ReservedQuantity: 0,
				})
			}

			// Simulate inbound with no existing stock
			results := ReserveOnInboundForTest(pendingItems, 0, inboundQty, false)

			if results == nil || len(results) == 0 {
				return true
			}

			// Build allocation map
			allocationMap := make(map[uint64]int)
			for _, r := range results {
				allocationMap[r.ItemID] = r.AllocatedQty
			}

			// Sort items by delivery priority
			sortedItems := make([]model.SalesOrderItemWithReservation, len(pendingItems))
			copy(sortedItems, pendingItems)
			SortItemsByDeliveryPriorityForTest(sortedItems)

			// Verify: if an item with later priority has allocation,
			// all items with earlier priority should be fully satisfied
			for i := 0; i < len(sortedItems); i++ {
				currentItem := sortedItems[i]
				currentAllocation := allocationMap[currentItem.ID]
				currentNeeded := currentItem.Quantity - currentItem.ShippedQuantity
				if currentNeeded < 0 {
					currentNeeded = 0
				}

				// If current item is not fully satisfied
				if currentAllocation < currentNeeded {
					// All later items should have zero allocation
					for j := i + 1; j < len(sortedItems); j++ {
						laterItem := sortedItems[j]
						laterAllocation := allocationMap[laterItem.ID]
						if laterAllocation > 0 {
							return false
						}
					}
				}
			}

			return true
		},
		gen.IntRange(1, 2000),
		gen.IntRange(2, 8),
		gen.SliceOfN(8, gen.IntRange(1, 500)),
		gen.SliceOfN(8, gen.IntRange(1, 60)),
	))

	properties.TestingRun(t)
}

// TestProperty_6_InboundTrigger_TotalAllocationNotExceedAvailable tests that total allocation doesn't exceed available stock
// **Validates: Requirements 4.1, 4.2**
func TestProperty_6_InboundTrigger_TotalAllocationNotExceedAvailable(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Total allocation after inbound should not exceed available stock
	properties.Property("Total allocation does not exceed available stock after inbound", prop.ForAll(
		func(currentStock int, inboundQty int, numPendingItems int, pendingQuantities []int) bool {
			if currentStock < 0 {
				currentStock = 0
			}
			if inboundQty <= 0 {
				return true
			}
			if numPendingItems <= 0 || len(pendingQuantities) == 0 {
				return true
			}

			// Create pending items
			baseTime := time.Now()
			pendingItems := make([]model.SalesOrderItemWithReservation, 0, numPendingItems)
			for i := 0; i < numPendingItems && i < len(pendingQuantities); i++ {
				qty := pendingQuantities[i]
				if qty < 0 {
					qty = 0
				}
				deliveryDate := baseTime.AddDate(0, 0, i+1)
				pendingItems = append(pendingItems, model.SalesOrderItemWithReservation{
					SalesOrderItem: model.SalesOrderItem{
						ID:              uint64(i + 1),
						ProductID:       1,
						Quantity:        qty,
						ShippedQuantity: 0,
						DeliveryDate:    &deliveryDate,
						CreatedAt:       baseTime.Add(time.Duration(i) * time.Hour),
					},
					ReservedQuantity: 0,
				})
			}

			results := ReserveOnInboundForTest(pendingItems, currentStock, inboundQty, false)

			if results == nil {
				return true
			}

			// Calculate total allocation
			totalAllocated := 0
			for _, r := range results {
				totalAllocated += r.AllocatedQty
			}

			// Total allocation should not exceed available stock (current + inbound)
			totalAvailable := currentStock + inboundQty
			return totalAllocated <= totalAvailable
		},
		gen.IntRange(0, 1000),
		gen.IntRange(1, 1000),
		gen.IntRange(1, 10),
		gen.SliceOfN(10, gen.IntRange(0, 500)),
	))

	properties.TestingRun(t)
}

// TestProperty_6_InboundTrigger_NewStockDistributedToPendingOrders tests that new stock is distributed to pending orders
// **Validates: Requirements 4.1, 4.2**
func TestProperty_6_InboundTrigger_NewStockDistributedToPendingOrders(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: When there are pending orders and new stock arrives, it should be distributed
	properties.Property("New stock is distributed to pending orders", prop.ForAll(
		func(inboundQty int, pendingQty int) bool {
			if inboundQty <= 0 || pendingQty <= 0 {
				return true
			}

			baseTime := time.Now()
			deliveryDate := baseTime.AddDate(0, 0, 10)

			// Single pending item
			pendingItems := []model.SalesOrderItemWithReservation{
				{
					SalesOrderItem: model.SalesOrderItem{
						ID:              1,
						ProductID:       1,
						Quantity:        pendingQty,
						ShippedQuantity: 0,
						DeliveryDate:    &deliveryDate,
						CreatedAt:       baseTime,
					},
					ReservedQuantity: 0, // No current reservation
				},
			}

			// No existing stock, new inbound
			results := ReserveOnInboundForTest(pendingItems, 0, inboundQty, false)

			if results == nil || len(results) == 0 {
				return false // Should have allocation
			}

			// Expected allocation is min(inboundQty, pendingQty)
			expectedAllocation := inboundQty
			if pendingQty < expectedAllocation {
				expectedAllocation = pendingQty
			}

			return results[0].AllocatedQty == expectedAllocation
		},
		gen.IntRange(1, 1000),
		gen.IntRange(1, 1000),
	))

	properties.TestingRun(t)
}

// TestProperty_6_InboundTrigger_ExistingReservationsConsidered tests that existing reservations are considered
// **Validates: Requirements 4.1, 4.2**
func TestProperty_6_InboundTrigger_ExistingReservationsConsidered(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Existing reservations should be considered when allocating new stock
	properties.Property("Existing reservations are considered in allocation", prop.ForAll(
		func(currentStock int, inboundQty int, orderQty int, existingReserved int) bool {
			if currentStock < 0 {
				currentStock = 0
			}
			if inboundQty <= 0 || orderQty <= 0 {
				return true
			}
			if existingReserved < 0 {
				existingReserved = 0
			}
			if existingReserved > orderQty {
				existingReserved = orderQty
			}

			baseTime := time.Now()
			deliveryDate := baseTime.AddDate(0, 0, 10)

			// Item with existing reservation
			pendingItems := []model.SalesOrderItemWithReservation{
				{
					SalesOrderItem: model.SalesOrderItem{
						ID:              1,
						ProductID:       1,
						Quantity:        orderQty,
						ShippedQuantity: 0,
						DeliveryDate:    &deliveryDate,
						CreatedAt:       baseTime,
					},
					ReservedQuantity: existingReserved,
				},
			}

			results := ReserveOnInboundForTest(pendingItems, currentStock, inboundQty, false)

			if results == nil || len(results) == 0 {
				return true
			}

			// The allocation should consider total available stock
			totalAvailable := currentStock + inboundQty
			neededQty := orderQty // Note: allocation considers full order qty, not remaining

			expectedAllocation := totalAvailable
			if neededQty < expectedAllocation {
				expectedAllocation = neededQty
			}

			return results[0].AllocatedQty == expectedAllocation
		},
		gen.IntRange(0, 500),
		gen.IntRange(1, 500),
		gen.IntRange(1, 1000),
		gen.IntRange(0, 500),
	))

	properties.TestingRun(t)
}

// TestProperty_6_InboundTrigger_OnlyOnShelfTriggers tests that only on_shelf status triggers allocation
// **Validates: Requirements 4.4**
func TestProperty_6_InboundTrigger_OnlyOnShelfTriggers(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: The ReserveOnInbound function should only be called when status becomes on_shelf
	// This is enforced by the caller, but we test that positive quantity triggers allocation
	properties.Property("Positive quantity triggers allocation for pending items", prop.ForAll(
		func(inboundQty int, pendingQty int) bool {
			if inboundQty <= 0 || pendingQty <= 0 {
				return true
			}

			baseTime := time.Now()
			deliveryDate := baseTime.AddDate(0, 0, 10)

			pendingItems := []model.SalesOrderItemWithReservation{
				{
					SalesOrderItem: model.SalesOrderItem{
						ID:              1,
						ProductID:       1,
						Quantity:        pendingQty,
						ShippedQuantity: 0,
						DeliveryDate:    &deliveryDate,
						CreatedAt:       baseTime,
					},
					ReservedQuantity: 0,
				},
			}

			// Non-pre-allocated, positive quantity should trigger allocation
			results := ReserveOnInboundForTest(pendingItems, 0, inboundQty, false)

			// Should have results when there are pending items and positive inbound
			return results != nil && len(results) > 0
		},
		gen.IntRange(1, 1000),
		gen.IntRange(1, 1000),
	))

	properties.TestingRun(t)
}

// Feature: inventory-reservation, Property 7: 释放后重新分配
// **Validates: Requirements 5.1, 5.2, 5.3, 6.2, 6.3**
//
// For any 库存释放操作（取消订单或减少数量）：
// - 释放的库存应重新分配给其他等待的订单
// - 重新分配按交期优先级进行
// - 释放后占用总量不超过可用库存

// TestProperty_7_ReleaseAndReallocate_ReleasedStockIsReallocated tests that released stock is reallocated to waiting orders
// **Validates: Requirements 5.1, 5.2**
func TestProperty_7_ReleaseAndReallocate_ReleasedStockIsReallocated(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: When an order is cancelled, its reserved stock should be reallocated to other waiting orders
	properties.Property("Released stock is reallocated to waiting orders", prop.ForAll(
		func(releasedQty int, numPendingItems int, pendingQuantities []int) bool {
			if releasedQty <= 0 {
				return true
			}
			if numPendingItems <= 0 || len(pendingQuantities) == 0 {
				return true
			}

			// Create released reservation
			releasedReservations := []model.InventoryReservation{
				{
					SalesOrderID:     999, // Cancelled order
					SalesOrderItemID: 999,
					ProductID:        1,
					ReservedQuantity: releasedQty,
				},
			}

			// Create pending items for the same product
			baseTime := time.Now()
			pendingItems := make([]model.SalesOrderItemWithReservation, 0, numPendingItems)
			for i := 0; i < numPendingItems && i < len(pendingQuantities); i++ {
				qty := pendingQuantities[i]
				if qty <= 0 {
					qty = 1
				}
				deliveryDate := baseTime.AddDate(0, 0, i+1)
				pendingItems = append(pendingItems, model.SalesOrderItemWithReservation{
					SalesOrderItem: model.SalesOrderItem{
						ID:              uint64(i + 1),
						ProductID:       1,
						Quantity:        qty,
						ShippedQuantity: 0,
						DeliveryDate:    &deliveryDate,
						CreatedAt:       baseTime.Add(time.Duration(i) * time.Hour),
					},
					ReservedQuantity: 0, // No current reservation
				})
			}

			pendingItemsByProduct := map[uint64][]model.SalesOrderItemWithReservation{
				1: pendingItems,
			}

			// Available stock equals released quantity (simulating the release)
			availableStockByProduct := map[uint64]int{
				1: releasedQty,
			}

			results := ReleaseOnOrderCancelForTest(releasedReservations, pendingItemsByProduct, availableStockByProduct)

			// Should have reallocation results for product 1
			if results == nil || len(results[1]) == 0 {
				return false
			}

			// Calculate total reallocated
			totalReallocated := 0
			for _, r := range results[1] {
				totalReallocated += r.AllocatedQty
			}

			// Total reallocated should be min(released, total needed)
			totalNeeded := 0
			for _, item := range pendingItems {
				totalNeeded += item.Quantity - item.ShippedQuantity
			}

			expectedReallocated := releasedQty
			if totalNeeded < expectedReallocated {
				expectedReallocated = totalNeeded
			}

			return totalReallocated == expectedReallocated
		},
		gen.IntRange(1, 1000),
		gen.IntRange(1, 10),
		gen.SliceOfN(10, gen.IntRange(1, 500)),
	))

	properties.TestingRun(t)
}

// TestProperty_7_ReleaseAndReallocate_ReallocationFollowsDeliveryPriority tests that reallocation follows delivery date priority
// **Validates: Requirements 5.3**
func TestProperty_7_ReleaseAndReallocate_ReallocationFollowsDeliveryPriority(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Reallocation should follow delivery date priority
	properties.Property("Reallocation follows delivery date priority", prop.ForAll(
		func(releasedQty int, numPendingItems int, pendingQuantities []int, dayOffsets []int) bool {
			if releasedQty <= 0 {
				return true
			}
			if numPendingItems <= 1 || len(pendingQuantities) == 0 || len(dayOffsets) == 0 {
				return true
			}

			// Create released reservation
			releasedReservations := []model.InventoryReservation{
				{
					SalesOrderID:     999,
					SalesOrderItemID: 999,
					ProductID:        1,
					ReservedQuantity: releasedQty,
				},
			}

			// Create pending items with different delivery dates
			baseTime := time.Now()
			pendingItems := make([]model.SalesOrderItemWithReservation, 0, numPendingItems)
			for i := 0; i < numPendingItems && i < len(pendingQuantities) && i < len(dayOffsets); i++ {
				qty := pendingQuantities[i]
				if qty <= 0 {
					qty = 1
				}
				dayOffset := dayOffsets[i]
				if dayOffset < 1 {
					dayOffset = 1
				}
				deliveryDate := baseTime.AddDate(0, 0, dayOffset)
				pendingItems = append(pendingItems, model.SalesOrderItemWithReservation{
					SalesOrderItem: model.SalesOrderItem{
						ID:              uint64(i + 1),
						ProductID:       1,
						Quantity:        qty,
						ShippedQuantity: 0,
						DeliveryDate:    &deliveryDate,
						CreatedAt:       baseTime.Add(time.Duration(i) * time.Hour),
					},
					ReservedQuantity: 0,
				})
			}

			pendingItemsByProduct := map[uint64][]model.SalesOrderItemWithReservation{
				1: pendingItems,
			}
			availableStockByProduct := map[uint64]int{
				1: releasedQty,
			}

			results := ReleaseOnOrderCancelForTest(releasedReservations, pendingItemsByProduct, availableStockByProduct)

			if results == nil || len(results[1]) == 0 {
				return true
			}

			// Build allocation map
			allocationMap := make(map[uint64]int)
			for _, r := range results[1] {
				allocationMap[r.ItemID] = r.AllocatedQty
			}

			// Sort items by delivery priority
			sortedItems := make([]model.SalesOrderItemWithReservation, len(pendingItems))
			copy(sortedItems, pendingItems)
			SortItemsByDeliveryPriorityForTest(sortedItems)

			// Verify: if an item with later priority has allocation,
			// all items with earlier priority should be fully satisfied
			for i := 0; i < len(sortedItems); i++ {
				currentItem := sortedItems[i]
				currentAllocation := allocationMap[currentItem.ID]
				currentNeeded := currentItem.Quantity - currentItem.ShippedQuantity
				if currentNeeded < 0 {
					currentNeeded = 0
				}

				// If current item is not fully satisfied
				if currentAllocation < currentNeeded {
					// All later items should have zero allocation
					for j := i + 1; j < len(sortedItems); j++ {
						laterItem := sortedItems[j]
						laterAllocation := allocationMap[laterItem.ID]
						if laterAllocation > 0 {
							return false
						}
					}
				}
			}

			return true
		},
		gen.IntRange(1, 2000),
		gen.IntRange(2, 8),
		gen.SliceOfN(8, gen.IntRange(1, 500)),
		gen.SliceOfN(8, gen.IntRange(1, 60)),
	))

	properties.TestingRun(t)
}

// TestProperty_7_ReleaseAndReallocate_TotalAllocationNotExceedAvailable tests that total allocation doesn't exceed available stock
// **Validates: Requirements 5.2, 5.3**
func TestProperty_7_ReleaseAndReallocate_TotalAllocationNotExceedAvailable(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Total allocation after release should not exceed available stock
	properties.Property("Total allocation does not exceed available stock after release", prop.ForAll(
		func(releasedQty int, existingStock int, numPendingItems int, pendingQuantities []int) bool {
			if releasedQty <= 0 {
				return true
			}
			if existingStock < 0 {
				existingStock = 0
			}
			if numPendingItems <= 0 || len(pendingQuantities) == 0 {
				return true
			}

			// Create released reservation
			releasedReservations := []model.InventoryReservation{
				{
					SalesOrderID:     999,
					SalesOrderItemID: 999,
					ProductID:        1,
					ReservedQuantity: releasedQty,
				},
			}

			// Create pending items
			baseTime := time.Now()
			pendingItems := make([]model.SalesOrderItemWithReservation, 0, numPendingItems)
			for i := 0; i < numPendingItems && i < len(pendingQuantities); i++ {
				qty := pendingQuantities[i]
				if qty <= 0 {
					qty = 1
				}
				deliveryDate := baseTime.AddDate(0, 0, i+1)
				pendingItems = append(pendingItems, model.SalesOrderItemWithReservation{
					SalesOrderItem: model.SalesOrderItem{
						ID:              uint64(i + 1),
						ProductID:       1,
						Quantity:        qty,
						ShippedQuantity: 0,
						DeliveryDate:    &deliveryDate,
						CreatedAt:       baseTime.Add(time.Duration(i) * time.Hour),
					},
					ReservedQuantity: 0,
				})
			}

			pendingItemsByProduct := map[uint64][]model.SalesOrderItemWithReservation{
				1: pendingItems,
			}

			// Total available = existing + released
			totalAvailable := existingStock + releasedQty
			availableStockByProduct := map[uint64]int{
				1: totalAvailable,
			}

			results := ReleaseOnOrderCancelForTest(releasedReservations, pendingItemsByProduct, availableStockByProduct)

			if results == nil {
				return true
			}

			// Calculate total allocated
			totalAllocated := 0
			for _, r := range results[1] {
				totalAllocated += r.AllocatedQty
			}

			// Total allocation should not exceed available stock
			return totalAllocated <= totalAvailable
		},
		gen.IntRange(1, 1000),
		gen.IntRange(0, 1000),
		gen.IntRange(1, 10),
		gen.SliceOfN(10, gen.IntRange(1, 500)),
	))

	properties.TestingRun(t)
}

// TestProperty_7_ReleaseAndReallocate_NoReallocationWhenNoPendingItems tests that no reallocation occurs when there are no pending items
// **Validates: Requirements 5.2**
func TestProperty_7_ReleaseAndReallocate_NoReallocationWhenNoPendingItems(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: When there are no pending items, no reallocation should occur
	properties.Property("No reallocation when no pending items", prop.ForAll(
		func(releasedQty int) bool {
			if releasedQty <= 0 {
				return true
			}

			// Create released reservation
			releasedReservations := []model.InventoryReservation{
				{
					SalesOrderID:     999,
					SalesOrderItemID: 999,
					ProductID:        1,
					ReservedQuantity: releasedQty,
				},
			}

			// Empty pending items
			pendingItemsByProduct := map[uint64][]model.SalesOrderItemWithReservation{
				1: {},
			}
			availableStockByProduct := map[uint64]int{
				1: releasedQty,
			}

			results := ReleaseOnOrderCancelForTest(releasedReservations, pendingItemsByProduct, availableStockByProduct)

			// Should have no results for product 1 (empty pending items)
			return results == nil || len(results[1]) == 0
		},
		gen.IntRange(1, 1000),
	))

	properties.TestingRun(t)
}

// TestProperty_7_ReleaseAndReallocate_MultipleProductsHandledIndependently tests that multiple products are handled independently
// **Validates: Requirements 5.1, 5.2, 5.3**
func TestProperty_7_ReleaseAndReallocate_MultipleProductsHandledIndependently(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: When releasing reservations for multiple products, each product is handled independently
	properties.Property("Multiple products handled independently", prop.ForAll(
		func(releasedQty1 int, releasedQty2 int, pendingQty1 int, pendingQty2 int) bool {
			if releasedQty1 <= 0 || releasedQty2 <= 0 {
				return true
			}
			if pendingQty1 <= 0 {
				pendingQty1 = 1
			}
			if pendingQty2 <= 0 {
				pendingQty2 = 1
			}

			// Create released reservations for two products
			releasedReservations := []model.InventoryReservation{
				{
					SalesOrderID:     999,
					SalesOrderItemID: 999,
					ProductID:        1,
					ReservedQuantity: releasedQty1,
				},
				{
					SalesOrderID:     999,
					SalesOrderItemID: 998,
					ProductID:        2,
					ReservedQuantity: releasedQty2,
				},
			}

			baseTime := time.Now()
			deliveryDate := baseTime.AddDate(0, 0, 10)

			// Create pending items for each product
			pendingItemsByProduct := map[uint64][]model.SalesOrderItemWithReservation{
				1: {
					{
						SalesOrderItem: model.SalesOrderItem{
							ID:              1,
							ProductID:       1,
							Quantity:        pendingQty1,
							ShippedQuantity: 0,
							DeliveryDate:    &deliveryDate,
							CreatedAt:       baseTime,
						},
						ReservedQuantity: 0,
					},
				},
				2: {
					{
						SalesOrderItem: model.SalesOrderItem{
							ID:              2,
							ProductID:       2,
							Quantity:        pendingQty2,
							ShippedQuantity: 0,
							DeliveryDate:    &deliveryDate,
							CreatedAt:       baseTime,
						},
						ReservedQuantity: 0,
					},
				},
			}

			availableStockByProduct := map[uint64]int{
				1: releasedQty1,
				2: releasedQty2,
			}

			results := ReleaseOnOrderCancelForTest(releasedReservations, pendingItemsByProduct, availableStockByProduct)

			if results == nil {
				return false
			}

			// Check product 1 allocation
			if len(results[1]) != 1 {
				return false
			}
			expectedAlloc1 := releasedQty1
			if pendingQty1 < expectedAlloc1 {
				expectedAlloc1 = pendingQty1
			}
			if results[1][0].AllocatedQty != expectedAlloc1 {
				return false
			}

			// Check product 2 allocation
			if len(results[2]) != 1 {
				return false
			}
			expectedAlloc2 := releasedQty2
			if pendingQty2 < expectedAlloc2 {
				expectedAlloc2 = pendingQty2
			}
			if results[2][0].AllocatedQty != expectedAlloc2 {
				return false
			}

			return true
		},
		gen.IntRange(1, 1000),
		gen.IntRange(1, 1000),
		gen.IntRange(1, 1000),
		gen.IntRange(1, 1000),
	))

	properties.TestingRun(t)
}

// Feature: inventory-reservation, Property 8: 数量修改正确性
// **Validates: Requirements 6.1, 6.2, 6.4**
//
// For any 订单明细数量修改操作：
// - 增加数量时，尝试占用更多库存（受可用库存限制）
// - 减少数量时，释放多余占用
// - 修改后数量不能小于已出库数量

// TestProperty_8_QuantityChange_RejectsBelowShippedQuantity tests that quantity change is rejected when new quantity is below shipped quantity
// **Validates: Requirements 6.4**
func TestProperty_8_QuantityChange_RejectsBelowShippedQuantity(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Quantity change should be rejected when new quantity < shipped quantity
	properties.Property("Rejects quantity below shipped quantity", prop.ForAll(
		func(orderQty int, shippedQty int, currentReserved int, availableStock int) bool {
			if orderQty < 0 {
				orderQty = 0
			}
			if shippedQty <= 0 {
				shippedQty = 1
			}
			if currentReserved < 0 {
				currentReserved = 0
			}
			if availableStock < 0 {
				availableStock = 0
			}

			// New quantity is less than shipped quantity
			newQuantity := shippedQty - 1

			result := RecalculateOnQuantityChangeForTest(
				orderQty,
				shippedQty,
				currentReserved,
				newQuantity,
				availableStock,
				currentReserved,
			)

			// Should return error
			return result.Error == ErrQuantityBelowShipped
		},
		gen.IntRange(10, 1000),
		gen.IntRange(1, 500),
		gen.IntRange(0, 500),
		gen.IntRange(0, 1000),
	))

	properties.TestingRun(t)
}

// TestProperty_8_QuantityChange_AcceptsEqualToShippedQuantity tests that quantity change is accepted when new quantity equals shipped quantity
// **Validates: Requirements 6.4**
func TestProperty_8_QuantityChange_AcceptsEqualToShippedQuantity(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Quantity change should be accepted when new quantity = shipped quantity
	properties.Property("Accepts quantity equal to shipped quantity", prop.ForAll(
		func(orderQty int, shippedQty int, currentReserved int, availableStock int) bool {
			if orderQty < 0 {
				orderQty = 0
			}
			if shippedQty < 0 {
				shippedQty = 0
			}
			if currentReserved < 0 {
				currentReserved = 0
			}
			if availableStock < 0 {
				availableStock = 0
			}

			// New quantity equals shipped quantity
			newQuantity := shippedQty

			result := RecalculateOnQuantityChangeForTest(
				orderQty,
				shippedQty,
				currentReserved,
				newQuantity,
				availableStock,
				currentReserved,
			)

			// Should not return error
			return result.Error == nil
		},
		gen.IntRange(10, 1000),
		gen.IntRange(0, 500),
		gen.IntRange(0, 500),
		gen.IntRange(0, 1000),
	))

	properties.TestingRun(t)
}

// TestProperty_8_QuantityChange_IncreaseTriesToReserveMore tests that increasing quantity tries to reserve more stock
// **Validates: Requirements 6.1**
func TestProperty_8_QuantityChange_IncreaseTriesToReserveMore(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: When quantity increases, system should try to reserve more stock
	properties.Property("Quantity increase tries to reserve more stock", prop.ForAll(
		func(orderQty int, shippedQty int, currentReserved int, additionalQty int, availableStock int) bool {
			if orderQty < 0 {
				orderQty = 0
			}
			if shippedQty < 0 {
				shippedQty = 0
			}
			if shippedQty > orderQty {
				shippedQty = orderQty
			}
			if currentReserved < 0 {
				currentReserved = 0
			}
			if additionalQty <= 0 {
				additionalQty = 1
			}
			if availableStock < 0 {
				availableStock = 0
			}

			// Ensure currentReserved doesn't exceed oldNeeded (valid state)
			oldNeeded := orderQty - shippedQty
			if oldNeeded < 0 {
				oldNeeded = 0
			}
			if currentReserved > oldNeeded {
				currentReserved = oldNeeded
			}

			// Ensure currentReserved doesn't exceed availableStock (valid state)
			if currentReserved > availableStock {
				currentReserved = availableStock
			}

			// New quantity is higher
			newQuantity := orderQty + additionalQty

			result := RecalculateOnQuantityChangeForTest(
				orderQty,
				shippedQty,
				currentReserved,
				newQuantity,
				availableStock,
				currentReserved, // Total reserved for product = current reserved
			)

			if result.Error != nil {
				return false
			}

			// New needed quantity
			newNeeded := newQuantity - shippedQty
			if newNeeded < 0 {
				newNeeded = 0
			}

			// The function only increases reservation when newNeeded > oldNeeded
			// AND when additionalNeeded (newNeeded - currentReserved) > 0
			if newNeeded > oldNeeded {
				additionalNeeded := newNeeded - currentReserved
				if additionalNeeded > 0 {
					// Calculate free stock as the implementation does
					// freeStock = availableStock - totalReservedExcludingCurrent
					// Since totalReservedForProduct = currentReserved, totalReservedExcludingCurrent = 0
					freeStock := availableStock - 0
					if freeStock < 0 {
						freeStock = 0
					}

					// Expected new reserved = min(newNeeded, freeStock)
					// The implementation caps at freeStock (not currentReserved + freeStock)
					expectedNewReserved := currentReserved + additionalNeeded
					if expectedNewReserved > freeStock {
						expectedNewReserved = freeStock
					}
					if expectedNewReserved > newNeeded {
						expectedNewReserved = newNeeded
					}
					if expectedNewReserved < currentReserved {
						expectedNewReserved = currentReserved
					}
					return result.NewReserved == expectedNewReserved
				}
				// additionalNeeded <= 0 means currentReserved already covers newNeeded
				// No change expected
				return result.NewReserved == currentReserved
			}

			// If newNeeded <= oldNeeded, this is not an increase scenario
			return true
		},
		gen.IntRange(10, 500),
		gen.IntRange(0, 100),
		gen.IntRange(0, 200),
		gen.IntRange(1, 200),
		gen.IntRange(0, 500),
	))

	properties.TestingRun(t)
}

// TestProperty_8_QuantityChange_DecreaseReleasesExcess tests that decreasing quantity releases excess reservation
// **Validates: Requirements 6.2**
func TestProperty_8_QuantityChange_DecreaseReleasesExcess(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: When quantity decreases, excess reservation should be released
	properties.Property("Quantity decrease releases excess reservation", prop.ForAll(
		func(orderQty int, shippedQty int, currentReserved int, decreaseAmount int) bool {
			if orderQty < 10 {
				orderQty = 10
			}
			if shippedQty < 0 {
				shippedQty = 0
			}
			if shippedQty > orderQty {
				shippedQty = orderQty / 2
			}
			if currentReserved < 0 {
				currentReserved = 0
			}
			if decreaseAmount <= 0 {
				decreaseAmount = 1
			}

			// Calculate old needed and constrain currentReserved to valid state
			oldNeeded := orderQty - shippedQty
			if oldNeeded < 0 {
				oldNeeded = 0
			}
			if currentReserved > oldNeeded {
				currentReserved = oldNeeded
			}

			// New quantity is lower but still >= shipped
			newQuantity := orderQty - decreaseAmount
			if newQuantity < shippedQty {
				newQuantity = shippedQty
			}

			result := RecalculateOnQuantityChangeForTest(
				orderQty,
				shippedQty,
				currentReserved,
				newQuantity,
				1000, // Plenty of available stock
				currentReserved,
			)

			if result.Error != nil {
				return false
			}

			// New needed quantity
			newNeeded := newQuantity - shippedQty
			if newNeeded < 0 {
				newNeeded = 0
			}

			// Only check release behavior when newNeeded < oldNeeded (actual decrease)
			if newNeeded < oldNeeded {
				// If current reserved > new needed, should release excess
				if currentReserved > newNeeded {
					expectedReleased := currentReserved - newNeeded
					return result.ReleasedQuantity == expectedReleased &&
						result.NewReserved == newNeeded &&
						result.NeedsReallocation == true
				}
			}

			// Otherwise, no release needed
			return result.ReleasedQuantity == 0
		},
		gen.IntRange(10, 500),
		gen.IntRange(0, 100),
		gen.IntRange(50, 300),
		gen.IntRange(1, 200),
	))

	properties.TestingRun(t)
}

// TestProperty_8_QuantityChange_NewReservedNeverExceedsNewNeeded tests that new reserved never exceeds new needed quantity
// **Validates: Requirements 6.1, 6.2**
func TestProperty_8_QuantityChange_NewReservedNeverExceedsNewNeeded(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: New reserved quantity should never exceed new needed quantity
	// Note: This property only holds when the initial state is valid
	// (currentReserved <= oldNeeded)
	properties.Property("New reserved never exceeds new needed", prop.ForAll(
		func(orderQty int, shippedQty int, currentReserved int, newQuantity int, availableStock int) bool {
			if orderQty < 0 {
				orderQty = 0
			}
			if shippedQty < 0 {
				shippedQty = 0
			}
			if shippedQty > orderQty {
				shippedQty = orderQty
			}
			if availableStock < 0 {
				availableStock = 0
			}

			// Calculate old needed
			oldNeeded := orderQty - shippedQty
			if oldNeeded < 0 {
				oldNeeded = 0
			}

			// Ensure currentReserved is valid (doesn't exceed oldNeeded)
			if currentReserved < 0 {
				currentReserved = 0
			}
			if currentReserved > oldNeeded {
				currentReserved = oldNeeded
			}

			// Ensure new quantity >= shipped quantity
			if newQuantity < shippedQty {
				newQuantity = shippedQty
			}

			result := RecalculateOnQuantityChangeForTest(
				orderQty,
				shippedQty,
				currentReserved,
				newQuantity,
				availableStock,
				currentReserved,
			)

			if result.Error != nil {
				return true // Error case is handled separately
			}

			// New needed quantity
			newNeeded := newQuantity - shippedQty
			if newNeeded < 0 {
				newNeeded = 0
			}

			// New reserved should never exceed new needed
			return result.NewReserved <= newNeeded
		},
		gen.IntRange(0, 1000),
		gen.IntRange(0, 500),
		gen.IntRange(0, 500),
		gen.IntRange(0, 1000),
		gen.IntRange(0, 2000),
	))

	properties.TestingRun(t)
}

// TestProperty_8_QuantityChange_NewReservedNeverExceedsAvailableStock tests that new reserved never exceeds available stock
// **Validates: Requirements 6.1**
func TestProperty_8_QuantityChange_NewReservedNeverExceedsAvailableStock(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: New reserved quantity should never exceed available stock
	// Note: This property only holds when the initial state is valid
	// (currentReserved <= availableStock and currentReserved <= oldNeeded)
	properties.Property("New reserved never exceeds available stock", prop.ForAll(
		func(orderQty int, shippedQty int, currentReserved int, newQuantity int, availableStock int) bool {
			if orderQty < 0 {
				orderQty = 0
			}
			if shippedQty < 0 {
				shippedQty = 0
			}
			if shippedQty > orderQty {
				shippedQty = orderQty
			}
			if availableStock < 0 {
				availableStock = 0
			}

			// Calculate old needed
			oldNeeded := orderQty - shippedQty
			if oldNeeded < 0 {
				oldNeeded = 0
			}

			// Ensure currentReserved is valid:
			// 1. Doesn't exceed oldNeeded
			// 2. Doesn't exceed availableStock
			if currentReserved < 0 {
				currentReserved = 0
			}
			if currentReserved > oldNeeded {
				currentReserved = oldNeeded
			}
			if currentReserved > availableStock {
				currentReserved = availableStock
			}

			// Ensure new quantity >= shipped quantity
			if newQuantity < shippedQty {
				newQuantity = shippedQty
			}

			result := RecalculateOnQuantityChangeForTest(
				orderQty,
				shippedQty,
				currentReserved,
				newQuantity,
				availableStock,
				currentReserved, // Total reserved = current reserved (only this item)
			)

			if result.Error != nil {
				return true // Error case is handled separately
			}

			// New reserved should never exceed available stock
			return result.NewReserved <= availableStock
		},
		gen.IntRange(0, 1000),
		gen.IntRange(0, 500),
		gen.IntRange(0, 500),
		gen.IntRange(0, 1000),
		gen.IntRange(0, 2000),
	))

	properties.TestingRun(t)
}

// TestProperty_8_QuantityChange_NoChangeWhenQuantityUnchanged tests that no change occurs when quantity is unchanged
// **Validates: Requirements 6.1, 6.2**
func TestProperty_8_QuantityChange_NoChangeWhenQuantityUnchanged(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: When quantity is unchanged, reservation should remain the same
	properties.Property("No change when quantity unchanged", prop.ForAll(
		func(orderQty int, shippedQty int, currentReserved int, availableStock int) bool {
			if orderQty < 0 {
				orderQty = 0
			}
			if shippedQty < 0 {
				shippedQty = 0
			}
			if shippedQty > orderQty {
				shippedQty = orderQty
			}
			if currentReserved < 0 {
				currentReserved = 0
			}
			if availableStock < 0 {
				availableStock = 0
			}

			// New quantity equals old quantity
			newQuantity := orderQty

			result := RecalculateOnQuantityChangeForTest(
				orderQty,
				shippedQty,
				currentReserved,
				newQuantity,
				availableStock,
				currentReserved,
			)

			if result.Error != nil {
				return false
			}

			// No release should occur
			return result.ReleasedQuantity == 0 && result.NeedsReallocation == false
		},
		gen.IntRange(0, 1000),
		gen.IntRange(0, 500),
		gen.IntRange(0, 500),
		gen.IntRange(0, 2000),
	))

	properties.TestingRun(t)
}

// TestProperty_8_QuantityChange_ReallocationTriggeredOnDecrease tests that reallocation is triggered when quantity decreases and releases stock
// **Validates: Requirements 6.2**
func TestProperty_8_QuantityChange_ReallocationTriggeredOnDecrease(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: When quantity decreases and releases stock, reallocation should be triggered
	properties.Property("Reallocation triggered when quantity decrease releases stock", prop.ForAll(
		func(orderQty int, shippedQty int, currentReserved int) bool {
			if orderQty < 20 {
				orderQty = 20
			}
			if shippedQty < 0 {
				shippedQty = 0
			}
			if shippedQty > orderQty/2 {
				shippedQty = orderQty / 2
			}
			if currentReserved < 10 {
				currentReserved = 10
			}

			// New quantity that will cause release
			// newNeeded = newQuantity - shippedQty
			// We want currentReserved > newNeeded
			newNeeded := currentReserved - 5 // Will release 5
			if newNeeded < 0 {
				newNeeded = 0
			}
			newQuantity := newNeeded + shippedQty

			result := RecalculateOnQuantityChangeForTest(
				orderQty,
				shippedQty,
				currentReserved,
				newQuantity,
				1000,
				currentReserved,
			)

			if result.Error != nil {
				return false
			}

			// Should trigger reallocation when stock is released
			if result.ReleasedQuantity > 0 {
				return result.NeedsReallocation == true
			}

			return true
		},
		gen.IntRange(20, 500),
		gen.IntRange(0, 100),
		gen.IntRange(10, 200),
	))

	properties.TestingRun(t)
}
