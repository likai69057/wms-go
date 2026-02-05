package model

import (
	"time"
)

// BoxCodeStatus constants
const (
	BoxCodeStatusPendingInbound = "pending_inbound" // 待入库（快速打印后，未上架）
	BoxCodeStatusPendingPutaway = "pending_putaway" // 待上架（入库单已确认，未上架）
	BoxCodeStatusOnShelf        = "on_shelf"        // 已上架
	BoxCodeStatusPicked         = "picked"          // 已出库
	BoxCodeStatusScrapped       = "scrapped"        // 已报损
	BoxCodeStatusSplit          = "split"           // 已拆完
)

// InboundMode constants
const (
	InboundModePreCreated = "pre_created" // 预生成（先创建入库单）
	InboundModeQuickPrint = "quick_print" // 快速打印（车间直接打印标签）
)

// QualityStatus constants
const (
	QualityStatusGood         = "good"          // 良品
	QualityStatusDefective    = "defective"     // 次品
	QualityStatusPendingCheck = "pending_check" // 待检
)

// BoxCode represents a box code in the warehouse system
type BoxCode struct {
	BaseModel
	Code             string     `gorm:"column:code;type:varchar(100);not null;uniqueIndex" json:"code"`
	ProductID        uint64     `gorm:"column:product_id;not null" json:"productId"`
	BatchNo          string     `gorm:"column:batch_no;type:varchar(50);not null" json:"batchNo"`
	Quantity         int        `gorm:"column:quantity;not null" json:"quantity"`
	InitialQuantity  int        `gorm:"column:initial_quantity;not null" json:"initialQuantity"`
	LocationID       *uint64    `gorm:"column:location_id" json:"locationId"`
	InboundOrderID   *uint64    `gorm:"column:inbound_order_id" json:"inboundOrderId"`
	InboundItemID    *uint64    `gorm:"column:inbound_item_id" json:"inboundItemId"`
	ProductionDate   time.Time  `gorm:"column:production_date;type:date;not null" json:"productionDate"`
	ExpiryDate       *time.Time `gorm:"column:expiry_date;type:date" json:"expiryDate"`
	Status           string     `gorm:"column:status;type:varchar(20);not null;default:pending_putaway" json:"status"`
	QualityStatus    string     `gorm:"column:quality_status;type:varchar(20);not null;default:good" json:"qualityStatus"`
	IsFrozen         int8       `gorm:"column:is_frozen;type:tinyint;not null;default:0" json:"isFrozen"`
	ParentBoxCode    string     `gorm:"column:parent_box_code;type:varchar(100)" json:"parentBoxCode"`
	InboundMode      string     `gorm:"column:inbound_mode;type:varchar(20);not null;default:pre_created" json:"inboundMode"`
	IsPreAllocated   int8       `gorm:"column:is_pre_allocated;type:tinyint;not null;default:0" json:"isPreAllocated"`
	SalesOrderID     *uint64    `gorm:"column:sales_order_id" json:"salesOrderId"`
	SalesOrderItemID *uint64    `gorm:"column:sales_order_item_id" json:"salesOrderItemId"`
}

// TableName specifies the table name for BoxCode model
func (BoxCode) TableName() string {
	return "box_codes"
}

// IsPendingInbound checks if the box code is pending inbound
func (b *BoxCode) IsPendingInbound() bool {
	return b.Status == BoxCodeStatusPendingInbound
}

// IsPendingPutaway checks if the box code is pending putaway
func (b *BoxCode) IsPendingPutaway() bool {
	return b.Status == BoxCodeStatusPendingPutaway
}

// IsOnShelf checks if the box code is on shelf
func (b *BoxCode) IsOnShelf() bool {
	return b.Status == BoxCodeStatusOnShelf
}

// IsPicked checks if the box code is picked
func (b *BoxCode) IsPicked() bool {
	return b.Status == BoxCodeStatusPicked
}

// IsScrapped checks if the box code is scrapped
func (b *BoxCode) IsScrapped() bool {
	return b.Status == BoxCodeStatusScrapped
}

// IsSplit checks if the box code is split
func (b *BoxCode) IsSplit() bool {
	return b.Status == BoxCodeStatusSplit
}

// IsGood checks if the quality status is good
func (b *BoxCode) IsGood() bool {
	return b.QualityStatus == QualityStatusGood
}

// IsAvailableForPicking checks if the box code is available for picking
func (b *BoxCode) IsAvailableForPicking() bool {
	return b.Status == BoxCodeStatusOnShelf &&
		b.IsFrozen == 0 &&
		b.QualityStatus == QualityStatusGood &&
		!b.IsExpired()
}

// IsExpired checks if the box code is expired
func (b *BoxCode) IsExpired() bool {
	if b.ExpiryDate == nil {
		return false
	}
	return time.Now().After(*b.ExpiryDate)
}

// IsNearExpiry checks if the box code is near expiry based on warning days
func (b *BoxCode) IsNearExpiry(warningDays int) bool {
	if b.ExpiryDate == nil || warningDays <= 0 {
		return false
	}
	warningDate := time.Now().AddDate(0, 0, warningDays)
	return b.ExpiryDate.Before(warningDate)
}

// IsPreAllocatedBox checks if the box code is pre-allocated to a sales order
func (b *BoxCode) IsPreAllocatedBox() bool {
	return b.IsPreAllocated == 1
}

// CanCancelPreAllocation checks if the pre-allocation can be cancelled
// Pre-allocation can only be cancelled if the box code is not yet shipped (picked)
func (b *BoxCode) CanCancelPreAllocation() bool {
	return b.IsPreAllocatedBox() && b.Status != BoxCodeStatusPicked
}

// SetPreAllocation sets the pre-allocation fields for the box code
func (b *BoxCode) SetPreAllocation(salesOrderID, salesOrderItemID uint64) {
	b.IsPreAllocated = 1
	b.SalesOrderID = &salesOrderID
	b.SalesOrderItemID = &salesOrderItemID
}

// ClearPreAllocation clears the pre-allocation fields
func (b *BoxCode) ClearPreAllocation() {
	b.IsPreAllocated = 0
	b.SalesOrderID = nil
	b.SalesOrderItemID = nil
}
