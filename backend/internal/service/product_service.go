package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"wms/internal/model"
	"wms/internal/repository"

	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

var (
	// ErrProductNotFound is returned when product is not found
	ErrProductNotFound = errors.New("成品不存在")
	// ErrProductCodeExists is returned when product code already exists
	ErrProductCodeExists = errors.New("成品编码已存在")
	// ErrProductHasStock is returned when trying to delete a product with stock
	ErrProductHasStock = errors.New("成品存在库存，无法删除")
)

// ProductService handles product business logic
type ProductService struct {
	productRepo  *repository.ProductRepository
	categoryRepo *repository.ProductCategoryRepository
	userRepo     *repository.UserRepository
}

// NewProductService creates a new ProductService
func NewProductService() *ProductService {
	return &ProductService{
		productRepo:  repository.NewProductRepository(),
		categoryRepo: repository.NewProductCategoryRepository(),
		userRepo:     repository.NewUserRepository(),
	}
}

// ProductListRequest represents the request for listing products
type ProductListRequest struct {
	Code     string `form:"code"`
	Name     string `form:"name"`
	Status   *int8  `form:"status"`
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"pageSize,default=10"`
}

// ProductListResponse represents a product in the list response
type ProductListResponse struct {
	ID            uint64  `json:"id"`
	Code          string  `json:"code"`
	CategoryID    *uint64 `json:"categoryId"`
	CategoryName  string  `json:"categoryName"`
	Name          string  `json:"name"`
	Spec          string  `json:"spec"`
	Unit          string  `json:"unit"`
	Barcode       string  `json:"barcode"`
	Version       string  `json:"version"`
	Description   string  `json:"description"`
	ShelfLifeDays *int    `json:"shelfLifeDays"`
	WarningDays   *int    `json:"warningDays"`
	MinStock      *int    `json:"minStock"`
	MaxStock      *int    `json:"maxStock"`
	Status        int8    `json:"status"`
	CreatedBy     string  `json:"createdBy"`
	CreatedAt     string  `json:"createdAt"`
	UpdatedBy     string  `json:"updatedBy"`
	UpdatedAt     string  `json:"updatedAt"`
}

// List returns a paginated list of products
func (s *ProductService) List(ctx context.Context, req *ProductListRequest) ([]ProductListResponse, int64, error) {
	// Validate pagination
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}

	query := &repository.ProductListQuery{
		Code:     req.Code,
		Name:     req.Name,
		Status:   req.Status,
		Page:     req.Page,
		PageSize: req.PageSize,
	}

	products, total, err := s.productRepo.List(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	// 收集所有需要查询的用户ID和类别ID
	userIDs := make(map[uint64]bool)
	categoryIDs := make(map[uint64]bool)
	for _, product := range products {
		if product.CreatedBy > 0 {
			userIDs[product.CreatedBy] = true
		}
		if product.UpdatedBy > 0 {
			userIDs[product.UpdatedBy] = true
		}
		if product.CategoryID != nil {
			categoryIDs[*product.CategoryID] = true
		}
	}

	// 批量查询用户名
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

	// 批量查询类别名
	categoryNames := make(map[uint64]string)
	if len(categoryIDs) > 0 {
		ids := make([]uint64, 0, len(categoryIDs))
		for id := range categoryIDs {
			ids = append(ids, id)
		}
		categories, err := s.categoryRepo.FindByIDs(ctx, ids)
		if err == nil {
			for _, cat := range categories {
				categoryNames[cat.ID] = cat.Name
			}
		}
	}

	// Convert to response
	result := make([]ProductListResponse, len(products))
	for i, product := range products {
		categoryName := ""
		if product.CategoryID != nil {
			categoryName = categoryNames[*product.CategoryID]
		}
		result[i] = ProductListResponse{
			ID:            product.ID,
			Code:          product.Code,
			CategoryID:    product.CategoryID,
			CategoryName:  categoryName,
			Name:          product.Name,
			Spec:          product.Spec,
			Unit:          product.Unit,
			Barcode:       product.Barcode,
			Version:       product.Version,
			Description:   product.Description,
			ShelfLifeDays: product.ShelfLifeDays,
			WarningDays:   product.WarningDays,
			MinStock:      product.MinStock,
			MaxStock:      product.MaxStock,
			Status:        product.Status,
			CreatedBy:     userNames[product.CreatedBy],
			CreatedAt:     product.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedBy:     userNames[product.UpdatedBy],
			UpdatedAt:     product.UpdatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	return result, total, nil
}

// CreateProductRequest represents the request for creating a product
type CreateProductRequest struct {
	Code          string  `json:"code" binding:"required,min=1,max=50"`
	CategoryID    *uint64 `json:"categoryId"`
	Name          string  `json:"name" binding:"required,min=1,max=100"`
	Spec          string  `json:"spec" binding:"max=100"`
	Unit          string  `json:"unit" binding:"required,min=1,max=20"`
	Barcode       string  `json:"barcode" binding:"max=50"`
	Version       string  `json:"version" binding:"max=100"`
	Description   string  `json:"description"`
	ShelfLifeDays *int    `json:"shelfLifeDays"`
	WarningDays   *int    `json:"warningDays"`
	MinStock      *int    `json:"minStock"`
	MaxStock      *int    `json:"maxStock"`
}

// Create creates a new product
func (s *ProductService) Create(ctx context.Context, req *CreateProductRequest) (*model.Product, error) {
	// Check if code exists
	exists, err := s.productRepo.ExistsByCode(ctx, req.Code, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrProductCodeExists
	}

	product := &model.Product{
		Code:          req.Code,
		CategoryID:    req.CategoryID,
		Name:          req.Name,
		Spec:          req.Spec,
		Unit:          req.Unit,
		Barcode:       req.Barcode,
		Version:       req.Version,
		Description:   req.Description,
		ShelfLifeDays: req.ShelfLifeDays,
		WarningDays:   req.WarningDays,
		MinStock:      req.MinStock,
		MaxStock:      req.MaxStock,
		Status:        model.ProductStatusEnabled,
	}

	if err := s.productRepo.Create(ctx, product); err != nil {
		return nil, err
	}

	return product, nil
}

// ProductDetailResponse represents the detailed product response
type ProductDetailResponse struct {
	ID            uint64  `json:"id"`
	Code          string  `json:"code"`
	CategoryID    *uint64 `json:"categoryId"`
	CategoryName  string  `json:"categoryName"`
	Name          string  `json:"name"`
	Spec          string  `json:"spec"`
	Unit          string  `json:"unit"`
	Barcode       string  `json:"barcode"`
	Version       string  `json:"version"`
	Description   string  `json:"description"`
	ShelfLifeDays *int    `json:"shelfLifeDays"`
	WarningDays   *int    `json:"warningDays"`
	MinStock      *int    `json:"minStock"`
	MaxStock      *int    `json:"maxStock"`
	Status        int8    `json:"status"`
	CreatedBy     string  `json:"createdBy"`
	CreatedAt     string  `json:"createdAt"`
	UpdatedBy     string  `json:"updatedBy"`
	UpdatedAt     string  `json:"updatedAt"`
}

// GetByID returns a product by ID
func (s *ProductService) GetByID(ctx context.Context, id uint64) (*ProductDetailResponse, error) {
	product, err := s.productRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, err
	}

	categoryName := ""
	if product.CategoryID != nil {
		if cat, err := s.categoryRepo.FindByID(ctx, *product.CategoryID); err == nil {
			categoryName = cat.Name
		}
	}

	createdByName := ""
	if user, err := s.userRepo.FindByID(ctx, product.CreatedBy); err == nil {
		createdByName = user.Name
	}
	updatedByName := ""
	if user, err := s.userRepo.FindByID(ctx, product.UpdatedBy); err == nil {
		updatedByName = user.Name
	}

	return &ProductDetailResponse{
		ID:            product.ID,
		Code:          product.Code,
		CategoryID:    product.CategoryID,
		CategoryName:  categoryName,
		Name:          product.Name,
		Spec:          product.Spec,
		Unit:          product.Unit,
		Barcode:       product.Barcode,
		Version:       product.Version,
		Description:   product.Description,
		ShelfLifeDays: product.ShelfLifeDays,
		WarningDays:   product.WarningDays,
		MinStock:      product.MinStock,
		MaxStock:      product.MaxStock,
		Status:        product.Status,
		CreatedBy:     createdByName,
		CreatedAt:     product.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedBy:     updatedByName,
		UpdatedAt:     product.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// UpdateProductRequest represents the request for updating a product
type UpdateProductRequest struct {
	Code          string  `json:"code" binding:"required,min=1,max=50"`
	CategoryID    *uint64 `json:"categoryId"`
	Name          string  `json:"name" binding:"required,min=1,max=100"`
	Spec          string  `json:"spec" binding:"max=100"`
	Unit          string  `json:"unit" binding:"required,min=1,max=20"`
	Barcode       string  `json:"barcode" binding:"max=50"`
	Version       string  `json:"version" binding:"max=100"`
	Description   string  `json:"description"`
	ShelfLifeDays *int    `json:"shelfLifeDays"`
	WarningDays   *int    `json:"warningDays"`
	MinStock      *int    `json:"minStock"`
	MaxStock      *int    `json:"maxStock"`
}

// Update updates a product
func (s *ProductService) Update(ctx context.Context, id uint64, req *UpdateProductRequest) error {
	product, err := s.productRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrProductNotFound
		}
		return err
	}

	// Check if code exists (excluding current product)
	if req.Code != product.Code {
		exists, err := s.productRepo.ExistsByCode(ctx, req.Code, id)
		if err != nil {
			return err
		}
		if exists {
			return ErrProductCodeExists
		}
	}

	product.Code = req.Code
	product.CategoryID = req.CategoryID
	product.Name = req.Name
	product.Spec = req.Spec
	product.Unit = req.Unit
	product.Barcode = req.Barcode
	product.Version = req.Version
	product.Description = req.Description
	product.ShelfLifeDays = req.ShelfLifeDays
	product.WarningDays = req.WarningDays
	product.MinStock = req.MinStock
	product.MaxStock = req.MaxStock

	return s.productRepo.Update(ctx, product)
}

// Delete deletes a product
func (s *ProductService) Delete(ctx context.Context, id uint64) error {
	// Check if product exists
	_, err := s.productRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrProductNotFound
		}
		return err
	}

	// Check if product has stock
	hasStock, err := s.productRepo.HasStock(ctx, id)
	if err != nil {
		return err
	}
	if hasStock {
		return ErrProductHasStock
	}

	return s.productRepo.Delete(ctx, id)
}

// UpdateStatusRequest represents the request for updating product status
type UpdateProductStatusRequest struct {
	Status int8 `json:"status" binding:"oneof=0 1"`
}

// UpdateStatus updates a product's status (enable/disable)
func (s *ProductService) UpdateStatus(ctx context.Context, id uint64, status int8) error {
	// Check if product exists
	_, err := s.productRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrProductNotFound
		}
		return err
	}

	return s.productRepo.UpdateStatus(ctx, id, status)
}

// GenerateTemplate generates an Excel template for product import
func (s *ProductService) GenerateTemplate(ctx context.Context) ([]byte, string, error) {
	f := excelize.NewFile()
	defer f.Close()

	sheet := "成品导入模板"
	f.SetSheetName("Sheet1", sheet)

	// Set headers
	headers := []string{"成品编码*", "成品名称*", "规格", "单位*", "条码", "版本描述", "产品说明", "保质期(天)", "临期预警(天)", "安全库存下限", "安全库存上限"}
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, header)
	}

	// Set column widths
	f.SetColWidth(sheet, "A", "A", 15)
	f.SetColWidth(sheet, "B", "B", 20)
	f.SetColWidth(sheet, "C", "C", 15)
	f.SetColWidth(sheet, "D", "D", 10)
	f.SetColWidth(sheet, "E", "E", 15)
	f.SetColWidth(sheet, "F", "F", 15)
	f.SetColWidth(sheet, "G", "G", 30)
	f.SetColWidth(sheet, "H", "K", 12)

	// Set header style
	style, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#E0E0E0"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	f.SetCellStyle(sheet, "A1", "K1", style)

	// Add sample data
	sampleData := []string{"CP001", "示例成品", "500g/袋", "PCS", "6901234567890", "V1.0", "这是产品说明", "365", "30", "100", "1000"}
	for i, value := range sampleData {
		cell, _ := excelize.CoordinatesToCellName(i+1, 2)
		f.SetCellValue(sheet, cell, value)
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, "", err
	}

	filename := fmt.Sprintf("成品导入模板_%s.xlsx", time.Now().Format("20060102"))
	return buf.Bytes(), filename, nil
}

// Export exports products to Excel file
func (s *ProductService) Export(ctx context.Context, ids []uint64) ([]byte, string, error) {
	var products []model.Product
	var err error

	if len(ids) > 0 {
		products, err = s.productRepo.GetByIDs(ctx, ids)
	} else {
		// 导出全部数据，不使用分页限制
		products, err = s.productRepo.GetAll(ctx)
	}
	if err != nil {
		return nil, "", err
	}

	f := excelize.NewFile()
	defer f.Close()

	sheet := "成品列表"
	f.SetSheetName("Sheet1", sheet)

	// Set headers
	headers := []string{"ID", "成品编码", "成品名称", "规格", "单位", "条码", "版本描述", "产品说明", "保质期(天)", "临期预警(天)", "安全库存下限", "安全库存上限", "状态", "创建时间"}
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, header)
	}

	// Set header style
	style, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#E0E0E0"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	f.SetCellStyle(sheet, "A1", "N1", style)

	// Fill data
	for i, product := range products {
		row := i + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), product.ID)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), product.Code)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), product.Name)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), product.Spec)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", row), product.Unit)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", row), product.Barcode)
		f.SetCellValue(sheet, fmt.Sprintf("G%d", row), product.Version)
		f.SetCellValue(sheet, fmt.Sprintf("H%d", row), product.Description)
		if product.ShelfLifeDays != nil {
			f.SetCellValue(sheet, fmt.Sprintf("I%d", row), *product.ShelfLifeDays)
		}
		if product.WarningDays != nil {
			f.SetCellValue(sheet, fmt.Sprintf("J%d", row), *product.WarningDays)
		}
		if product.MinStock != nil {
			f.SetCellValue(sheet, fmt.Sprintf("K%d", row), *product.MinStock)
		}
		if product.MaxStock != nil {
			f.SetCellValue(sheet, fmt.Sprintf("L%d", row), *product.MaxStock)
		}
		status := "禁用"
		if product.Status == 1 {
			status = "启用"
		}
		f.SetCellValue(sheet, fmt.Sprintf("M%d", row), status)
		f.SetCellValue(sheet, fmt.Sprintf("N%d", row), product.CreatedAt.Format("2006-01-02 15:04:05"))
	}

	// Set column widths
	f.SetColWidth(sheet, "A", "A", 10)
	f.SetColWidth(sheet, "B", "B", 15)
	f.SetColWidth(sheet, "C", "C", 20)
	f.SetColWidth(sheet, "D", "D", 15)
	f.SetColWidth(sheet, "E", "E", 10)
	f.SetColWidth(sheet, "F", "F", 15)
	f.SetColWidth(sheet, "G", "G", 15)
	f.SetColWidth(sheet, "H", "H", 30)
	f.SetColWidth(sheet, "I", "L", 12)
	f.SetColWidth(sheet, "M", "M", 10)
	f.SetColWidth(sheet, "N", "N", 20)

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, "", err
	}

	filename := fmt.Sprintf("成品列表_%s.xlsx", time.Now().Format("20060102150405"))
	return buf.Bytes(), filename, nil
}

// ImportResult represents the result of import operation
type ImportResult struct {
	Total   int      `json:"total"`
	Success int      `json:"success"`
	Failed  int      `json:"failed"`
	Errors  []string `json:"errors"`
}

// Import imports products from Excel file
func (s *ProductService) Import(ctx context.Context, reader io.Reader) (*ImportResult, error) {
	f, err := excelize.OpenReader(reader)
	if err != nil {
		return nil, fmt.Errorf("无法读取Excel文件: %v", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, errors.New("Excel文件中没有工作表")
	}

	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, fmt.Errorf("无法读取工作表: %v", err)
	}

	if len(rows) < 2 {
		return nil, errors.New("Excel文件中没有数据")
	}

	result := &ImportResult{
		Total:  len(rows) - 1,
		Errors: []string{},
	}

	// 预先获取所有已存在的编码，避免逐条查询
	existingCodes, err := s.productRepo.GetAllCodes(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取已有编码失败: %v", err)
	}

	// 用于检测本次导入中的重复编码
	importCodes := make(map[string]int)

	// 收集有效的产品数据
	var validProducts []*model.Product

	// Skip header row
	for i, row := range rows[1:] {
		rowNum := i + 2
		if len(row) < 4 {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("第%d行: 数据不完整", rowNum))
			continue
		}

		code := strings.TrimSpace(getCell(row, 0))
		name := strings.TrimSpace(getCell(row, 1))
		spec := strings.TrimSpace(getCell(row, 2))
		unit := strings.TrimSpace(getCell(row, 3))
		barcode := strings.TrimSpace(getCell(row, 4))
		version := strings.TrimSpace(getCell(row, 5))
		description := strings.TrimSpace(getCell(row, 6))

		if code == "" {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("第%d行: 成品编码不能为空", rowNum))
			continue
		}
		if name == "" {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("第%d行: 成品名称不能为空", rowNum))
			continue
		}
		if unit == "" {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("第%d行: 单位不能为空", rowNum))
			continue
		}

		// 检查数据库中是否已存在
		if existingCodes[code] {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("第%d行: 成品编码 %s 已存在", rowNum, code))
			continue
		}

		// 检查本次导入中是否有重复
		if prevRow, exists := importCodes[code]; exists {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("第%d行: 成品编码 %s 与第%d行重复", rowNum, code, prevRow))
			continue
		}
		importCodes[code] = rowNum

		product := &model.Product{
			Code:        code,
			Name:        name,
			Spec:        spec,
			Unit:        unit,
			Barcode:     barcode,
			Version:     version,
			Description: description,
			Status:      model.ProductStatusEnabled,
		}

		// Parse optional numeric fields
		if shelfLifeDays := parseIntPtr(getCell(row, 7)); shelfLifeDays != nil {
			product.ShelfLifeDays = shelfLifeDays
		}
		if warningDays := parseIntPtr(getCell(row, 8)); warningDays != nil {
			product.WarningDays = warningDays
		}
		if minStock := parseIntPtr(getCell(row, 9)); minStock != nil {
			product.MinStock = minStock
		}
		if maxStock := parseIntPtr(getCell(row, 10)); maxStock != nil {
			product.MaxStock = maxStock
		}

		validProducts = append(validProducts, product)
	}

	// 批量插入有效的产品
	if len(validProducts) > 0 {
		if err := s.productRepo.BatchCreate(ctx, validProducts); err != nil {
			return nil, fmt.Errorf("批量创建失败: %v", err)
		}
		result.Success = len(validProducts)
	}

	return result, nil
}

// getCell safely gets cell value from row
func getCell(row []string, index int) string {
	if index < len(row) {
		return row[index]
	}
	return ""
}

// parseIntPtr parses string to int pointer
func parseIntPtr(s string) *int {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	if v, err := strconv.Atoi(s); err == nil {
		return &v
	}
	return nil
}

// BatchUpdate updates products from Excel file by product code
func (s *ProductService) BatchUpdate(ctx context.Context, reader io.Reader) (*ImportResult, error) {
	f, err := excelize.OpenReader(reader)
	if err != nil {
		return nil, fmt.Errorf("无法读取Excel文件: %v", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, errors.New("Excel文件中没有工作表")
	}

	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, fmt.Errorf("无法读取工作表: %v", err)
	}

	if len(rows) < 2 {
		return nil, errors.New("Excel文件中没有数据")
	}

	result := &ImportResult{
		Total:  len(rows) - 1,
		Errors: []string{},
	}

	// 预先获取所有产品，建立编码到产品的映射
	productMap, err := s.productRepo.GetAllByCodeMap(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取产品数据失败: %v", err)
	}

	// 收集需要更新的产品
	var productsToUpdate []*model.Product

	// Skip header row
	for i, row := range rows[1:] {
		rowNum := i + 2
		if len(row) < 1 {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("第%d行: 数据不完整", rowNum))
			continue
		}

		code := strings.TrimSpace(getCell(row, 0))
		if code == "" {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("第%d行: 成品编码不能为空", rowNum))
			continue
		}

		// 查找产品
		product, exists := productMap[code]
		if !exists {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("第%d行: 成品编码 %s 不存在", rowNum, code))
			continue
		}

		// 更新字段（只更新非空字段）
		if name := strings.TrimSpace(getCell(row, 1)); name != "" {
			product.Name = name
		}
		if spec := strings.TrimSpace(getCell(row, 2)); spec != "" {
			product.Spec = spec
		}
		if unit := strings.TrimSpace(getCell(row, 3)); unit != "" {
			product.Unit = unit
		}
		if barcode := strings.TrimSpace(getCell(row, 4)); barcode != "" {
			product.Barcode = barcode
		}
		if version := strings.TrimSpace(getCell(row, 5)); version != "" {
			product.Version = version
		}
		if description := strings.TrimSpace(getCell(row, 6)); description != "" {
			product.Description = description
		}
		if shelfLifeDays := parseIntPtr(getCell(row, 7)); shelfLifeDays != nil {
			product.ShelfLifeDays = shelfLifeDays
		}
		if warningDays := parseIntPtr(getCell(row, 8)); warningDays != nil {
			product.WarningDays = warningDays
		}
		if minStock := parseIntPtr(getCell(row, 9)); minStock != nil {
			product.MinStock = minStock
		}
		if maxStock := parseIntPtr(getCell(row, 10)); maxStock != nil {
			product.MaxStock = maxStock
		}

		productsToUpdate = append(productsToUpdate, product)
	}

	// 批量更新产品
	if len(productsToUpdate) > 0 {
		if err := s.productRepo.BatchUpdate(ctx, productsToUpdate); err != nil {
			return nil, fmt.Errorf("批量更新失败: %v", err)
		}
		result.Success = len(productsToUpdate)
	}

	return result, nil
}
