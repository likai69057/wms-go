package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"wms/internal/model"
	"wms/internal/pkg/database"
)

// BoxCodeRepository handles box code data access
type BoxCodeRepository struct {
	db *gorm.DB
}

// NewBoxCodeRepository creates a new BoxCodeRepository
func NewBoxCodeRepository() *BoxCodeRepository {
	return &BoxCodeRepository{
		db: database.GetDB(),
	}
}

// getDB returns the database instance, refreshing if needed
func (r *BoxCodeRepository) getDB() *gorm.DB {
	if r.db == nil {
		r.db = database.GetDB()
	}
	return r.db
}

// Create creates a new box code
func (r *BoxCodeRepository) Create(ctx context.Context, boxCode *model.BoxCode) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(boxCode).Error
}

// BatchCreate creates multiple box codes in a single transaction
func (r *BoxCodeRepository) BatchCreate(ctx context.Context, boxCodes []model.BoxCode) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Create(&boxCodes).Error
}

// FindByID finds a box code by ID
func (r *BoxCodeRepository) FindByID(ctx context.Context, id uint64) (*model.BoxCode, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var boxCode model.BoxCode
	err := db.WithContext(ctx).First(&boxCode, id).Error
	if err != nil {
		return nil, err
	}
	return &boxCode, nil
}

// FindByCode finds a box code by its code string
func (r *BoxCodeRepository) FindByCode(ctx context.Context, code string) (*model.BoxCode, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var boxCode model.BoxCode
	err := db.WithContext(ctx).Where("code = ?", code).First(&boxCode).Error
	if err != nil {
		return nil, err
	}
	return &boxCode, nil
}

// ExistsByCode checks if a box code already exists
func (r *BoxCodeRepository) ExistsByCode(ctx context.Context, code string) (bool, error) {
	db := r.getDB()
	if db == nil {
		return false, ErrDatabaseNotConnected
	}
	var count int64
	err := db.WithContext(ctx).Model(&model.BoxCode{}).Where("code = ?", code).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// Update updates a box code
func (r *BoxCodeRepository) Update(ctx context.Context, boxCode *model.BoxCode) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Save(boxCode).Error
}

// FindByInboundOrderID finds all box codes for an inbound order
func (r *BoxCodeRepository) FindByInboundOrderID(ctx context.Context, inboundOrderID uint64) ([]model.BoxCode, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var boxCodes []model.BoxCode
	err := db.WithContext(ctx).Where("inbound_order_id = ?", inboundOrderID).Find(&boxCodes).Error
	if err != nil {
		return nil, err
	}
	return boxCodes, nil
}

// GetMaxSequenceForBatch gets the maximum sequence number for a product and batch
// This is used to generate unique box codes
func (r *BoxCodeRepository) GetMaxSequenceForBatch(ctx context.Context, productCode string, batchNo string) (int, error) {
	db := r.getDB()
	if db == nil {
		return 0, ErrDatabaseNotConnected
	}

	// Box code format: {productCode}-{batchNo}-{sequence}
	// We need to find the max sequence for this product and batch
	prefix := fmt.Sprintf("%s-%s-", productCode, batchNo)

	var maxCode string
	err := db.WithContext(ctx).Model(&model.BoxCode{}).
		Where("code LIKE ?", prefix+"%").
		Order("code DESC").
		Limit(1).
		Pluck("code", &maxCode).Error
	if err != nil {
		return 0, err
	}

	if maxCode == "" {
		return 0, nil
	}

	// Extract sequence from the code
	var seq int
	// The code format is: productCode-batchNo-sequence (4 digits)
	// We need to extract the last 4 characters
	if len(maxCode) >= 4 {
		seqStr := maxCode[len(maxCode)-4:]
		fmt.Sscanf(seqStr, "%d", &seq)
	}

	return seq, nil
}

// CountByInboundOrderID counts box codes for an inbound order
func (r *BoxCodeRepository) CountByInboundOrderID(ctx context.Context, inboundOrderID uint64) (int64, error) {
	db := r.getDB()
	if db == nil {
		return 0, ErrDatabaseNotConnected
	}
	var count int64
	err := db.WithContext(ctx).Model(&model.BoxCode{}).
		Where("inbound_order_id = ?", inboundOrderID).
		Count(&count).Error
	return count, err
}

// BoxCodeListQuery represents the query parameters for box code list
type BoxCodeListQuery struct {
	ProductID      *uint64
	BatchNo        string
	LocationID     *uint64
	InboundOrderID *uint64
	Status         string
	QualityStatus  string
	IsFrozen       *int8
	Page           int
	PageSize       int
}

// List returns a paginated list of box codes
func (r *BoxCodeRepository) List(ctx context.Context, query *BoxCodeListQuery) ([]model.BoxCode, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var boxCodes []model.BoxCode
	var total int64

	tx := db.WithContext(ctx).Model(&model.BoxCode{})

	// Apply filters
	if query.ProductID != nil {
		tx = tx.Where("product_id = ?", *query.ProductID)
	}
	if query.BatchNo != "" {
		tx = tx.Where("batch_no = ?", query.BatchNo)
	}
	if query.LocationID != nil {
		tx = tx.Where("location_id = ?", *query.LocationID)
	}
	if query.InboundOrderID != nil {
		tx = tx.Where("inbound_order_id = ?", *query.InboundOrderID)
	}
	if query.Status != "" {
		tx = tx.Where("status = ?", query.Status)
	}
	if query.QualityStatus != "" {
		tx = tx.Where("quality_status = ?", query.QualityStatus)
	}
	if query.IsFrozen != nil {
		tx = tx.Where("is_frozen = ?", *query.IsFrozen)
	}

	// Count total
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	offset := (query.Page - 1) * query.PageSize
	if err := tx.Offset(offset).Limit(query.PageSize).Order("id DESC").Find(&boxCodes).Error; err != nil {
		return nil, 0, err
	}

	return boxCodes, total, nil
}

// GetTodaySequenceCount gets the count of box codes created today for a product
func (r *BoxCodeRepository) GetTodaySequenceCount(ctx context.Context, productCode string, batchNo string) (int, error) {
	db := r.getDB()
	if db == nil {
		return 0, ErrDatabaseNotConnected
	}

	prefix := fmt.Sprintf("%s-%s-", productCode, batchNo)
	today := time.Now().Format("2006-01-02")

	var count int64
	err := db.WithContext(ctx).Model(&model.BoxCode{}).
		Where("code LIKE ?", prefix+"%").
		Where("DATE(created_at) = ?", today).
		Count(&count).Error
	if err != nil {
		return 0, err
	}

	return int(count), nil
}

// PreAllocatedBoxCodeListQuery represents the query parameters for pre-allocated box code list
type PreAllocatedBoxCodeListQuery struct {
	SalesOrderID     *uint64
	SalesOrderItemID *uint64
	ProductID        *uint64
	Status           string
	Page             int
	PageSize         int
}

// ListPreAllocated returns a paginated list of pre-allocated box codes
func (r *BoxCodeRepository) ListPreAllocated(ctx context.Context, query *PreAllocatedBoxCodeListQuery) ([]model.BoxCode, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var boxCodes []model.BoxCode
	var total int64

	tx := db.WithContext(ctx).Model(&model.BoxCode{}).Where("is_pre_allocated = ?", 1)

	// Apply filters
	if query.SalesOrderID != nil {
		tx = tx.Where("sales_order_id = ?", *query.SalesOrderID)
	}
	if query.SalesOrderItemID != nil {
		tx = tx.Where("sales_order_item_id = ?", *query.SalesOrderItemID)
	}
	if query.ProductID != nil {
		tx = tx.Where("product_id = ?", *query.ProductID)
	}
	if query.Status != "" {
		tx = tx.Where("status = ?", query.Status)
	}

	// Count total
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	offset := (query.Page - 1) * query.PageSize
	if err := tx.Offset(offset).Limit(query.PageSize).Order("id DESC").Find(&boxCodes).Error; err != nil {
		return nil, 0, err
	}

	return boxCodes, total, nil
}

// CancelPreAllocation cancels the pre-allocation status of a box code
func (r *BoxCodeRepository) CancelPreAllocation(ctx context.Context, code string) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}

	return db.WithContext(ctx).Model(&model.BoxCode{}).
		Where("code = ?", code).
		Updates(map[string]interface{}{
			"is_pre_allocated":    0,
			"sales_order_id":      nil,
			"sales_order_item_id": nil,
		}).Error
}

// GetAvailableBatchNumbers returns distinct batch numbers for a product that have available stock
func (r *BoxCodeRepository) GetAvailableBatchNumbers(ctx context.Context, productID uint64) ([]string, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	var batchNumbers []string
	err := db.WithContext(ctx).Model(&model.BoxCode{}).
		Select("DISTINCT batch_no").
		Where("product_id = ?", productID).
		Where("status = ?", model.BoxCodeStatusOnShelf).
		Where("is_frozen = ?", 0).
		Where("quality_status = ?", model.QualityStatusGood).
		Where("quantity > 0").
		Where("(expiry_date IS NULL OR expiry_date > ?)", time.Now()).
		Order("batch_no ASC").
		Pluck("batch_no", &batchNumbers).Error
	if err != nil {
		return nil, err
	}

	return batchNumbers, nil
}

// GetAvailableStockByProductID returns the total available stock quantity for a product
// Available stock = on_shelf, not frozen, good quality, not expired
func (r *BoxCodeRepository) GetAvailableStockByProductID(ctx context.Context, productID uint64) (int, error) {
	db := r.getDB()
	if db == nil {
		return 0, ErrDatabaseNotConnected
	}

	var totalQuantity int
	err := db.WithContext(ctx).Model(&model.BoxCode{}).
		Select("COALESCE(SUM(quantity), 0)").
		Where("product_id = ?", productID).
		Where("status = ?", model.BoxCodeStatusOnShelf).
		Where("is_frozen = ?", 0).
		Where("quality_status = ?", model.QualityStatusGood).
		Where("quantity > 0").
		Where("(expiry_date IS NULL OR expiry_date > ?)", time.Now()).
		Scan(&totalQuantity).Error
	if err != nil {
		return 0, err
	}

	return totalQuantity, nil
}

// GetLatestPreAllocatedBatch returns the latest batch of pre-allocated box codes
// based on the most recent created_at timestamp for pending_inbound status
// Only returns box codes created by the specified user
func (r *BoxCodeRepository) GetLatestPreAllocatedBatch(ctx context.Context, userID uint64) ([]model.BoxCode, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	// First, find the latest created_at for pending_inbound pre-allocated box codes created by this user
	var latestCreatedAt time.Time
	err := db.WithContext(ctx).Model(&model.BoxCode{}).
		Select("created_at").
		Where("is_pre_allocated = ?", 1).
		Where("status = ?", model.BoxCodeStatusPendingInbound).
		Where("created_by = ?", userID).
		Order("created_at DESC").
		Limit(1).
		Scan(&latestCreatedAt).Error
	if err != nil {
		return nil, err
	}

	if latestCreatedAt.IsZero() {
		return []model.BoxCode{}, nil
	}

	// Then, get all box codes with the same created_at (same batch) created by this user
	// We use a time window of 1 second to account for slight variations
	var boxCodes []model.BoxCode
	err = db.WithContext(ctx).
		Where("is_pre_allocated = ?", 1).
		Where("status = ?", model.BoxCodeStatusPendingInbound).
		Where("created_by = ?", userID).
		Where("created_at >= ? AND created_at <= ?",
			latestCreatedAt.Add(-time.Second),
			latestCreatedAt.Add(time.Second)).
		Order("id ASC").
		Find(&boxCodes).Error
	if err != nil {
		return nil, err
	}

	return boxCodes, nil
}

// GetGeneralPoolQuantity gets the total quantity in the general inventory pool for a product
// General pool = on_shelf status, not pre-allocated, not frozen, good quality, not expired
// This is the inventory available for reservation by sales orders
func (r *BoxCodeRepository) GetGeneralPoolQuantity(ctx context.Context, productID uint64) (int, error) {
	db := r.getDB()
	if db == nil {
		return 0, ErrDatabaseNotConnected
	}
	return r.getGeneralPoolQuantityInternal(ctx, db, productID)
}

// GetGeneralPoolQuantityWithLock gets the general pool quantity with row-level locking
// Used for concurrent inventory reservation operations to prevent over-allocation
func (r *BoxCodeRepository) GetGeneralPoolQuantityWithLock(ctx context.Context, tx *gorm.DB, productID uint64) (int, error) {
	// Use SELECT FOR UPDATE to lock the rows being read
	// This prevents other transactions from modifying these rows until this transaction completes
	var totalQuantity int
	err := tx.WithContext(ctx).Model(&model.BoxCode{}).
		Select("COALESCE(SUM(quantity), 0)").
		Where("product_id = ?", productID).
		Where("status = ?", model.BoxCodeStatusOnShelf).
		Where("is_pre_allocated = ?", 0).
		Where("is_frozen = ?", 0).
		Where("quality_status = ?", model.QualityStatusGood).
		Where("quantity > 0").
		Where("(expiry_date IS NULL OR expiry_date > ?)", time.Now()).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Scan(&totalQuantity).Error
	if err != nil {
		return 0, err
	}
	return totalQuantity, nil
}

// getGeneralPoolQuantityInternal is the internal implementation for getting general pool quantity
func (r *BoxCodeRepository) getGeneralPoolQuantityInternal(ctx context.Context, db *gorm.DB, productID uint64) (int, error) {
	var totalQuantity int
	err := db.WithContext(ctx).Model(&model.BoxCode{}).
		Select("COALESCE(SUM(quantity), 0)").
		Where("product_id = ?", productID).
		Where("status = ?", model.BoxCodeStatusOnShelf).
		Where("is_pre_allocated = ?", 0).
		Where("is_frozen = ?", 0).
		Where("quality_status = ?", model.QualityStatusGood).
		Where("quantity > 0").
		Where("(expiry_date IS NULL OR expiry_date > ?)", time.Now()).
		Scan(&totalQuantity).Error
	if err != nil {
		return 0, err
	}
	return totalQuantity, nil
}

// GetPreAllocatedQuantityByItemID gets the total pre-allocated quantity for a specific sales order item
// Pre-allocated = on_shelf status, is_pre_allocated = 1, bound to specific sales_order_item_id
func (r *BoxCodeRepository) GetPreAllocatedQuantityByItemID(ctx context.Context, salesOrderItemID uint64) (int, error) {
	db := r.getDB()
	if db == nil {
		return 0, ErrDatabaseNotConnected
	}
	var totalQuantity int
	err := db.WithContext(ctx).Model(&model.BoxCode{}).
		Select("COALESCE(SUM(quantity), 0)").
		Where("sales_order_item_id = ?", salesOrderItemID).
		Where("status = ?", model.BoxCodeStatusOnShelf).
		Where("is_pre_allocated = ?", 1).
		Where("is_frozen = ?", 0).
		Where("quality_status = ?", model.QualityStatusGood).
		Where("quantity > 0").
		Where("(expiry_date IS NULL OR expiry_date > ?)", time.Now()).
		Scan(&totalQuantity).Error
	if err != nil {
		return 0, err
	}
	return totalQuantity, nil
}

// BatchGetPreAllocatedQuantityByItemIDs gets pre-allocated quantities for multiple sales order items
func (r *BoxCodeRepository) BatchGetPreAllocatedQuantityByItemIDs(ctx context.Context, salesOrderItemIDs []uint64) (map[uint64]int, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	if len(salesOrderItemIDs) == 0 {
		return make(map[uint64]int), nil
	}

	type result struct {
		SalesOrderItemID uint64 `gorm:"column:sales_order_item_id"`
		TotalQuantity    int    `gorm:"column:total_quantity"`
	}

	var results []result
	err := db.WithContext(ctx).Model(&model.BoxCode{}).
		Select("sales_order_item_id, COALESCE(SUM(quantity), 0) as total_quantity").
		Where("sales_order_item_id IN ?", salesOrderItemIDs).
		Where("status = ?", model.BoxCodeStatusOnShelf).
		Where("is_pre_allocated = ?", 1).
		Where("is_frozen = ?", 0).
		Where("quality_status = ?", model.QualityStatusGood).
		Where("quantity > 0").
		Where("(expiry_date IS NULL OR expiry_date > ?)", time.Now()).
		Group("sales_order_item_id").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}

	resultMap := make(map[uint64]int)
	for _, r := range results {
		resultMap[r.SalesOrderItemID] = r.TotalQuantity
	}
	return resultMap, nil
}

// ==================== 库存管理模块扩展方法 ====================

// StockQueryRequest 库存查询请求参数
type StockQueryRequest struct {
	ProductCode      string
	ProductName      string
	WarehouseID      *uint64
	LocationID       *uint64
	BatchNo          string
	QualityStatus    string
	Status           string
	IsFrozen         *int8
	IncludeZeroStock bool // 是否包含库存为0的产品
	Page             int
	PageSize         int
}

// StockSummary 库存汇总信息
type StockSummary struct {
	ProductID       uint64 `json:"productId"`
	ProductCode     string `json:"productCode"`
	ProductName     string `json:"productName"`
	TotalQty        int    `json:"totalQty"`
	AvailableQty    int    `json:"availableQty"`
	FrozenQty       int    `json:"frozenQty"`
	PreAllocatedQty int    `json:"preAllocatedQty"`
}

// StockTotalSummary 库存总汇总
type StockTotalSummary struct {
	TotalQty        int `json:"totalQty"`
	AvailableQty    int `json:"availableQty"`
	FrozenQty       int `json:"frozenQty"`
	PreAllocatedQty int `json:"preAllocatedQty"`
}

// QueryStock 多维度查询库存
func (r *BoxCodeRepository) QueryStock(ctx context.Context, req *StockQueryRequest) ([]StockSummary, int64, *StockTotalSummary, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, nil, ErrDatabaseNotConnected
	}

	// 判断是否有箱码相关的筛选条件
	hasBoxCodeFilter := req.WarehouseID != nil || req.LocationID != nil || req.BatchNo != "" ||
		req.QualityStatus != "" || req.Status != "" || req.IsFrozen != nil

	// 构建基础查询 - 以 products 表为主表
	var tx *gorm.DB

	if hasBoxCodeFilter {
		// 有箱码筛选条件时，使用 INNER JOIN
		tx = db.WithContext(ctx).Table("products").
			Select(`
				products.id as product_id,
				products.code as product_code,
				products.name as product_name,
				COALESCE(SUM(box_codes.quantity), 0) as total_qty,
				COALESCE(SUM(CASE WHEN box_codes.status = 'on_shelf' AND box_codes.is_frozen = 0 AND box_codes.quality_status = 'good' AND box_codes.is_pre_allocated = 0 AND (box_codes.expiry_date IS NULL OR box_codes.expiry_date > NOW()) THEN box_codes.quantity ELSE 0 END), 0) as available_qty,
				COALESCE(SUM(CASE WHEN box_codes.is_frozen = 1 THEN box_codes.quantity ELSE 0 END), 0) as frozen_qty,
				COALESCE(SUM(CASE WHEN box_codes.is_pre_allocated = 1 THEN box_codes.quantity ELSE 0 END), 0) as pre_allocated_qty
			`).
			Joins("INNER JOIN box_codes ON box_codes.product_id = products.id AND box_codes.deleted_at IS NULL AND box_codes.status IN ?", []string{model.BoxCodeStatusOnShelf, model.BoxCodeStatusPendingPutaway}).
			Where("products.deleted_at IS NULL")
	} else {
		// 无箱码筛选条件时，使用 LEFT JOIN 显示所有产品
		tx = db.WithContext(ctx).Table("products").
			Select(`
				products.id as product_id,
				products.code as product_code,
				products.name as product_name,
				COALESCE(SUM(box_codes.quantity), 0) as total_qty,
				COALESCE(SUM(CASE WHEN box_codes.status = 'on_shelf' AND box_codes.is_frozen = 0 AND box_codes.quality_status = 'good' AND box_codes.is_pre_allocated = 0 AND (box_codes.expiry_date IS NULL OR box_codes.expiry_date > NOW()) THEN box_codes.quantity ELSE 0 END), 0) as available_qty,
				COALESCE(SUM(CASE WHEN box_codes.is_frozen = 1 THEN box_codes.quantity ELSE 0 END), 0) as frozen_qty,
				COALESCE(SUM(CASE WHEN box_codes.is_pre_allocated = 1 THEN box_codes.quantity ELSE 0 END), 0) as pre_allocated_qty
			`).
			Joins("LEFT JOIN box_codes ON box_codes.product_id = products.id AND box_codes.deleted_at IS NULL AND box_codes.status IN ?", []string{model.BoxCodeStatusOnShelf, model.BoxCodeStatusPendingPutaway}).
			Where("products.deleted_at IS NULL")
	}

	// 应用产品筛选条件
	if req.ProductCode != "" {
		tx = tx.Where("products.code LIKE ?", "%"+req.ProductCode+"%")
	}
	if req.ProductName != "" {
		tx = tx.Where("products.name LIKE ?", "%"+req.ProductName+"%")
	}

	// 应用箱码筛选条件（仅在有箱码筛选时生效）
	if hasBoxCodeFilter {
		if req.WarehouseID != nil {
			tx = tx.Joins("JOIN locations ON locations.id = box_codes.location_id").
				Where("locations.warehouse_id = ?", *req.WarehouseID)
		}
		if req.LocationID != nil {
			tx = tx.Where("box_codes.location_id = ?", *req.LocationID)
		}
		if req.BatchNo != "" {
			tx = tx.Where("box_codes.batch_no = ?", req.BatchNo)
		}
		if req.QualityStatus != "" {
			tx = tx.Where("box_codes.quality_status = ?", req.QualityStatus)
		}
		if req.Status != "" {
			tx = tx.Where("box_codes.status = ?", req.Status)
		}
		if req.IsFrozen != nil {
			tx = tx.Where("box_codes.is_frozen = ?", *req.IsFrozen)
		}
	}

	// 分组
	tx = tx.Group("products.id, products.code, products.name")

	// 如果不包含零库存，添加 HAVING 条件
	if !req.IncludeZeroStock {
		tx = tx.Having("COALESCE(SUM(box_codes.quantity), 0) > 0")
	}

	// 统计总数
	var total int64
	countTx := db.WithContext(ctx).Table("(?) as subquery", tx).Count(&total)
	if countTx.Error != nil {
		return nil, 0, nil, countTx.Error
	}

	// 查询全局汇总（符合筛选条件的所有产品的汇总）
	var globalSummary StockTotalSummary
	summaryTx := db.WithContext(ctx).Table("(?) as subquery", tx).
		Select(`
			COALESCE(SUM(total_qty), 0) as total_qty,
			COALESCE(SUM(available_qty), 0) as available_qty,
			COALESCE(SUM(frozen_qty), 0) as frozen_qty,
			COALESCE(SUM(pre_allocated_qty), 0) as pre_allocated_qty
		`).Scan(&globalSummary)
	if summaryTx.Error != nil {
		return nil, 0, nil, summaryTx.Error
	}

	// 分页查询
	var summaries []StockSummary
	offset := (req.Page - 1) * req.PageSize
	// 排序：优先显示有库存的产品，然后按产品编码排序
	if err := tx.Offset(offset).Limit(req.PageSize).Order("total_qty DESC, products.code ASC").Scan(&summaries).Error; err != nil {
		return nil, 0, nil, err
	}

	return summaries, total, &globalSummary, nil
}

// LocationStock 库位库存信息
type LocationStock struct {
	LocationID   uint64 `json:"locationId"`
	LocationCode string `json:"locationCode"`
	Quantity     int    `json:"quantity"`
}

// GetLocationDistribution 获取产品的库位分布
func (r *BoxCodeRepository) GetLocationDistribution(ctx context.Context, productIDs []uint64) (map[uint64][]LocationStock, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}

	if len(productIDs) == 0 {
		return make(map[uint64][]LocationStock), nil
	}

	var results []struct {
		ProductID    uint64 `gorm:"column:product_id"`
		LocationID   uint64 `gorm:"column:location_id"`
		LocationCode string `gorm:"column:location_code"`
		Quantity     int    `gorm:"column:quantity"`
	}

	err := db.WithContext(ctx).Table("box_codes").
		Select(`
			box_codes.product_id,
			box_codes.location_id,
			locations.code as location_code,
			COALESCE(SUM(box_codes.quantity), 0) as quantity
		`).
		Joins("JOIN locations ON locations.id = box_codes.location_id").
		Where("box_codes.product_id IN ?", productIDs).
		Where("box_codes.deleted_at IS NULL").
		Where("box_codes.status IN ?", []string{model.BoxCodeStatusOnShelf, model.BoxCodeStatusPendingPutaway}).
		Where("box_codes.location_id IS NOT NULL").
		Group("box_codes.product_id, box_codes.location_id, locations.code").
		Order("locations.code ASC").
		Scan(&results).Error

	if err != nil {
		return nil, err
	}

	// 按产品ID分组
	distribution := make(map[uint64][]LocationStock)
	for _, r := range results {
		distribution[r.ProductID] = append(distribution[r.ProductID], LocationStock{
			LocationID:   r.LocationID,
			LocationCode: r.LocationCode,
			Quantity:     r.Quantity,
		})
	}

	return distribution, nil
}

// ExpiryQueryRequest 效期查询请求参数
type ExpiryQueryRequest struct {
	WarningDays int // 临期天数
	MinDays     int // 最小天数
	MaxDays     int // 最大天数
	ProductID   *uint64
	WarehouseID *uint64
	Page        int
	PageSize    int
}

// GetExpiryWarning 查询临期成品列表
func (r *BoxCodeRepository) GetExpiryWarning(ctx context.Context, req *ExpiryQueryRequest) ([]model.BoxCode, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	now := time.Now()
	warningDate := now.AddDate(0, 0, req.WarningDays)

	tx := db.WithContext(ctx).Model(&model.BoxCode{}).
		Where("status = ?", model.BoxCodeStatusOnShelf).
		Where("expiry_date IS NOT NULL").
		Where("expiry_date > ?", now).
		Where("expiry_date <= ?", warningDate)

	// 按天数范围筛选
	if req.MinDays > 0 {
		minDate := now.AddDate(0, 0, req.MinDays)
		tx = tx.Where("expiry_date >= ?", minDate)
	}
	if req.MaxDays > 0 {
		maxDate := now.AddDate(0, 0, req.MaxDays)
		tx = tx.Where("expiry_date <= ?", maxDate)
	}

	if req.ProductID != nil {
		tx = tx.Where("product_id = ?", *req.ProductID)
	}
	if req.WarehouseID != nil {
		tx = tx.Joins("JOIN locations ON locations.id = box_codes.location_id").
			Where("locations.warehouse_id = ?", *req.WarehouseID)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var boxCodes []model.BoxCode
	offset := (req.Page - 1) * req.PageSize
	if err := tx.Offset(offset).Limit(req.PageSize).Order("expiry_date ASC").Find(&boxCodes).Error; err != nil {
		return nil, 0, err
	}

	return boxCodes, total, nil
}

// GetExpiredList 查询已过期成品列表
func (r *BoxCodeRepository) GetExpiredList(ctx context.Context, req *ExpiryQueryRequest) ([]model.BoxCode, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	now := time.Now()

	tx := db.WithContext(ctx).Model(&model.BoxCode{}).
		Where("status = ?", model.BoxCodeStatusOnShelf).
		Where("expiry_date IS NOT NULL").
		Where("expiry_date <= ?", now)

	if req.ProductID != nil {
		tx = tx.Where("product_id = ?", *req.ProductID)
	}
	if req.WarehouseID != nil {
		tx = tx.Joins("JOIN locations ON locations.id = box_codes.location_id").
			Where("locations.warehouse_id = ?", *req.WarehouseID)
	}

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var boxCodes []model.BoxCode
	offset := (req.Page - 1) * req.PageSize
	if err := tx.Offset(offset).Limit(req.PageSize).Order("expiry_date ASC").Find(&boxCodes).Error; err != nil {
		return nil, 0, err
	}

	return boxCodes, total, nil
}

// UpdateFrozenStatus 更新箱码冻结状态
func (r *BoxCodeRepository) UpdateFrozenStatus(ctx context.Context, codes []string, isFrozen int8) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Model(&model.BoxCode{}).
		Where("code IN ?", codes).
		Update("is_frozen", isFrozen).Error
}

// UpdateQualityStatus 更新箱码质量状态
func (r *BoxCodeRepository) UpdateQualityStatus(ctx context.Context, codes []string, qualityStatus string) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Model(&model.BoxCode{}).
		Where("code IN ?", codes).
		Update("quality_status", qualityStatus).Error
}

// SplitBoxCode 拆箱操作 - 创建新箱码并更新原箱码
func (r *BoxCodeRepository) SplitBoxCode(ctx context.Context, tx *gorm.DB, originalCode string, newBoxCode *model.BoxCode, remainingQty int) error {
	if tx == nil {
		tx = r.getDB()
	}
	if tx == nil {
		return ErrDatabaseNotConnected
	}

	// 创建新箱码
	if err := tx.WithContext(ctx).Create(newBoxCode).Error; err != nil {
		return err
	}

	// 更新原箱码数量和状态
	updates := map[string]interface{}{
		"quantity": remainingQty,
	}
	if remainingQty == 0 {
		updates["status"] = model.BoxCodeStatusSplit
	}

	return tx.WithContext(ctx).Model(&model.BoxCode{}).
		Where("code = ?", originalCode).
		Updates(updates).Error
}

// FindByCodes 根据多个箱码查询
func (r *BoxCodeRepository) FindByCodes(ctx context.Context, codes []string) ([]model.BoxCode, error) {
	db := r.getDB()
	if db == nil {
		return nil, ErrDatabaseNotConnected
	}
	var boxCodes []model.BoxCode
	err := db.WithContext(ctx).Where("code IN ?", codes).Find(&boxCodes).Error
	if err != nil {
		return nil, err
	}
	return boxCodes, nil
}

// GetBoxCodesByLocationID 根据库位ID查询箱码列表
func (r *BoxCodeRepository) GetBoxCodesByLocationID(ctx context.Context, locationID uint64, page, pageSize int) ([]model.BoxCode, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var boxCodes []model.BoxCode
	var total int64

	tx := db.WithContext(ctx).Model(&model.BoxCode{}).
		Where("location_id = ?", locationID).
		Where("status = ?", model.BoxCodeStatusOnShelf)

	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := tx.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&boxCodes).Error; err != nil {
		return nil, 0, err
	}

	return boxCodes, total, nil
}

// GetBoxCodesByProductID 根据产品ID查询箱码列表
func (r *BoxCodeRepository) GetBoxCodesByProductID(ctx context.Context, productID uint64, page, pageSize int) ([]model.BoxCode, int64, error) {
	db := r.getDB()
	if db == nil {
		return nil, 0, ErrDatabaseNotConnected
	}

	var boxCodes []model.BoxCode
	var total int64

	tx := db.WithContext(ctx).Model(&model.BoxCode{}).
		Where("product_id = ?", productID).
		Where("status IN ?", []string{model.BoxCodeStatusOnShelf, model.BoxCodeStatusPendingPutaway})

	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := tx.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&boxCodes).Error; err != nil {
		return nil, 0, err
	}

	return boxCodes, total, nil
}

// GetSplitSequence 获取拆箱序号
func (r *BoxCodeRepository) GetSplitSequence(ctx context.Context, parentCode string) (int, error) {
	db := r.getDB()
	if db == nil {
		return 0, ErrDatabaseNotConnected
	}

	var count int64
	err := db.WithContext(ctx).Model(&model.BoxCode{}).
		Where("parent_box_code = ?", parentCode).
		Count(&count).Error
	if err != nil {
		return 0, err
	}

	return int(count) + 1, nil
}

// UpdateStatusToScrapped 更新箱码状态为已报损
func (r *BoxCodeRepository) UpdateStatusToScrapped(ctx context.Context, codes []string) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Model(&model.BoxCode{}).
		Where("code IN ?", codes).
		Update("status", model.BoxCodeStatusScrapped).Error
}

// UpdateLocationID 更新箱码库位
func (r *BoxCodeRepository) UpdateLocationID(ctx context.Context, codes []string, locationID uint64) error {
	db := r.getDB()
	if db == nil {
		return ErrDatabaseNotConnected
	}
	return db.WithContext(ctx).Model(&model.BoxCode{}).
		Where("code IN ?", codes).
		Update("location_id", locationID).Error
}
