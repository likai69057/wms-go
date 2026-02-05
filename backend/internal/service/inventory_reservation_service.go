package service

import (
	"context"
	"errors"
	"sort"
	"time"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/repository"
)

var (
	// ErrReservationNotFound 占用记录不存在
	ErrReservationNotFound = errors.New("占用记录不存在")

	// ErrQuantityBelowShipped 修改数量小于已出库数量
	ErrQuantityBelowShipped = errors.New("修改数量不能小于已出库数量")

	// ErrConcurrentConflict 并发冲突
	ErrConcurrentConflict = errors.New("并发操作冲突，请重试")

	// ErrOrderNotPending 订单状态不允许操作
	ErrOrderNotPending = errors.New("只有待出库状态的订单可以操作")
)

// InventoryReservationService 库存占用服务
// 负责管理库存的逻辑占用和释放
type InventoryReservationService struct {
	reservationRepo    *repository.InventoryReservationRepository
	boxCodeRepo        *repository.BoxCodeRepository
	salesOrderItemRepo *repository.SalesOrderItemRepository
}

// NewInventoryReservationService creates a new InventoryReservationService
func NewInventoryReservationService() *InventoryReservationService {
	return &InventoryReservationService{
		reservationRepo:    repository.NewInventoryReservationRepository(),
		boxCodeRepo:        repository.NewBoxCodeRepository(),
		salesOrderItemRepo: repository.NewSalesOrderItemRepository(),
	}
}

// GetReservationInfo 获取订单明细的库存占用信息
// Requirements: 1.1, 1.2, 1.3, 1.4
func (s *InventoryReservationService) GetReservationInfo(ctx context.Context, itemID uint64) (*model.ReservationInfo, error) {
	// Get the sales order item
	item, err := s.salesOrderItemRepo.FindByID(ctx, itemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("订单明细不存在")
		}
		return nil, err
	}

	// Get the reservation record for this item
	reservation, err := s.reservationRepo.FindByItemID(ctx, itemID)
	reservedQuantity := 0
	if err == nil && reservation != nil {
		reservedQuantity = reservation.ReservedQuantity
	}

	// Get the available stock from general pool (non-pre-allocated, on_shelf)
	// 实际库存 = 通用库存池（普通入库的库存，不包含直发区）
	availableStock, err := s.boxCodeRepo.GetGeneralPoolQuantity(ctx, item.ProductID)
	if err != nil {
		return nil, err
	}

	// Get pre-allocated quantity for this specific item (直发区库存)
	preAllocatedQuantity, err := s.boxCodeRepo.GetPreAllocatedQuantityByItemID(ctx, itemID)
	if err != nil {
		preAllocatedQuantity = 0
	}

	// Calculate pending production
	// 待生产 = 订单数量 - 占用库存 - 已出库 - 预分配入库
	pendingProduction := calculatePendingProductionWithPreAlloc(item.Quantity, reservedQuantity, item.ShippedQuantity, preAllocatedQuantity)

	return &model.ReservationInfo{
		ItemID:               itemID,
		OrderQuantity:        item.Quantity,
		ReservedQuantity:     reservedQuantity,
		PreAllocatedQuantity: preAllocatedQuantity,
		AvailableStock:       availableStock,
		PendingProduction:    pendingProduction,
		ShippedQuantity:      item.ShippedQuantity,
	}, nil
}

// GetReservationInfoBatch 批量获取订单明细的库存占用信息
// Requirements: 1.1, 1.2, 1.3, 1.4
func (s *InventoryReservationService) GetReservationInfoBatch(ctx context.Context, itemIDs []uint64) (map[uint64]*model.ReservationInfo, error) {
	if len(itemIDs) == 0 {
		return make(map[uint64]*model.ReservationInfo), nil
	}

	result := make(map[uint64]*model.ReservationInfo)

	// Get all reservations for these items
	reservations, err := s.reservationRepo.BatchFindByItemIDs(ctx, itemIDs)
	if err != nil {
		return nil, err
	}

	// Get all pre-allocated quantities for these items
	preAllocatedMap, err := s.boxCodeRepo.BatchGetPreAllocatedQuantityByItemIDs(ctx, itemIDs)
	if err != nil {
		preAllocatedMap = make(map[uint64]int)
	}

	// Collect product IDs for batch stock query
	productStockCache := make(map[uint64]int)

	// Process each item
	for _, itemID := range itemIDs {
		item, err := s.salesOrderItemRepo.FindByID(ctx, itemID)
		if err != nil {
			continue // Skip items that don't exist
		}

		// Get reserved quantity
		reservedQuantity := 0
		if reservation, ok := reservations[itemID]; ok {
			reservedQuantity = reservation.ReservedQuantity
		}

		// Get pre-allocated quantity
		preAllocatedQuantity := 0
		if preAlloc, ok := preAllocatedMap[itemID]; ok {
			preAllocatedQuantity = preAlloc
		}

		// Get general pool stock (with caching)
		// 实际库存 = 通用库存池（普通入库的库存，不包含直发区）
		availableStock, ok := productStockCache[item.ProductID]
		if !ok {
			availableStock, err = s.boxCodeRepo.GetGeneralPoolQuantity(ctx, item.ProductID)
			if err != nil {
				availableStock = 0
			}
			productStockCache[item.ProductID] = availableStock
		}

		// Calculate pending production (考虑预分配库存)
		pendingProduction := calculatePendingProductionWithPreAlloc(item.Quantity, reservedQuantity, item.ShippedQuantity, preAllocatedQuantity)

		result[itemID] = &model.ReservationInfo{
			ItemID:               itemID,
			OrderQuantity:        item.Quantity,
			ReservedQuantity:     reservedQuantity,
			PreAllocatedQuantity: preAllocatedQuantity,
			AvailableStock:       availableStock,
			PendingProduction:    pendingProduction,
			ShippedQuantity:      item.ShippedQuantity,
		}
	}

	return result, nil
}

// calculatePendingProduction 计算待生产数量
// Requirements: 1.3, 1.4 - pending = max(0, order_qty - reserved - shipped)
func calculatePendingProduction(orderQuantity, reservedQuantity, shippedQuantity int) int {
	pending := orderQuantity - reservedQuantity - shippedQuantity
	if pending < 0 {
		return 0
	}
	return pending
}

// calculatePendingProductionWithPreAlloc 计算待生产数量（考虑预分配库存）
// 待生产 = max(0, 订单数量 - 占用库存 - 已出库 - 预分配入库)
func calculatePendingProductionWithPreAlloc(orderQuantity, reservedQuantity, shippedQuantity, preAllocatedQuantity int) int {
	pending := orderQuantity - reservedQuantity - shippedQuantity - preAllocatedQuantity
	if pending < 0 {
		return 0
	}
	return pending
}

// sortItemsByDeliveryPriority 按交期优先级排序订单明细
// Requirements: 2.1, 2.2, 2.3
// - Items with earlier delivery date come first
// - Items with same delivery date are sorted by creation time
// - Items without delivery date come last
func sortItemsByDeliveryPriority(items []model.SalesOrderItemWithReservation) {
	sort.Slice(items, func(i, j int) bool {
		itemI := items[i]
		itemJ := items[j]

		// Both have delivery dates
		if itemI.DeliveryDate != nil && itemJ.DeliveryDate != nil {
			if !itemI.DeliveryDate.Equal(*itemJ.DeliveryDate) {
				return itemI.DeliveryDate.Before(*itemJ.DeliveryDate)
			}
			// Same delivery date, sort by creation time
			return itemI.CreatedAt.Before(itemJ.CreatedAt)
		}

		// Only itemI has delivery date - it comes first
		if itemI.DeliveryDate != nil && itemJ.DeliveryDate == nil {
			return true
		}

		// Only itemJ has delivery date - it comes first
		if itemI.DeliveryDate == nil && itemJ.DeliveryDate != nil {
			return false
		}

		// Neither has delivery date - sort by creation time
		return itemI.CreatedAt.Before(itemJ.CreatedAt)
	})
}

// SortItemsByDeliveryPriorityForTest exports the sorting function for testing
// This is a wrapper that allows property tests to verify the sorting logic
func SortItemsByDeliveryPriorityForTest(items []model.SalesOrderItemWithReservation) {
	sortItemsByDeliveryPriority(items)
}

// CalculatePendingProductionForTest exports the calculation function for testing
func CalculatePendingProductionForTest(orderQuantity, reservedQuantity, shippedQuantity int) int {
	return calculatePendingProduction(orderQuantity, reservedQuantity, shippedQuantity)
}

// TestableReservationInfo is a struct for property testing without database dependencies
type TestableReservationInfo struct {
	OrderQuantity     int
	ReservedQuantity  int
	AvailableStock    int
	ShippedQuantity   int
	PendingProduction int
}

// CalculateReservationInfoForTest calculates reservation info for testing
// This simulates the calculation logic without database access
func CalculateReservationInfoForTest(orderQuantity, reservedQuantity, availableStock, shippedQuantity int) TestableReservationInfo {
	pendingProduction := calculatePendingProduction(orderQuantity, reservedQuantity, shippedQuantity)
	return TestableReservationInfo{
		OrderQuantity:     orderQuantity,
		ReservedQuantity:  reservedQuantity,
		AvailableStock:    availableStock,
		ShippedQuantity:   shippedQuantity,
		PendingProduction: pendingProduction,
	}
}

// TestableBoxCode represents a box code for testing
type TestableBoxCode struct {
	ProductID      uint64
	Quantity       int
	Status         string
	IsPreAllocated bool
	IsFrozen       bool
	QualityStatus  string
	ExpiryDate     *time.Time
}

// CalculateGeneralPoolQuantityForTest calculates general pool quantity for testing
// This simulates the logic: sum of quantity for non-pre-allocated, on_shelf, not frozen, good quality, not expired
func CalculateGeneralPoolQuantityForTest(boxCodes []TestableBoxCode, productID uint64) int {
	total := 0
	now := time.Now()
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
		if bc.ExpiryDate != nil && bc.ExpiryDate.Before(now) {
			continue
		}
		if bc.Quantity <= 0 {
			continue
		}
		total += bc.Quantity
	}
	return total
}

// AllocationResult represents the result of inventory allocation for a single item
type AllocationResult struct {
	ItemID           uint64 // 订单明细ID
	ProductID        uint64 // 产品ID
	RequestedQty     int    // 请求数量（需要从通用库存占用的数量）
	AllocatedQty     int    // 分配数量
	PreviousReserved int    // 之前已占用数量
	PreAllocatedQty  int    // 预分配库存数量（直发区）
}

// allocateInventory 按交期优先级分配库存
// Requirements: 2.4, 3.2, 3.3
// - 按交期优先级分配库存
// - 确保分配数量不超过可用库存
// - 考虑预分配库存：需要占用的数量 = 订单需求 - 已出库 - 预分配库存
// - 返回每个明细的分配结果
func (s *InventoryReservationService) allocateInventory(
	items []model.SalesOrderItemWithReservation,
	availableStock int,
) []AllocationResult {
	if len(items) == 0 {
		return nil
	}

	// Sort items by delivery priority
	sortItemsByDeliveryPriority(items)

	results := make([]AllocationResult, 0, len(items))
	remainingStock := availableStock

	for _, item := range items {
		// Calculate how much this item needs (order quantity - shipped quantity)
		totalNeeded := item.Quantity - item.ShippedQuantity
		if totalNeeded < 0 {
			totalNeeded = 0
		}

		// 需要从通用库存占用的数量 = 总需求 - 预分配库存
		// 预分配库存已经专属于该订单，不需要再从通用库存占用
		neededFromGeneralPool := totalNeeded - item.PreAllocatedQty
		if neededFromGeneralPool < 0 {
			neededFromGeneralPool = 0
		}

		// Determine allocation amount
		var allocatedQty int
		if remainingStock >= neededFromGeneralPool {
			// Sufficient stock - allocate full amount needed
			allocatedQty = neededFromGeneralPool
		} else if remainingStock > 0 {
			// Partial stock - allocate what's available
			allocatedQty = remainingStock
		} else {
			// No stock left
			allocatedQty = 0
		}

		// Deduct from remaining stock
		remainingStock -= allocatedQty

		results = append(results, AllocationResult{
			ItemID:           item.ID,
			ProductID:        item.ProductID,
			RequestedQty:     neededFromGeneralPool,
			AllocatedQty:     allocatedQty,
			PreviousReserved: item.ReservedQuantity,
			PreAllocatedQty:  item.PreAllocatedQty,
		})
	}

	return results
}

// AllocateInventoryForTest exports the allocation function for property testing
// This allows testing the allocation logic without database dependencies
func AllocateInventoryForTest(items []model.SalesOrderItemWithReservation, availableStock int) []AllocationResult {
	s := &InventoryReservationService{}
	return s.allocateInventory(items, availableStock)
}

// ReserveOnOrderCreate 创建订单时占用库存
// Requirements: 3.1, 3.2, 3.3, 3.4
// - 检查可用库存
// - 按交期优先级分配
// - 处理优先级抢占（新订单交期更早时重新分配）
func (s *InventoryReservationService) ReserveOnOrderCreate(ctx context.Context, orderID uint64) error {
	db := s.reservationRepo.GetDB()
	if db == nil {
		return errors.New("database not connected")
	}

	// Use transaction for consistency
	return db.Transaction(func(tx *gorm.DB) error {
		// Get order items
		items, err := s.salesOrderItemRepo.FindByOrderID(ctx, orderID)
		if err != nil {
			return err
		}

		if len(items) == 0 {
			return nil // No items to reserve
		}

		// Group items by product for batch processing
		productItems := make(map[uint64][]model.SalesOrderItem)
		for _, item := range items {
			productItems[item.ProductID] = append(productItems[item.ProductID], item)
		}

		// Process each product
		for productID, orderItems := range productItems {
			if err := s.reserveForProduct(ctx, tx, orderID, productID, orderItems); err != nil {
				return err
			}
		}

		return nil
	})
}

// ReserveOnInbound 入库上架时分配库存
// Requirements: 4.1, 4.2, 4.3, 4.4
// - 检查等待库存的订单
// - 按交期优先级分配新入库库存
// - 排除预分配箱码
// - 只有状态变为on_shelf时才触发分配
func (s *InventoryReservationService) ReserveOnInbound(ctx context.Context, productID uint64, quantity int, isPreAllocated bool) error {
	// Requirements 4.3: Pre-allocated box codes should not trigger general pool allocation
	if isPreAllocated {
		return nil
	}

	// Requirements 4.4: Only trigger when box code becomes on_shelf (caller ensures this)
	if quantity <= 0 {
		return nil
	}

	db := s.reservationRepo.GetDB()
	if db == nil {
		return errors.New("database not connected")
	}

	// Use transaction for consistency
	return db.Transaction(func(tx *gorm.DB) error {
		// Requirements 4.1: Check if there are orders waiting for inventory
		pendingItems, err := s.reservationRepo.GetPendingItemsByProductWithTx(ctx, tx, productID)
		if err != nil {
			return err
		}

		// No orders waiting for this product
		if len(pendingItems) == 0 {
			return nil
		}

		// Get current available stock with lock
		availableStock, err := s.boxCodeRepo.GetGeneralPoolQuantityWithLock(ctx, tx, productID)
		if err != nil {
			return err
		}

		// Requirements 4.2: Allocate by delivery date priority
		// The pendingItems are already sorted by delivery priority from the repository
		results := s.allocateInventory(pendingItems, availableStock)

		// Apply allocation results
		for _, result := range results {
			if result.AllocatedQty == result.PreviousReserved {
				// No change needed
				continue
			}

			existingReservation, err := s.reservationRepo.FindByItemID(ctx, result.ItemID)
			if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}

			if existingReservation != nil {
				// Update existing reservation
				if err := s.reservationRepo.UpdateReservedQuantityWithTx(ctx, tx, existingReservation.ID, result.AllocatedQty); err != nil {
					return err
				}
			} else if result.AllocatedQty > 0 {
				// Create new reservation for item that didn't have one
				item, err := s.salesOrderItemRepo.FindByID(ctx, result.ItemID)
				if err != nil {
					return err
				}
				reservation := &model.InventoryReservation{
					SalesOrderID:     item.SalesOrderID,
					SalesOrderItemID: result.ItemID,
					ProductID:        result.ProductID,
					ReservedQuantity: result.AllocatedQty,
				}
				if err := s.reservationRepo.CreateWithTx(ctx, tx, reservation); err != nil {
					return err
				}
			}
		}

		return nil
	})
}

// ReserveOnInboundForTest is a testable version of ReserveOnInbound logic
// This allows property testing without database dependencies
// Returns the allocation results for the given pending items and new inbound quantity
func ReserveOnInboundForTest(
	pendingItems []model.SalesOrderItemWithReservation,
	currentAvailableStock int,
	inboundQuantity int,
	isPreAllocated bool,
) []AllocationResult {
	// Requirements 4.3: Pre-allocated box codes should not trigger allocation
	if isPreAllocated {
		return nil
	}

	// Requirements 4.4: Only trigger when quantity > 0
	if inboundQuantity <= 0 {
		return nil
	}

	// Requirements 4.1: No pending items means no allocation needed
	if len(pendingItems) == 0 {
		return nil
	}

	// The new available stock after inbound
	newAvailableStock := currentAvailableStock + inboundQuantity

	// Requirements 4.2: Allocate by delivery date priority
	s := &InventoryReservationService{}
	return s.allocateInventory(pendingItems, newAvailableStock)
}

// ReleaseOnOrderCancel 取消订单时释放库存
// Requirements: 5.1, 5.2, 5.3
// - 释放订单所有明细的占用
// - 重新分配给其他等待的订单
func (s *InventoryReservationService) ReleaseOnOrderCancel(ctx context.Context, orderID uint64) error {
	db := s.reservationRepo.GetDB()
	if db == nil {
		return errors.New("database not connected")
	}

	// Use transaction for consistency
	return db.Transaction(func(tx *gorm.DB) error {
		// Requirements 5.1: Get all reservations for this order
		reservations, err := s.reservationRepo.FindByOrderID(ctx, orderID)
		if err != nil {
			return err
		}

		if len(reservations) == 0 {
			return nil // No reservations to release
		}

		// Collect product IDs that need reallocation
		productIDs := make(map[uint64]bool)
		for _, reservation := range reservations {
			if reservation.ReservedQuantity > 0 {
				productIDs[reservation.ProductID] = true
			}
		}

		// Requirements 5.1: Delete all reservations for this order
		if err := s.reservationRepo.DeleteByOrderIDWithTx(ctx, tx, orderID); err != nil {
			return err
		}

		// Requirements 5.2, 5.3: Reallocate released stock to other waiting orders
		for productID := range productIDs {
			if err := s.reallocateForProduct(ctx, tx, productID); err != nil {
				return err
			}
		}

		return nil
	})
}

// reallocateForProduct reallocates inventory for a product to waiting orders
// Requirements: 5.2, 5.3 - Reallocate by delivery date priority
func (s *InventoryReservationService) reallocateForProduct(ctx context.Context, tx *gorm.DB, productID uint64) error {
	// Get available stock with lock
	availableStock, err := s.boxCodeRepo.GetGeneralPoolQuantityWithLock(ctx, tx, productID)
	if err != nil {
		return err
	}

	// Get all pending items for this product (sorted by delivery priority)
	pendingItems, err := s.reservationRepo.GetPendingItemsByProductWithTx(ctx, tx, productID)
	if err != nil {
		return err
	}

	if len(pendingItems) == 0 {
		return nil // No pending items to allocate
	}

	// Allocate inventory based on delivery priority
	results := s.allocateInventory(pendingItems, availableStock)

	// Apply allocation results
	for _, result := range results {
		if result.AllocatedQty == result.PreviousReserved {
			// No change needed
			continue
		}

		existingReservation, err := s.reservationRepo.FindByItemID(ctx, result.ItemID)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		if existingReservation != nil {
			// Update existing reservation
			if err := s.reservationRepo.UpdateReservedQuantityWithTx(ctx, tx, existingReservation.ID, result.AllocatedQty); err != nil {
				return err
			}
		} else if result.AllocatedQty > 0 {
			// Create new reservation for item that didn't have one
			item, err := s.salesOrderItemRepo.FindByID(ctx, result.ItemID)
			if err != nil {
				return err
			}
			reservation := &model.InventoryReservation{
				SalesOrderID:     item.SalesOrderID,
				SalesOrderItemID: result.ItemID,
				ProductID:        result.ProductID,
				ReservedQuantity: result.AllocatedQty,
			}
			if err := s.reservationRepo.CreateWithTx(ctx, tx, reservation); err != nil {
				return err
			}
		}
	}

	return nil
}

// RecalculateOnQuantityChange 修改订单数量时重新计算
// Requirements: 6.1, 6.2, 6.3, 6.4
// - 处理数量增加（尝试占用更多）
// - 处理数量减少（释放多余占用）
// - 校验修改后数量不小于已出库数量
func (s *InventoryReservationService) RecalculateOnQuantityChange(ctx context.Context, itemID uint64, newQuantity int) error {
	db := s.reservationRepo.GetDB()
	if db == nil {
		return errors.New("database not connected")
	}

	// Use transaction for consistency
	return db.Transaction(func(tx *gorm.DB) error {
		// Get the sales order item
		item, err := s.salesOrderItemRepo.FindByID(ctx, itemID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("订单明细不存在")
			}
			return err
		}

		// Requirements 6.4: Validate new quantity is not less than shipped quantity
		if newQuantity < item.ShippedQuantity {
			return ErrQuantityBelowShipped
		}

		// Get current reservation
		currentReservation, err := s.reservationRepo.FindByItemID(ctx, itemID)
		currentReserved := 0
		if err == nil && currentReservation != nil {
			currentReserved = currentReservation.ReservedQuantity
		}

		// Calculate needed quantity change
		oldNeeded := item.Quantity - item.ShippedQuantity
		if oldNeeded < 0 {
			oldNeeded = 0
		}
		newNeeded := newQuantity - item.ShippedQuantity
		if newNeeded < 0 {
			newNeeded = 0
		}

		// Requirements 6.1: Handle quantity increase - try to reserve more
		if newNeeded > oldNeeded {
			// Need more inventory
			additionalNeeded := newNeeded - currentReserved
			if additionalNeeded > 0 {
				// Get available stock with lock
				availableStock, err := s.boxCodeRepo.GetGeneralPoolQuantityWithLock(ctx, tx, item.ProductID)
				if err != nil {
					return err
				}

				// Get total reserved for this product (excluding current item)
				totalReserved, err := s.reservationRepo.GetTotalReservedByProductWithTx(ctx, tx, item.ProductID)
				if err != nil {
					return err
				}
				totalReservedExcludingCurrent := totalReserved - currentReserved
				if totalReservedExcludingCurrent < 0 {
					totalReservedExcludingCurrent = 0
				}

				// Calculate how much more we can reserve (stock not reserved by others)
				freeStock := availableStock - totalReservedExcludingCurrent
				if freeStock < 0 {
					freeStock = 0
				}

				// New reservation amount - capped at available stock and new needed
				newReserved := currentReserved + additionalNeeded

				// Cap at what's actually available
				maxReservable := freeStock
				if newReserved > maxReservable {
					newReserved = maxReservable
				}
				if newReserved > newNeeded {
					newReserved = newNeeded
				}
				// Ensure we don't go below current reserved
				if newReserved < currentReserved {
					newReserved = currentReserved
				}

				// Update or create reservation
				if currentReservation != nil {
					if err := s.reservationRepo.UpdateReservedQuantityWithTx(ctx, tx, currentReservation.ID, newReserved); err != nil {
						return err
					}
				} else if newReserved > 0 {
					reservation := &model.InventoryReservation{
						SalesOrderID:     item.SalesOrderID,
						SalesOrderItemID: itemID,
						ProductID:        item.ProductID,
						ReservedQuantity: newReserved,
					}
					if err := s.reservationRepo.CreateWithTx(ctx, tx, reservation); err != nil {
						return err
					}
				}
			}
		} else if newNeeded < oldNeeded {
			// Requirements 6.2: Handle quantity decrease - release excess reservation
			if currentReserved > newNeeded {
				// Need to release some reservation
				if currentReservation != nil {
					if newNeeded > 0 {
						if err := s.reservationRepo.UpdateReservedQuantityWithTx(ctx, tx, currentReservation.ID, newNeeded); err != nil {
							return err
						}
					} else {
						// Delete reservation if no longer needed
						if err := s.reservationRepo.DeleteByItemIDWithTx(ctx, tx, itemID); err != nil {
							return err
						}
					}
				}

				// Requirements 6.3: Reallocate released stock to other waiting orders
				if err := s.reallocateForProduct(ctx, tx, item.ProductID); err != nil {
					return err
				}
			}
		}

		return nil
	})
}

// ReleaseOnOrderCancelForTest is a testable version of ReleaseOnOrderCancel logic
// This allows property testing without database dependencies
// Returns the reallocation results after releasing reservations
func ReleaseOnOrderCancelForTest(
	releasedReservations []model.InventoryReservation,
	pendingItemsByProduct map[uint64][]model.SalesOrderItemWithReservation,
	availableStockByProduct map[uint64]int,
) map[uint64][]AllocationResult {
	if len(releasedReservations) == 0 {
		return nil
	}

	// Collect product IDs that need reallocation
	productIDs := make(map[uint64]bool)
	for _, reservation := range releasedReservations {
		if reservation.ReservedQuantity > 0 {
			productIDs[reservation.ProductID] = true
		}
	}

	// Reallocate for each product
	results := make(map[uint64][]AllocationResult)
	s := &InventoryReservationService{}

	for productID := range productIDs {
		pendingItems, ok := pendingItemsByProduct[productID]
		if !ok || len(pendingItems) == 0 {
			continue
		}

		availableStock, ok := availableStockByProduct[productID]
		if !ok {
			availableStock = 0
		}

		// Allocate inventory based on delivery priority
		allocationResults := s.allocateInventory(pendingItems, availableStock)
		if len(allocationResults) > 0 {
			results[productID] = allocationResults
		}
	}

	return results
}

// RecalculateOnQuantityChangeForTest is a testable version of RecalculateOnQuantityChange logic
// This allows property testing without database dependencies
type QuantityChangeResult struct {
	NewReserved       int  // New reserved quantity for the item
	ReleasedQuantity  int  // Quantity released (if any)
	NeedsReallocation bool // Whether reallocation is needed
	Error             error
}

func RecalculateOnQuantityChangeForTest(
	orderQuantity int,
	shippedQuantity int,
	currentReserved int,
	newQuantity int,
	availableStock int,
	totalReservedForProduct int,
) QuantityChangeResult {
	// Validate new quantity is not less than shipped quantity
	if newQuantity < shippedQuantity {
		return QuantityChangeResult{Error: ErrQuantityBelowShipped}
	}

	// Calculate needed quantities
	oldNeeded := orderQuantity - shippedQuantity
	if oldNeeded < 0 {
		oldNeeded = 0
	}
	newNeeded := newQuantity - shippedQuantity
	if newNeeded < 0 {
		newNeeded = 0
	}

	result := QuantityChangeResult{
		NewReserved:       currentReserved,
		ReleasedQuantity:  0,
		NeedsReallocation: false,
	}

	// Handle quantity increase
	if newNeeded > oldNeeded {
		additionalNeeded := newNeeded - currentReserved
		if additionalNeeded > 0 {
			// Calculate free stock (stock not reserved by other items)
			totalReservedExcludingCurrent := totalReservedForProduct - currentReserved
			if totalReservedExcludingCurrent < 0 {
				totalReservedExcludingCurrent = 0
			}
			freeStock := availableStock - totalReservedExcludingCurrent
			if freeStock < 0 {
				freeStock = 0
			}

			// New reservation amount - capped at available stock and new needed
			newReserved := currentReserved + additionalNeeded

			// Cap at what's actually available (freeStock + what we already have)
			maxReservable := freeStock
			if currentReserved < availableStock {
				maxReservable = availableStock - totalReservedExcludingCurrent
			}
			if newReserved > maxReservable {
				newReserved = maxReservable
			}
			if newReserved > newNeeded {
				newReserved = newNeeded
			}
			// Ensure we don't go below current reserved (shouldn't happen but safety check)
			if newReserved < currentReserved {
				newReserved = currentReserved
			}

			result.NewReserved = newReserved
		}
	} else if newNeeded < oldNeeded {
		// Handle quantity decrease
		if currentReserved > newNeeded {
			result.ReleasedQuantity = currentReserved - newNeeded
			result.NewReserved = newNeeded
			result.NeedsReallocation = true
		}
	}

	return result
}

// reserveForProduct handles reservation for a single product
// This implements priority preemption: when new order has earlier delivery date,
// it will preempt inventory from orders with later delivery dates
func (s *InventoryReservationService) reserveForProduct(
	ctx context.Context,
	tx *gorm.DB,
	orderID uint64,
	productID uint64,
	newItems []model.SalesOrderItem,
) error {
	// Get available stock with lock to prevent concurrent over-allocation
	physicalStock, err := s.boxCodeRepo.GetGeneralPoolQuantityWithLock(ctx, tx, productID)
	if err != nil {
		return err
	}

	// Get all existing pending items for this product (including their current reservations)
	// EXCLUDING items from the current order (they are in newItems)
	existingItems, err := s.reservationRepo.GetPendingItemsByProductExcludingOrderWithTx(ctx, tx, productID, orderID)
	if err != nil {
		return err
	}

	// Get pre-allocated quantities for new items
	newItemIDs := make([]uint64, len(newItems))
	for i, item := range newItems {
		newItemIDs[i] = item.ID
	}
	preAllocatedMap, err := s.boxCodeRepo.BatchGetPreAllocatedQuantityByItemIDs(ctx, newItemIDs)
	if err != nil {
		preAllocatedMap = make(map[uint64]int)
	}

	// Convert new items to SalesOrderItemWithReservation format
	newItemsWithReservation := make([]model.SalesOrderItemWithReservation, 0, len(newItems))
	for _, item := range newItems {
		preAllocQty := 0
		if qty, ok := preAllocatedMap[item.ID]; ok {
			preAllocQty = qty
		}
		newItemsWithReservation = append(newItemsWithReservation, model.SalesOrderItemWithReservation{
			SalesOrderItem:   item,
			ReservedQuantity: 0, // New items have no reservation yet
			PreAllocatedQty:  preAllocQty,
		})
	}

	// Combine existing items and new items
	allItems := append(existingItems, newItemsWithReservation...)

	// Sort ALL items by delivery priority (this enables preemption)
	sortItemsByDeliveryPriority(allItems)

	// Reallocate inventory based on priority
	results := s.allocateInventory(allItems, physicalStock)

	// Apply allocation results
	for _, result := range results {
		// Check if this is a new item (belongs to current order)
		isNewItem := false
		for _, newItem := range newItems {
			if newItem.ID == result.ItemID {
				isNewItem = true
				break
			}
		}

		if isNewItem {
			// Create new reservation for new item
			if result.AllocatedQty > 0 {
				reservation := &model.InventoryReservation{
					SalesOrderID:     orderID,
					SalesOrderItemID: result.ItemID,
					ProductID:        productID,
					ReservedQuantity: result.AllocatedQty,
				}
				if err := s.reservationRepo.CreateWithTx(ctx, tx, reservation); err != nil {
					return err
				}
			}
		} else {
			// Update existing reservation if changed (preemption case)
			if result.AllocatedQty != result.PreviousReserved {
				existingReservation, err := s.reservationRepo.FindByItemID(ctx, result.ItemID)
				if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
					return err
				}

				if existingReservation != nil {
					if result.AllocatedQty > 0 {
						if err := s.reservationRepo.UpdateReservedQuantityWithTx(ctx, tx, existingReservation.ID, result.AllocatedQty); err != nil {
							return err
						}
					} else {
						// Delete reservation if no longer allocated
						if err := s.reservationRepo.DeleteByItemIDWithTx(ctx, tx, result.ItemID); err != nil {
							return err
						}
					}
				} else if result.AllocatedQty > 0 {
					// Create new reservation for existing item that didn't have one
					item, err := s.salesOrderItemRepo.FindByID(ctx, result.ItemID)
					if err != nil {
						return err
					}
					reservation := &model.InventoryReservation{
						SalesOrderID:     item.SalesOrderID,
						SalesOrderItemID: result.ItemID,
						ProductID:        productID,
						ReservedQuantity: result.AllocatedQty,
					}
					if err := s.reservationRepo.CreateWithTx(ctx, tx, reservation); err != nil {
						return err
					}
				}
			}
		}
	}

	return nil
}

// PreAllocationStockInfo 预分配标签界面的库存信息
type PreAllocationStockInfo struct {
	GeneralPoolStock     int `json:"generalPoolStock"`     // 通用库存池数量（不含预分配）
	ItemReservedQty      int `json:"itemReservedQty"`      // 该订单明细自己占用的库存数量
	AvailableStock       int `json:"availableStock"`       // 可用库存 = 该订单自己占用的库存
	PreAllocatedQuantity int `json:"preAllocatedQuantity"` // 该订单明细已有的预分配入库数量
	NeedProductionQty    int `json:"needProductionQty"`    // 需要生产数量
}

// GetPreAllocationStockInfo 获取预分配标签界面需要的库存信息
// 用于预分配标签打印界面显示正确的可用库存和需要生产数量
// 对于预分配标签界面：
// - 可用库存 = 该订单明细自己占用的库存（这些库存是专属于该订单的）
// - 需要生产数量 = 待发数量 - 该订单自己占用的库存 - 已预分配入库
func (s *InventoryReservationService) GetPreAllocationStockInfo(ctx context.Context, itemID uint64) (*PreAllocationStockInfo, error) {
	// Get the sales order item
	item, err := s.salesOrderItemRepo.FindByID(ctx, itemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("订单明细不存在")
		}
		return nil, err
	}

	// 1. 获取通用库存池数量（不含预分配库存）
	generalPoolStock, err := s.boxCodeRepo.GetGeneralPoolQuantity(ctx, item.ProductID)
	if err != nil {
		return nil, err
	}

	// 2. 获取该订单明细自己占用的库存数量
	reservation, err := s.reservationRepo.FindByItemID(ctx, itemID)
	itemReservedQty := 0
	if err == nil && reservation != nil {
		itemReservedQty = reservation.ReservedQuantity
	}

	// 3. 获取该订单明细已有的预分配入库数量
	preAllocatedQuantity, err := s.boxCodeRepo.GetPreAllocatedQuantityByItemID(ctx, itemID)
	if err != nil {
		preAllocatedQuantity = 0
	}

	// 4. 可用库存 = 该订单明细自己占用的库存
	// 这些库存是专属于该订单的，可以用于预分配生产
	availableStock := itemReservedQty

	// 5. 计算需要生产数量 = 待发数量 - 该订单自己占用的库存 - 已预分配入库
	remainingQty := item.Quantity - item.ShippedQuantity
	if remainingQty < 0 {
		remainingQty = 0
	}
	needProductionQty := remainingQty - itemReservedQty - preAllocatedQuantity
	if needProductionQty < 0 {
		needProductionQty = 0
	}

	return &PreAllocationStockInfo{
		GeneralPoolStock:     generalPoolStock,
		ItemReservedQty:      itemReservedQty,
		AvailableStock:       availableStock,
		PreAllocatedQuantity: preAllocatedQuantity,
		NeedProductionQty:    needProductionQty,
	}, nil
}

// RecalculateAfterPick 拣货后重新计算库存占用
// 当库存被拣走后，需要重新分配剩余库存给等待的订单
func (s *InventoryReservationService) RecalculateAfterPick(ctx context.Context, productID uint64) error {
	db := s.reservationRepo.GetDB()
	if db == nil {
		return errors.New("database not connected")
	}

	// Use transaction for consistency
	return db.Transaction(func(tx *gorm.DB) error {
		// 1. 获取当前通用库存池的可用库存（带锁）
		availableStock, err := s.boxCodeRepo.GetGeneralPoolQuantityWithLock(ctx, tx, productID)
		if err != nil {
			return err
		}

		// 2. 获取所有等待库存的订单明细（按交期优先级排序）
		pendingItems, err := s.reservationRepo.GetPendingItemsByProductWithTx(ctx, tx, productID)
		if err != nil {
			return err
		}

		if len(pendingItems) == 0 {
			return nil // 没有等待的订单
		}

		// 3. 按交期优先级重新分配库存
		results := s.allocateInventory(pendingItems, availableStock)

		// 4. 更新库存占用记录
		for _, result := range results {
			existingReservation, err := s.reservationRepo.FindByItemID(ctx, result.ItemID)
			if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}

			if existingReservation != nil {
				// 更新现有占用记录
				if result.AllocatedQty != existingReservation.ReservedQuantity {
					if result.AllocatedQty > 0 {
						if err := s.reservationRepo.UpdateReservedQuantityWithTx(ctx, tx, existingReservation.ID, result.AllocatedQty); err != nil {
							return err
						}
					} else {
						// 删除占用记录（库存不足）
						if err := s.reservationRepo.DeleteByItemIDWithTx(ctx, tx, result.ItemID); err != nil {
							return err
						}
					}
				}
			} else if result.AllocatedQty > 0 {
				// 创建新的占用记录
				item, err := s.salesOrderItemRepo.FindByID(ctx, result.ItemID)
				if err != nil {
					return err
				}
				reservation := &model.InventoryReservation{
					SalesOrderID:     item.SalesOrderID,
					SalesOrderItemID: result.ItemID,
					ProductID:        result.ProductID,
					ReservedQuantity: result.AllocatedQty,
				}
				if err := s.reservationRepo.CreateWithTx(ctx, tx, reservation); err != nil {
					return err
				}
			}
		}

		return nil
	})
}
