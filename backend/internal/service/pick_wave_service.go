package service

import (
	"context"
	"errors"
	"time"

	"wms/internal/model"
	"wms/internal/pkg/database"
	"wms/internal/repository"

	"gorm.io/gorm"
)

var (
	// ErrPickWaveNotFound is returned when pick wave is not found
	ErrPickWaveNotFound = errors.New("波次不存在")
	// ErrPickWaveCannotDelete is returned when wave cannot be deleted
	ErrPickWaveCannotDelete = errors.New("波次状态不允许删除")
	// ErrPickWaveOrdersRequired is returned when no orders are provided
	ErrPickWaveOrdersRequired = errors.New("请选择出库单")
	// ErrPickWaveOrderNotPending is returned when order is not in pending status
	ErrPickWaveOrderNotPending = errors.New("出库单状态不允许加入波次")
)

// PickWaveService handles pick wave business logic
type PickWaveService struct {
	waveRepo    *repository.PickWaveRepository
	orderRepo   *repository.OutboundOrderRepository
	productRepo *repository.ProductRepository
	userRepo    *repository.UserRepository
}

// NewPickWaveService creates a new PickWaveService
func NewPickWaveService() *PickWaveService {
	return &PickWaveService{
		waveRepo:    repository.NewPickWaveRepository(),
		orderRepo:   repository.NewOutboundOrderRepository(),
		productRepo: repository.NewProductRepository(),
		userRepo:    repository.NewUserRepository(),
	}
}

// PickWaveListRequest represents the request for listing pick waves
type PickWaveListRequest struct {
	WaveNo    string `form:"waveNo"`
	Status    string `form:"status"`
	StartDate string `form:"startDate"`
	EndDate   string `form:"endDate"`
	Page      int    `form:"page,default=1"`
	PageSize  int    `form:"pageSize,default=10"`
}

// PickWaveListResponse represents a pick wave in the list response
type PickWaveListResponse struct {
	ID             uint64 `json:"id"`
	WaveNo         string `json:"waveNo"`
	Status         string `json:"status"`
	StatusText     string `json:"statusText"`
	TotalOrders    int    `json:"totalOrders"`
	TotalItems     int    `json:"totalItems"`
	TotalQuantity  int    `json:"totalQuantity"`
	PickedQuantity int    `json:"pickedQuantity"`
	Progress       string `json:"progress"`
	CreatedBy      string `json:"createdBy"`
	CreatedAt      string `json:"createdAt"`
	StartedAt      string `json:"startedAt"`
	CompletedAt    string `json:"completedAt"`
}

// List returns a paginated list of pick waves
func (s *PickWaveService) List(ctx context.Context, req *PickWaveListRequest) ([]PickWaveListResponse, int64, error) {
	// Validate pagination
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}

	query := &repository.PickWaveListQuery{
		WaveNo:   req.WaveNo,
		Status:   req.Status,
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	// Parse dates
	if req.StartDate != "" {
		if t, err := time.Parse("2006-01-02", req.StartDate); err == nil {
			query.StartDate = &t
		}
	}
	if req.EndDate != "" {
		if t, err := time.Parse("2006-01-02", req.EndDate); err == nil {
			query.EndDate = &t
		}
	}

	waves, total, err := s.waveRepo.List(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	// Collect user IDs for batch query
	userIDs := make(map[uint64]bool)
	for _, wave := range waves {
		if wave.CreatedBy > 0 {
			userIDs[wave.CreatedBy] = true
		}
	}

	// Batch query user names
	userNames := make(map[uint64]string)
	if len(userIDs) > 0 {
		ids := make([]uint64, 0, len(userIDs))
		for id := range userIDs {
			ids = append(ids, id)
		}
		users, err := s.userRepo.FindByIDs(ctx, ids)
		if err == nil {
			for _, user := range users {
				userNames[user.ID] = user.Name
			}
		}
	}

	// Convert to response
	result := make([]PickWaveListResponse, len(waves))
	for i, wave := range waves {
		progress := "0%"
		if wave.TotalQuantity > 0 {
			progress = formatProgress(wave.PickedQuantity, wave.TotalQuantity)
		}

		startedAt := ""
		if wave.StartedAt != nil {
			startedAt = wave.StartedAt.Format("2006-01-02 15:04:05")
		}
		completedAt := ""
		if wave.CompletedAt != nil {
			completedAt = wave.CompletedAt.Format("2006-01-02 15:04:05")
		}

		result[i] = PickWaveListResponse{
			ID:             wave.ID,
			WaveNo:         wave.WaveNo,
			Status:         wave.Status,
			StatusText:     getWaveStatusText(wave.Status),
			TotalOrders:    wave.TotalOrders,
			TotalItems:     wave.TotalItems,
			TotalQuantity:  wave.TotalQuantity,
			PickedQuantity: wave.PickedQuantity,
			Progress:       progress,
			CreatedBy:      userNames[wave.CreatedBy],
			CreatedAt:      wave.CreatedAt.Format("2006-01-02 15:04:05"),
			StartedAt:      startedAt,
			CompletedAt:    completedAt,
		}
	}

	return result, total, nil
}

func getWaveStatusText(status string) string {
	switch status {
	case model.PickWaveStatusPending:
		return "待拣货"
	case model.PickWaveStatusPicking:
		return "拣货中"
	case model.PickWaveStatusCompleted:
		return "已完成"
	default:
		return status
	}
}

func formatProgress(picked, total int) string {
	if total <= 0 {
		return "0%"
	}
	return formatPercent(float64(picked) / float64(total) * 100)
}

func formatPercent(p float64) string {
	if p >= 100 {
		return "100%"
	}
	return formatFloat(p) + "%"
}

func formatFloat(f float64) string {
	if f == float64(int(f)) {
		return formatInt(int(f))
	}
	return formatFloatWithPrecision(f, 1)
}

func formatInt(i int) string {
	return string(rune('0'+i/10)) + string(rune('0'+i%10))
}

func formatFloatWithPrecision(f float64, precision int) string {
	// Simple implementation for percentage formatting
	intPart := int(f)
	fracPart := int((f - float64(intPart)) * 10)
	if precision == 1 {
		return string(rune('0'+intPart/10)) + string(rune('0'+intPart%10)) + "." + string(rune('0'+fracPart))
	}
	return string(rune('0'+intPart/10)) + string(rune('0'+intPart%10))
}

// CreatePickWaveRequest represents the request for creating a pick wave
type CreatePickWaveRequest struct {
	OutboundOrderIDs []uint64 `json:"outboundOrderIds" binding:"required,min=1"`
}

// Create creates a new pick wave
func (s *PickWaveService) Create(ctx context.Context, req *CreatePickWaveRequest, userID uint64) (*model.PickWave, error) {
	if len(req.OutboundOrderIDs) == 0 {
		return nil, ErrPickWaveOrdersRequired
	}

	// Validate all orders are in pending status
	totalItems := 0
	totalQuantity := 0
	for _, orderID := range req.OutboundOrderIDs {
		order, err := s.orderRepo.FindByIDWithItems(ctx, orderID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, ErrOutboundOrderNotFound
			}
			return nil, err
		}
		if order.Status != model.OutboundOrderStatusPending {
			return nil, ErrPickWaveOrderNotPending
		}
		totalItems += len(order.Items)
		for _, item := range order.Items {
			totalQuantity += item.Quantity
		}
	}

	// Generate wave number
	waveNo, err := s.waveRepo.GenerateWaveNo(ctx)
	if err != nil {
		return nil, err
	}

	// Start transaction
	db := database.GetDB()
	tx := db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Create wave
	wave := &model.PickWave{
		WaveNo:        waveNo,
		Status:        model.PickWaveStatusPending,
		TotalOrders:   len(req.OutboundOrderIDs),
		TotalItems:    totalItems,
		TotalQuantity: totalQuantity,
	}
	wave.CreatedBy = userID

	if err := tx.WithContext(ctx).Create(wave).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Add orders to wave
	orders := make([]model.PickWaveOrder, len(req.OutboundOrderIDs))
	for i, orderID := range req.OutboundOrderIDs {
		orders[i] = model.PickWaveOrder{
			WaveID:          wave.ID,
			OutboundOrderID: orderID,
			CreatedAt:       time.Now(),
		}
	}
	if err := tx.WithContext(ctx).Create(&orders).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return wave, nil
}

// PickWaveDetailResponse represents the detail response for a pick wave
type PickWaveDetailResponse struct {
	ID             uint64                  `json:"id"`
	WaveNo         string                  `json:"waveNo"`
	Status         string                  `json:"status"`
	StatusText     string                  `json:"statusText"`
	TotalOrders    int                     `json:"totalOrders"`
	TotalItems     int                     `json:"totalItems"`
	TotalQuantity  int                     `json:"totalQuantity"`
	PickedQuantity int                     `json:"pickedQuantity"`
	Progress       string                  `json:"progress"`
	CreatedBy      string                  `json:"createdBy"`
	CreatedAt      string                  `json:"createdAt"`
	StartedAt      string                  `json:"startedAt"`
	CompletedAt    string                  `json:"completedAt"`
	Orders         []PickWaveOrderResponse `json:"orders"`
}

// PickWaveOrderResponse represents an outbound order in the wave detail
type PickWaveOrderResponse struct {
	ID             uint64 `json:"id"`
	OrderNo        string `json:"orderNo"`
	SalesOrderNo   string `json:"salesOrderNo"`
	CustomerName   string `json:"customerName"`
	Status         string `json:"status"`
	StatusText     string `json:"statusText"`
	TotalQuantity  int    `json:"totalQuantity"`
	PickedQuantity int    `json:"pickedQuantity"`
	Progress       string `json:"progress"`
}

// GetByID returns a pick wave by ID with details
func (s *PickWaveService) GetByID(ctx context.Context, id uint64) (*PickWaveDetailResponse, error) {
	wave, err := s.waveRepo.FindByIDWithOrders(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPickWaveNotFound
		}
		return nil, err
	}

	// Get creator name
	createdBy := ""
	if wave.CreatedBy > 0 {
		if user, err := s.userRepo.FindByID(ctx, wave.CreatedBy); err == nil {
			createdBy = user.Name
		}
	}

	// Get order details
	orders := make([]PickWaveOrderResponse, 0, len(wave.Orders))
	for _, wo := range wave.Orders {
		order, err := s.orderRepo.FindByIDWithItems(ctx, wo.OutboundOrderID)
		if err != nil {
			continue
		}

		totalQty := 0
		pickedQty := 0
		for _, item := range order.Items {
			totalQty += item.Quantity
			pickedQty += item.PickedQuantity
		}

		salesOrderNo := ""
		customerName := ""
		// Get sales order info if needed
		// (simplified - in production would batch query)

		orders = append(orders, PickWaveOrderResponse{
			ID:             order.ID,
			OrderNo:        order.OrderNo,
			SalesOrderNo:   salesOrderNo,
			CustomerName:   customerName,
			Status:         order.Status,
			StatusText:     getOutboundStatusText(order.Status),
			TotalQuantity:  totalQty,
			PickedQuantity: pickedQty,
			Progress:       formatProgress(pickedQty, totalQty),
		})
	}

	progress := formatProgress(wave.PickedQuantity, wave.TotalQuantity)
	startedAt := ""
	if wave.StartedAt != nil {
		startedAt = wave.StartedAt.Format("2006-01-02 15:04:05")
	}
	completedAt := ""
	if wave.CompletedAt != nil {
		completedAt = wave.CompletedAt.Format("2006-01-02 15:04:05")
	}

	return &PickWaveDetailResponse{
		ID:             wave.ID,
		WaveNo:         wave.WaveNo,
		Status:         wave.Status,
		StatusText:     getWaveStatusText(wave.Status),
		TotalOrders:    wave.TotalOrders,
		TotalItems:     wave.TotalItems,
		TotalQuantity:  wave.TotalQuantity,
		PickedQuantity: wave.PickedQuantity,
		Progress:       progress,
		CreatedBy:      createdBy,
		CreatedAt:      wave.CreatedAt.Format("2006-01-02 15:04:05"),
		StartedAt:      startedAt,
		CompletedAt:    completedAt,
		Orders:         orders,
	}, nil
}

// Delete deletes a pick wave
func (s *PickWaveService) Delete(ctx context.Context, id uint64) error {
	wave, err := s.waveRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPickWaveNotFound
		}
		return err
	}

	// Can only delete pending waves
	if wave.Status != model.PickWaveStatusPending {
		return ErrPickWaveCannotDelete
	}

	// Start transaction
	db := database.GetDB()
	tx := db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Remove orders from wave
	if err := tx.WithContext(ctx).Where("wave_id = ?", id).Delete(&model.PickWaveOrder{}).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Delete wave
	now := time.Now()
	if err := tx.WithContext(ctx).Model(&model.PickWave{}).Where("id = ?", id).Update("deleted_at", now).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

// GetPendingWaves returns pending pick waves for PDA
func (s *PickWaveService) GetPendingWaves(ctx context.Context) ([]PickWaveListResponse, error) {
	waves, err := s.waveRepo.GetPendingWaves(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]PickWaveListResponse, len(waves))
	for i, wave := range waves {
		progress := formatProgress(wave.PickedQuantity, wave.TotalQuantity)
		startedAt := ""
		if wave.StartedAt != nil {
			startedAt = wave.StartedAt.Format("2006-01-02 15:04:05")
		}

		result[i] = PickWaveListResponse{
			ID:             wave.ID,
			WaveNo:         wave.WaveNo,
			Status:         wave.Status,
			StatusText:     getWaveStatusText(wave.Status),
			TotalOrders:    wave.TotalOrders,
			TotalItems:     wave.TotalItems,
			TotalQuantity:  wave.TotalQuantity,
			PickedQuantity: wave.PickedQuantity,
			Progress:       progress,
			CreatedAt:      wave.CreatedAt.Format("2006-01-02 15:04:05"),
			StartedAt:      startedAt,
		}
	}

	return result, nil
}

// WavePickTaskResponse represents a merged pick task for wave picking
type WavePickTaskResponse struct {
	ProductID        uint64                   `json:"productId"`
	ProductCode      string                   `json:"productCode"`
	ProductName      string                   `json:"productName"`
	TotalRequiredQty int                      `json:"totalRequiredQty"`
	TotalPickedQty   int                      `json:"totalPickedQty"`
	RemainingQty     int                      `json:"remainingQty"`
	OrderItems       []WavePickOrderItem      `json:"orderItems"`
	RecommendedBoxes []RecommendedBoxResponse `json:"recommendedBoxes"`
}

// WavePickOrderItem represents an order item in the wave pick task
type WavePickOrderItem struct {
	OutboundOrderID uint64 `json:"outboundOrderId"`
	OutboundOrderNo string `json:"outboundOrderNo"`
	OutboundItemID  uint64 `json:"outboundItemId"`
	RequiredQty     int    `json:"requiredQty"`
	PickedQty       int    `json:"pickedQty"`
	RemainingQty    int    `json:"remainingQty"`
}

// GetWavePickTasks returns merged pick tasks for a wave (Task 7.2)
func (s *PickWaveService) GetWavePickTasks(ctx context.Context, waveID uint64) ([]WavePickTaskResponse, error) {
	wave, err := s.waveRepo.FindByIDWithOrders(ctx, waveID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPickWaveNotFound
		}
		return nil, err
	}

	// Check wave status
	if wave.Status == model.PickWaveStatusCompleted {
		return nil, errors.New("波次已完成")
	}

	// Collect all items from all orders, grouped by product
	productTasks := make(map[uint64]*WavePickTaskResponse)

	for _, wo := range wave.Orders {
		order, err := s.orderRepo.FindByIDWithItems(ctx, wo.OutboundOrderID)
		if err != nil {
			continue
		}

		for _, item := range order.Items {
			remainingQty := item.Quantity - item.PickedQuantity
			if remainingQty <= 0 {
				continue
			}

			task, exists := productTasks[item.ProductID]
			if !exists {
				// Get product info
				product, err := s.productRepo.FindByID(ctx, item.ProductID)
				if err != nil {
					continue
				}

				task = &WavePickTaskResponse{
					ProductID:   item.ProductID,
					ProductCode: product.Code,
					ProductName: product.Name,
					OrderItems:  make([]WavePickOrderItem, 0),
				}
				productTasks[item.ProductID] = task
			}

			task.TotalRequiredQty += item.Quantity
			task.TotalPickedQty += item.PickedQuantity
			task.RemainingQty += remainingQty

			task.OrderItems = append(task.OrderItems, WavePickOrderItem{
				OutboundOrderID: order.ID,
				OutboundOrderNo: order.OrderNo,
				OutboundItemID:  item.ID,
				RequiredQty:     item.Quantity,
				PickedQty:       item.PickedQuantity,
				RemainingQty:    remainingQty,
			})
		}
	}

	// Convert to slice and add recommended boxes
	result := make([]WavePickTaskResponse, 0, len(productTasks))
	outboundService := NewOutboundOrderService()

	for _, task := range productTasks {
		if task.RemainingQty > 0 {
			// Get recommended boxes using FIFO
			product, _ := s.productRepo.FindByID(ctx, task.ProductID)
			warningDays := 30
			if product != nil && product.WarningDays != nil {
				warningDays = *product.WarningDays
			}
			task.RecommendedBoxes = outboundService.getRecommendedBoxes(ctx, task.ProductID, task.RemainingQty, warningDays)
			result = append(result, *task)
		}
	}

	return result, nil
}

// StartWave starts picking for a wave (Task 7.3)
func (s *PickWaveService) StartWave(ctx context.Context, waveID uint64, userID uint64) error {
	wave, err := s.waveRepo.FindByIDWithOrders(ctx, waveID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPickWaveNotFound
		}
		return err
	}

	if wave.Status != model.PickWaveStatusPending {
		return errors.New("波次状态不允许开始拣货")
	}

	db := database.GetDB()
	tx := db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Update wave status
	now := time.Now()
	wave.Status = model.PickWaveStatusPicking
	wave.StartedAt = &now
	wave.UpdatedBy = userID
	if err := tx.WithContext(ctx).Save(wave).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Update all associated outbound orders to picking status
	for _, wo := range wave.Orders {
		if err := tx.WithContext(ctx).Model(&model.OutboundOrder{}).
			Where("id = ? AND status = ?", wo.OutboundOrderID, model.OutboundOrderStatusPending).
			Updates(map[string]interface{}{
				"status":     model.OutboundOrderStatusPicking,
				"updated_by": userID,
			}).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit().Error
}

// CompleteWave completes a wave (Task 7.3)
func (s *PickWaveService) CompleteWave(ctx context.Context, waveID uint64, userID uint64) error {
	wave, err := s.waveRepo.FindByIDWithOrders(ctx, waveID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPickWaveNotFound
		}
		return err
	}

	if wave.Status != model.PickWaveStatusPicking {
		return errors.New("波次状态不允许完成")
	}

	// Check if all orders are fully picked
	for _, wo := range wave.Orders {
		order, err := s.orderRepo.FindByIDWithItems(ctx, wo.OutboundOrderID)
		if err != nil {
			return err
		}
		for _, item := range order.Items {
			if item.PickedQuantity < item.Quantity {
				return errors.New("波次内出库单未全部拣货完成")
			}
		}
	}

	db := database.GetDB()
	tx := db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Update wave status
	now := time.Now()
	wave.Status = model.PickWaveStatusCompleted
	wave.CompletedAt = &now
	wave.UpdatedBy = userID
	if err := tx.WithContext(ctx).Save(wave).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Update all associated outbound orders to picked status
	for _, wo := range wave.Orders {
		if err := tx.WithContext(ctx).Model(&model.OutboundOrder{}).
			Where("id = ?", wo.OutboundOrderID).
			Updates(map[string]interface{}{
				"status":     model.OutboundOrderStatusPicked,
				"updated_by": userID,
			}).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit().Error
}

// UpdateWaveProgress updates wave picked quantity (called after each pick)
func (s *PickWaveService) UpdateWaveProgress(ctx context.Context, waveID uint64) error {
	wave, err := s.waveRepo.FindByIDWithOrders(ctx, waveID)
	if err != nil {
		return err
	}

	// Calculate total picked quantity
	totalPicked := 0
	for _, wo := range wave.Orders {
		order, err := s.orderRepo.FindByIDWithItems(ctx, wo.OutboundOrderID)
		if err != nil {
			continue
		}
		for _, item := range order.Items {
			totalPicked += item.PickedQuantity
		}
	}

	wave.PickedQuantity = totalPicked
	return s.waveRepo.Update(ctx, wave)
}
