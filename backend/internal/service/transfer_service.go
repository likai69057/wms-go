package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/repository"
)

// Transfer service errors
var (
	ErrTransferOrderNotFound         = errors.New("调拨单不存在")
	ErrTransferOrderAlreadyConfirmed = errors.New("调拨单已确认，不可修改")
	ErrSameSourceAndTarget           = errors.New("源库位与目标库位相同")
	ErrBoxCodeNotInSourceLocation    = errors.New("箱码不在源库位")
	ErrBoxCodeAlreadyInTransfer      = errors.New("箱码已在调拨单中")
	ErrBoxCodeCannotTransfer         = errors.New("箱码状态不允许调拨")
	ErrSourceLocationNotFound        = errors.New("源库位不存在")
	ErrTargetLocationNotFound        = errors.New("目标库位不存在")
)

// TransferService handles transfer order business logic
type TransferService struct {
	transferOrderRepo *repository.TransferOrderRepository
	boxCodeRepo       *repository.BoxCodeRepository
	boxCodeTraceRepo  *repository.BoxCodeTraceRepository
	productRepo       *repository.ProductRepository
	locationRepo      *repository.LocationRepository
	userRepo          *repository.UserRepository
}

// NewTransferService creates a new TransferService
func NewTransferService() *TransferService {
	return &TransferService{
		transferOrderRepo: repository.NewTransferOrderRepository(),
		boxCodeRepo:       repository.NewBoxCodeRepository(),
		boxCodeTraceRepo:  repository.NewBoxCodeTraceRepository(),
		productRepo:       repository.NewProductRepository(),
		locationRepo:      repository.NewLocationRepository(),
		userRepo:          repository.NewUserRepository(),
	}
}

// ==================== 调拨单创建相关 ====================

// CreateTransferOrderRequest 创建调拨单请求
type CreateTransferOrderRequest struct {
	SourceLocID  uint64 `json:"sourceLocId" binding:"required"`
	TargetLocID  uint64 `json:"targetLocId" binding:"required"`
	Remark       string `json:"remark"`
	OperatorID   uint64 `json:"-"`
	OperatorName string `json:"-"`
}

// CreateTransferOrderResponse 创建调拨单响应
type CreateTransferOrderResponse struct {
	ID      uint64 `json:"id"`
	OrderNo string `json:"orderNo"`
}

// CreateTransferOrder 创建调拨单
// 需求: 9.1, 9.3
func (s *TransferService) CreateTransferOrder(ctx context.Context, req *CreateTransferOrderRequest) (*CreateTransferOrderResponse, error) {
	// 验证源库位和目标库位不能相同
	if req.SourceLocID == req.TargetLocID {
		return nil, ErrSameSourceAndTarget
	}

	// 验证源库位存在
	sourceLoc, err := s.locationRepo.FindByID(ctx, req.SourceLocID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSourceLocationNotFound
		}
		return nil, fmt.Errorf("查询源库位失败: %w", err)
	}

	// 验证目标库位存在
	targetLoc, err := s.locationRepo.FindByID(ctx, req.TargetLocID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTargetLocationNotFound
		}
		return nil, fmt.Errorf("查询目标库位失败: %w", err)
	}

	// 生成调拨单号
	orderNo := s.generateTransferOrderNo()

	// 创建调拨单
	order := &model.TransferOrder{
		OrderNo:       orderNo,
		Status:        model.TransferOrderStatusDraft,
		SourceLocID:   req.SourceLocID,
		SourceLocName: sourceLoc.Code,
		TargetLocID:   req.TargetLocID,
		TargetLocName: targetLoc.Code,
		TotalQty:      0,
		Remark:        req.Remark,
		OperatorID:    req.OperatorID,
		OperatorName:  req.OperatorName,
	}

	if err := s.transferOrderRepo.Create(ctx, order); err != nil {
		return nil, fmt.Errorf("创建调拨单失败: %w", err)
	}

	return &CreateTransferOrderResponse{
		ID:      order.ID,
		OrderNo: order.OrderNo,
	}, nil
}

// ==================== 调拨明细添加相关 ====================

// AddTransferItemRequest 添加调拨明细请求
type AddTransferItemRequest struct {
	BoxCode string `json:"boxCode" binding:"required"`
}

// AddTransferItem 添加调拨明细
// 需求: 9.2
func (s *TransferService) AddTransferItem(ctx context.Context, orderID uint64, req *AddTransferItemRequest) error {
	// 查询调拨单
	order, err := s.transferOrderRepo.FindByID(ctx, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrTransferOrderNotFound
		}
		return fmt.Errorf("查询调拨单失败: %w", err)
	}

	// 验证调拨单状态
	if order.IsConfirmed() {
		return ErrTransferOrderAlreadyConfirmed
	}

	// 查询箱码
	boxCode, err := s.boxCodeRepo.FindByCode(ctx, req.BoxCode)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrBoxCodeNotFound
		}
		return fmt.Errorf("查询箱码失败: %w", err)
	}

	// 验证箱码状态
	if boxCode.Status == model.BoxCodeStatusScrapped {
		return fmt.Errorf("箱码 %s 已报损，无法调拨", req.BoxCode)
	}
	if boxCode.Status == model.BoxCodeStatusPicked {
		return fmt.Errorf("箱码 %s 已出库，无法调拨", req.BoxCode)
	}
	if boxCode.Status != model.BoxCodeStatusOnShelf {
		return fmt.Errorf("箱码 %s 状态不允许调拨，当前状态: %s", req.BoxCode, boxCode.Status)
	}

	// 验证箱码是否在源库位
	if boxCode.LocationID == nil || *boxCode.LocationID != order.SourceLocID {
		return ErrBoxCodeNotInSourceLocation
	}

	// 检查箱码是否已在调拨单中
	for _, item := range order.Items {
		if item.BoxCode == req.BoxCode {
			return ErrBoxCodeAlreadyInTransfer
		}
	}

	// 获取产品信息
	product, err := s.productRepo.FindByID(ctx, boxCode.ProductID)
	if err != nil {
		return fmt.Errorf("获取产品信息失败: %w", err)
	}

	// 创建调拨明细
	item := &model.TransferOrderItem{
		TransferOrderID: orderID,
		BoxCode:         req.BoxCode,
		ProductID:       boxCode.ProductID,
		ProductCode:     product.Code,
		ProductName:     product.Name,
		BatchNo:         boxCode.BatchNo,
		Quantity:        boxCode.Quantity,
	}

	if err := s.transferOrderRepo.AddItem(ctx, item); err != nil {
		return fmt.Errorf("添加调拨明细失败: %w", err)
	}

	// 更新调拨单总数量
	newTotalQty := order.TotalQty + boxCode.Quantity
	if err := s.transferOrderRepo.UpdateTotalQty(ctx, orderID, newTotalQty); err != nil {
		return fmt.Errorf("更新调拨单总数量失败: %w", err)
	}

	return nil
}

// ==================== 调拨确认相关 ====================

// ConfirmTransfer 确认调拨单
// 需求: 9.5, 9.7
func (s *TransferService) ConfirmTransfer(ctx context.Context, orderID uint64, operatorID uint64) error {
	// 查询调拨单
	order, err := s.transferOrderRepo.FindByID(ctx, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrTransferOrderNotFound
		}
		return fmt.Errorf("查询调拨单失败: %w", err)
	}

	// 验证调拨单状态
	if order.IsConfirmed() {
		return ErrTransferOrderAlreadyConfirmed
	}

	// 验证调拨单是否有明细
	if len(order.Items) == 0 {
		return errors.New("调拨单没有明细，无法确认")
	}

	// 收集所有箱码
	boxCodes := make([]string, len(order.Items))
	for i, item := range order.Items {
		boxCodes[i] = item.BoxCode
	}

	// 更新箱码库位信息
	if err := s.boxCodeRepo.UpdateLocationID(ctx, boxCodes, order.TargetLocID); err != nil {
		return fmt.Errorf("更新箱码库位失败: %w", err)
	}

	// 确认调拨单
	if err := s.transferOrderRepo.Confirm(ctx, orderID); err != nil {
		return fmt.Errorf("确认调拨单失败: %w", err)
	}

	// 记录追溯记录
	for _, item := range order.Items {
		trace := &model.BoxCodeTrace{
			BoxCode:        item.BoxCode,
			Action:         model.BoxCodeTraceActionTransfer,
			FromLocationID: &order.SourceLocID,
			ToLocationID:   &order.TargetLocID,
			RelatedOrderNo: order.OrderNo,
			OperatorID:     &operatorID,
			Remark:         fmt.Sprintf("调拨: %s -> %s", order.SourceLocName, order.TargetLocName),
			CreatedAt:      time.Now(),
		}
		if err := s.boxCodeTraceRepo.Create(ctx, trace); err != nil {
			// 记录失败不影响主流程
			fmt.Printf("记录追溯记录失败: %v\n", err)
		}
	}

	return nil
}

// ==================== 调拨查询相关 ====================

// TransferOrderQueryRequest 调拨单查询请求
type TransferOrderQueryRequest struct {
	OrderNo     string     `form:"orderNo"`
	Status      string     `form:"status"`
	SourceLocID *uint64    `form:"sourceLocId"`
	TargetLocID *uint64    `form:"targetLocId"`
	StartDate   *time.Time `form:"startDate"`
	EndDate     *time.Time `form:"endDate"`
	Page        int        `form:"page,default=1"`
	PageSize    int        `form:"pageSize,default=20"`
}

// TransferOrderListItem 调拨单列表项
type TransferOrderListItem struct {
	ID            uint64     `json:"id"`
	OrderNo       string     `json:"orderNo"`
	Status        string     `json:"status"`
	StatusText    string     `json:"statusText"`
	SourceLocID   uint64     `json:"sourceLocId"`
	SourceLocName string     `json:"sourceLocName"`
	TargetLocID   uint64     `json:"targetLocId"`
	TargetLocName string     `json:"targetLocName"`
	TotalQty      int        `json:"totalQty"`
	Remark        string     `json:"remark"`
	CreatedBy     uint64     `json:"createdBy"`
	CreatorName   string     `json:"creatorName"`
	ConfirmedAt   *time.Time `json:"confirmedAt"`
	CreatedAt     time.Time  `json:"createdAt"`
	ItemCount     int        `json:"itemCount"`
	ProductCodes  string     `json:"productCodes"` // 产品编码列表，逗号分隔
	ProductNames  string     `json:"productNames"` // 产品名称列表，逗号分隔
}

// TransferOrderListResponse 调拨单列表响应
type TransferOrderListResponse struct {
	List  []TransferOrderListItem `json:"list"`
	Total int64                   `json:"total"`
}

// ListTransferOrders 查询调拨单列表
// 需求: 9.6
func (s *TransferService) ListTransferOrders(ctx context.Context, req *TransferOrderQueryRequest) (*TransferOrderListResponse, error) {
	// 验证分页参数
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 20
	}

	// 构建查询参数
	query := &repository.TransferOrderListQuery{
		OrderNo:     req.OrderNo,
		Status:      req.Status,
		SourceLocID: req.SourceLocID,
		TargetLocID: req.TargetLocID,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
		Page:        req.Page,
		PageSize:    req.PageSize,
	}

	// 查询调拨单列表
	orders, total, err := s.transferOrderRepo.List(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("查询调拨单列表失败: %w", err)
	}

	// 收集所有创建人ID
	userIDs := make([]uint64, 0, len(orders))
	userIDSet := make(map[uint64]bool)
	for _, order := range orders {
		if order.CreatedBy > 0 && !userIDSet[order.CreatedBy] {
			userIDs = append(userIDs, order.CreatedBy)
			userIDSet[order.CreatedBy] = true
		}
	}

	// 批量查询用户信息
	userMap := make(map[uint64]string)
	if len(userIDs) > 0 {
		users, err := s.userRepo.FindByIDs(ctx, userIDs)
		if err == nil {
			for _, user := range users {
				userMap[user.ID] = user.Name
			}
		}
	}

	// 构建响应
	list := make([]TransferOrderListItem, len(orders))
	for i, order := range orders {
		// 收集产品编码和名称
		var productCodes []string
		var productNames []string
		seenCode := make(map[string]bool)
		seenName := make(map[string]bool)
		for _, item := range order.Items {
			if item.ProductCode != "" && !seenCode[item.ProductCode] {
				productCodes = append(productCodes, item.ProductCode)
				seenCode[item.ProductCode] = true
			}
			if item.ProductName != "" && !seenName[item.ProductName] {
				productNames = append(productNames, item.ProductName)
				seenName[item.ProductName] = true
			}
		}

		list[i] = TransferOrderListItem{
			ID:            order.ID,
			OrderNo:       order.OrderNo,
			Status:        order.Status,
			StatusText:    getTransferOrderStatusText(order.Status),
			SourceLocID:   order.SourceLocID,
			SourceLocName: order.SourceLocName,
			TargetLocID:   order.TargetLocID,
			TargetLocName: order.TargetLocName,
			TotalQty:      order.TotalQty,
			Remark:        order.Remark,
			CreatedBy:     order.CreatedBy,
			CreatorName:   userMap[order.CreatedBy],
			ConfirmedAt:   order.ConfirmedAt,
			CreatedAt:     order.CreatedAt,
			ItemCount:     len(order.Items),
			ProductCodes:  strings.Join(productCodes, ", "),
			ProductNames:  strings.Join(productNames, ", "),
		}
	}

	return &TransferOrderListResponse{
		List:  list,
		Total: total,
	}, nil
}

// TransferOrderDetailResponse 调拨单详情响应
type TransferOrderDetailResponse struct {
	ID            uint64                    `json:"id"`
	OrderNo       string                    `json:"orderNo"`
	Status        string                    `json:"status"`
	StatusText    string                    `json:"statusText"`
	SourceLocID   uint64                    `json:"sourceLocId"`
	SourceLocName string                    `json:"sourceLocName"`
	TargetLocID   uint64                    `json:"targetLocId"`
	TargetLocName string                    `json:"targetLocName"`
	TotalQty      int                       `json:"totalQty"`
	Remark        string                    `json:"remark"`
	CreatedBy     uint64                    `json:"createdBy"`
	CreatorName   string                    `json:"creatorName"`
	ConfirmedAt   *time.Time                `json:"confirmedAt"`
	CreatedAt     time.Time                 `json:"createdAt"`
	UpdatedAt     time.Time                 `json:"updatedAt"`
	Items         []TransferOrderItemDetail `json:"items"`
}

// TransferOrderItemDetail 调拨单明细详情
type TransferOrderItemDetail struct {
	ID          uint64 `json:"id"`
	BoxCode     string `json:"boxCode"`
	ProductID   uint64 `json:"productId"`
	ProductCode string `json:"productCode"`
	ProductName string `json:"productName"`
	BatchNo     string `json:"batchNo"`
	Quantity    int    `json:"quantity"`
}

// GetTransferOrderDetail 获取调拨单详情
func (s *TransferService) GetTransferOrderDetail(ctx context.Context, orderID uint64) (*TransferOrderDetailResponse, error) {
	// 查询调拨单
	order, err := s.transferOrderRepo.FindByID(ctx, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTransferOrderNotFound
		}
		return nil, fmt.Errorf("查询调拨单失败: %w", err)
	}

	// 获取创建人名称
	var creatorName string
	if order.CreatedBy > 0 {
		user, err := s.userRepo.FindByID(ctx, order.CreatedBy)
		if err == nil {
			creatorName = user.Name
		}
	}

	// 构建响应
	items := make([]TransferOrderItemDetail, len(order.Items))
	for i, item := range order.Items {
		items[i] = TransferOrderItemDetail{
			ID:          item.ID,
			BoxCode:     item.BoxCode,
			ProductID:   item.ProductID,
			ProductCode: item.ProductCode,
			ProductName: item.ProductName,
			BatchNo:     item.BatchNo,
			Quantity:    item.Quantity,
		}
	}

	return &TransferOrderDetailResponse{
		ID:            order.ID,
		OrderNo:       order.OrderNo,
		Status:        order.Status,
		StatusText:    getTransferOrderStatusText(order.Status),
		SourceLocID:   order.SourceLocID,
		SourceLocName: order.SourceLocName,
		TargetLocID:   order.TargetLocID,
		TargetLocName: order.TargetLocName,
		TotalQty:      order.TotalQty,
		Remark:        order.Remark,
		CreatedBy:     order.CreatedBy,
		CreatorName:   creatorName,
		ConfirmedAt:   order.ConfirmedAt,
		CreatedAt:     order.CreatedAt,
		UpdatedAt:     order.UpdatedAt,
		Items:         items,
	}, nil
}

// ==================== 辅助函数 ====================

// generateTransferOrderNo 生成调拨单号
func (s *TransferService) generateTransferOrderNo() string {
	// 格式: DB + 年月日 + 6位序号
	now := time.Now()
	return fmt.Sprintf("DB%s%06d", now.Format("20060102"), now.UnixNano()%1000000)
}

// getTransferOrderStatusText 获取调拨单状态文本
func getTransferOrderStatusText(status string) string {
	switch status {
	case model.TransferOrderStatusDraft:
		return "草稿"
	case model.TransferOrderStatusConfirmed:
		return "已确认"
	default:
		return status
	}
}
