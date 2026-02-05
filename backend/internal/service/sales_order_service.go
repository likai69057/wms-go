package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/repository"
)

var (
	// ErrSalesOrderNotFound is returned when sales order is not found
	ErrSalesOrderNotFound = errors.New("销售订单不存在")
	// ErrSalesOrderNoExists is returned when order number already exists
	ErrSalesOrderNoExists = errors.New("订单号已存在")
	// ErrSalesOrderHasOutbound is returned when trying to delete an order with outbound records
	ErrSalesOrderHasOutbound = errors.New("订单已有出库记录，无法删除")
	// ErrSalesOrderCannotDelete is returned when order status doesn't allow deletion
	ErrSalesOrderCannotDelete = errors.New("订单状态不允许删除")
	// ErrSalesOrderCannotUpdate is returned when order status doesn't allow update
	ErrSalesOrderCannotUpdate = errors.New("订单状态不允许修改")
	// ErrSalesOrderItemsRequired is returned when no items are provided
	ErrSalesOrderItemsRequired = errors.New("订单明细不能为空")
	// ErrInvalidOrderStatus is returned when an invalid status is provided
	ErrInvalidOrderStatus = errors.New("无效的订单状态")
)

// SalesOrderService handles sales order business logic
type SalesOrderService struct {
	orderRepo          *repository.SalesOrderRepository
	itemRepo           *repository.SalesOrderItemRepository
	customerRepo       *repository.CustomerRepository
	productRepo        *repository.ProductRepository
	userRepo           *repository.UserRepository
	reservationService *InventoryReservationService
}

// NewSalesOrderService creates a new SalesOrderService
func NewSalesOrderService() *SalesOrderService {
	return &SalesOrderService{
		orderRepo:          repository.NewSalesOrderRepository(),
		itemRepo:           repository.NewSalesOrderItemRepository(),
		customerRepo:       repository.NewCustomerRepository(),
		productRepo:        repository.NewProductRepository(),
		userRepo:           repository.NewUserRepository(),
		reservationService: NewInventoryReservationService(),
	}
}

// SalesOrderListRequest represents the request for listing sales orders
type SalesOrderListRequest struct {
	OrderNo    string  `form:"orderNo"`
	CustomerPO string  `form:"customerPo"`
	CustomerID *uint64 `form:"customerId"`
	CreatedBy  *uint64 `form:"createdBy"`
	Status     string  `form:"status"`
	StartDate  string  `form:"startDate"`
	EndDate    string  `form:"endDate"`
	Page       int     `form:"page,default=1"`
	PageSize   int     `form:"pageSize,default=10"`
}

// SalesOrderListResponse represents a sales order in the list response
type SalesOrderListResponse struct {
	ID           uint64  `json:"id"`
	OrderNo      string  `json:"orderNo"`
	CustomerID   uint64  `json:"customerId"`
	CustomerName string  `json:"customerName"`
	Status       string  `json:"status"`
	StatusText   string  `json:"statusText"`
	TotalAmount  float64 `json:"totalAmount"`
	CustomerPO   string  `json:"customerPo"`
	Remark       string  `json:"remark"`
	OrderDate    string  `json:"orderDate"`
	CreatedBy    string  `json:"createdBy"`
	CreatedAt    string  `json:"createdAt"`
	UpdatedBy    string  `json:"updatedBy"`
	UpdatedAt    string  `json:"updatedAt"`
}

// List returns a paginated list of sales orders
func (s *SalesOrderService) List(ctx context.Context, req *SalesOrderListRequest) ([]SalesOrderListResponse, int64, error) {
	// Validate pagination
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}

	query := &repository.SalesOrderListQuery{
		OrderNo:    req.OrderNo,
		CustomerPO: req.CustomerPO,
		CustomerID: req.CustomerID,
		CreatedBy:  req.CreatedBy,
		Status:     req.Status,
		Page:       req.Page,
		PageSize:   req.PageSize,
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

	orders, total, err := s.orderRepo.List(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	// Collect user IDs and customer IDs for batch query
	userIDs := make(map[uint64]bool)
	customerIDs := make(map[uint64]bool)
	for _, order := range orders {
		if order.CreatedBy > 0 {
			userIDs[order.CreatedBy] = true
		}
		if order.UpdatedBy > 0 {
			userIDs[order.UpdatedBy] = true
		}
		customerIDs[order.CustomerID] = true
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

	// Batch query customer names
	customerNames := make(map[uint64]string)
	for customerID := range customerIDs {
		if customer, err := s.customerRepo.FindByID(ctx, customerID); err == nil {
			customerNames[customerID] = customer.Name
		}
	}

	// Convert to response
	result := make([]SalesOrderListResponse, len(orders))
	for i, order := range orders {
		result[i] = SalesOrderListResponse{
			ID:           order.ID,
			OrderNo:      order.OrderNo,
			CustomerID:   order.CustomerID,
			CustomerName: customerNames[order.CustomerID],
			Status:       order.Status,
			StatusText:   getStatusText(order.Status),
			TotalAmount:  order.TotalAmount,
			CustomerPO:   order.CustomerPO,
			Remark:       order.Remark,
			OrderDate:    order.OrderDate.Format("2006-01-02"),
			CreatedBy:    userNames[order.CreatedBy],
			CreatedAt:    order.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedBy:    userNames[order.UpdatedBy],
			UpdatedAt:    order.UpdatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	return result, total, nil
}

// getStatusText returns the display text for a status
func getStatusText(status string) string {
	switch status {
	case model.SalesOrderStatusPending:
		return "待出库"
	case model.SalesOrderStatusPartial:
		return "部分出库"
	case model.SalesOrderStatusCompleted:
		return "已完成"
	case model.SalesOrderStatusCancelled:
		return "已取消"
	default:
		return status
	}
}

// CreateSalesOrderItemRequest represents an item in the create request
type CreateSalesOrderItemRequest struct {
	ProductID    uint64  `json:"productId" binding:"required"`
	Quantity     int     `json:"quantity" binding:"required,min=1"`
	UnitPrice    float64 `json:"unitPrice" binding:"min=0"`
	DeliveryDate string  `json:"deliveryDate"`
	CustomerPO   string  `json:"customerPo" binding:"max=100"`
}

// CreateSalesOrderRequest represents the request for creating a sales order
type CreateSalesOrderRequest struct {
	CustomerID uint64                        `json:"customerId" binding:"required"`
	OrderDate  string                        `json:"orderDate" binding:"required"`
	CustomerPO string                        `json:"customerPo" binding:"max=100"`
	Remark     string                        `json:"remark" binding:"max=200"`
	Items      []CreateSalesOrderItemRequest `json:"items" binding:"required,min=1,dive"`
}

// Create creates a new sales order
func (s *SalesOrderService) Create(ctx context.Context, req *CreateSalesOrderRequest) (*model.SalesOrder, error) {
	// Validate items
	if len(req.Items) == 0 {
		return nil, ErrSalesOrderItemsRequired
	}

	// Validate customer exists
	_, err := s.customerRepo.FindByID(ctx, req.CustomerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCustomerNotFound
		}
		return nil, err
	}

	// Parse order date
	orderDate, err := time.Parse("2006-01-02", req.OrderDate)
	if err != nil {
		return nil, errors.New("无效的订单日期格式")
	}

	// Generate order number
	orderNo, err := s.orderRepo.GenerateOrderNo(ctx)
	if err != nil {
		return nil, err
	}

	// Calculate total amount and create items
	var totalAmount float64
	items := make([]model.SalesOrderItem, len(req.Items))
	for i, itemReq := range req.Items {
		// Validate product exists
		_, err := s.productRepo.FindByID(ctx, itemReq.ProductID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, ErrProductNotFound
			}
			return nil, err
		}

		amount := float64(itemReq.Quantity) * itemReq.UnitPrice
		totalAmount += amount

		item := model.SalesOrderItem{
			ProductID:  itemReq.ProductID,
			Quantity:   itemReq.Quantity,
			UnitPrice:  itemReq.UnitPrice,
			Amount:     amount,
			CustomerPO: itemReq.CustomerPO,
		}

		// If item's CustomerPO is empty, inherit from order level
		if item.CustomerPO == "" && req.CustomerPO != "" {
			item.CustomerPO = req.CustomerPO
		}

		// Parse delivery date if provided
		if itemReq.DeliveryDate != "" {
			if deliveryDate, err := time.Parse("2006-01-02", itemReq.DeliveryDate); err == nil {
				item.DeliveryDate = &deliveryDate
			}
		}

		items[i] = item
	}

	order := &model.SalesOrder{
		OrderNo:     orderNo,
		CustomerID:  req.CustomerID,
		Status:      model.SalesOrderStatusPending,
		TotalAmount: totalAmount,
		CustomerPO:  req.CustomerPO,
		Remark:      req.Remark,
		OrderDate:   orderDate,
		Items:       items,
	}

	if err := s.orderRepo.Create(ctx, order); err != nil {
		return nil, err
	}

	// Requirements 3.1, 3.2, 3.3, 3.4: Reserve inventory for the new order
	// This will check available stock and allocate by delivery date priority
	if err := s.reservationService.ReserveOnOrderCreate(ctx, order.ID); err != nil {
		// Log the error but don't fail the order creation
		// The order is created successfully, just without reservation
		// This allows the system to continue working even if reservation fails
		log.Printf("Warning: Failed to reserve inventory for order %d: %v", order.ID, err)
	}

	return order, nil
}

// SalesOrderItemResponse represents an item in the detail response
type SalesOrderItemResponse struct {
	ID                   uint64  `json:"id"`
	ProductID            uint64  `json:"productId"`
	ProductCode          string  `json:"productCode"`
	ProductName          string  `json:"productName"`
	ProductSpec          string  `json:"productSpec"`
	ProductUnit          string  `json:"productUnit"`
	Quantity             int     `json:"quantity"`
	UnitPrice            float64 `json:"unitPrice"`
	Amount               float64 `json:"amount"`
	ShippedQuantity      int     `json:"shippedQuantity"`
	DeliveryDate         string  `json:"deliveryDate"`
	CustomerPO           string  `json:"customerPo"`
	ReservedQuantity     int     `json:"reservedQuantity"`     // 占用库存数量（从通用库存池占用）
	PreAllocatedQuantity int     `json:"preAllocatedQuantity"` // 预分配入库数量（直发区库存）
	AvailableStock       int     `json:"availableStock"`       // 实际库存数量（通用库存池）
	PendingProduction    int     `json:"pendingProduction"`    // 待生产数量
}

// SalesOrderDetailResponse represents the detailed sales order response
type SalesOrderDetailResponse struct {
	ID           uint64                   `json:"id"`
	OrderNo      string                   `json:"orderNo"`
	CustomerID   uint64                   `json:"customerId"`
	CustomerName string                   `json:"customerName"`
	Status       string                   `json:"status"`
	StatusText   string                   `json:"statusText"`
	TotalAmount  float64                  `json:"totalAmount"`
	CustomerPO   string                   `json:"customerPo"`
	Remark       string                   `json:"remark"`
	OrderDate    string                   `json:"orderDate"`
	Items        []SalesOrderItemResponse `json:"items"`
	CreatedBy    string                   `json:"createdBy"`
	CreatedAt    string                   `json:"createdAt"`
	UpdatedBy    string                   `json:"updatedBy"`
	UpdatedAt    string                   `json:"updatedAt"`
}

// GetByID returns a sales order by ID with items
func (s *SalesOrderService) GetByID(ctx context.Context, id uint64) (*SalesOrderDetailResponse, error) {
	order, err := s.orderRepo.FindByIDWithItems(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSalesOrderNotFound
		}
		return nil, err
	}

	// Get customer name
	customerName := ""
	if customer, err := s.customerRepo.FindByID(ctx, order.CustomerID); err == nil {
		customerName = customer.Name
	}

	// Get user names
	createdByName := ""
	if user, err := s.userRepo.FindByID(ctx, order.CreatedBy); err == nil {
		createdByName = user.Name
	}
	updatedByName := ""
	if user, err := s.userRepo.FindByID(ctx, order.UpdatedBy); err == nil {
		updatedByName = user.Name
	}

	// Get product info for items
	productIDs := make([]uint64, len(order.Items))
	itemIDs := make([]uint64, len(order.Items))
	for i, item := range order.Items {
		productIDs[i] = item.ProductID
		itemIDs[i] = item.ID
	}
	products, _ := s.productRepo.GetByIDs(ctx, productIDs)
	productMap := make(map[uint64]*model.Product)
	for i := range products {
		productMap[products[i].ID] = &products[i]
	}

	// Requirements 8.1, 8.2, 8.3, 8.4, 8.5: Get reservation info for items
	reservationInfoMap, err := s.reservationService.GetReservationInfoBatch(ctx, itemIDs)
	if err != nil {
		// Log the error but continue without reservation info
		log.Printf("Warning: Failed to get reservation info for order %d: %v", id, err)
		reservationInfoMap = make(map[uint64]*model.ReservationInfo)
	}

	// Build item responses
	itemResponses := make([]SalesOrderItemResponse, len(order.Items))
	for i, item := range order.Items {
		itemResp := SalesOrderItemResponse{
			ID:              item.ID,
			ProductID:       item.ProductID,
			Quantity:        item.Quantity,
			UnitPrice:       item.UnitPrice,
			Amount:          item.Amount,
			ShippedQuantity: item.ShippedQuantity,
			CustomerPO:      item.CustomerPO,
		}
		if item.DeliveryDate != nil {
			itemResp.DeliveryDate = item.DeliveryDate.Format("2006-01-02")
		}
		if product, ok := productMap[item.ProductID]; ok {
			itemResp.ProductCode = product.Code
			itemResp.ProductName = product.Name
			itemResp.ProductSpec = product.Spec
			itemResp.ProductUnit = product.Unit
		}
		// Add reservation info
		if reservationInfo, ok := reservationInfoMap[item.ID]; ok {
			itemResp.ReservedQuantity = reservationInfo.ReservedQuantity
			itemResp.PreAllocatedQuantity = reservationInfo.PreAllocatedQuantity
			itemResp.AvailableStock = reservationInfo.AvailableStock
			itemResp.PendingProduction = reservationInfo.PendingProduction
		}
		itemResponses[i] = itemResp
	}

	return &SalesOrderDetailResponse{
		ID:           order.ID,
		OrderNo:      order.OrderNo,
		CustomerID:   order.CustomerID,
		CustomerName: customerName,
		Status:       order.Status,
		StatusText:   getStatusText(order.Status),
		TotalAmount:  order.TotalAmount,
		CustomerPO:   order.CustomerPO,
		Remark:       order.Remark,
		OrderDate:    order.OrderDate.Format("2006-01-02"),
		Items:        itemResponses,
		CreatedBy:    createdByName,
		CreatedAt:    order.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedBy:    updatedByName,
		UpdatedAt:    order.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// UpdateSalesOrderItemRequest represents an item in the update request
type UpdateSalesOrderItemRequest struct {
	ID           uint64  `json:"id"`
	ProductID    uint64  `json:"productId" binding:"required"`
	Quantity     int     `json:"quantity" binding:"required,min=1"`
	UnitPrice    float64 `json:"unitPrice" binding:"min=0"`
	DeliveryDate string  `json:"deliveryDate"`
	CustomerPO   string  `json:"customerPo" binding:"max=100"`
}

// UpdateSalesOrderRequest represents the request for updating a sales order
type UpdateSalesOrderRequest struct {
	CustomerID uint64                        `json:"customerId" binding:"required"`
	OrderDate  string                        `json:"orderDate" binding:"required"`
	CustomerPO string                        `json:"customerPo" binding:"max=100"`
	Remark     string                        `json:"remark" binding:"max=200"`
	Items      []UpdateSalesOrderItemRequest `json:"items" binding:"required,min=1,dive"`
}

// Update updates a sales order
func (s *SalesOrderService) Update(ctx context.Context, id uint64, req *UpdateSalesOrderRequest) error {
	order, err := s.orderRepo.FindByIDWithItems(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrSalesOrderNotFound
		}
		return err
	}

	// Only pending orders can be updated
	if !order.IsPending() {
		return ErrSalesOrderCannotUpdate
	}

	// Validate items
	if len(req.Items) == 0 {
		return ErrSalesOrderItemsRequired
	}

	// Validate customer exists
	_, err = s.customerRepo.FindByID(ctx, req.CustomerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrCustomerNotFound
		}
		return err
	}

	// Parse order date
	orderDate, err := time.Parse("2006-01-02", req.OrderDate)
	if err != nil {
		return errors.New("无效的订单日期格式")
	}

	// Requirements 6.1: Release existing reservations before deleting items
	// This will release the inventory and allow reallocation
	if err := s.reservationService.ReleaseOnOrderCancel(ctx, id); err != nil {
		log.Printf("Warning: Failed to release reservations for order %d during update: %v", id, err)
	}

	// Delete existing items
	if err := s.itemRepo.DeleteByOrderID(ctx, id); err != nil {
		return err
	}

	// Calculate total amount and create new items
	var totalAmount float64
	items := make([]model.SalesOrderItem, len(req.Items))
	for i, itemReq := range req.Items {
		// Validate product exists
		_, err := s.productRepo.FindByID(ctx, itemReq.ProductID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrProductNotFound
			}
			return err
		}

		amount := float64(itemReq.Quantity) * itemReq.UnitPrice
		totalAmount += amount

		item := model.SalesOrderItem{
			SalesOrderID: id,
			ProductID:    itemReq.ProductID,
			Quantity:     itemReq.Quantity,
			UnitPrice:    itemReq.UnitPrice,
			Amount:       amount,
			CustomerPO:   itemReq.CustomerPO,
		}

		// If item's CustomerPO is empty, inherit from order level
		if item.CustomerPO == "" && req.CustomerPO != "" {
			item.CustomerPO = req.CustomerPO
		}

		// Parse delivery date if provided
		if itemReq.DeliveryDate != "" {
			if deliveryDate, err := time.Parse("2006-01-02", itemReq.DeliveryDate); err == nil {
				item.DeliveryDate = &deliveryDate
			}
		}

		items[i] = item
	}

	// Create new items
	if err := s.itemRepo.BatchCreate(ctx, items); err != nil {
		return err
	}

	// Update order
	order.CustomerID = req.CustomerID
	order.OrderDate = orderDate
	order.CustomerPO = req.CustomerPO
	order.Remark = req.Remark
	order.TotalAmount = totalAmount

	if err := s.orderRepo.Update(ctx, order); err != nil {
		return err
	}

	// Requirements 6.1, 6.2, 6.3: Reserve inventory for the updated order
	// This will allocate inventory based on the new items and delivery dates
	if err := s.reservationService.ReserveOnOrderCreate(ctx, id); err != nil {
		log.Printf("Warning: Failed to reserve inventory for updated order %d: %v", id, err)
	}

	return nil
}

// Delete deletes a sales order
func (s *SalesOrderService) Delete(ctx context.Context, id uint64) error {
	order, err := s.orderRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrSalesOrderNotFound
		}
		return err
	}

	// Only pending orders can be deleted
	if !order.CanBeDeleted() {
		return ErrSalesOrderCannotDelete
	}

	// Check if order has outbound records
	hasOutbound, err := s.orderRepo.HasOutboundOrders(ctx, id)
	if err != nil {
		return err
	}
	if hasOutbound {
		return ErrSalesOrderHasOutbound
	}

	return s.orderRepo.Delete(ctx, id)
}

// UpdateStatusRequest represents the request for updating order status
type UpdateSalesOrderStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=pending partial completed cancelled"`
}

// UpdateStatus updates a sales order's status
func (s *SalesOrderService) UpdateStatus(ctx context.Context, id uint64, status string) error {
	// Validate status
	validStatuses := map[string]bool{
		model.SalesOrderStatusPending:   true,
		model.SalesOrderStatusPartial:   true,
		model.SalesOrderStatusCompleted: true,
		model.SalesOrderStatusCancelled: true,
	}
	if !validStatuses[status] {
		return ErrInvalidOrderStatus
	}

	// Check if order exists
	_, err := s.orderRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrSalesOrderNotFound
		}
		return err
	}

	return s.orderRepo.UpdateStatus(ctx, id, status)
}

// CancelOrder cancels a sales order
func (s *SalesOrderService) CancelOrder(ctx context.Context, id uint64) error {
	order, err := s.orderRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrSalesOrderNotFound
		}
		return err
	}

	// Only pending orders can be cancelled
	if !order.IsPending() {
		return errors.New("只有待出库状态的订单可以取消")
	}

	// Requirements 5.1, 5.2, 5.3: Release inventory reservations
	// This will release the occupied inventory and reallocate to other waiting orders
	if err := s.reservationService.ReleaseOnOrderCancel(ctx, id); err != nil {
		log.Printf("Warning: Failed to release reservations for cancelled order %d: %v", id, err)
	}

	return s.orderRepo.UpdateStatus(ctx, id, model.SalesOrderStatusCancelled)
}

// GenerateTemplate generates an Excel template for sales order import
func (s *SalesOrderService) GenerateTemplate(ctx context.Context) ([]byte, string, error) {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "销售订单导入模板"
	f.SetSheetName("Sheet1", sheet)

	// Set headers
	headers := []string{"客户名称/编码*", "客户PO*", "订单日期", "成品编码*", "数量*", "单价", "交货日期", "备注"}
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, header)
	}

	// Set column widths
	f.SetColWidth(sheet, "A", "A", 20)
	f.SetColWidth(sheet, "B", "B", 15)
	f.SetColWidth(sheet, "C", "C", 12)
	f.SetColWidth(sheet, "D", "D", 15)
	f.SetColWidth(sheet, "E", "E", 10)
	f.SetColWidth(sheet, "F", "F", 10)
	f.SetColWidth(sheet, "G", "G", 12)
	f.SetColWidth(sheet, "H", "H", 20)

	// Set header style
	style, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#E0E0E0"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	f.SetCellStyle(sheet, "A1", "H1", style)

	// Add sample data - same PO means same order
	sampleData := [][]interface{}{
		{"示例客户", "PO001", "2026-01-16", "P001", 100, 10.5, "2026-01-20", ""},
		{"示例客户", "PO001", "2026-01-16", "P002", 200, 8.25, "2026-01-22", ""},
		{"另一客户", "PO002", "2026-01-17", "P003", 50, 15.0, "2026-01-25", ""},
	}
	for i, row := range sampleData {
		for j, value := range row {
			cell, _ := excelize.CoordinatesToCellName(j+1, i+2)
			f.SetCellValue(sheet, cell, value)
		}
	}

	// Add note
	f.SetCellValue(sheet, "A6", "说明：1. 相同客户PO的行会被合并为同一个订单；2. 客户名称/编码列可填写客户全称或客户编码")
	noteStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Color: "#FF0000", Italic: true},
	})
	f.SetCellStyle(sheet, "A6", "A6", noteStyle)

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, "", err
	}

	filename := fmt.Sprintf("销售订单导入模板_%s.xlsx", time.Now().Format("20060102"))
	return buf.Bytes(), filename, nil
}

// SalesOrderImportResult represents the result of import operation
type SalesOrderImportResult struct {
	Total   int      `json:"total"`
	Success int      `json:"success"`
	Failed  int      `json:"failed"`
	Errors  []string `json:"errors"`
}

// Import imports sales orders from Excel file
func (s *SalesOrderService) Import(ctx context.Context, reader io.Reader) (*SalesOrderImportResult, error) {
	// 创建性能日志文件
	logFile, _ := os.OpenFile("logs/import_perf.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	defer logFile.Close()
	logger := log.New(logFile, "", log.LstdFlags)

	startTime := time.Now()
	logger.Printf("[Import] 开始导入...")

	f, err := excelize.OpenReader(reader)
	if err != nil {
		return nil, fmt.Errorf("无法读取Excel文件: %v", err)
	}
	defer f.Close()
	logger.Printf("[Import] Excel解析完成, 耗时: %v", time.Since(startTime))

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, errors.New("Excel文件中没有工作表")
	}

	sheetName := sheets[0]

	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("无法读取工作表: %v", err)
	}
	logger.Printf("[Import] GetRows完成, 行数: %d, 耗时: %v", len(rows), time.Since(startTime))

	if len(rows) < 2 {
		return nil, errors.New("Excel文件中没有数据")
	}

	result := &SalesOrderImportResult{
		Errors: []string{},
	}

	// 按客户PO分组
	type importItem struct {
		rowNum       int
		customerName string
		customerPO   string
		orderDate    string
		productCode  string
		quantity     int
		unitPrice    float64
		deliveryDate string
		remark       string
	}

	orderGroups := make(map[string][]importItem)
	var orderKeys []string                // 保持顺序
	productCodes := make(map[string]bool) // 收集所有产品编码

	// 第一遍：解析 Excel 数据，收集产品编码
	for i := 2; i <= len(rows); i++ {
		rowNum := i

		customerName := strings.TrimSpace(getCellValueByAxis(f, sheetName, i, 1))
		customerPO := strings.TrimSpace(getCellValueByAxis(f, sheetName, i, 2))
		orderDate := strings.TrimSpace(getCellValueByAxis(f, sheetName, i, 3))
		productCode := strings.TrimSpace(getCellValueByAxis(f, sheetName, i, 4))
		quantityStr := strings.TrimSpace(getCellValueByAxis(f, sheetName, i, 5))
		unitPriceStr := strings.TrimSpace(getCellValueByAxis(f, sheetName, i, 6))
		deliveryDate := strings.TrimSpace(getCellValueByAxis(f, sheetName, i, 7))
		remark := strings.TrimSpace(getCellValueByAxis(f, sheetName, i, 8))

		if customerName == "" || customerPO == "" || productCode == "" {
			continue
		}

		quantity, _ := strconv.Atoi(quantityStr)
		if quantity <= 0 {
			quantity = 1
		}

		unitPrice, _ := strconv.ParseFloat(unitPriceStr, 64)

		item := importItem{
			rowNum:       rowNum,
			customerName: customerName,
			customerPO:   customerPO,
			orderDate:    orderDate,
			productCode:  productCode,
			quantity:     quantity,
			unitPrice:    unitPrice,
			deliveryDate: deliveryDate,
			remark:       remark,
		}

		if _, exists := orderGroups[customerPO]; !exists {
			orderKeys = append(orderKeys, customerPO)
		}
		orderGroups[customerPO] = append(orderGroups[customerPO], item)
		productCodes[productCode] = true
	}
	logger.Printf("[Import] Excel数据解析完成, 订单数: %d, 产品编码数: %d, 耗时: %v", len(orderKeys), len(productCodes), time.Since(startTime))

	if len(orderKeys) == 0 {
		return nil, errors.New("Excel文件中没有有效数据")
	}

	// 预先获取所有客户，建立名称到ID和编码到ID的映射
	customerNameMap := make(map[string]uint64)
	customerCodeMap := make(map[string]uint64)
	customers, _, _ := s.customerRepo.List(ctx, &repository.CustomerListQuery{Page: 1, PageSize: 10000})
	for _, c := range customers {
		customerNameMap[c.Name] = c.ID
		customerCodeMap[c.Code] = c.ID
	}
	logger.Printf("[Import] 客户数据加载完成, 数量: %d, 耗时: %v", len(customers), time.Since(startTime))

	// 只查询导入文件中涉及的产品（按编码批量查询）
	productMap := make(map[string]*model.Product)
	codes := make([]string, 0, len(productCodes))
	for code := range productCodes {
		codes = append(codes, code)
	}
	if len(codes) > 0 {
		products, _ := s.productRepo.GetByCodes(ctx, codes)
		for i := range products {
			productMap[products[i].Code] = &products[i]
		}
	}
	logger.Printf("[Import] 产品数据加载完成, 数量: %d, 耗时: %v", len(productMap), time.Since(startTime))

	result.Total = len(orderKeys)

	// 创建订单
	for _, customerPO := range orderKeys {
		items := orderGroups[customerPO]
		if len(items) == 0 {
			continue
		}

		firstItem := items[0]

		// 验证客户（先按名称查找，再按编码查找）
		customerID, ok := customerNameMap[firstItem.customerName]
		if !ok {
			// 尝试按编码查找
			customerID, ok = customerCodeMap[firstItem.customerName]
		}
		if !ok {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("PO %s: 客户 \"%s\" 不存在（可填写客户名称或客户编码）", customerPO, firstItem.customerName))
			continue
		}

		// 解析订单日期
		orderDate := time.Now()
		if firstItem.orderDate != "" {
			if t, ok := parseDate(firstItem.orderDate); ok {
				orderDate = t
			}
		}

		// 构建订单明细
		var orderItems []model.SalesOrderItem
		var totalAmount float64
		hasError := false

		for _, item := range items {
			product, ok := productMap[item.productCode]
			if !ok {
				result.Failed++
				result.Errors = append(result.Errors, fmt.Sprintf("PO %s 第%d行: 成品 \"%s\" 不存在", customerPO, item.rowNum, item.productCode))
				hasError = true
				break
			}

			amount := float64(item.quantity) * item.unitPrice
			totalAmount += amount

			orderItem := model.SalesOrderItem{
				ProductID:  product.ID,
				Quantity:   item.quantity,
				UnitPrice:  item.unitPrice,
				Amount:     amount,
				CustomerPO: customerPO, // Inherit from order level (customerPO is the grouping key)
			}

			if item.deliveryDate != "" {
				if t, ok := parseDate(item.deliveryDate); ok {
					orderItem.DeliveryDate = &t
				}
			}

			orderItems = append(orderItems, orderItem)
		}

		if hasError {
			continue
		}

		// 生成订单号
		orderNo, err := s.orderRepo.GenerateOrderNo(ctx)
		if err != nil {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("PO %s: 生成订单号失败", customerPO))
			continue
		}

		// 创建订单
		order := &model.SalesOrder{
			OrderNo:     orderNo,
			CustomerID:  customerID,
			Status:      model.SalesOrderStatusPending,
			TotalAmount: totalAmount,
			CustomerPO:  customerPO,
			Remark:      firstItem.remark,
			OrderDate:   orderDate,
			Items:       orderItems,
		}

		if err := s.orderRepo.Create(ctx, order); err != nil {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("PO %s: 创建订单失败 - %v", customerPO, err))
			continue
		}

		result.Success++
	}

	return result, nil
}

// Export exports sales orders to Excel file with optional filters
func (s *SalesOrderService) Export(ctx context.Context, req *SalesOrderListRequest) ([]byte, string, error) {
	// 构建查询条件
	query := &repository.SalesOrderListQuery{
		OrderNo:    req.OrderNo,
		CustomerPO: req.CustomerPO,
		CustomerID: req.CustomerID,
		CreatedBy:  req.CreatedBy,
		Status:     req.Status,
		Page:       1,
		PageSize:   100000, // 导出不分页
	}

	// 解析日期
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

	// 获取订单
	orders, _, err := s.orderRepo.List(ctx, query)
	if err != nil {
		return nil, "", err
	}

	f := excelize.NewFile()
	defer f.Close()

	sheet := "销售订单明细"
	f.SetSheetName("Sheet1", sheet)

	// Set headers - 添加库存信息字段
	headers := []string{"订单号", "客户名称", "客户PO", "订单日期", "订单状态", "成品编码", "成品名称", "单位", "数量", "单价", "金额", "交货日期", "已出库数量", "占用库存", "实际库存", "待生产数量", "创建人", "创建时间"}
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, header)
	}

	// Set header style
	style, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "#FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#4A90D9"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	f.SetCellStyle(sheet, "A1", "R1", style)

	// 获取客户名称映射
	customerNames := make(map[uint64]string)
	for _, order := range orders {
		if _, ok := customerNames[order.CustomerID]; !ok {
			if customer, err := s.customerRepo.FindByID(ctx, order.CustomerID); err == nil {
				customerNames[order.CustomerID] = customer.Name
			}
		}
	}

	// 获取用户名称映射
	userNames := make(map[uint64]string)

	row := 2
	for _, order := range orders {
		// 获取订单详情（包含明细）
		orderDetail, err := s.orderRepo.FindByIDWithItems(ctx, order.ID)
		if err != nil {
			continue
		}

		// 获取创建人名称
		createdByName := ""
		if orderDetail.CreatedBy > 0 {
			if name, ok := userNames[orderDetail.CreatedBy]; ok {
				createdByName = name
			} else {
				if user, err := s.userRepo.FindByID(ctx, orderDetail.CreatedBy); err == nil {
					createdByName = user.Name
					userNames[orderDetail.CreatedBy] = user.Name
				}
			}
		}

		// 获取成品信息
		productIDs := make([]uint64, len(orderDetail.Items))
		itemIDs := make([]uint64, len(orderDetail.Items))
		for i, item := range orderDetail.Items {
			productIDs[i] = item.ProductID
			itemIDs[i] = item.ID
		}
		products, _ := s.productRepo.GetByIDs(ctx, productIDs)
		productMap := make(map[uint64]*model.Product)
		for i := range products {
			productMap[products[i].ID] = &products[i]
		}

		// 获取库存占用信息
		reservationInfoMap, _ := s.reservationService.GetReservationInfoBatch(ctx, itemIDs)

		for _, item := range orderDetail.Items {
			product := productMap[item.ProductID]
			productCode := ""
			productName := ""
			productUnit := ""
			if product != nil {
				productCode = product.Code
				productName = product.Name
				productUnit = product.Unit
			}

			deliveryDate := ""
			if item.DeliveryDate != nil {
				deliveryDate = item.DeliveryDate.Format("2006-01-02")
			}

			// 获取库存占用信息
			reservedQty := 0
			availableStock := 0
			pendingProduction := 0
			if info, ok := reservationInfoMap[item.ID]; ok && info != nil {
				reservedQty = info.ReservedQuantity
				availableStock = info.AvailableStock
				pendingProduction = info.PendingProduction
			}

			f.SetCellValue(sheet, fmt.Sprintf("A%d", row), orderDetail.OrderNo)
			f.SetCellValue(sheet, fmt.Sprintf("B%d", row), customerNames[orderDetail.CustomerID])
			f.SetCellValue(sheet, fmt.Sprintf("C%d", row), orderDetail.CustomerPO)
			f.SetCellValue(sheet, fmt.Sprintf("D%d", row), orderDetail.OrderDate.Format("2006-01-02"))
			f.SetCellValue(sheet, fmt.Sprintf("E%d", row), getStatusText(orderDetail.Status))
			f.SetCellValue(sheet, fmt.Sprintf("F%d", row), productCode)
			f.SetCellValue(sheet, fmt.Sprintf("G%d", row), productName)
			f.SetCellValue(sheet, fmt.Sprintf("H%d", row), productUnit)
			f.SetCellValue(sheet, fmt.Sprintf("I%d", row), item.Quantity)
			f.SetCellValue(sheet, fmt.Sprintf("J%d", row), item.UnitPrice)
			f.SetCellValue(sheet, fmt.Sprintf("K%d", row), item.Amount)
			f.SetCellValue(sheet, fmt.Sprintf("L%d", row), deliveryDate)
			f.SetCellValue(sheet, fmt.Sprintf("M%d", row), item.ShippedQuantity)
			f.SetCellValue(sheet, fmt.Sprintf("N%d", row), reservedQty)
			f.SetCellValue(sheet, fmt.Sprintf("O%d", row), availableStock)
			f.SetCellValue(sheet, fmt.Sprintf("P%d", row), pendingProduction)
			f.SetCellValue(sheet, fmt.Sprintf("Q%d", row), createdByName)
			f.SetCellValue(sheet, fmt.Sprintf("R%d", row), orderDetail.CreatedAt.Format("2006-01-02 15:04:05"))
			row++
		}
	}

	// Set column widths
	f.SetColWidth(sheet, "A", "A", 18)
	f.SetColWidth(sheet, "B", "B", 15)
	f.SetColWidth(sheet, "C", "C", 15)
	f.SetColWidth(sheet, "D", "D", 12)
	f.SetColWidth(sheet, "E", "E", 10)
	f.SetColWidth(sheet, "F", "F", 15)
	f.SetColWidth(sheet, "G", "G", 25)
	f.SetColWidth(sheet, "H", "H", 8)
	f.SetColWidth(sheet, "I", "I", 10)
	f.SetColWidth(sheet, "J", "J", 10)
	f.SetColWidth(sheet, "K", "K", 12)
	f.SetColWidth(sheet, "L", "L", 12)
	f.SetColWidth(sheet, "M", "M", 10)
	f.SetColWidth(sheet, "N", "N", 10)
	f.SetColWidth(sheet, "O", "O", 10)
	f.SetColWidth(sheet, "P", "P", 12)
	f.SetColWidth(sheet, "Q", "Q", 10)
	f.SetColWidth(sheet, "R", "R", 18)

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, "", err
	}

	filename := fmt.Sprintf("销售订单明细_%s.xlsx", time.Now().Format("20060102150405"))
	return buf.Bytes(), filename, nil
}

// getCellValue safely gets cell value from row
func getCellValue(row []string, index int) string {
	if index >= 0 && index < len(row) {
		return row[index]
	}
	return ""
}

// getCellValueByAxis 通过行号和列号获取单元格值
func getCellValueByAxis(f *excelize.File, sheet string, row, col int) string {
	cell, err := excelize.CoordinatesToCellName(col, row)
	if err != nil {
		return ""
	}
	value, err := f.GetCellValue(sheet, cell)
	if err != nil {
		return ""
	}
	return value
}

// parseDate 尝试解析多种日期格式
func parseDate(dateStr string) (time.Time, bool) {
	if dateStr == "" {
		return time.Time{}, false
	}

	// 去除可能的空格
	dateStr = strings.TrimSpace(dateStr)

	// 支持的日期格式列表
	formats := []string{
		"2006-01-02",  // 标准格式 2026-01-03
		"2006-1-2",    // 短格式 2026-1-3
		"2006-01-2",   // 混合格式 2026-01-3
		"2006-1-02",   // 混合格式 2026-1-03
		"2006/01/02",  // 斜杠格式 2026/01/03
		"2006/1/2",    // 斜杠短格式 2026/1/3
		"2006/01/2",   // 混合格式
		"2006/1/02",   // 混合格式
		"20060102",    // 无分隔符 20260103
		"2006.01.02",  // 点分隔 2026.01.03
		"2006.1.2",    // 点分隔短格式 2026.1.3
		"01-02-2006",  // 美式格式 01-03-2026
		"1-2-2006",    // 美式短格式 1-3-2026
		"01/02/2006",  // 美式斜杠格式
		"1/2/2006",    // 美式斜杠短格式
		"02/01/2006",  // 欧式格式 03/01/2026
		"2/1/2006",    // 欧式短格式 3/1/2026
		"2006年01月02日", // 中文格式
		"2006年1月2日",   // 中文短格式
		time.RFC3339,  // ISO 8601
		"2006-01-02T15:04:05",
		// Excel 自定义日期格式（短年份）
		"01-02-06", // Excel 格式 01-24-26 (月-日-年)
		"1-2-06",   // Excel 短格式 1-24-26
		"01/02/06", // Excel 斜杠格式 01/24/26
		"1/2/06",   // Excel 斜杠短格式 1/24/26
	}

	for _, format := range formats {
		if t, err := time.Parse(format, dateStr); err == nil {
			// 对于短年份格式，Go 会解析为 0006 年，需要修正为 2000 年代
			if t.Year() < 100 {
				t = t.AddDate(2000, 0, 0)
			}
			return t, true
		}
	}

	// 尝试解析 Excel 数字日期格式（Excel 序列号）
	// Excel 日期是从 1900-01-01 开始的天数（但有个 bug，认为 1900 是闰年）
	if days, err := strconv.ParseFloat(dateStr, 64); err == nil && days > 0 && days < 100000 {
		// Excel 日期从 1899-12-30 开始（因为 Excel 的 1900 闰年 bug）
		baseDate := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
		return baseDate.AddDate(0, 0, int(days)), true
	}

	return time.Time{}, false
}

// SalesOrderItemSearchResult represents a sales order item search result for pre-allocation
type SalesOrderItemSearchResult struct {
	ID                   uint64  `json:"id"`
	SalesOrderID         uint64  `json:"salesOrderId"`
	SalesOrderNo         string  `json:"salesOrderNo"`
	CustomerName         string  `json:"customerName"`
	CustomerPO           string  `json:"customerPo"`
	ProductID            uint64  `json:"productId"`
	ProductCode          string  `json:"productCode"`
	ProductName          string  `json:"productName"`
	ProductSpec          string  `json:"productSpec"`
	ProductUnit          string  `json:"productUnit"`
	Quantity             int     `json:"quantity"`
	UnitPrice            float64 `json:"unitPrice"`
	Amount               float64 `json:"amount"`
	ShippedQuantity      int     `json:"shippedQuantity"`
	DeliveryDate         string  `json:"deliveryDate"`
	ReservedQuantity     int     `json:"reservedQuantity"`
	PreAllocatedQuantity int     `json:"preAllocatedQuantity"`
	AvailableStock       int     `json:"availableStock"`
	PendingProduction    int     `json:"pendingProduction"`
}

// SearchItemsByProductCode searches sales order items by product code for pre-allocation
// Only returns items from pending or partial orders
func (s *SalesOrderService) SearchItemsByProductCode(ctx context.Context, productCode string) ([]SalesOrderItemSearchResult, error) {
	if productCode == "" {
		return []SalesOrderItemSearchResult{}, nil
	}

	// 按产品编码模糊查询产品
	products, err := s.productRepo.SearchByCode(ctx, productCode)
	if err != nil {
		return nil, err
	}

	if len(products) == 0 {
		return []SalesOrderItemSearchResult{}, nil
	}

	// 收集产品ID
	productIDs := make([]uint64, len(products))
	productMap := make(map[uint64]*model.Product)
	for i, p := range products {
		productIDs[i] = p.ID
		productMap[p.ID] = &products[i]
	}

	// 查询包含这些产品的待发货订单明细
	items, err := s.itemRepo.FindByProductIDsWithPendingOrders(ctx, productIDs)
	if err != nil {
		return nil, err
	}

	if len(items) == 0 {
		return []SalesOrderItemSearchResult{}, nil
	}

	// 收集订单ID和明细ID
	orderIDs := make(map[uint64]bool)
	itemIDs := make([]uint64, len(items))
	for i, item := range items {
		orderIDs[item.SalesOrderID] = true
		itemIDs[i] = item.ID
	}

	// 批量获取订单信息
	orderMap := make(map[uint64]*model.SalesOrder)
	for orderID := range orderIDs {
		if order, err := s.orderRepo.FindByID(ctx, orderID); err == nil {
			orderMap[orderID] = order
		}
	}

	// 批量获取客户信息
	customerMap := make(map[uint64]string)
	for _, order := range orderMap {
		if _, ok := customerMap[order.CustomerID]; !ok {
			if customer, err := s.customerRepo.FindByID(ctx, order.CustomerID); err == nil {
				customerMap[order.CustomerID] = customer.Name
			}
		}
	}

	// 获取库存占用信息
	reservationInfoMap, _ := s.reservationService.GetReservationInfoBatch(ctx, itemIDs)

	// 构建结果
	results := make([]SalesOrderItemSearchResult, 0, len(items))
	for _, item := range items {
		order := orderMap[item.SalesOrderID]
		if order == nil {
			continue
		}

		product := productMap[item.ProductID]
		if product == nil {
			continue
		}

		result := SalesOrderItemSearchResult{
			ID:              item.ID,
			SalesOrderID:    item.SalesOrderID,
			SalesOrderNo:    order.OrderNo,
			CustomerName:    customerMap[order.CustomerID],
			CustomerPO:      order.CustomerPO,
			ProductID:       item.ProductID,
			ProductCode:     product.Code,
			ProductName:     product.Name,
			ProductSpec:     product.Spec,
			ProductUnit:     product.Unit,
			Quantity:        item.Quantity,
			UnitPrice:       item.UnitPrice,
			Amount:          item.Amount,
			ShippedQuantity: item.ShippedQuantity,
		}

		if item.DeliveryDate != nil {
			result.DeliveryDate = item.DeliveryDate.Format("2006-01-02")
		}

		// 添加库存占用信息
		if info, ok := reservationInfoMap[item.ID]; ok && info != nil {
			result.ReservedQuantity = info.ReservedQuantity
			result.PreAllocatedQuantity = info.PreAllocatedQuantity
			result.AvailableStock = info.AvailableStock
			result.PendingProduction = info.PendingProduction
		}

		results = append(results, result)
	}

	return results, nil
}
