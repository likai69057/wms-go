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

// Scrap service errors
var (
	ErrScrapOrderNotFound         = errors.New("报损单不存在")
	ErrScrapOrderAlreadyConfirmed = errors.New("报损单已确认，不可修改")
	ErrInvalidScrapReason         = errors.New("无效的报损原因")
	ErrBoxCodeAlreadyInScrap      = errors.New("箱码已在报损单中")
	ErrBoxCodeCannotScrap         = errors.New("箱码状态不允许报损")
)

// ScrapService handles scrap order business logic
type ScrapService struct {
	scrapOrderRepo   *repository.ScrapOrderRepository
	boxCodeRepo      *repository.BoxCodeRepository
	boxCodeTraceRepo *repository.BoxCodeTraceRepository
	productRepo      *repository.ProductRepository
	locationRepo     *repository.LocationRepository
	userRepo         *repository.UserRepository
}

// NewScrapService creates a new ScrapService
func NewScrapService() *ScrapService {
	return &ScrapService{
		scrapOrderRepo:   repository.NewScrapOrderRepository(),
		boxCodeRepo:      repository.NewBoxCodeRepository(),
		boxCodeTraceRepo: repository.NewBoxCodeTraceRepository(),
		productRepo:      repository.NewProductRepository(),
		locationRepo:     repository.NewLocationRepository(),
		userRepo:         repository.NewUserRepository(),
	}
}

// ==================== 报损单创建相关 ====================

// CreateScrapOrderRequest 创建报损单请求
type CreateScrapOrderRequest struct {
	Remark       string `json:"remark"`
	OperatorID   uint64 `json:"-"`
	OperatorName string `json:"-"`
}

// CreateScrapOrderResponse 创建报损单响应
type CreateScrapOrderResponse struct {
	ID      uint64 `json:"id"`
	OrderNo string `json:"orderNo"`
}

// CreateScrapOrder 创建报损单
// 需求: 6.1
func (s *ScrapService) CreateScrapOrder(ctx context.Context, req *CreateScrapOrderRequest) (*CreateScrapOrderResponse, error) {
	// 生成报损单号
	orderNo, err := s.scrapOrderRepo.GenerateOrderNo(ctx)
	if err != nil {
		return nil, fmt.Errorf("生成报损单号失败: %w", err)
	}

	// 创建报损单
	order := &model.ScrapOrder{
		OrderNo:      orderNo,
		Status:       model.ScrapOrderStatusDraft,
		TotalQty:     0,
		Remark:       req.Remark,
		OperatorID:   req.OperatorID,
		OperatorName: req.OperatorName,
	}

	if err := s.scrapOrderRepo.Create(ctx, order); err != nil {
		return nil, fmt.Errorf("创建报损单失败: %w", err)
	}

	return &CreateScrapOrderResponse{
		ID:      order.ID,
		OrderNo: order.OrderNo,
	}, nil
}

// ==================== 报损明细添加相关 ====================

// AddScrapItemRequest 添加报损明细请求
type AddScrapItemRequest struct {
	BoxCode      string `json:"boxCode" binding:"required"`
	Reason       string `json:"reason" binding:"required"`
	ReasonDetail string `json:"reasonDetail"`
}

// AddScrapItem 添加报损明细
// 需求: 6.2, 6.3, 6.5
func (s *ScrapService) AddScrapItem(ctx context.Context, orderID uint64, req *AddScrapItemRequest) error {
	// 验证报损原因
	if !model.IsValidScrapReason(req.Reason) {
		return ErrInvalidScrapReason
	}

	// 查询报损单
	order, err := s.scrapOrderRepo.FindByID(ctx, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrScrapOrderNotFound
		}
		return fmt.Errorf("查询报损单失败: %w", err)
	}

	// 验证报损单状态
	if order.IsConfirmed() {
		return ErrScrapOrderAlreadyConfirmed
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
		return fmt.Errorf("箱码 %s 已报损", req.BoxCode)
	}
	if boxCode.Status == model.BoxCodeStatusPicked {
		return fmt.Errorf("箱码 %s 已出库，无法报损", req.BoxCode)
	}

	// 检查箱码是否已在其他草稿报损单中
	exists, err := s.scrapOrderRepo.CheckBoxCodeInScrapOrder(ctx, req.BoxCode)
	if err != nil {
		return fmt.Errorf("检查箱码状态失败: %w", err)
	}
	if exists {
		return ErrBoxCodeAlreadyInScrap
	}

	// 获取产品信息
	product, err := s.productRepo.FindByID(ctx, boxCode.ProductID)
	if err != nil {
		return fmt.Errorf("获取产品信息失败: %w", err)
	}

	// 获取库位信息
	var locationName string
	if boxCode.LocationID != nil {
		location, err := s.locationRepo.FindByID(ctx, *boxCode.LocationID)
		if err == nil {
			locationName = location.Code
		}
	}

	// 创建报损明细
	item := &model.ScrapOrderItem{
		ScrapOrderID: orderID,
		BoxCode:      req.BoxCode,
		ProductID:    boxCode.ProductID,
		ProductCode:  product.Code,
		ProductName:  product.Name,
		BatchNo:      boxCode.BatchNo,
		Quantity:     boxCode.Quantity,
		Reason:       req.Reason,
		ReasonDetail: req.ReasonDetail,
		LocationID:   boxCode.LocationID,
		LocationName: locationName,
	}

	if err := s.scrapOrderRepo.AddItem(ctx, item); err != nil {
		return fmt.Errorf("添加报损明细失败: %w", err)
	}

	// 更新报损单总数量
	newTotalQty := order.TotalQty + boxCode.Quantity
	if err := s.scrapOrderRepo.UpdateTotalQty(ctx, orderID, newTotalQty); err != nil {
		return fmt.Errorf("更新报损单总数量失败: %w", err)
	}

	return nil
}

// ==================== 报损确认相关 ====================

// ConfirmScrap 确认报损单
// 需求: 6.6, 6.7
func (s *ScrapService) ConfirmScrap(ctx context.Context, orderID uint64, operatorID uint64) error {
	// 查询报损单
	order, err := s.scrapOrderRepo.FindByID(ctx, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrScrapOrderNotFound
		}
		return fmt.Errorf("查询报损单失败: %w", err)
	}

	// 验证报损单状态
	if order.IsConfirmed() {
		return ErrScrapOrderAlreadyConfirmed
	}

	// 验证报损单是否有明细
	if len(order.Items) == 0 {
		return errors.New("报损单没有明细，无法确认")
	}

	// 收集所有箱码
	boxCodes := make([]string, len(order.Items))
	for i, item := range order.Items {
		boxCodes[i] = item.BoxCode
	}

	// 更新箱码状态为已报损
	if err := s.boxCodeRepo.UpdateStatusToScrapped(ctx, boxCodes); err != nil {
		return fmt.Errorf("更新箱码状态失败: %w", err)
	}

	// 确认报损单
	if err := s.scrapOrderRepo.Confirm(ctx, orderID); err != nil {
		return fmt.Errorf("确认报损单失败: %w", err)
	}

	// 记录追溯记录
	for _, item := range order.Items {
		trace := &model.BoxCodeTrace{
			BoxCode:        item.BoxCode,
			Action:         model.BoxCodeTraceActionScrap,
			QuantityChange: scrapIntPtr(-item.Quantity),
			QuantityBefore: scrapIntPtr(item.Quantity),
			QuantityAfter:  scrapIntPtr(0),
			RelatedOrderNo: order.OrderNo,
			OperatorID:     &operatorID,
			Remark:         fmt.Sprintf("报损原因: %s", getScrapReasonText(item.Reason)),
			CreatedAt:      time.Now(),
		}
		if item.ReasonDetail != "" {
			trace.Remark = fmt.Sprintf("报损原因: %s, 详情: %s", getScrapReasonText(item.Reason), item.ReasonDetail)
		}
		if err := s.boxCodeTraceRepo.Create(ctx, trace); err != nil {
			// 记录失败不影响主流程
			fmt.Printf("记录追溯记录失败: %v\n", err)
		}
	}

	return nil
}

// ==================== 报损查询相关 ====================

// ScrapOrderQueryRequest 报损单查询请求
type ScrapOrderQueryRequest struct {
	OrderNo   string     `form:"orderNo"`
	Status    string     `form:"status"`
	Reason    string     `form:"reason"`
	StartDate *time.Time `form:"startDate"`
	EndDate   *time.Time `form:"endDate"`
	Page      int        `form:"page,default=1"`
	PageSize  int        `form:"pageSize,default=20"`
}

// ScrapOrderListItem 报损单列表项
type ScrapOrderListItem struct {
	ID           uint64     `json:"id"`
	OrderNo      string     `json:"orderNo"`
	Status       string     `json:"status"`
	StatusText   string     `json:"statusText"`
	TotalQty     int        `json:"totalQty"`
	Remark       string     `json:"remark"`
	CreatedBy    uint64     `json:"createdBy"`
	CreatorName  string     `json:"creatorName"`
	ConfirmedAt  *time.Time `json:"confirmedAt"`
	CreatedAt    time.Time  `json:"createdAt"`
	ItemCount    int        `json:"itemCount"`
	ProductCodes string     `json:"productCodes"` // 产品编码列表，逗号分隔
	ProductNames string     `json:"productNames"` // 产品名称列表，逗号分隔
}

// ScrapOrderListResponse 报损单列表响应
type ScrapOrderListResponse struct {
	List  []ScrapOrderListItem `json:"list"`
	Total int64                `json:"total"`
}

// ListScrapOrders 查询报损单列表
// 需求: 6.8, 6.9
func (s *ScrapService) ListScrapOrders(ctx context.Context, req *ScrapOrderQueryRequest) (*ScrapOrderListResponse, error) {
	// 验证分页参数
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 20
	}

	// 构建查询参数
	query := &repository.ScrapOrderListQuery{
		OrderNo:   req.OrderNo,
		Status:    req.Status,
		Reason:    req.Reason,
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
		Page:      req.Page,
		PageSize:  req.PageSize,
	}

	// 查询报损单列表
	orders, total, err := s.scrapOrderRepo.List(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("查询报损单列表失败: %w", err)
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
	list := make([]ScrapOrderListItem, len(orders))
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

		list[i] = ScrapOrderListItem{
			ID:           order.ID,
			OrderNo:      order.OrderNo,
			Status:       order.Status,
			StatusText:   getScrapOrderStatusText(order.Status),
			TotalQty:     order.TotalQty,
			Remark:       order.Remark,
			CreatedBy:    order.CreatedBy,
			CreatorName:  userMap[order.CreatedBy],
			ConfirmedAt:  order.ConfirmedAt,
			CreatedAt:    order.CreatedAt,
			ItemCount:    len(order.Items),
			ProductCodes: strings.Join(productCodes, ", "),
			ProductNames: strings.Join(productNames, ", "),
		}
	}

	return &ScrapOrderListResponse{
		List:  list,
		Total: total,
	}, nil
}

// ScrapOrderDetailResponse 报损单详情响应
type ScrapOrderDetailResponse struct {
	ID          uint64                 `json:"id"`
	OrderNo     string                 `json:"orderNo"`
	Status      string                 `json:"status"`
	StatusText  string                 `json:"statusText"`
	TotalQty    int                    `json:"totalQty"`
	Remark      string                 `json:"remark"`
	CreatedBy   uint64                 `json:"createdBy"`
	CreatorName string                 `json:"creatorName"`
	ConfirmedAt *time.Time             `json:"confirmedAt"`
	CreatedAt   time.Time              `json:"createdAt"`
	UpdatedAt   time.Time              `json:"updatedAt"`
	Items       []ScrapOrderItemDetail `json:"items"`
}

// ScrapOrderItemDetail 报损单明细详情
type ScrapOrderItemDetail struct {
	ID           uint64  `json:"id"`
	BoxCode      string  `json:"boxCode"`
	ProductID    uint64  `json:"productId"`
	ProductCode  string  `json:"productCode"`
	ProductName  string  `json:"productName"`
	BatchNo      string  `json:"batchNo"`
	Quantity     int     `json:"quantity"`
	Reason       string  `json:"reason"`
	ReasonText   string  `json:"reasonText"`
	ReasonDetail string  `json:"reasonDetail"`
	LocationID   *uint64 `json:"locationId"`
	LocationName string  `json:"locationName"`
}

// GetScrapOrderDetail 获取报损单详情
func (s *ScrapService) GetScrapOrderDetail(ctx context.Context, orderID uint64) (*ScrapOrderDetailResponse, error) {
	// 查询报损单
	order, err := s.scrapOrderRepo.FindByID(ctx, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrScrapOrderNotFound
		}
		return nil, fmt.Errorf("查询报损单失败: %w", err)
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
	items := make([]ScrapOrderItemDetail, len(order.Items))
	for i, item := range order.Items {
		items[i] = ScrapOrderItemDetail{
			ID:           item.ID,
			BoxCode:      item.BoxCode,
			ProductID:    item.ProductID,
			ProductCode:  item.ProductCode,
			ProductName:  item.ProductName,
			BatchNo:      item.BatchNo,
			Quantity:     item.Quantity,
			Reason:       item.Reason,
			ReasonText:   getScrapReasonText(item.Reason),
			ReasonDetail: item.ReasonDetail,
			LocationID:   item.LocationID,
			LocationName: item.LocationName,
		}
	}

	return &ScrapOrderDetailResponse{
		ID:          order.ID,
		OrderNo:     order.OrderNo,
		Status:      order.Status,
		StatusText:  getScrapOrderStatusText(order.Status),
		TotalQty:    order.TotalQty,
		Remark:      order.Remark,
		CreatedBy:   order.CreatedBy,
		CreatorName: creatorName,
		ConfirmedAt: order.ConfirmedAt,
		CreatedAt:   order.CreatedAt,
		UpdatedAt:   order.UpdatedAt,
		Items:       items,
	}, nil
}

// ==================== 辅助函数 ====================

// getScrapOrderStatusText 获取报损单状态文本
func getScrapOrderStatusText(status string) string {
	switch status {
	case model.ScrapOrderStatusDraft:
		return "草稿"
	case model.ScrapOrderStatusConfirmed:
		return "已确认"
	default:
		return status
	}
}

// getScrapReasonText 获取报损原因文本
func getScrapReasonText(reason string) string {
	switch reason {
	case model.ScrapReasonDamaged:
		return "破损"
	case model.ScrapReasonExpired:
		return "过期"
	case model.ScrapReasonQuality:
		return "质量问题"
	case model.ScrapReasonOther:
		return "其他"
	default:
		return reason
	}
}

// scrapIntPtr 返回int指针
func scrapIntPtr(i int) *int {
	return &i
}
