package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"wms/internal/model"
	"wms/internal/repository"
)

type LabelService struct {
	labelRepo            *repository.LabelTemplateRepository
	productRepo          *repository.ProductRepository
	boxCodeRepo          *repository.BoxCodeRepository
	boxCodeSvc           *BoxCodeService
	salesOrderRepo       *repository.SalesOrderRepository
	salesOrderItemRepo   *repository.SalesOrderItemRepository
	customerRepo         *repository.CustomerRepository
	locationRepo         *repository.LocationRepository
	warehouseRepo        *repository.WarehouseRepository
	inboundOrderRepo     *repository.InboundOrderRepository
	inboundOrderItemRepo *repository.InboundOrderItemRepository
	reservationService   *InventoryReservationService
}

func NewLabelService() *LabelService {
	return &LabelService{
		labelRepo:            repository.NewLabelTemplateRepository(),
		productRepo:          repository.NewProductRepository(),
		boxCodeRepo:          repository.NewBoxCodeRepository(),
		boxCodeSvc:           NewBoxCodeService(),
		salesOrderRepo:       repository.NewSalesOrderRepository(),
		salesOrderItemRepo:   repository.NewSalesOrderItemRepository(),
		customerRepo:         repository.NewCustomerRepository(),
		locationRepo:         repository.NewLocationRepository(),
		warehouseRepo:        repository.NewWarehouseRepository(),
		inboundOrderRepo:     repository.NewInboundOrderRepository(),
		inboundOrderItemRepo: repository.NewInboundOrderItemRepository(),
		reservationService:   NewInventoryReservationService(),
	}
}

// QuickPrintLabelRequest 快速打印标签请求
type QuickPrintLabelRequest struct {
	ProductID      uint64    `json:"productId" binding:"required"`
	Quantity       int       `json:"quantity" binding:"required,min=1"`
	BoxCount       int       `json:"boxCount" binding:"required,min=1"`
	QuantityPerBox int       `json:"quantityPerBox"`
	ProductionDate time.Time `json:"productionDate" binding:"required"`
	TemplateID     *uint64   `json:"templateId"`
}

// QuickPrintLabelResponse 快速打印标签响应
type QuickPrintLabelResponse struct {
	BoxCodes     []string           `json:"boxCodes"`
	LabelData    []BoxCodeLabelData `json:"labelData"`
	TemplateInfo *LabelTemplateInfo `json:"templateInfo"`
}

// LabelTemplateInfo 标签模板信息
type LabelTemplateInfo struct {
	ID            uint64  `json:"id"`
	Name          string  `json:"name"`
	Width         int     `json:"width"`
	Height        int     `json:"height"`
	TemplateData  string  `json:"templateData"`
	FieldsConfig  *string `json:"fieldsConfig"`
	BarcodeType   string  `json:"barcodeType"`
	QRCodeContent *string `json:"qrcodeContent"`
	CustomerID    *uint64 `json:"customerId"`
}

// QuickPrintLabel 快速打印标签（车间使用）
func (s *LabelService) QuickPrintLabel(ctx context.Context, req *QuickPrintLabelRequest) (*QuickPrintLabelResponse, error) {
	// 1. 验证成品是否存在
	product, err := s.productRepo.FindByID(ctx, req.ProductID)
	if err != nil {
		return nil, fmt.Errorf("成品不存在")
	}

	// 2. 获取标签模板
	var template *model.LabelTemplate
	if req.TemplateID != nil {
		template, err = s.labelRepo.GetByID(ctx, *req.TemplateID)
		if err != nil {
			return nil, fmt.Errorf("标签模板不存在")
		}
	} else {
		template, err = s.labelRepo.GetDefault(ctx)
		if err != nil {
			return nil, fmt.Errorf("未找到默认标签模板")
		}
	}

	// 3. 生成批次号（当前日期）
	batchNo := req.ProductionDate.Format("20060102")

	// 4. 计算过期日期
	var expiryDate *time.Time
	if product.ShelfLifeDays != nil && *product.ShelfLifeDays > 0 {
		expiry := req.ProductionDate.AddDate(0, 0, *product.ShelfLifeDays)
		expiryDate = &expiry
	}

	// 5. 获取当前批次的最大流水号
	maxSeq, err := s.boxCodeRepo.GetMaxSequenceForBatch(ctx, product.Code, batchNo)
	if err != nil {
		maxSeq = 0
	}

	// 6. 计算每箱数量（优先使用前端传来的箱装量）
	var quantityPerBox int
	if req.QuantityPerBox > 0 {
		quantityPerBox = req.QuantityPerBox
	} else {
		quantityPerBox = req.Quantity / req.BoxCount
	}

	// 7. 生成箱码记录
	var boxCodes []model.BoxCode
	var labelDataList []BoxCodeLabelData

	remainingQty := req.Quantity
	for i := 0; i < req.BoxCount; i++ {
		sequence := maxSeq + i + 1
		boxCode := s.boxCodeSvc.GenerateBoxCode(product.Code, batchNo, sequence)

		// 计算当前箱的数量
		var currentQty int
		if i == req.BoxCount-1 {
			// 最后一箱装剩余的所有数量
			currentQty = remainingQty
		} else {
			// 其他箱按箱装量装
			currentQty = quantityPerBox
			remainingQty -= quantityPerBox
		}

		// 创建箱码记录（状态为 pending_inbound）
		bc := model.BoxCode{
			Code:            boxCode,
			ProductID:       req.ProductID,
			BatchNo:         batchNo,
			Quantity:        currentQty,
			InitialQuantity: currentQty,
			ProductionDate:  req.ProductionDate,
			ExpiryDate:      expiryDate,
			Status:          model.BoxCodeStatusPendingInbound,
			QualityStatus:   model.QualityStatusGood,
			InboundMode:     model.InboundModeQuickPrint,
		}

		if err := s.boxCodeRepo.Create(ctx, &bc); err != nil {
			return nil, fmt.Errorf("创建箱码失败: %v", err)
		}

		boxCodes = append(boxCodes, bc)

		// 生成标签数据
		var expiryDateStr *string
		if expiryDate != nil {
			s := expiryDate.Format("2006-01-02")
			expiryDateStr = &s
		}

		labelData := BoxCodeLabelData{
			Code:           boxCode,
			ProductCode:    product.Code,
			ProductName:    product.Name,
			ProductSpec:    product.Spec,
			ProductUnit:    product.Unit,
			Quantity:       currentQty,
			BatchNo:        batchNo,
			ProductionDate: req.ProductionDate.Format("2006-01-02"),
			ExpiryDate:     expiryDateStr,
		}

		labelDataList = append(labelDataList, labelData)
	}

	// 8. 返回结果
	var codes []string
	for _, bc := range boxCodes {
		codes = append(codes, bc.Code)
	}

	return &QuickPrintLabelResponse{
		BoxCodes:  codes,
		LabelData: labelDataList,
		TemplateInfo: &LabelTemplateInfo{
			ID:            template.ID,
			Name:          template.Name,
			Width:         template.Width,
			Height:        template.Height,
			TemplateData:  template.TemplateData,
			FieldsConfig:  template.FieldsConfig,
			BarcodeType:   template.BarcodeType,
			QRCodeContent: template.QRCodeContent,
			CustomerID:    template.CustomerID,
		},
	}, nil
}

// ListTemplates 获取标签模板列表
func (s *LabelService) ListTemplates(ctx context.Context) ([]model.LabelTemplate, error) {
	return s.labelRepo.List(ctx)
}

// GetTemplateByID 根据ID获取标签模板
func (s *LabelService) GetTemplateByID(ctx context.Context, id uint64) (*model.LabelTemplate, error) {
	return s.labelRepo.GetByID(ctx, id)
}

// CreateTemplate 创建标签模板
type CreateTemplateRequest struct {
	Name          string                 `json:"name" binding:"required"`
	Code          string                 `json:"code"`
	Width         int                    `json:"width" binding:"required,min=1"`
	Height        int                    `json:"height" binding:"required,min=1"`
	TemplateData  map[string]interface{} `json:"templateData"`
	FieldsConfig  interface{}            `json:"fieldsConfig"`
	BarcodeType   string                 `json:"barcodeType"`
	QRCodeContent string                 `json:"qrcodeContent"`
	CustomerID    *uint64                `json:"customerId"`
	IsDefault     int8                   `json:"isDefault"`
}

func (s *LabelService) CreateTemplate(ctx context.Context, req *CreateTemplateRequest) (*model.LabelTemplate, error) {
	// 如果没有提供编码，自动生成
	code := req.Code
	if code == "" {
		code = fmt.Sprintf("TPL%d", time.Now().UnixNano()/1000000)
	}

	// 检查编码是否已存在
	exists, err := s.labelRepo.ExistsByCode(ctx, code, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("模板编码已存在")
	}

	// 序列化模板数据
	var templateDataJSON []byte
	if req.TemplateData != nil {
		templateDataJSON, err = json.Marshal(req.TemplateData)
		if err != nil {
			return nil, fmt.Errorf("模板数据格式错误")
		}
	} else {
		templateDataJSON = []byte("{}")
	}

	// 序列化字段配置
	var fieldsConfigPtr *string
	if req.FieldsConfig != nil {
		fieldsConfigBytes, err := json.Marshal(req.FieldsConfig)
		if err != nil {
			return nil, fmt.Errorf("字段配置格式错误")
		}
		fieldsConfigJSON := string(fieldsConfigBytes)
		fieldsConfigPtr = &fieldsConfigJSON
	}

	var qrcodeContentPtr *string
	if req.QRCodeContent != "" {
		qrcodeContentPtr = &req.QRCodeContent
	}

	template := &model.LabelTemplate{
		Name:          req.Name,
		Code:          code,
		Width:         req.Width,
		Height:        req.Height,
		TemplateData:  string(templateDataJSON),
		FieldsConfig:  fieldsConfigPtr,
		BarcodeType:   req.BarcodeType,
		QRCodeContent: qrcodeContentPtr,
		CustomerID:    req.CustomerID,
		IsDefault:     req.IsDefault,
		Status:        1,
	}

	if err := s.labelRepo.Create(ctx, template); err != nil {
		return nil, err
	}

	return template, nil
}

// UpdateTemplate 更新标签模板
type UpdateTemplateRequest struct {
	Name          string                 `json:"name"`
	Width         int                    `json:"width" binding:"min=1"`
	Height        int                    `json:"height" binding:"min=1"`
	TemplateData  map[string]interface{} `json:"templateData"`
	FieldsConfig  interface{}            `json:"fieldsConfig"`
	BarcodeType   string                 `json:"barcodeType"`
	QRCodeContent string                 `json:"qrcodeContent"`
	IsDefault     *int8                  `json:"isDefault"`
	Status        *int8                  `json:"status"`
}

func (s *LabelService) UpdateTemplate(ctx context.Context, id uint64, req *UpdateTemplateRequest) error {
	template, err := s.labelRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("模板不存在")
	}

	if req.Name != "" {
		template.Name = req.Name
	}
	if req.Width > 0 {
		template.Width = req.Width
	}
	if req.Height > 0 {
		template.Height = req.Height
	}
	if req.TemplateData != nil {
		templateDataJSON, err := json.Marshal(req.TemplateData)
		if err != nil {
			return fmt.Errorf("模板数据格式错误")
		}
		template.TemplateData = string(templateDataJSON)
	}
	// 更新字段配置
	if req.FieldsConfig != nil {
		fieldsConfigBytes, err := json.Marshal(req.FieldsConfig)
		if err != nil {
			return fmt.Errorf("字段配置格式错误")
		}
		fieldsConfigJSON := string(fieldsConfigBytes)
		template.FieldsConfig = &fieldsConfigJSON
	}
	// 更新条码类型
	if req.BarcodeType != "" {
		template.BarcodeType = req.BarcodeType
	}
	// 更新二维码内容
	if req.QRCodeContent != "" {
		template.QRCodeContent = &req.QRCodeContent
	}
	if req.IsDefault != nil {
		template.IsDefault = *req.IsDefault
	}
	if req.Status != nil {
		template.Status = *req.Status
	}

	return s.labelRepo.Update(ctx, template)
}

// DeleteTemplate 删除标签模板
func (s *LabelService) DeleteTemplate(ctx context.Context, id uint64) error {
	return s.labelRepo.Delete(ctx, id)
}

// PreAllocateLabelRequest 预分配标签打印请求
type PreAllocateLabelRequest struct {
	ProductID        uint64    `json:"productId" binding:"required"`
	SalesOrderID     uint64    `json:"salesOrderId" binding:"required"`
	SalesOrderItemID uint64    `json:"salesOrderItemId" binding:"required"`
	Quantity         int       `json:"quantity" binding:"required,min=1"`
	BoxCount         int       `json:"boxCount" binding:"required,min=1"`
	QuantityPerBox   int       `json:"quantityPerBox"`
	ProductionDate   time.Time `json:"productionDate" binding:"required"`
	TemplateID       *uint64   `json:"templateId"`
	AllowExcess      bool      `json:"allowExcess"` // 是否允许超量打印
}

// PreAllocateLabelData 预分配标签数据（包含订单信息）
type PreAllocateLabelData struct {
	Code           string  `json:"code"`           // 箱码（用于生成条码）
	ProductCode    string  `json:"productCode"`    // 成品编码
	ProductName    string  `json:"productName"`    // 成品名称
	ProductSpec    string  `json:"productSpec"`    // 成品规格
	ProductUnit    string  `json:"productUnit"`    // 成品单位
	Quantity       int     `json:"quantity"`       // 数量
	BatchNo        string  `json:"batchNo"`        // 批次号
	ProductionDate string  `json:"productionDate"` // 生产日期
	ExpiryDate     *string `json:"expiryDate"`     // 过期日期
	DeliveryDate   *string `json:"deliveryDate"`   // 交货日期
	SalesOrderNo   string  `json:"salesOrderNo"`   // 销售订单号
	CustomerName   string  `json:"customerName"`   // 客户名称
	CustomerPO     string  `json:"customerPo"`     // 客户PO号
	IsPreAllocated bool    `json:"isPreAllocated"` // 是否预分配
}

// PreAllocateLabelResponse 预分配标签打印响应
type PreAllocateLabelResponse struct {
	BoxCodes          []string               `json:"boxCodes"`
	LabelData         []PreAllocateLabelData `json:"labelData"`
	TemplateInfo      *LabelTemplateInfo     `json:"templateInfo"`
	SalesOrder        *SalesOrderInfo        `json:"salesOrder"`
	AvailableStock    int                    `json:"availableStock"`    // 可用库存
	NeedProductionQty int                    `json:"needProductionQty"` // 需要生产数量
	PreAllocatedQty   int                    `json:"preAllocatedQty"`   // 预分配数量
	NormalQty         int                    `json:"normalQty"`         // 普通标签数量
}

// SalesOrderInfo 销售订单信息
type SalesOrderInfo struct {
	ID           uint64 `json:"id"`
	OrderNo      string `json:"orderNo"`
	CustomerID   uint64 `json:"customerId"`
	CustomerName string `json:"customerName"`
	CustomerPO   string `json:"customerPo"`
}

// BatchInboundSession 批量入库会话
type BatchInboundSession struct {
	SessionID     string   `json:"sessionId"`
	SalesOrderID  uint64   `json:"salesOrderId"`
	SalesOrderNo  string   `json:"salesOrderNo"`
	ProductID     uint64   `json:"productId"`
	ProductCode   string   `json:"productCode"`
	ProductName   string   `json:"productName"`
	CustomerPO    string   `json:"customerPo"`
	TotalQuantity int      `json:"totalQuantity"`
	BoxCount      int      `json:"boxCount"`
	BoxCodes      []string `json:"boxCodes"`
	CreatedAt     string   `json:"createdAt"`
}

// CreateBatchInboundSessionRequest 创建批量入库会话请求
type CreateBatchInboundSessionRequest struct {
	BoxCodes []string `json:"boxCodes" binding:"required,min=1"`
}

// CreateBatchInboundSession 创建批量入库会话（用于生成批量入库二维码）
func (s *LabelService) CreateBatchInboundSession(ctx context.Context, boxCodes []string) (*BatchInboundSession, error) {
	if len(boxCodes) == 0 {
		return nil, fmt.Errorf("箱码列表不能为空")
	}

	// 获取第一个箱码的信息作为会话基础信息
	firstBoxCode, err := s.boxCodeRepo.FindByCode(ctx, boxCodes[0])
	if err != nil {
		return nil, fmt.Errorf("箱码不存在: %s", boxCodes[0])
	}

	// 验证所有箱码都是预分配的且属于同一个订单
	var totalQty int
	var validBoxCodes []string
	for _, code := range boxCodes {
		bc, err := s.boxCodeRepo.FindByCode(ctx, code)
		if err != nil {
			continue // 跳过不存在的箱码
		}
		if bc.IsPreAllocated != 1 {
			continue // 跳过非预分配箱码
		}
		if bc.Status != model.BoxCodeStatusPendingInbound {
			continue // 跳过已入库的箱码
		}
		if firstBoxCode.SalesOrderID != nil && bc.SalesOrderID != nil && *bc.SalesOrderID != *firstBoxCode.SalesOrderID {
			continue // 跳过不同订单的箱码
		}
		totalQty += bc.Quantity
		validBoxCodes = append(validBoxCodes, code)
	}

	if len(validBoxCodes) == 0 {
		return nil, fmt.Errorf("没有有效的预分配箱码可以批量入库")
	}

	// 获取产品信息
	product, err := s.productRepo.FindByID(ctx, firstBoxCode.ProductID)
	if err != nil {
		return nil, fmt.Errorf("产品不存在")
	}

	// 获取订单信息
	var salesOrderNo, customerPO string
	var salesOrderID uint64
	if firstBoxCode.SalesOrderID != nil {
		salesOrder, err := s.salesOrderRepo.FindByID(ctx, *firstBoxCode.SalesOrderID)
		if err == nil {
			salesOrderID = salesOrder.ID
			salesOrderNo = salesOrder.OrderNo
			customerPO = salesOrder.CustomerPO
		}
	}

	// 生成会话ID（使用时间戳+随机数）
	sessionID := fmt.Sprintf("BI%d", time.Now().UnixNano()/1000000)

	return &BatchInboundSession{
		SessionID:     sessionID,
		SalesOrderID:  salesOrderID,
		SalesOrderNo:  salesOrderNo,
		ProductID:     product.ID,
		ProductCode:   product.Code,
		ProductName:   product.Name,
		CustomerPO:    customerPO,
		TotalQuantity: totalQty,
		BoxCount:      len(validBoxCodes),
		BoxCodes:      validBoxCodes,
		CreatedAt:     time.Now().Format("2006-01-02 15:04:05"),
	}, nil
}

// ProcessBatchInboundRequest 处理批量入库请求
type ProcessBatchInboundRequest struct {
	BoxCodes   []string `json:"boxCodes" binding:"required,min=1"`
	LocationID uint64   `json:"locationId"` // 可选，不传则自动使用直发区库位
}

// ProcessBatchInboundResponse 处理批量入库响应
type ProcessBatchInboundResponse struct {
	SuccessCount  int      `json:"successCount"`
	FailedCount   int      `json:"failedCount"`
	TotalQuantity int      `json:"totalQuantity"`
	FailedCodes   []string `json:"failedCodes,omitempty"`
	Message       string   `json:"message"`
	LocationCode  string   `json:"locationCode"` // 入库库位编码
}

// getOrCreateDirectShipLocation 获取或创建直发区虚拟库位
func (s *LabelService) getOrCreateDirectShipLocation(ctx context.Context) (*model.Location, error) {
	// 直发区库位编码固定为 DS-00-00-00
	directShipCode := "DS-00-00-00"

	// 先尝试查找已存在的直发区库位（跨仓库查找）
	location, err := s.locationRepo.FindByCodeGlobal(ctx, directShipCode)
	if err == nil && location != nil {
		return location, nil
	}

	// 获取第一个仓库作为默认仓库
	warehouses, _, err := s.warehouseRepo.List(ctx, &repository.WarehouseListQuery{Page: 1, PageSize: 1})
	if err != nil || len(warehouses) == 0 {
		return nil, fmt.Errorf("未找到可用仓库")
	}

	// 创建直发区虚拟库位
	newLocation := &model.Location{
		WarehouseID: warehouses[0].ID,
		Code:        directShipCode,
		Zone:        "DS",
		Row:         "00",
		Shelf:       "00",
		Level:       "00",
		Barcode:     "LOC:" + directShipCode,
		Status:      model.LocationStatusEnabled,
	}

	if err := s.locationRepo.Create(ctx, newLocation); err != nil {
		// 如果创建失败（可能是并发创建），再次尝试查找
		location, err = s.locationRepo.FindByCodeGlobal(ctx, directShipCode)
		if err == nil && location != nil {
			return location, nil
		}
		return nil, fmt.Errorf("创建直发区库位失败: %w", err)
	}

	return newLocation, nil
}

// ProcessBatchInbound 处理批量入库（PDA扫描批量入库二维码后调用）
func (s *LabelService) ProcessBatchInbound(ctx context.Context, req *ProcessBatchInboundRequest) (*ProcessBatchInboundResponse, error) {
	if len(req.BoxCodes) == 0 {
		return nil, fmt.Errorf("箱码列表不能为空")
	}

	// 如果没有指定库位，自动使用直发区库位
	var locationID uint64
	var locationCode string
	if req.LocationID == 0 {
		location, err := s.getOrCreateDirectShipLocation(ctx)
		if err != nil {
			return nil, err
		}
		locationID = location.ID
		locationCode = location.Code
	} else {
		locationID = req.LocationID
		// 获取库位编码
		location, err := s.locationRepo.FindByID(ctx, locationID)
		if err != nil {
			return nil, fmt.Errorf("库位不存在")
		}
		locationCode = location.Code
	}

	var successCount, failedCount, totalQty int
	var failedCodes []string
	var successBoxCodes []*model.BoxCode

	// 第一步：验证并收集所有有效的箱码
	for _, code := range req.BoxCodes {
		bc, err := s.boxCodeRepo.FindByCode(ctx, code)
		if err != nil {
			failedCount++
			failedCodes = append(failedCodes, code)
			continue
		}

		// 检查状态
		if bc.Status != model.BoxCodeStatusPendingInbound {
			failedCount++
			failedCodes = append(failedCodes, code)
			continue
		}

		successBoxCodes = append(successBoxCodes, bc)
	}

	if len(successBoxCodes) == 0 {
		return &ProcessBatchInboundResponse{
			SuccessCount:  0,
			FailedCount:   failedCount,
			TotalQuantity: 0,
			FailedCodes:   failedCodes,
			Message:       "没有有效的箱码可以入库",
			LocationCode:  locationCode,
		}, nil
	}

	// 第二步：生成入库单
	orderNo, err := s.inboundOrderRepo.GenerateOrderNo(ctx)
	if err != nil {
		return nil, fmt.Errorf("生成入库单号失败: %w", err)
	}

	// 获取关联的客户PO号（如果有）
	var relatedOrderNo string
	if successBoxCodes[0].SalesOrderID != nil {
		salesOrder, err := s.salesOrderRepo.FindByID(ctx, *successBoxCodes[0].SalesOrderID)
		if err == nil {
			// 优先使用销售订单明细的客户PO，否则使用订单的客户PO
			if successBoxCodes[0].SalesOrderItemID != nil {
				salesOrderItem, err := s.salesOrderItemRepo.FindByID(ctx, *successBoxCodes[0].SalesOrderItemID)
				if err == nil {
					relatedOrderNo = salesOrderItem.GetEffectivePO(salesOrder.CustomerPO)
				} else {
					relatedOrderNo = salesOrder.CustomerPO
				}
			} else {
				relatedOrderNo = salesOrder.CustomerPO
			}
		}
	}

	inboundOrder := &model.InboundOrder{
		OrderNo:        orderNo,
		Type:           model.InboundOrderTypeDirectShip, // 生产直发类型
		RelatedOrderNo: relatedOrderNo,
		Status:         model.InboundOrderStatusConfirmed, // 直接确认状态
		OrderDate:      time.Now(),
		AutoGenerated:  1, // 标记为自动生成
	}

	if err := s.inboundOrderRepo.Create(ctx, inboundOrder); err != nil {
		return nil, fmt.Errorf("创建入库单失败: %w", err)
	}

	// 第三步：按产品和批次分组创建入库单明细
	type itemKey struct {
		ProductID      uint64
		BatchNo        string
		ProductionDate string
	}
	itemMap := make(map[itemKey]*model.InboundOrderItem)

	for _, bc := range successBoxCodes {
		key := itemKey{
			ProductID:      bc.ProductID,
			BatchNo:        bc.BatchNo,
			ProductionDate: bc.ProductionDate.Format("2006-01-02"),
		}

		if item, ok := itemMap[key]; ok {
			item.BoxCount++
			item.TotalQuantity += bc.Quantity
		} else {
			itemMap[key] = &model.InboundOrderItem{
				InboundOrderID: inboundOrder.ID,
				ProductID:      bc.ProductID,
				BoxCount:       1,
				QuantityPerBox: bc.Quantity,
				TotalQuantity:  bc.Quantity,
				BatchNo:        bc.BatchNo,
				ProductionDate: bc.ProductionDate,
				LocationID:     &locationID,
			}
		}
	}

	// 创建入库单明细
	for _, item := range itemMap {
		if err := s.inboundOrderItemRepo.Create(ctx, item); err != nil {
			// 记录错误但继续处理
			fmt.Printf("创建入库单明细失败: %v\n", err)
		}
	}

	// 第四步：更新箱码状态
	for _, bc := range successBoxCodes {
		bc.Status = model.BoxCodeStatusOnShelf
		bc.LocationID = &locationID
		bc.InboundOrderID = &inboundOrder.ID
		if err := s.boxCodeRepo.Update(ctx, bc); err != nil {
			failedCount++
			failedCodes = append(failedCodes, bc.Code)
			continue
		}

		successCount++
		totalQty += bc.Quantity
	}

	// Requirements 4.1, 4.2, 4.3, 4.4: Trigger inventory reservation for non-pre-allocated box codes
	s.triggerInventoryReservation(ctx, successBoxCodes)

	return &ProcessBatchInboundResponse{
		SuccessCount:  successCount,
		FailedCount:   failedCount,
		TotalQuantity: totalQty,
		FailedCodes:   failedCodes,
		Message:       fmt.Sprintf("批量入库完成：成功%d箱，失败%d箱，入库单号：%s", successCount, failedCount, orderNo),
		LocationCode:  locationCode,
	}, nil
}

// triggerInventoryReservation triggers inventory reservation for non-pre-allocated box codes
// Requirements 4.1, 4.2, 4.3, 4.4
func (s *LabelService) triggerInventoryReservation(ctx context.Context, boxCodes []*model.BoxCode) {
	// Aggregate quantities by product for efficient reservation allocation
	productQuantities := make(map[uint64]int)
	for _, bc := range boxCodes {
		if !bc.IsPreAllocatedBox() && bc.Quantity > 0 {
			productQuantities[bc.ProductID] += bc.Quantity
		}
	}

	// Allocate inventory for each product
	for productID, quantity := range productQuantities {
		if err := s.reservationService.ReserveOnInbound(ctx, productID, quantity, false); err != nil {
			// Log the error but don't fail the operation
			fmt.Printf("Warning: Failed to allocate inventory for product %d after batch inbound: %v\n", productID, err)
		}
	}
}

// PreAllocateLabel 预分配标签打印（关联销售订单）
// Requirements: 6.3.1, 6.3.2, 6.3.4
func (s *LabelService) PreAllocateLabel(ctx context.Context, req *PreAllocateLabelRequest) (*PreAllocateLabelResponse, error) {
	// 1. 验证成品是否存在
	product, err := s.productRepo.FindByID(ctx, req.ProductID)
	if err != nil {
		return nil, fmt.Errorf("成品不存在")
	}

	// 2. 验证销售订单是否存在
	salesOrder, err := s.salesOrderRepo.FindByID(ctx, req.SalesOrderID)
	if err != nil {
		return nil, fmt.Errorf("销售订单不存在")
	}

	// 3. 验证销售订单状态
	if salesOrder.IsCancelled() {
		return nil, fmt.Errorf("销售订单已取消")
	}
	if salesOrder.IsCompleted() {
		return nil, fmt.Errorf("销售订单已完成")
	}

	// 4. 验证销售订单明细是否存在
	salesOrderItem, err := s.salesOrderItemRepo.FindByID(ctx, req.SalesOrderItemID)
	if err != nil {
		return nil, fmt.Errorf("销售订单明细不存在")
	}

	// 5. 验证明细是否属于该订单
	if salesOrderItem.SalesOrderID != req.SalesOrderID {
		return nil, fmt.Errorf("销售订单明细不属于该订单")
	}

	// 6. 验证成品是否与订单明细匹配
	if salesOrderItem.ProductID != req.ProductID {
		return nil, fmt.Errorf("成品与订单明细不匹配")
	}

	// 7. 计算待发数量
	remainingOrderQty := salesOrderItem.Quantity - salesOrderItem.ShippedQuantity
	if remainingOrderQty <= 0 {
		return nil, fmt.Errorf("该订单明细已全部发货")
	}

	// 8. 验证打印数量（如果不允许超量）
	if !req.AllowExcess && req.Quantity > remainingOrderQty {
		return nil, fmt.Errorf("打印数量(%d)超过待发数量(%d)，如需超量打印请开启允许超量选项", req.Quantity, remainingOrderQty)
	}

	// 9. 获取客户信息
	customer, err := s.customerRepo.FindByID(ctx, salesOrder.CustomerID)
	if err != nil {
		return nil, fmt.Errorf("客户信息不存在")
	}

	// 10. 获取标签模板
	var template *model.LabelTemplate
	if req.TemplateID != nil {
		template, err = s.labelRepo.GetByID(ctx, *req.TemplateID)
		if err != nil {
			return nil, fmt.Errorf("标签模板不存在")
		}
	} else {
		template, err = s.labelRepo.GetDefault(ctx)
		if err != nil {
			return nil, fmt.Errorf("未找到默认标签模板")
		}
	}

	// 11. 生成批次号（当前日期）
	batchNo := req.ProductionDate.Format("20060102")

	// 12. 计算过期日期
	var expiryDate *time.Time
	if product.ShelfLifeDays != nil && *product.ShelfLifeDays > 0 {
		expiry := req.ProductionDate.AddDate(0, 0, *product.ShelfLifeDays)
		expiryDate = &expiry
	}

	// 13. 获取当前批次的最大流水号
	maxSeq, err := s.boxCodeRepo.GetMaxSequenceForBatch(ctx, product.Code, batchNo)
	if err != nil {
		maxSeq = 0
	}

	// 14. 计算每箱数量（优先使用前端传来的箱装量）
	var quantityPerBox int
	if req.QuantityPerBox > 0 {
		quantityPerBox = req.QuantityPerBox
	} else {
		quantityPerBox = req.Quantity / req.BoxCount
	}

	// 15. 获取客户PO号（优先使用明细的PO号，否则使用订单的PO号）
	customerPO := salesOrderItem.GetEffectivePO(salesOrder.CustomerPO)

	// 16. 获取该订单明细的库存占用信息
	// 使用 InventoryReservationService 获取正确的可用库存和需要生产数量
	stockInfo, err := s.reservationService.GetPreAllocationStockInfo(ctx, req.SalesOrderItemID)
	var availableStock, needProductionQty int
	if err != nil {
		// 如果获取失败，使用旧逻辑作为后备
		availableStock = 0
		needProductionQty = remainingOrderQty
	} else {
		availableStock = stockInfo.AvailableStock       // 该订单自己占用的库存
		needProductionQty = stockInfo.NeedProductionQty // 需要生产的数量
	}

	// 17. 计算预分配数量和普通数量
	// 预分配数量 = min(打印总数量, 需要生产的数量)
	preAllocQty := needProductionQty
	if req.Quantity < needProductionQty {
		preAllocQty = req.Quantity
	}
	normalQty := req.Quantity - preAllocQty // 普通标签数量（超出需要生产数量的部分）

	// 18. 计算预分配箱数和普通箱数
	// 预分配箱：尽量装满整箱，最后一箱可以不满
	preAllocFullBoxes := preAllocQty / quantityPerBox
	preAllocLastBoxQty := preAllocQty % quantityPerBox
	preAllocBoxCount := preAllocFullBoxes
	if preAllocLastBoxQty > 0 {
		preAllocBoxCount++
	}

	// 普通箱：剩余数量
	normalFullBoxes := normalQty / quantityPerBox
	normalLastBoxQty := normalQty % quantityPerBox
	normalBoxCount := normalFullBoxes
	if normalLastBoxQty > 0 {
		normalBoxCount++
	}

	// 19. 生成箱码记录
	var boxCodes []model.BoxCode
	var labelDataList []PreAllocateLabelData

	// 先生成预分配箱码
	preAllocRemaining := preAllocQty
	for i := 0; i < preAllocBoxCount; i++ {
		sequence := maxSeq + i + 1
		boxCode := s.boxCodeSvc.GenerateBoxCode(product.Code, batchNo, sequence)

		// 计算当前箱的数量
		var currentQty int
		if preAllocRemaining >= quantityPerBox {
			currentQty = quantityPerBox
		} else {
			currentQty = preAllocRemaining
		}
		preAllocRemaining -= currentQty

		// 创建预分配箱码记录
		salesOrderID := req.SalesOrderID
		salesOrderItemID := req.SalesOrderItemID
		bc := model.BoxCode{
			Code:             boxCode,
			ProductID:        req.ProductID,
			BatchNo:          batchNo,
			Quantity:         currentQty,
			InitialQuantity:  currentQty,
			ProductionDate:   req.ProductionDate,
			ExpiryDate:       expiryDate,
			Status:           model.BoxCodeStatusPendingInbound,
			QualityStatus:    model.QualityStatusGood,
			InboundMode:      model.InboundModeQuickPrint,
			IsPreAllocated:   1,
			SalesOrderID:     &salesOrderID,
			SalesOrderItemID: &salesOrderItemID,
		}

		if err := s.boxCodeRepo.Create(ctx, &bc); err != nil {
			return nil, fmt.Errorf("创建预分配箱码失败: %v", err)
		}

		boxCodes = append(boxCodes, bc)

		// 生成标签数据
		var expiryDateStr *string
		if expiryDate != nil {
			str := expiryDate.Format("2006-01-02")
			expiryDateStr = &str
		}

		var deliveryDateStr *string
		if salesOrderItem.DeliveryDate != nil {
			str := salesOrderItem.DeliveryDate.Format("2006-01-02")
			deliveryDateStr = &str
		}

		labelData := PreAllocateLabelData{
			Code:           boxCode,
			ProductCode:    product.Code,
			ProductName:    product.Name,
			ProductSpec:    product.Spec,
			ProductUnit:    product.Unit,
			Quantity:       currentQty,
			BatchNo:        batchNo,
			ProductionDate: req.ProductionDate.Format("2006-01-02"),
			ExpiryDate:     expiryDateStr,
			DeliveryDate:   deliveryDateStr,
			IsPreAllocated: true,
			SalesOrderNo:   salesOrder.OrderNo,
			CustomerName:   customer.Name,
			CustomerPO:     customerPO,
		}

		labelDataList = append(labelDataList, labelData)
	}

	// 再生成普通箱码
	normalRemaining := normalQty
	for i := 0; i < normalBoxCount; i++ {
		sequence := maxSeq + preAllocBoxCount + i + 1
		boxCode := s.boxCodeSvc.GenerateBoxCode(product.Code, batchNo, sequence)

		// 计算当前箱的数量
		var currentQty int
		if normalRemaining >= quantityPerBox {
			currentQty = quantityPerBox
		} else {
			currentQty = normalRemaining
		}
		normalRemaining -= currentQty

		// 创建普通箱码记录（不关联订单）
		bc := model.BoxCode{
			Code:            boxCode,
			ProductID:       req.ProductID,
			BatchNo:         batchNo,
			Quantity:        currentQty,
			InitialQuantity: currentQty,
			ProductionDate:  req.ProductionDate,
			ExpiryDate:      expiryDate,
			Status:          model.BoxCodeStatusPendingInbound,
			QualityStatus:   model.QualityStatusGood,
			InboundMode:     model.InboundModeQuickPrint,
			IsPreAllocated:  0,
		}

		if err := s.boxCodeRepo.Create(ctx, &bc); err != nil {
			return nil, fmt.Errorf("创建普通箱码失败: %v", err)
		}

		boxCodes = append(boxCodes, bc)

		// 生成标签数据
		var expiryDateStr *string
		if expiryDate != nil {
			str := expiryDate.Format("2006-01-02")
			expiryDateStr = &str
		}

		labelData := PreAllocateLabelData{
			Code:           boxCode,
			ProductCode:    product.Code,
			ProductName:    product.Name,
			ProductSpec:    product.Spec,
			ProductUnit:    product.Unit,
			Quantity:       currentQty,
			BatchNo:        batchNo,
			ProductionDate: req.ProductionDate.Format("2006-01-02"),
			ExpiryDate:     expiryDateStr,
			IsPreAllocated: false,
		}

		labelDataList = append(labelDataList, labelData)
	}

	// 21. 返回结果
	var codes []string
	for _, bc := range boxCodes {
		codes = append(codes, bc.Code)
	}

	return &PreAllocateLabelResponse{
		BoxCodes:  codes,
		LabelData: labelDataList,
		TemplateInfo: &LabelTemplateInfo{
			ID:            template.ID,
			Name:          template.Name,
			Width:         template.Width,
			Height:        template.Height,
			TemplateData:  template.TemplateData,
			FieldsConfig:  template.FieldsConfig,
			BarcodeType:   template.BarcodeType,
			QRCodeContent: template.QRCodeContent,
			CustomerID:    template.CustomerID,
		},
		SalesOrder: &SalesOrderInfo{
			ID:           salesOrder.ID,
			OrderNo:      salesOrder.OrderNo,
			CustomerID:   salesOrder.CustomerID,
			CustomerName: customer.Name,
			CustomerPO:   salesOrder.CustomerPO,
		},
		AvailableStock:    availableStock,
		NeedProductionQty: needProductionQty,
		PreAllocatedQty:   preAllocQty,
		NormalQty:         normalQty,
	}, nil
}
