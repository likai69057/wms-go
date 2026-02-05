package service

import (
	"context"
	"fmt"

	"wms/internal/model"
	"wms/internal/repository"

	"github.com/xuri/excelize/v2"
)

// WarningService handles inventory warning business logic
type WarningService struct {
	productRepo *repository.ProductRepository
	boxCodeRepo *repository.BoxCodeRepository
}

// NewWarningService creates a new WarningService
func NewWarningService() *WarningService {
	return &WarningService{
		productRepo: repository.NewProductRepository(),
		boxCodeRepo: repository.NewBoxCodeRepository(),
	}
}

// ==================== 请求/响应结构 ====================

// StockWarningRequest 库存预警查询请求
type StockWarningRequest struct {
	WarningType string `form:"warningType"` // low: 低库存, high: 高库存, all: 全部
	ProductCode string `form:"productCode"` // 成品编码（模糊匹配）
	ProductName string `form:"productName"` // 成品名称（模糊匹配）
	Page        int    `form:"page,default=1"`
	PageSize    int    `form:"pageSize,default=20"`
}

// StockWarningItem 库存预警项
type StockWarningItem struct {
	ProductID    uint64 `json:"productId"`
	ProductCode  string `json:"productCode"`
	ProductName  string `json:"productName"`
	ProductSpec  string `json:"productSpec"`
	ProductUnit  string `json:"productUnit"`
	CurrentStock int    `json:"currentStock"` // 当前可用库存
	MinStock     *int   `json:"minStock"`     // 安全库存下限
	MaxStock     *int   `json:"maxStock"`     // 安全库存上限
	WarningType  string `json:"warningType"`  // low: 低库存, high: 高库存
	Shortage     int    `json:"shortage"`     // 缺口数量（低库存时为正数）
	Excess       int    `json:"excess"`       // 超出数量（高库存时为正数）
}

// StockWarningResponse 库存预警响应
type StockWarningResponse struct {
	List  []StockWarningItem `json:"list"`
	Total int64              `json:"total"`
}

// WarningStatsResponse 预警统计响应
type WarningStatsResponse struct {
	LowStockCount     int `json:"lowStockCount"`     // 低库存预警数量
	HighStockCount    int `json:"highStockCount"`    // 高库存预警数量
	TotalWarning      int `json:"totalWarning"`      // 总预警数量
	ExpiryWarning     int `json:"expiryWarning"`     // 临期预警数量
	ExpiredCount      int `json:"expiredCount"`      // 已过期数量
	ConfiguredCount   int `json:"configuredCount"`   // 已配置安全库存的成品数量
	TotalProductCount int `json:"totalProductCount"` // 总成品数量
}

// SetSafetyStockRequest 设置安全库存请求
type SetSafetyStockRequest struct {
	ProductID uint64 `json:"productId" binding:"required"`
	MinStock  *int   `json:"minStock"`
	MaxStock  *int   `json:"maxStock"`
}

// ==================== 服务方法 ====================

// GetStockWarning 获取库存预警列表
// 需求: 8.3, 8.4, 8.6
func (s *WarningService) GetStockWarning(ctx context.Context, req *StockWarningRequest) (*StockWarningResponse, error) {
	// 验证分页参数
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 20
	}
	if req.WarningType == "" {
		req.WarningType = "all"
	}

	// 获取所有已配置安全库存的成品
	products, err := s.getProductsWithSafetyStock(ctx, req.ProductCode, req.ProductName)
	if err != nil {
		return nil, fmt.Errorf("获取成品列表失败: %w", err)
	}

	// 收集产品ID
	productIDs := make([]uint64, 0, len(products))
	for _, p := range products {
		productIDs = append(productIDs, p.ID)
	}

	// 批量获取各产品的可用库存
	stockMap, err := s.getAvailableStockByProductIDs(ctx, productIDs)
	if err != nil {
		return nil, fmt.Errorf("获取库存数量失败: %w", err)
	}

	// 筛选预警项
	warningItems := make([]StockWarningItem, 0)
	for _, product := range products {
		currentStock := stockMap[product.ID]

		var warningType string
		var shortage, excess int

		// 检查低库存预警
		if product.MinStock != nil && currentStock < *product.MinStock {
			warningType = "low"
			shortage = *product.MinStock - currentStock
		}

		// 检查高库存预警
		if product.MaxStock != nil && currentStock > *product.MaxStock {
			warningType = "high"
			excess = currentStock - *product.MaxStock
		}

		// 根据请求类型筛选
		if warningType == "" {
			continue
		}
		if req.WarningType != "all" && req.WarningType != warningType {
			continue
		}

		item := StockWarningItem{
			ProductID:    product.ID,
			ProductCode:  product.Code,
			ProductName:  product.Name,
			ProductSpec:  product.Spec,
			ProductUnit:  product.Unit,
			CurrentStock: currentStock,
			MinStock:     product.MinStock,
			MaxStock:     product.MaxStock,
			WarningType:  warningType,
			Shortage:     shortage,
			Excess:       excess,
		}
		warningItems = append(warningItems, item)
	}

	// 分页处理
	total := int64(len(warningItems))
	start := (req.Page - 1) * req.PageSize
	end := start + req.PageSize
	if start > len(warningItems) {
		start = len(warningItems)
	}
	if end > len(warningItems) {
		end = len(warningItems)
	}

	return &StockWarningResponse{
		List:  warningItems[start:end],
		Total: total,
	}, nil
}

// SetSafetyStock 设置成品安全库存
// 需求: 8.1, 8.2
func (s *WarningService) SetSafetyStock(ctx context.Context, req *SetSafetyStockRequest) error {
	// 查询成品
	product, err := s.productRepo.FindByID(ctx, req.ProductID)
	if err != nil {
		return fmt.Errorf("成品不存在: %w", err)
	}

	// 验证参数
	if req.MinStock != nil && req.MaxStock != nil && *req.MinStock > *req.MaxStock {
		return fmt.Errorf("安全库存下限不能大于上限")
	}

	// 更新安全库存
	product.MinStock = req.MinStock
	product.MaxStock = req.MaxStock

	if err := s.productRepo.Update(ctx, product); err != nil {
		return fmt.Errorf("更新安全库存失败: %w", err)
	}

	return nil
}

// GetWarningStats 获取预警统计
// 需求: 8.5
func (s *WarningService) GetWarningStats(ctx context.Context) (*WarningStatsResponse, error) {
	// 获取所有成品
	allProducts, err := s.productRepo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取成品列表失败: %w", err)
	}

	// 统计已配置安全库存的成品
	configuredProducts := make([]model.Product, 0)
	for _, p := range allProducts {
		if p.MinStock != nil || p.MaxStock != nil {
			configuredProducts = append(configuredProducts, p)
		}
	}

	// 收集已配置安全库存的产品ID
	productIDs := make([]uint64, 0, len(configuredProducts))
	for _, p := range configuredProducts {
		productIDs = append(productIDs, p.ID)
	}

	// 批量获取各产品的可用库存
	stockMap, err := s.getAvailableStockByProductIDs(ctx, productIDs)
	if err != nil {
		return nil, fmt.Errorf("获取库存数量失败: %w", err)
	}

	// 统计预警数量
	var lowStockCount, highStockCount int
	for _, product := range configuredProducts {
		currentStock := stockMap[product.ID]

		if product.MinStock != nil && currentStock < *product.MinStock {
			lowStockCount++
		}
		if product.MaxStock != nil && currentStock > *product.MaxStock {
			highStockCount++
		}
	}

	// 获取临期和过期统计
	expiryWarning, expiredCount, err := s.getExpiryStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取效期统计失败: %w", err)
	}

	return &WarningStatsResponse{
		LowStockCount:     lowStockCount,
		HighStockCount:    highStockCount,
		TotalWarning:      lowStockCount + highStockCount,
		ExpiryWarning:     expiryWarning,
		ExpiredCount:      expiredCount,
		ConfiguredCount:   len(configuredProducts),
		TotalProductCount: len(allProducts),
	}, nil
}

// ==================== 辅助方法 ====================

// getProductsWithSafetyStock 获取已配置安全库存的成品列表
func (s *WarningService) getProductsWithSafetyStock(ctx context.Context, productCode, productName string) ([]model.Product, error) {
	// 获取所有成品
	allProducts, err := s.productRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	// 筛选已配置安全库存的成品
	result := make([]model.Product, 0)
	for _, p := range allProducts {
		// 必须配置了安全库存
		if p.MinStock == nil && p.MaxStock == nil {
			continue
		}

		// 按编码筛选
		if productCode != "" && !containsIgnoreCase(p.Code, productCode) {
			continue
		}

		// 按名称筛选
		if productName != "" && !containsIgnoreCase(p.Name, productName) {
			continue
		}

		result = append(result, p)
	}

	return result, nil
}

// getAvailableStockByProductIDs 批量获取产品的可用库存
func (s *WarningService) getAvailableStockByProductIDs(ctx context.Context, productIDs []uint64) (map[uint64]int, error) {
	result := make(map[uint64]int)

	for _, productID := range productIDs {
		stock, err := s.boxCodeRepo.GetAvailableStockByProductID(ctx, productID)
		if err != nil {
			return nil, err
		}
		result[productID] = stock
	}

	return result, nil
}

// getExpiryStats 获取效期统计
func (s *WarningService) getExpiryStats(ctx context.Context) (expiryWarning int, expiredCount int, err error) {
	// 默认临期天数为30天
	defaultWarningDays := 30

	// 查询临期数量
	warningReq := &repository.ExpiryQueryRequest{
		WarningDays: defaultWarningDays,
		Page:        1,
		PageSize:    1,
	}
	_, expiryTotal, err := s.boxCodeRepo.GetExpiryWarning(ctx, warningReq)
	if err != nil {
		return 0, 0, err
	}

	// 查询过期数量
	expiredReq := &repository.ExpiryQueryRequest{
		Page:     1,
		PageSize: 1,
	}
	_, expiredTotal, err := s.boxCodeRepo.GetExpiredList(ctx, expiredReq)
	if err != nil {
		return 0, 0, err
	}

	return int(expiryTotal), int(expiredTotal), nil
}

// containsIgnoreCase 忽略大小写的字符串包含检查
func containsIgnoreCase(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
			len(substr) == 0 ||
			findIgnoreCase(s, substr) >= 0)
}

// findIgnoreCase 忽略大小写查找子串
func findIgnoreCase(s, substr string) int {
	if len(substr) == 0 {
		return 0
	}
	if len(s) < len(substr) {
		return -1
	}

	// 简单实现：转换为小写后查找
	sLower := toLower(s)
	substrLower := toLower(substr)

	for i := 0; i <= len(sLower)-len(substrLower); i++ {
		if sLower[i:i+len(substrLower)] == substrLower {
			return i
		}
	}
	return -1
}

// toLower 转换为小写
func toLower(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			result[i] = c + 32
		} else {
			result[i] = c
		}
	}
	return string(result)
}

// ==================== 导出功能 ====================

// ExportWarningReport 导出预警报表
// 需求: 8.7
func (s *WarningService) ExportWarningReport(ctx context.Context) ([]byte, error) {
	// 获取所有预警项
	req := &StockWarningRequest{
		WarningType: "all",
		Page:        1,
		PageSize:    10000, // 获取所有
	}

	resp, err := s.GetStockWarning(ctx, req)
	if err != nil {
		return nil, err
	}

	// 创建Excel文件
	f := excelize.NewFile()
	defer f.Close()

	sheet := "库存预警"
	f.SetSheetName("Sheet1", sheet)

	// 设置表头
	headers := []string{"成品编码", "成品名称", "规格", "单位", "当前库存", "安全库存下限", "安全库存上限", "预警类型", "缺口/超出数量"}
	for i, header := range headers {
		cell := fmt.Sprintf("%c1", 'A'+i)
		f.SetCellValue(sheet, cell, header)
	}

	// 填充数据
	for i, item := range resp.List {
		row := i + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), item.ProductCode)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), item.ProductName)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), item.ProductSpec)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), item.ProductUnit)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", row), item.CurrentStock)

		if item.MinStock != nil {
			f.SetCellValue(sheet, fmt.Sprintf("F%d", row), *item.MinStock)
		}
		if item.MaxStock != nil {
			f.SetCellValue(sheet, fmt.Sprintf("G%d", row), *item.MaxStock)
		}

		warningTypeText := "低库存"
		if item.WarningType == "high" {
			warningTypeText = "高库存"
		}
		f.SetCellValue(sheet, fmt.Sprintf("H%d", row), warningTypeText)

		if item.WarningType == "low" {
			f.SetCellValue(sheet, fmt.Sprintf("I%d", row), item.Shortage)
		} else {
			f.SetCellValue(sheet, fmt.Sprintf("I%d", row), item.Excess)
		}
	}

	// 设置列宽
	f.SetColWidth(sheet, "A", "A", 15)
	f.SetColWidth(sheet, "B", "B", 20)
	f.SetColWidth(sheet, "C", "C", 15)
	f.SetColWidth(sheet, "D", "D", 10)
	f.SetColWidth(sheet, "E", "I", 15)

	// 写入buffer
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("生成Excel失败: %w", err)
	}

	return buf.Bytes(), nil
}
