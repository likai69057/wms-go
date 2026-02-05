package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"wms/internal/model"
	"wms/internal/repository"

	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

// Inventory service errors
var (
	ErrBoxCodeAlreadyFrozen      = errors.New("箱码已冻结")
	ErrBoxCodeNotFrozen          = errors.New("箱码未冻结")
	ErrBoxCodeScrapped           = errors.New("箱码已报损")
	ErrBoxCodePicked             = errors.New("箱码已出库")
	ErrSplitQuantityExceedsStock = errors.New("拆箱数量超过剩余数量")
	ErrSplitQuantityInvalid      = errors.New("拆箱数量必须大于0")
	ErrFreezeReasonRequired      = errors.New("冻结原因不能为空")
	ErrQualityReasonRequired     = errors.New("质量状态变更原因不能为空")
	ErrInvalidQualityStatus      = errors.New("无效的质量状态")
	ErrBoxCodesRequired          = errors.New("箱码列表不能为空")
)

// InventoryService handles inventory business logic
type InventoryService struct {
	boxCodeRepo             *repository.BoxCodeRepository
	boxCodeTraceRepo        *repository.BoxCodeTraceRepository
	freezeRecordRepo        *repository.FreezeRecordRepository
	qualityChangeRecordRepo *repository.QualityChangeRecordRepository
	productRepo             *repository.ProductRepository
	locationRepo            *repository.LocationRepository
}

// NewInventoryService creates a new InventoryService
func NewInventoryService() *InventoryService {
	return &InventoryService{
		boxCodeRepo:             repository.NewBoxCodeRepository(),
		boxCodeTraceRepo:        repository.NewBoxCodeTraceRepository(),
		freezeRecordRepo:        repository.NewFreezeRecordRepository(),
		qualityChangeRecordRepo: repository.NewQualityChangeRecordRepository(),
		productRepo:             repository.NewProductRepository(),
		locationRepo:            repository.NewLocationRepository(),
	}
}

// ==================== 库存查询相关 ====================

// InventoryStockQueryRequest 库存查询请求
type InventoryStockQueryRequest struct {
	ProductCode      string  `form:"productCode"`      // 成品编码（模糊匹配）
	ProductName      string  `form:"productName"`      // 成品名称（模糊匹配）
	WarehouseID      *uint64 `form:"warehouseId"`      // 仓库ID
	LocationID       *uint64 `form:"locationId"`       // 库位ID
	BatchNo          string  `form:"batchNo"`          // 批次号
	QualityStatus    string  `form:"qualityStatus"`    // 质量状态
	Status           string  `form:"status"`           // 箱码状态
	IsFrozen         *int8   `form:"isFrozen"`         // 是否冻结
	IncludeZeroStock *bool   `form:"includeZeroStock"` // 是否包含库存为0的产品
	Page             int     `form:"page,default=1"`
	PageSize         int     `form:"pageSize,default=20"`
}

// StockSummaryItem 库存汇总项
type StockSummaryItem struct {
	ProductID            uint64          `json:"productId"`
	ProductCode          string          `json:"productCode"`
	ProductName          string          `json:"productName"`
	ProductSpec          string          `json:"productSpec"`
	ProductUnit          string          `json:"productUnit"`
	TotalQty             int             `json:"totalQty"`
	AvailableQty         int             `json:"availableQty"`
	FrozenQty            int             `json:"frozenQty"`
	PreAllocatedQty      int             `json:"preAllocatedQty"`
	LocationDistribution []LocationStock `json:"locationDistribution"`
}

// LocationStock 库位库存信息
type LocationStock struct {
	LocationID   uint64 `json:"locationId"`
	LocationCode string `json:"locationCode"`
	Quantity     int    `json:"quantity"`
}

// StockQueryResponse 库存查询响应
type StockQueryResponse struct {
	List    []StockSummaryItem `json:"list"`
	Total   int64              `json:"total"`
	Summary StockTotalSummary  `json:"summary"`
}

// StockTotalSummary 库存总汇总
type StockTotalSummary struct {
	TotalQty        int `json:"totalQty"`
	AvailableQty    int `json:"availableQty"`
	FrozenQty       int `json:"frozenQty"`
	PreAllocatedQty int `json:"preAllocatedQty"`
}

// QueryStock 多维度查询库存
// 需求: 1.1-1.6
func (s *InventoryService) QueryStock(ctx context.Context, req *InventoryStockQueryRequest) (*StockQueryResponse, error) {
	// 验证分页参数
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 20
	}

	// 调用 repository 查询
	// 默认不包含零库存
	includeZeroStock := false
	if req.IncludeZeroStock != nil {
		includeZeroStock = *req.IncludeZeroStock
	}

	repoReq := &repository.StockQueryRequest{
		ProductCode:      req.ProductCode,
		ProductName:      req.ProductName,
		WarehouseID:      req.WarehouseID,
		LocationID:       req.LocationID,
		BatchNo:          req.BatchNo,
		QualityStatus:    req.QualityStatus,
		Status:           req.Status,
		IsFrozen:         req.IsFrozen,
		IncludeZeroStock: includeZeroStock,
		Page:             req.Page,
		PageSize:         req.PageSize,
	}

	summaries, total, globalSummary, err := s.boxCodeRepo.QueryStock(ctx, repoReq)
	if err != nil {
		return nil, fmt.Errorf("查询库存失败: %w", err)
	}

	// 收集产品ID获取详细信息
	productIDs := make([]uint64, 0, len(summaries))
	for _, sum := range summaries {
		productIDs = append(productIDs, sum.ProductID)
	}

	// 批量获取产品信息
	productMap := make(map[uint64]*model.Product)
	if len(productIDs) > 0 {
		products, err := s.productRepo.GetByIDs(ctx, productIDs)
		if err != nil {
			return nil, fmt.Errorf("获取产品信息失败: %w", err)
		}
		for i := range products {
			productMap[products[i].ID] = &products[i]
		}
	}

	// 获取库位分布信息
	locationDistribution := make(map[uint64][]repository.LocationStock)
	if len(productIDs) > 0 {
		locationDistribution, err = s.boxCodeRepo.GetLocationDistribution(ctx, productIDs)
		if err != nil {
			// 获取库位分布失败不影响主流程，只记录日志
			fmt.Printf("获取库位分布失败: %v\n", err)
		}
	}

	// 构建响应
	list := make([]StockSummaryItem, len(summaries))

	for i, sum := range summaries {
		item := StockSummaryItem{
			ProductID:            sum.ProductID,
			ProductCode:          sum.ProductCode,
			ProductName:          sum.ProductName,
			TotalQty:             sum.TotalQty,
			AvailableQty:         sum.AvailableQty,
			FrozenQty:            sum.FrozenQty,
			PreAllocatedQty:      sum.PreAllocatedQty,
			LocationDistribution: []LocationStock{},
		}

		// 补充产品详细信息
		if product, ok := productMap[sum.ProductID]; ok {
			item.ProductSpec = product.Spec
			item.ProductUnit = product.Unit
		}

		// 补充库位分布信息
		if locDist, ok := locationDistribution[sum.ProductID]; ok {
			for _, loc := range locDist {
				item.LocationDistribution = append(item.LocationDistribution, LocationStock{
					LocationID:   loc.LocationID,
					LocationCode: loc.LocationCode,
					Quantity:     loc.Quantity,
				})
			}
		}

		list[i] = item
	}

	// 使用全局汇总数据
	totalSummary := StockTotalSummary{
		TotalQty:        globalSummary.TotalQty,
		AvailableQty:    globalSummary.AvailableQty,
		FrozenQty:       globalSummary.FrozenQty,
		PreAllocatedQty: globalSummary.PreAllocatedQty,
	}

	return &StockQueryResponse{
		List:    list,
		Total:   total,
		Summary: totalSummary,
	}, nil
}

// ExportStock 导出库存数据到 Excel
func (s *InventoryService) ExportStock(ctx context.Context, req *InventoryStockQueryRequest) (*excelize.File, error) {
	// 设置大页面获取所有数据
	req.Page = 1
	req.PageSize = 10000 // 最多导出10000条

	// 默认不包含零库存
	includeZeroStock := false
	if req.IncludeZeroStock != nil {
		includeZeroStock = *req.IncludeZeroStock
	}

	repoReq := &repository.StockQueryRequest{
		ProductCode:      req.ProductCode,
		ProductName:      req.ProductName,
		WarehouseID:      req.WarehouseID,
		LocationID:       req.LocationID,
		BatchNo:          req.BatchNo,
		QualityStatus:    req.QualityStatus,
		Status:           req.Status,
		IsFrozen:         req.IsFrozen,
		IncludeZeroStock: includeZeroStock,
		Page:             req.Page,
		PageSize:         req.PageSize,
	}

	summaries, _, _, err := s.boxCodeRepo.QueryStock(ctx, repoReq)
	if err != nil {
		return nil, fmt.Errorf("查询库存失败: %w", err)
	}

	// 收集产品ID获取详细信息
	productIDs := make([]uint64, 0, len(summaries))
	for _, sum := range summaries {
		productIDs = append(productIDs, sum.ProductID)
	}

	// 批量获取产品信息
	productMap := make(map[uint64]*model.Product)
	if len(productIDs) > 0 {
		products, err := s.productRepo.GetByIDs(ctx, productIDs)
		if err != nil {
			return nil, fmt.Errorf("获取产品信息失败: %w", err)
		}
		for i := range products {
			productMap[products[i].ID] = &products[i]
		}
	}

	// 获取库位分布信息
	locationDistribution := make(map[uint64][]repository.LocationStock)
	if len(productIDs) > 0 {
		locationDistribution, _ = s.boxCodeRepo.GetLocationDistribution(ctx, productIDs)
	}

	// 创建 Excel 文件
	f := excelize.NewFile()
	sheetName := "库存数据"
	f.SetSheetName("Sheet1", sheetName)

	// 设置表头
	headers := []string{"成品编码", "成品名称", "规格", "单位", "总数量", "可用数量", "冻结数量", "预分配数量", "库位分布"}
	for i, header := range headers {
		cell := fmt.Sprintf("%c1", 'A'+i)
		f.SetCellValue(sheetName, cell, header)
	}

	// 设置表头样式
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#E0E0E0"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	f.SetRowStyle(sheetName, 1, 1, headerStyle)

	// 填充数据
	for i, sum := range summaries {
		row := i + 2
		spec := ""
		unit := ""
		if product, ok := productMap[sum.ProductID]; ok {
			spec = product.Spec
			unit = product.Unit
		}

		// 格式化库位分布
		locDistStr := ""
		if locDist, ok := locationDistribution[sum.ProductID]; ok && len(locDist) > 0 {
			parts := make([]string, 0, len(locDist))
			for _, loc := range locDist {
				parts = append(parts, fmt.Sprintf("%s(%d个)", loc.LocationCode, loc.Quantity))
			}
			locDistStr = joinStrings(parts, "; ")
		}

		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), sum.ProductCode)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), sum.ProductName)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), spec)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), unit)
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), sum.TotalQty)
		f.SetCellValue(sheetName, fmt.Sprintf("F%d", row), sum.AvailableQty)
		f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), sum.FrozenQty)
		f.SetCellValue(sheetName, fmt.Sprintf("H%d", row), sum.PreAllocatedQty)
		f.SetCellValue(sheetName, fmt.Sprintf("I%d", row), locDistStr)
	}

	// 设置列宽
	f.SetColWidth(sheetName, "A", "A", 15)
	f.SetColWidth(sheetName, "B", "B", 25)
	f.SetColWidth(sheetName, "C", "C", 15)
	f.SetColWidth(sheetName, "D", "D", 8)
	f.SetColWidth(sheetName, "E", "H", 12)
	f.SetColWidth(sheetName, "I", "I", 40)

	return f, nil
}

// joinStrings 连接字符串数组
func joinStrings(parts []string, sep string) string {
	if len(parts) == 0 {
		return ""
	}
	result := parts[0]
	for i := 1; i < len(parts); i++ {
		result += sep + parts[i]
	}
	return result
}

// BoxCodeDetailResponse 箱码详情响应
type BoxCodeDetailResponse struct {
	ID                uint64  `json:"id"`
	Code              string  `json:"code"`
	ProductID         uint64  `json:"productId"`
	ProductCode       string  `json:"productCode"`
	ProductName       string  `json:"productName"`
	ProductSpec       string  `json:"productSpec"`
	ProductUnit       string  `json:"productUnit"`
	BatchNo           string  `json:"batchNo"`
	Quantity          int     `json:"quantity"`
	InitialQuantity   int     `json:"initialQuantity"`
	LocationID        *uint64 `json:"locationId"`
	LocationCode      string  `json:"locationCode"`
	WarehouseID       *uint64 `json:"warehouseId"`
	WarehouseName     string  `json:"warehouseName"`
	ProductionDate    string  `json:"productionDate"`
	ExpiryDate        *string `json:"expiryDate"`
	Status            string  `json:"status"`
	StatusText        string  `json:"statusText"`
	QualityStatus     string  `json:"qualityStatus"`
	QualityStatusText string  `json:"qualityStatusText"`
	IsFrozen          bool    `json:"isFrozen"`
	IsPreAllocated    bool    `json:"isPreAllocated"`
	SalesOrderID      *uint64 `json:"salesOrderId"`
	SalesOrderNo      string  `json:"salesOrderNo"`
	ParentBoxCode     string  `json:"parentBoxCode"`
	CreatedAt         string  `json:"createdAt"`
	UpdatedAt         string  `json:"updatedAt"`
}

// GetBoxCodeDetail 获取箱码详情
// 需求: 1.7, 1.8
func (s *InventoryService) GetBoxCodeDetail(ctx context.Context, code string) (*BoxCodeDetailResponse, error) {
	// 查询箱码
	boxCode, err := s.boxCodeRepo.FindByCode(ctx, code)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrBoxCodeNotFound
		}
		return nil, fmt.Errorf("查询箱码失败: %w", err)
	}

	// 获取产品信息
	product, err := s.productRepo.FindByID(ctx, boxCode.ProductID)
	if err != nil {
		return nil, fmt.Errorf("获取产品信息失败: %w", err)
	}

	// 构建响应
	resp := &BoxCodeDetailResponse{
		ID:                boxCode.ID,
		Code:              boxCode.Code,
		ProductID:         boxCode.ProductID,
		ProductCode:       product.Code,
		ProductName:       product.Name,
		ProductSpec:       product.Spec,
		ProductUnit:       product.Unit,
		BatchNo:           boxCode.BatchNo,
		Quantity:          boxCode.Quantity,
		InitialQuantity:   boxCode.InitialQuantity,
		LocationID:        boxCode.LocationID,
		ProductionDate:    boxCode.ProductionDate.Format("2006-01-02"),
		Status:            boxCode.Status,
		StatusText:        getBoxCodeStatusText(boxCode.Status),
		QualityStatus:     boxCode.QualityStatus,
		QualityStatusText: getInventoryQualityStatusText(boxCode.QualityStatus),
		IsFrozen:          boxCode.IsFrozen == 1,
		IsPreAllocated:    boxCode.IsPreAllocated == 1,
		SalesOrderID:      boxCode.SalesOrderID,
		ParentBoxCode:     boxCode.ParentBoxCode,
		CreatedAt:         boxCode.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:         boxCode.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	// 设置过期日期
	if boxCode.ExpiryDate != nil {
		expiryStr := boxCode.ExpiryDate.Format("2006-01-02")
		resp.ExpiryDate = &expiryStr
	}

	// 获取库位信息
	if boxCode.LocationID != nil {
		location, err := s.locationRepo.FindByID(ctx, *boxCode.LocationID)
		if err == nil {
			resp.LocationCode = location.Code
			resp.WarehouseID = &location.WarehouseID
			// 获取仓库名称
			warehouseRepo := repository.NewWarehouseRepository()
			warehouse, err := warehouseRepo.FindByID(ctx, location.WarehouseID)
			if err == nil {
				resp.WarehouseName = warehouse.Name
			}
		}
	}

	// 获取销售订单号
	if boxCode.SalesOrderID != nil {
		salesOrderRepo := repository.NewSalesOrderRepository()
		salesOrder, err := salesOrderRepo.FindByID(ctx, *boxCode.SalesOrderID)
		if err == nil {
			resp.SalesOrderNo = salesOrder.OrderNo
		}
	}

	return resp, nil
}

// LocationBoxCodesRequest 库位箱码列表请求
type LocationBoxCodesRequest struct {
	LocationID uint64 `form:"locationId" binding:"required"`
	Page       int    `form:"page,default=1"`
	PageSize   int    `form:"pageSize,default=20"`
}

// LocationBoxCodeItem 库位箱码项
type LocationBoxCodeItem struct {
	ID            uint64  `json:"id"`
	Code          string  `json:"code"`
	ProductID     uint64  `json:"productId"`
	ProductCode   string  `json:"productCode"`
	ProductName   string  `json:"productName"`
	BatchNo       string  `json:"batchNo"`
	Quantity      int     `json:"quantity"`
	ExpiryDate    *string `json:"expiryDate"`
	QualityStatus string  `json:"qualityStatus"`
	IsFrozen      bool    `json:"isFrozen"`
}

// GetLocationBoxCodes 获取库位下的箱码明细列表
// 需求: 1.7
func (s *InventoryService) GetLocationBoxCodes(ctx context.Context, req *LocationBoxCodesRequest) ([]LocationBoxCodeItem, int64, error) {
	// 验证分页参数
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 20
	}

	// 查询箱码列表
	boxCodes, total, err := s.boxCodeRepo.GetBoxCodesByLocationID(ctx, req.LocationID, req.Page, req.PageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("查询库位箱码失败: %w", err)
	}

	if len(boxCodes) == 0 {
		return []LocationBoxCodeItem{}, 0, nil
	}

	// 收集产品ID
	productIDs := make([]uint64, 0, len(boxCodes))
	productIDMap := make(map[uint64]bool)
	for _, bc := range boxCodes {
		if !productIDMap[bc.ProductID] {
			productIDs = append(productIDs, bc.ProductID)
			productIDMap[bc.ProductID] = true
		}
	}

	// 批量获取产品信息
	products, err := s.productRepo.GetByIDs(ctx, productIDs)
	if err != nil {
		return nil, 0, fmt.Errorf("获取产品信息失败: %w", err)
	}
	productMap := make(map[uint64]*model.Product)
	for i := range products {
		productMap[products[i].ID] = &products[i]
	}

	// 构建响应
	list := make([]LocationBoxCodeItem, len(boxCodes))
	for i, bc := range boxCodes {
		item := LocationBoxCodeItem{
			ID:            bc.ID,
			Code:          bc.Code,
			ProductID:     bc.ProductID,
			BatchNo:       bc.BatchNo,
			Quantity:      bc.Quantity,
			QualityStatus: bc.QualityStatus,
			IsFrozen:      bc.IsFrozen == 1,
		}

		if product, ok := productMap[bc.ProductID]; ok {
			item.ProductCode = product.Code
			item.ProductName = product.Name
		}

		if bc.ExpiryDate != nil {
			expiryStr := bc.ExpiryDate.Format("2006-01-02")
			item.ExpiryDate = &expiryStr
		}

		list[i] = item
	}

	return list, total, nil
}

// ProductBoxCodesRequest 产品箱码列表请求
type ProductBoxCodesRequest struct {
	ProductID uint64 `form:"productId" binding:"required"`
	Page      int    `form:"page,default=1"`
	PageSize  int    `form:"pageSize,default=20"`
}

// ProductBoxCodeItem 产品箱码项
type ProductBoxCodeItem struct {
	ID            uint64  `json:"id"`
	Code          string  `json:"code"`
	ProductID     uint64  `json:"productId"`
	ProductCode   string  `json:"productCode"`
	ProductName   string  `json:"productName"`
	BatchNo       string  `json:"batchNo"`
	Quantity      int     `json:"quantity"`
	LocationID    *uint64 `json:"locationId"`
	LocationCode  string  `json:"locationCode"`
	ExpiryDate    *string `json:"expiryDate"`
	QualityStatus string  `json:"qualityStatus"`
	IsFrozen      bool    `json:"isFrozen"`
	Status        string  `json:"status"`
}

// GetProductBoxCodes 获取产品的箱码明细列表
// 需求: 1.7
func (s *InventoryService) GetProductBoxCodes(ctx context.Context, req *ProductBoxCodesRequest) ([]ProductBoxCodeItem, int64, error) {
	// 验证分页参数
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 20
	}

	// 查询箱码列表
	boxCodes, total, err := s.boxCodeRepo.GetBoxCodesByProductID(ctx, req.ProductID, req.Page, req.PageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("查询产品箱码失败: %w", err)
	}

	if len(boxCodes) == 0 {
		return []ProductBoxCodeItem{}, 0, nil
	}

	// 获取产品信息
	product, err := s.productRepo.FindByID(ctx, req.ProductID)
	if err != nil {
		return nil, 0, fmt.Errorf("获取产品信息失败: %w", err)
	}

	// 收集库位ID
	locationIDs := make([]uint64, 0)
	locationIDMap := make(map[uint64]bool)
	for _, bc := range boxCodes {
		if bc.LocationID != nil && !locationIDMap[*bc.LocationID] {
			locationIDs = append(locationIDs, *bc.LocationID)
			locationIDMap[*bc.LocationID] = true
		}
	}

	// 批量获取库位信息
	locationMap := make(map[uint64]*model.Location)
	for _, locID := range locationIDs {
		loc, err := s.locationRepo.FindByID(ctx, locID)
		if err == nil {
			locationMap[locID] = loc
		}
	}

	// 构建响应
	list := make([]ProductBoxCodeItem, len(boxCodes))
	for i, bc := range boxCodes {
		item := ProductBoxCodeItem{
			ID:            bc.ID,
			Code:          bc.Code,
			ProductID:     bc.ProductID,
			ProductCode:   product.Code,
			ProductName:   product.Name,
			BatchNo:       bc.BatchNo,
			Quantity:      bc.Quantity,
			LocationID:    bc.LocationID,
			QualityStatus: bc.QualityStatus,
			IsFrozen:      bc.IsFrozen == 1,
			Status:        bc.Status,
		}

		if bc.LocationID != nil {
			if loc, ok := locationMap[*bc.LocationID]; ok {
				item.LocationCode = loc.Code
			}
		}

		if bc.ExpiryDate != nil {
			expiryStr := bc.ExpiryDate.Format("2006-01-02")
			item.ExpiryDate = &expiryStr
		}

		list[i] = item
	}

	return list, total, nil
}

// ==================== 效期管理相关 ====================

// InventoryExpiryQueryRequest 效期查询请求
type InventoryExpiryQueryRequest struct {
	WarningDays int     `form:"warningDays,default=30"` // 临期天数
	MinDays     int     `form:"minDays"`                // 最小天数
	MaxDays     int     `form:"maxDays"`                // 最大天数
	ProductID   *uint64 `form:"productId"`              // 产品ID
	WarehouseID *uint64 `form:"warehouseId"`            // 仓库ID
	Page        int     `form:"page,default=1"`
	PageSize    int     `form:"pageSize,default=20"`
}

// ExpiryBoxCodeItem 效期箱码项
type ExpiryBoxCodeItem struct {
	ID             uint64  `json:"id"`
	Code           string  `json:"code"`
	ProductID      uint64  `json:"productId"`
	ProductCode    string  `json:"productCode"`
	ProductName    string  `json:"productName"`
	ProductSpec    string  `json:"productSpec"`
	BatchNo        string  `json:"batchNo"`
	Quantity       int     `json:"quantity"`
	LocationID     *uint64 `json:"locationId"`
	LocationCode   string  `json:"locationCode"`
	ProductionDate string  `json:"productionDate"`
	ExpiryDate     string  `json:"expiryDate"`
	DaysToExpiry   int     `json:"daysToExpiry"` // 距过期天数（负数表示已过期）
	QualityStatus  string  `json:"qualityStatus"`
	IsFrozen       bool    `json:"isFrozen"`
}

// ExpiryListResponse 效期列表响应
type ExpiryListResponse struct {
	List  []ExpiryBoxCodeItem `json:"list"`
	Total int64               `json:"total"`
}

// GetExpiryWarning 查询临期成品列表
// 需求: 3.1, 3.6
func (s *InventoryService) GetExpiryWarning(ctx context.Context, req *InventoryExpiryQueryRequest) (*ExpiryListResponse, error) {
	// 验证参数
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 20
	}
	if req.WarningDays <= 0 {
		req.WarningDays = 30
	}

	// 调用 repository 查询
	repoReq := &repository.ExpiryQueryRequest{
		WarningDays: req.WarningDays,
		MinDays:     req.MinDays,
		MaxDays:     req.MaxDays,
		ProductID:   req.ProductID,
		WarehouseID: req.WarehouseID,
		Page:        req.Page,
		PageSize:    req.PageSize,
	}

	boxCodes, total, err := s.boxCodeRepo.GetExpiryWarning(ctx, repoReq)
	if err != nil {
		return nil, fmt.Errorf("查询临期成品失败: %w", err)
	}

	// 转换为响应格式
	list, err := s.convertToExpiryItems(ctx, boxCodes)
	if err != nil {
		return nil, err
	}

	return &ExpiryListResponse{
		List:  list,
		Total: total,
	}, nil
}

// GetExpiredList 查询已过期成品列表
// 需求: 3.2
func (s *InventoryService) GetExpiredList(ctx context.Context, req *InventoryExpiryQueryRequest) (*ExpiryListResponse, error) {
	// 验证参数
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 20
	}

	// 调用 repository 查询
	repoReq := &repository.ExpiryQueryRequest{
		ProductID:   req.ProductID,
		WarehouseID: req.WarehouseID,
		Page:        req.Page,
		PageSize:    req.PageSize,
	}

	boxCodes, total, err := s.boxCodeRepo.GetExpiredList(ctx, repoReq)
	if err != nil {
		return nil, fmt.Errorf("查询过期成品失败: %w", err)
	}

	// 转换为响应格式
	list, err := s.convertToExpiryItems(ctx, boxCodes)
	if err != nil {
		return nil, err
	}

	return &ExpiryListResponse{
		List:  list,
		Total: total,
	}, nil
}

// convertToExpiryItems 转换箱码列表为效期项列表
func (s *InventoryService) convertToExpiryItems(ctx context.Context, boxCodes []model.BoxCode) ([]ExpiryBoxCodeItem, error) {
	if len(boxCodes) == 0 {
		return []ExpiryBoxCodeItem{}, nil
	}

	// 收集产品ID和库位ID
	productIDs := make([]uint64, 0)
	productIDMap := make(map[uint64]bool)
	locationIDs := make([]uint64, 0)
	locationIDMap := make(map[uint64]bool)

	for _, bc := range boxCodes {
		if !productIDMap[bc.ProductID] {
			productIDs = append(productIDs, bc.ProductID)
			productIDMap[bc.ProductID] = true
		}
		if bc.LocationID != nil && !locationIDMap[*bc.LocationID] {
			locationIDs = append(locationIDs, *bc.LocationID)
			locationIDMap[*bc.LocationID] = true
		}
	}

	// 批量获取产品信息
	products, err := s.productRepo.GetByIDs(ctx, productIDs)
	if err != nil {
		return nil, fmt.Errorf("获取产品信息失败: %w", err)
	}
	productMap := make(map[uint64]*model.Product)
	for i := range products {
		productMap[products[i].ID] = &products[i]
	}

	// 批量获取库位信息
	locationMap := make(map[uint64]*model.Location)
	for _, locID := range locationIDs {
		loc, err := s.locationRepo.FindByID(ctx, locID)
		if err == nil {
			locationMap[locID] = loc
		}
	}

	// 构建响应
	now := time.Now()
	list := make([]ExpiryBoxCodeItem, len(boxCodes))
	for i, bc := range boxCodes {
		item := ExpiryBoxCodeItem{
			ID:             bc.ID,
			Code:           bc.Code,
			ProductID:      bc.ProductID,
			BatchNo:        bc.BatchNo,
			Quantity:       bc.Quantity,
			LocationID:     bc.LocationID,
			ProductionDate: bc.ProductionDate.Format("2006-01-02"),
			QualityStatus:  bc.QualityStatus,
			IsFrozen:       bc.IsFrozen == 1,
		}

		if product, ok := productMap[bc.ProductID]; ok {
			item.ProductCode = product.Code
			item.ProductName = product.Name
			item.ProductSpec = product.Spec
		}

		if bc.LocationID != nil {
			if loc, ok := locationMap[*bc.LocationID]; ok {
				item.LocationCode = loc.Code
			}
		}

		if bc.ExpiryDate != nil {
			item.ExpiryDate = bc.ExpiryDate.Format("2006-01-02")
			item.DaysToExpiry = int(bc.ExpiryDate.Sub(now).Hours() / 24)
		}

		list[i] = item
	}

	return list, nil
}

// ==================== 冻结/解冻相关 ====================

// InventoryFreezeRequest 冻结请求
type InventoryFreezeRequest struct {
	BoxCodes     []string `json:"boxCodes" binding:"required"`
	Reason       string   `json:"reason" binding:"required"`
	OperatorID   uint64   `json:"-"`
	OperatorName string   `json:"-"`
}

// InventoryUnfreezeRequest 解冻请求
type InventoryUnfreezeRequest struct {
	BoxCodes     []string `json:"boxCodes" binding:"required"`
	Reason       string   `json:"reason"`
	OperatorID   uint64   `json:"-"`
	OperatorName string   `json:"-"`
}

// FreezeBoxCodes 批量冻结箱码
// 需求: 2.1, 2.2, 2.3, 2.8
func (s *InventoryService) FreezeBoxCodes(ctx context.Context, req *InventoryFreezeRequest) error {
	// 验证参数
	if len(req.BoxCodes) == 0 {
		return ErrBoxCodesRequired
	}
	if req.Reason == "" {
		return ErrFreezeReasonRequired
	}

	// 查询箱码
	boxCodes, err := s.boxCodeRepo.FindByCodes(ctx, req.BoxCodes)
	if err != nil {
		return fmt.Errorf("查询箱码失败: %w", err)
	}

	// 验证箱码
	boxCodeMap := make(map[string]*model.BoxCode)
	for i := range boxCodes {
		boxCodeMap[boxCodes[i].Code] = &boxCodes[i]
	}

	for _, code := range req.BoxCodes {
		bc, ok := boxCodeMap[code]
		if !ok {
			return fmt.Errorf("箱码 %s 不存在", code)
		}
		if bc.IsFrozen == 1 {
			return fmt.Errorf("箱码 %s 已冻结", code)
		}
		if bc.Status == model.BoxCodeStatusScrapped {
			return fmt.Errorf("箱码 %s 已报损，无法冻结", code)
		}
		if bc.Status == model.BoxCodeStatusPicked {
			return fmt.Errorf("箱码 %s 已出库，无法冻结", code)
		}
	}

	// 更新冻结状态
	if err := s.boxCodeRepo.UpdateFrozenStatus(ctx, req.BoxCodes, 1); err != nil {
		return fmt.Errorf("更新冻结状态失败: %w", err)
	}

	// 记录冻结历史和追溯记录
	for _, code := range req.BoxCodes {
		// 记录冻结记录
		freezeRecord := &model.FreezeRecord{
			BoxCode:      code,
			Action:       model.FreezeActionFreeze,
			Reason:       req.Reason,
			OperatorID:   req.OperatorID,
			OperatorName: req.OperatorName,
		}
		if err := s.freezeRecordRepo.Create(ctx, freezeRecord); err != nil {
			// 记录失败不影响主流程，只记录日志
			fmt.Printf("记录冻结历史失败: %v\n", err)
		}

		// 记录追溯记录
		trace := &model.BoxCodeTrace{
			BoxCode:    code,
			Action:     model.BoxCodeTraceActionFreeze,
			OperatorID: &req.OperatorID,
			Remark:     fmt.Sprintf("冻结原因: %s", req.Reason),
			CreatedAt:  time.Now(),
		}
		if err := s.boxCodeTraceRepo.Create(ctx, trace); err != nil {
			fmt.Printf("记录追溯记录失败: %v\n", err)
		}
	}

	return nil
}

// UnfreezeBoxCodes 批量解冻箱码
// 需求: 2.6, 2.7, 2.8
func (s *InventoryService) UnfreezeBoxCodes(ctx context.Context, req *InventoryUnfreezeRequest) error {
	// 验证参数
	if len(req.BoxCodes) == 0 {
		return ErrBoxCodesRequired
	}

	// 查询箱码
	boxCodes, err := s.boxCodeRepo.FindByCodes(ctx, req.BoxCodes)
	if err != nil {
		return fmt.Errorf("查询箱码失败: %w", err)
	}

	// 验证箱码
	boxCodeMap := make(map[string]*model.BoxCode)
	for i := range boxCodes {
		boxCodeMap[boxCodes[i].Code] = &boxCodes[i]
	}

	for _, code := range req.BoxCodes {
		bc, ok := boxCodeMap[code]
		if !ok {
			return fmt.Errorf("箱码 %s 不存在", code)
		}
		if bc.IsFrozen == 0 {
			return fmt.Errorf("箱码 %s 未冻结", code)
		}
	}

	// 更新冻结状态
	if err := s.boxCodeRepo.UpdateFrozenStatus(ctx, req.BoxCodes, 0); err != nil {
		return fmt.Errorf("更新冻结状态失败: %w", err)
	}

	// 记录解冻历史和追溯记录
	for _, code := range req.BoxCodes {
		// 记录解冻记录
		freezeRecord := &model.FreezeRecord{
			BoxCode:      code,
			Action:       model.FreezeActionUnfreeze,
			Reason:       req.Reason,
			OperatorID:   req.OperatorID,
			OperatorName: req.OperatorName,
		}
		if err := s.freezeRecordRepo.Create(ctx, freezeRecord); err != nil {
			fmt.Printf("记录解冻历史失败: %v\n", err)
		}

		// 记录追溯记录
		remark := "解冻"
		if req.Reason != "" {
			remark = fmt.Sprintf("解冻原因: %s", req.Reason)
		}
		trace := &model.BoxCodeTrace{
			BoxCode:    code,
			Action:     model.BoxCodeTraceActionUnfreeze,
			OperatorID: &req.OperatorID,
			Remark:     remark,
			CreatedAt:  time.Now(),
		}
		if err := s.boxCodeTraceRepo.Create(ctx, trace); err != nil {
			fmt.Printf("记录追溯记录失败: %v\n", err)
		}
	}

	return nil
}

// GetFreezeHistory 获取箱码的冻结/解冻历史
// 需求: 2.8
func (s *InventoryService) GetFreezeHistory(ctx context.Context, boxCode string) ([]model.FreezeRecord, error) {
	return s.freezeRecordRepo.FindByBoxCode(ctx, boxCode)
}

// ==================== 质量状态管理相关 ====================

// InventoryQualityStatusRequest 质量状态修改请求
type InventoryQualityStatusRequest struct {
	BoxCodes      []string `json:"boxCodes" binding:"required"`
	QualityStatus string   `json:"qualityStatus" binding:"required"`
	Reason        string   `json:"reason" binding:"required"`
	OperatorID    uint64   `json:"-"`
	OperatorName  string   `json:"-"`
}

// UpdateQualityStatus 批量修改质量状态
// 需求: 4.1, 4.2, 4.3, 4.7
func (s *InventoryService) UpdateQualityStatus(ctx context.Context, req *InventoryQualityStatusRequest) error {
	// 验证参数
	if len(req.BoxCodes) == 0 {
		return ErrBoxCodesRequired
	}
	if req.Reason == "" {
		return ErrQualityReasonRequired
	}
	if !model.IsValidQualityStatus(req.QualityStatus) {
		return ErrInvalidQualityStatus
	}

	// 查询箱码
	boxCodes, err := s.boxCodeRepo.FindByCodes(ctx, req.BoxCodes)
	if err != nil {
		return fmt.Errorf("查询箱码失败: %w", err)
	}

	// 验证箱码并收集旧状态
	boxCodeMap := make(map[string]*model.BoxCode)
	for i := range boxCodes {
		boxCodeMap[boxCodes[i].Code] = &boxCodes[i]
	}

	for _, code := range req.BoxCodes {
		bc, ok := boxCodeMap[code]
		if !ok {
			return fmt.Errorf("箱码 %s 不存在", code)
		}
		if bc.Status == model.BoxCodeStatusScrapped {
			return fmt.Errorf("箱码 %s 已报损，无法修改质量状态", code)
		}
		if bc.Status == model.BoxCodeStatusPicked {
			return fmt.Errorf("箱码 %s 已出库，无法修改质量状态", code)
		}
	}

	// 更新质量状态
	if err := s.boxCodeRepo.UpdateQualityStatus(ctx, req.BoxCodes, req.QualityStatus); err != nil {
		return fmt.Errorf("更新质量状态失败: %w", err)
	}

	// 记录质量变更历史和追溯记录
	for _, code := range req.BoxCodes {
		bc := boxCodeMap[code]
		oldStatus := bc.QualityStatus

		// 记录质量变更记录
		qualityRecord := &model.QualityChangeRecord{
			BoxCode:      code,
			OldStatus:    oldStatus,
			NewStatus:    req.QualityStatus,
			Reason:       req.Reason,
			OperatorID:   req.OperatorID,
			OperatorName: req.OperatorName,
		}
		if err := s.qualityChangeRecordRepo.Create(ctx, qualityRecord); err != nil {
			fmt.Printf("记录质量变更历史失败: %v\n", err)
		}

		// 记录追溯记录
		trace := &model.BoxCodeTrace{
			BoxCode:    code,
			Action:     model.BoxCodeTraceActionQualityChange,
			OperatorID: &req.OperatorID,
			Remark:     fmt.Sprintf("质量状态变更: %s -> %s, 原因: %s", getInventoryQualityStatusText(oldStatus), getInventoryQualityStatusText(req.QualityStatus), req.Reason),
			CreatedAt:  time.Now(),
		}
		if err := s.boxCodeTraceRepo.Create(ctx, trace); err != nil {
			fmt.Printf("记录追溯记录失败: %v\n", err)
		}
	}

	return nil
}

// GetQualityChangeHistory 获取箱码的质量状态变更历史
// 需求: 4.7
func (s *InventoryService) GetQualityChangeHistory(ctx context.Context, boxCode string) ([]model.QualityChangeRecord, error) {
	return s.qualityChangeRecordRepo.FindByBoxCode(ctx, boxCode)
}

// ==================== 拆箱管理相关 ====================

// InventorySplitRequest 拆箱请求
type InventorySplitRequest struct {
	BoxCode      string `json:"boxCode" binding:"required"`
	SplitQty     int    `json:"splitQty" binding:"required,min=1"`
	OperatorID   uint64 `json:"-"`
	OperatorName string `json:"-"`
}

// InventorySplitResponse 拆箱响应
type InventorySplitResponse struct {
	NewBoxCode   string `json:"newBoxCode"`
	NewQty       int    `json:"newQty"`
	RemainingQty int    `json:"remainingQty"`
}

// SplitBoxCode 拆箱操作
// 需求: 5.1-5.9
func (s *InventoryService) SplitBoxCode(ctx context.Context, req *InventorySplitRequest) (*InventorySplitResponse, error) {
	// 验证参数
	if req.SplitQty <= 0 {
		return nil, ErrSplitQuantityInvalid
	}

	// 查询原箱码
	originalBoxCode, err := s.boxCodeRepo.FindByCode(ctx, req.BoxCode)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrBoxCodeNotFound
		}
		return nil, fmt.Errorf("查询箱码失败: %w", err)
	}

	// 验证箱码状态
	if originalBoxCode.Status == model.BoxCodeStatusScrapped {
		return nil, ErrBoxCodeScrapped
	}
	if originalBoxCode.Status == model.BoxCodeStatusPicked {
		return nil, ErrBoxCodePicked
	}
	if originalBoxCode.Status == model.BoxCodeStatusSplit {
		return nil, errors.New("箱码已拆完，无法继续拆箱")
	}

	// 验证拆箱数量
	if req.SplitQty >= originalBoxCode.Quantity {
		return nil, ErrSplitQuantityExceedsStock
	}

	// 获取拆箱序号
	splitSeq, err := s.boxCodeRepo.GetSplitSequence(ctx, req.BoxCode)
	if err != nil {
		return nil, fmt.Errorf("获取拆箱序号失败: %w", err)
	}

	// 生成新箱码（格式：原箱码-S序号）
	newCode := fmt.Sprintf("%s-S%d", req.BoxCode, splitSeq)

	// 计算剩余数量
	remainingQty := originalBoxCode.Quantity - req.SplitQty

	// 创建新箱码（继承原箱码属性）
	newBoxCode := &model.BoxCode{
		Code:             newCode,
		ProductID:        originalBoxCode.ProductID,
		BatchNo:          originalBoxCode.BatchNo,
		Quantity:         req.SplitQty,
		InitialQuantity:  req.SplitQty,
		LocationID:       originalBoxCode.LocationID,
		InboundOrderID:   originalBoxCode.InboundOrderID,
		InboundItemID:    originalBoxCode.InboundItemID,
		ProductionDate:   originalBoxCode.ProductionDate,
		ExpiryDate:       originalBoxCode.ExpiryDate,
		Status:           originalBoxCode.Status,
		QualityStatus:    originalBoxCode.QualityStatus,
		IsFrozen:         originalBoxCode.IsFrozen,
		ParentBoxCode:    req.BoxCode,
		InboundMode:      originalBoxCode.InboundMode,
		IsPreAllocated:   originalBoxCode.IsPreAllocated,
		SalesOrderID:     originalBoxCode.SalesOrderID,
		SalesOrderItemID: originalBoxCode.SalesOrderItemID,
	}

	// 执行拆箱操作（在事务中）
	if err := s.boxCodeRepo.SplitBoxCode(ctx, nil, req.BoxCode, newBoxCode, remainingQty); err != nil {
		return nil, fmt.Errorf("拆箱操作失败: %w", err)
	}

	// 记录追溯记录 - 原箱码
	originalTrace := &model.BoxCodeTrace{
		BoxCode:        req.BoxCode,
		Action:         model.BoxCodeTraceActionSplit,
		QuantityChange: inventoryIntPtr(-req.SplitQty),
		QuantityBefore: inventoryIntPtr(originalBoxCode.Quantity),
		QuantityAfter:  inventoryIntPtr(remainingQty),
		OperatorID:     &req.OperatorID,
		Remark:         fmt.Sprintf("拆箱: 拆出 %d 到新箱码 %s", req.SplitQty, newCode),
		CreatedAt:      time.Now(),
	}
	if err := s.boxCodeTraceRepo.Create(ctx, originalTrace); err != nil {
		fmt.Printf("记录原箱码追溯记录失败: %v\n", err)
	}

	// 记录追溯记录 - 新箱码
	newTrace := &model.BoxCodeTrace{
		BoxCode:        newCode,
		Action:         model.BoxCodeTraceActionSplit,
		QuantityChange: inventoryIntPtr(req.SplitQty),
		QuantityBefore: inventoryIntPtr(0),
		QuantityAfter:  inventoryIntPtr(req.SplitQty),
		OperatorID:     &req.OperatorID,
		Remark:         fmt.Sprintf("从箱码 %s 拆出", req.BoxCode),
		CreatedAt:      time.Now(),
	}
	if err := s.boxCodeTraceRepo.Create(ctx, newTrace); err != nil {
		fmt.Printf("记录新箱码追溯记录失败: %v\n", err)
	}

	return &InventorySplitResponse{
		NewBoxCode:   newCode,
		NewQty:       req.SplitQty,
		RemainingQty: remainingQty,
	}, nil
}

// ==================== 辅助函数 ====================

// getInventoryQualityStatusText 获取质量状态文本
func getInventoryQualityStatusText(status string) string {
	switch status {
	case model.QualityStatusGood:
		return "良品"
	case model.QualityStatusDefective:
		return "次品"
	case model.QualityStatusPendingCheck:
		return "待检"
	default:
		return status
	}
}

// inventoryIntPtr 返回int指针
func inventoryIntPtr(i int) *int {
	return &i
}

// ==================== 导出功能 ====================

// ExportExpiryReport 导出效期报表
// 需求: 3.7
func (s *InventoryService) ExportExpiryReport(items []ExpiryBoxCodeItem, reportType string) ([]byte, error) {
	// 创建Excel文件
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "临期成品"
	if reportType == "expired" {
		sheetName = "已过期成品"
	}
	f.SetSheetName("Sheet1", sheetName)

	// 设置表头
	headers := []string{"箱码", "成品编码", "成品名称", "规格", "批次号", "数量", "库位", "生产日期", "过期日期", "距过期天数", "质量状态", "冻结状态"}
	for i, header := range headers {
		cell := fmt.Sprintf("%c1", 'A'+i)
		f.SetCellValue(sheetName, cell, header)
	}

	// 填充数据
	for i, item := range items {
		row := i + 2
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), item.Code)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), item.ProductCode)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), item.ProductName)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), item.ProductSpec)
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), item.BatchNo)
		f.SetCellValue(sheetName, fmt.Sprintf("F%d", row), item.Quantity)
		f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), item.LocationCode)
		f.SetCellValue(sheetName, fmt.Sprintf("H%d", row), item.ProductionDate)
		f.SetCellValue(sheetName, fmt.Sprintf("I%d", row), item.ExpiryDate)

		// 距过期天数
		daysText := fmt.Sprintf("%d天", item.DaysToExpiry)
		if item.DaysToExpiry < 0 {
			daysText = fmt.Sprintf("已过期%d天", -item.DaysToExpiry)
		}
		f.SetCellValue(sheetName, fmt.Sprintf("J%d", row), daysText)

		// 质量状态
		f.SetCellValue(sheetName, fmt.Sprintf("K%d", row), getInventoryQualityStatusText(item.QualityStatus))

		// 冻结状态
		frozenText := "否"
		if item.IsFrozen {
			frozenText = "是"
		}
		f.SetCellValue(sheetName, fmt.Sprintf("L%d", row), frozenText)
	}

	// 设置列宽
	f.SetColWidth(sheetName, "A", "A", 25)
	f.SetColWidth(sheetName, "B", "B", 15)
	f.SetColWidth(sheetName, "C", "C", 20)
	f.SetColWidth(sheetName, "D", "D", 15)
	f.SetColWidth(sheetName, "E", "E", 15)
	f.SetColWidth(sheetName, "F", "F", 10)
	f.SetColWidth(sheetName, "G", "G", 12)
	f.SetColWidth(sheetName, "H", "I", 12)
	f.SetColWidth(sheetName, "J", "J", 15)
	f.SetColWidth(sheetName, "K", "L", 10)

	// 写入buffer
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("生成Excel失败: %w", err)
	}

	return buf.Bytes(), nil
}
