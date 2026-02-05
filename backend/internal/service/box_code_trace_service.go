package service

import (
	"context"
	"fmt"
	"time"

	"wms/internal/model"
	"wms/internal/repository"

	"github.com/xuri/excelize/v2"
)

// BoxCodeTraceService handles box code trace business logic
type BoxCodeTraceService struct {
	boxCodeTraceRepo *repository.BoxCodeTraceRepository
	boxCodeRepo      *repository.BoxCodeRepository
	productRepo      *repository.ProductRepository
	locationRepo     *repository.LocationRepository
}

// NewBoxCodeTraceService creates a new BoxCodeTraceService
func NewBoxCodeTraceService() *BoxCodeTraceService {
	return &BoxCodeTraceService{
		boxCodeTraceRepo: repository.NewBoxCodeTraceRepository(),
		boxCodeRepo:      repository.NewBoxCodeRepository(),
		productRepo:      repository.NewProductRepository(),
		locationRepo:     repository.NewLocationRepository(),
	}
}

// ==================== 追溯查询相关 ====================

// TraceItem 追溯记录项
type TraceItem struct {
	ID             uint64  `json:"id"`
	BoxCode        string  `json:"boxCode"`
	Action         string  `json:"action"`
	ActionText     string  `json:"actionText"`
	FromLocationID *uint64 `json:"fromLocationId"`
	FromLocation   string  `json:"fromLocation"`
	ToLocationID   *uint64 `json:"toLocationId"`
	ToLocation     string  `json:"toLocation"`
	QuantityChange *int    `json:"quantityChange"`
	QuantityBefore *int    `json:"quantityBefore"`
	QuantityAfter  *int    `json:"quantityAfter"`
	RelatedOrderNo string  `json:"relatedOrderNo"`
	OperatorID     *uint64 `json:"operatorId"`
	Remark         string  `json:"remark"`
	CreatedAt      string  `json:"createdAt"`
}

// TraceByCodeResponse 按箱码查询追溯响应
type TraceByCodeResponse struct {
	BoxCode     string      `json:"boxCode"`
	ProductID   uint64      `json:"productId"`
	ProductCode string      `json:"productCode"`
	ProductName string      `json:"productName"`
	BatchNo     string      `json:"batchNo"`
	Traces      []TraceItem `json:"traces"`
}

// GetTraceByCode 按箱码查询完整流转记录
// 需求: 7.1, 7.2, 7.3
func (s *BoxCodeTraceService) GetTraceByCode(ctx context.Context, code string) (*TraceByCodeResponse, error) {
	// 查询箱码信息
	boxCode, err := s.boxCodeRepo.FindByCode(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("箱码 %s 不存在", code)
	}

	// 获取产品信息
	product, err := s.productRepo.FindByID(ctx, boxCode.ProductID)
	if err != nil {
		return nil, fmt.Errorf("获取产品信息失败: %w", err)
	}

	// 查询追溯记录
	traces, err := s.boxCodeTraceRepo.FindByBoxCode(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("查询追溯记录失败: %w", err)
	}

	// 收集库位ID
	locationIDs := make([]uint64, 0)
	locationIDMap := make(map[uint64]bool)
	for _, trace := range traces {
		if trace.FromLocationID != nil && !locationIDMap[*trace.FromLocationID] {
			locationIDs = append(locationIDs, *trace.FromLocationID)
			locationIDMap[*trace.FromLocationID] = true
		}
		if trace.ToLocationID != nil && !locationIDMap[*trace.ToLocationID] {
			locationIDs = append(locationIDs, *trace.ToLocationID)
			locationIDMap[*trace.ToLocationID] = true
		}
	}

	// 批量获取库位信息
	locationMap := make(map[uint64]string)
	for _, locID := range locationIDs {
		loc, err := s.locationRepo.FindByID(ctx, locID)
		if err == nil {
			locationMap[locID] = loc.Code
		}
	}

	// 构建响应
	traceItems := make([]TraceItem, len(traces))
	for i, trace := range traces {
		item := TraceItem{
			ID:             trace.ID,
			BoxCode:        trace.BoxCode,
			Action:         trace.Action,
			ActionText:     getTraceActionText(trace.Action),
			FromLocationID: trace.FromLocationID,
			ToLocationID:   trace.ToLocationID,
			QuantityChange: trace.QuantityChange,
			QuantityBefore: trace.QuantityBefore,
			QuantityAfter:  trace.QuantityAfter,
			RelatedOrderNo: trace.RelatedOrderNo,
			OperatorID:     trace.OperatorID,
			Remark:         trace.Remark,
			CreatedAt:      trace.CreatedAt.Format("2006-01-02 15:04:05"),
		}

		if trace.FromLocationID != nil {
			if locCode, ok := locationMap[*trace.FromLocationID]; ok {
				item.FromLocation = locCode
			}
		}
		if trace.ToLocationID != nil {
			if locCode, ok := locationMap[*trace.ToLocationID]; ok {
				item.ToLocation = locCode
			}
		}

		traceItems[i] = item
	}

	return &TraceByCodeResponse{
		BoxCode:     code,
		ProductID:   boxCode.ProductID,
		ProductCode: product.Code,
		ProductName: product.Name,
		BatchNo:     boxCode.BatchNo,
		Traces:      traceItems,
	}, nil
}

// BatchTraceItem 批次追溯记录项
type BatchTraceItem struct {
	BoxCode   string      `json:"boxCode"`
	ProductID uint64      `json:"productId"`
	Traces    []TraceItem `json:"traces"`
}

// TraceByBatchResponse 按批次查询追溯响应
type TraceByBatchResponse struct {
	BatchNo     string           `json:"batchNo"`
	ProductID   uint64           `json:"productId"`
	ProductCode string           `json:"productCode"`
	ProductName string           `json:"productName"`
	BoxCodes    []BatchTraceItem `json:"boxCodes"`
	TotalTraces int              `json:"totalTraces"`
}

// GetTraceByBatch 按批次号查询该批次所有箱码的流转情况
// 需求: 7.5
func (s *BoxCodeTraceService) GetTraceByBatch(ctx context.Context, batchNo string) (*TraceByBatchResponse, error) {
	// 查询批次对应的追溯记录
	traces, err := s.boxCodeTraceRepo.FindByBatch(ctx, batchNo)
	if err != nil {
		return nil, fmt.Errorf("查询批次追溯记录失败: %w", err)
	}

	if len(traces) == 0 {
		return &TraceByBatchResponse{
			BatchNo:     batchNo,
			BoxCodes:    []BatchTraceItem{},
			TotalTraces: 0,
		}, nil
	}

	// 按箱码分组
	boxCodeTracesMap := make(map[string][]model.BoxCodeTrace)
	boxCodeOrder := make([]string, 0)
	for _, trace := range traces {
		if _, exists := boxCodeTracesMap[trace.BoxCode]; !exists {
			boxCodeOrder = append(boxCodeOrder, trace.BoxCode)
		}
		boxCodeTracesMap[trace.BoxCode] = append(boxCodeTracesMap[trace.BoxCode], trace)
	}

	// 获取第一个箱码的产品信息
	var productID uint64
	var productCode, productName string
	if len(boxCodeOrder) > 0 {
		boxCode, err := s.boxCodeRepo.FindByCode(ctx, boxCodeOrder[0])
		if err == nil {
			productID = boxCode.ProductID
			product, err := s.productRepo.FindByID(ctx, boxCode.ProductID)
			if err == nil {
				productCode = product.Code
				productName = product.Name
			}
		}
	}

	// 收集所有库位ID
	locationIDs := make([]uint64, 0)
	locationIDMap := make(map[uint64]bool)
	for _, traceList := range boxCodeTracesMap {
		for _, trace := range traceList {
			if trace.FromLocationID != nil && !locationIDMap[*trace.FromLocationID] {
				locationIDs = append(locationIDs, *trace.FromLocationID)
				locationIDMap[*trace.FromLocationID] = true
			}
			if trace.ToLocationID != nil && !locationIDMap[*trace.ToLocationID] {
				locationIDs = append(locationIDs, *trace.ToLocationID)
				locationIDMap[*trace.ToLocationID] = true
			}
		}
	}

	// 批量获取库位信息
	locationMap := make(map[uint64]string)
	for _, locID := range locationIDs {
		loc, err := s.locationRepo.FindByID(ctx, locID)
		if err == nil {
			locationMap[locID] = loc.Code
		}
	}

	// 构建响应
	boxCodeItems := make([]BatchTraceItem, 0, len(boxCodeOrder))
	for _, code := range boxCodeOrder {
		traceList := boxCodeTracesMap[code]
		traceItems := make([]TraceItem, len(traceList))
		for i, trace := range traceList {
			item := TraceItem{
				ID:             trace.ID,
				BoxCode:        trace.BoxCode,
				Action:         trace.Action,
				ActionText:     getTraceActionText(trace.Action),
				FromLocationID: trace.FromLocationID,
				ToLocationID:   trace.ToLocationID,
				QuantityChange: trace.QuantityChange,
				QuantityBefore: trace.QuantityBefore,
				QuantityAfter:  trace.QuantityAfter,
				RelatedOrderNo: trace.RelatedOrderNo,
				OperatorID:     trace.OperatorID,
				Remark:         trace.Remark,
				CreatedAt:      trace.CreatedAt.Format("2006-01-02 15:04:05"),
			}

			if trace.FromLocationID != nil {
				if locCode, ok := locationMap[*trace.FromLocationID]; ok {
					item.FromLocation = locCode
				}
			}
			if trace.ToLocationID != nil {
				if locCode, ok := locationMap[*trace.ToLocationID]; ok {
					item.ToLocation = locCode
				}
			}

			traceItems[i] = item
		}

		// 获取箱码的产品ID
		var boxProductID uint64
		boxCode, err := s.boxCodeRepo.FindByCode(ctx, code)
		if err == nil {
			boxProductID = boxCode.ProductID
		}

		boxCodeItems = append(boxCodeItems, BatchTraceItem{
			BoxCode:   code,
			ProductID: boxProductID,
			Traces:    traceItems,
		})
	}

	return &TraceByBatchResponse{
		BatchNo:     batchNo,
		ProductID:   productID,
		ProductCode: productCode,
		ProductName: productName,
		BoxCodes:    boxCodeItems,
		TotalTraces: len(traces),
	}, nil
}

// ==================== 追溯记录相关 ====================

// RecordTraceRequest 记录追溯请求
type RecordTraceRequest struct {
	BoxCode        string  `json:"boxCode" binding:"required"`
	Action         string  `json:"action" binding:"required"`
	FromLocationID *uint64 `json:"fromLocationId"`
	ToLocationID   *uint64 `json:"toLocationId"`
	QuantityChange *int    `json:"quantityChange"`
	QuantityBefore *int    `json:"quantityBefore"`
	QuantityAfter  *int    `json:"quantityAfter"`
	RelatedOrderNo string  `json:"relatedOrderNo"`
	OperatorID     *uint64 `json:"operatorId"`
	Remark         string  `json:"remark"`
}

// RecordTrace 记录追溯记录
// 需求: 7.2
func (s *BoxCodeTraceService) RecordTrace(ctx context.Context, req *RecordTraceRequest) error {
	// 验证操作类型
	if !model.IsValidTraceAction(req.Action) {
		return fmt.Errorf("无效的追溯操作类型: %s", req.Action)
	}

	// 创建追溯记录
	trace := &model.BoxCodeTrace{
		BoxCode:        req.BoxCode,
		Action:         req.Action,
		FromLocationID: req.FromLocationID,
		ToLocationID:   req.ToLocationID,
		QuantityChange: req.QuantityChange,
		QuantityBefore: req.QuantityBefore,
		QuantityAfter:  req.QuantityAfter,
		RelatedOrderNo: req.RelatedOrderNo,
		OperatorID:     req.OperatorID,
		Remark:         req.Remark,
		CreatedAt:      time.Now(),
	}

	if err := s.boxCodeTraceRepo.Create(ctx, trace); err != nil {
		return fmt.Errorf("记录追溯失败: %w", err)
	}

	return nil
}

// ExportTraceReport 导出追溯报告
// 需求: 7.6
func (s *BoxCodeTraceService) ExportTraceReport(ctx context.Context, code string) ([]byte, error) {
	// 获取追溯数据
	traceData, err := s.GetTraceByCode(ctx, code)
	if err != nil {
		return nil, err
	}

	// 创建Excel文件
	f := excelize.NewFile()
	sheetName := "追溯报告"
	f.SetSheetName("Sheet1", sheetName)

	// 设置表头样式
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#E0E0E0"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "#000000", Style: 1},
			{Type: "top", Color: "#000000", Style: 1},
			{Type: "bottom", Color: "#000000", Style: 1},
			{Type: "right", Color: "#000000", Style: 1},
		},
	})

	// 写入箱码基本信息
	f.SetCellValue(sheetName, "A1", "箱码追溯报告")
	f.MergeCell(sheetName, "A1", "G1")
	f.SetCellValue(sheetName, "A3", "箱码:")
	f.SetCellValue(sheetName, "B3", traceData.BoxCode)
	f.SetCellValue(sheetName, "C3", "成品编码:")
	f.SetCellValue(sheetName, "D3", traceData.ProductCode)
	f.SetCellValue(sheetName, "E3", "成品名称:")
	f.SetCellValue(sheetName, "F3", traceData.ProductName)
	f.SetCellValue(sheetName, "A4", "批次号:")
	f.SetCellValue(sheetName, "B4", traceData.BatchNo)

	// 写入流转记录表头
	headers := []string{"序号", "操作类型", "源库位", "目标库位", "数量变化", "关联单号", "备注", "操作时间"}
	for i, header := range headers {
		cell := fmt.Sprintf("%c6", 'A'+i)
		f.SetCellValue(sheetName, cell, header)
		f.SetCellStyle(sheetName, cell, cell, headerStyle)
	}

	// 写入流转记录数据
	for i, trace := range traceData.Traces {
		row := i + 7
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), i+1)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), trace.ActionText)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), trace.FromLocation)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), trace.ToLocation)

		// 数量变化
		qtyChange := ""
		if trace.QuantityBefore != nil && trace.QuantityAfter != nil {
			qtyChange = fmt.Sprintf("%d → %d", *trace.QuantityBefore, *trace.QuantityAfter)
		}
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), qtyChange)
		f.SetCellValue(sheetName, fmt.Sprintf("F%d", row), trace.RelatedOrderNo)
		f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), trace.Remark)
		f.SetCellValue(sheetName, fmt.Sprintf("H%d", row), trace.CreatedAt)
	}

	// 设置列宽
	f.SetColWidth(sheetName, "A", "A", 8)
	f.SetColWidth(sheetName, "B", "B", 12)
	f.SetColWidth(sheetName, "C", "D", 15)
	f.SetColWidth(sheetName, "E", "E", 15)
	f.SetColWidth(sheetName, "F", "F", 20)
	f.SetColWidth(sheetName, "G", "G", 30)
	f.SetColWidth(sheetName, "H", "H", 20)

	// 写入缓冲区
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("生成Excel文件失败: %w", err)
	}

	return buf.Bytes(), nil
}

// ==================== 辅助函数 ====================

// getTraceActionText 获取追溯操作类型文本
func getTraceActionText(action string) string {
	switch action {
	case model.BoxCodeTraceActionInbound:
		return "入库"
	case model.BoxCodeTraceActionPutaway:
		return "上架"
	case model.BoxCodeTraceActionTransfer:
		return "调拨"
	case model.BoxCodeTraceActionSplit:
		return "拆箱"
	case model.BoxCodeTraceActionQualityChange:
		return "质量变更"
	case model.BoxCodeTraceActionFreeze:
		return "冻结"
	case model.BoxCodeTraceActionUnfreeze:
		return "解冻"
	case model.BoxCodeTraceActionPick:
		return "出库"
	case model.BoxCodeTraceActionScrap:
		return "报损"
	case model.BoxCodeTraceActionCancelPick:
		return "取消拣货"
	default:
		return action
	}
}
