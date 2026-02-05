package model

import (
	"time"
)

// ScrapReason constants for scrap order items
const (
	ScrapReasonDamaged = "damaged" // 破损
	ScrapReasonExpired = "expired" // 过期
	ScrapReasonQuality = "quality" // 质量问题
	ScrapReasonOther   = "other"   // 其他
)

// ScrapOrderStatus constants
const (
	ScrapOrderStatusDraft     = "draft"     // 草稿
	ScrapOrderStatusConfirmed = "confirmed" // 已确认
)

// ScrapOrder represents a scrap order in the warehouse system
type ScrapOrder struct {
	BaseModel
	OrderNo      string           `gorm:"column:order_no;type:varchar(50);not null;uniqueIndex" json:"orderNo"`
	Status       string           `gorm:"column:status;type:varchar(20);not null;default:draft" json:"status"`
	TotalQty     int              `gorm:"column:total_qty;not null;default:0" json:"totalQty"`
	Remark       string           `gorm:"column:remark;type:varchar(500)" json:"remark"`
	OperatorID   uint64           `gorm:"column:operator_id;not null" json:"operatorId"`
	OperatorName string           `gorm:"column:operator_name;type:varchar(50)" json:"operatorName"`
	ConfirmedAt  *time.Time       `gorm:"column:confirmed_at" json:"confirmedAt"`
	Items        []ScrapOrderItem `gorm:"foreignKey:ScrapOrderID" json:"items"`
}

// TableName specifies the table name for ScrapOrder model
func (ScrapOrder) TableName() string {
	return "scrap_orders"
}

// IsDraft checks if the scrap order is in draft status
func (s *ScrapOrder) IsDraft() bool {
	return s.Status == ScrapOrderStatusDraft
}

// IsConfirmed checks if the scrap order is confirmed
func (s *ScrapOrder) IsConfirmed() bool {
	return s.Status == ScrapOrderStatusConfirmed
}

// ScrapOrderItem represents an item in a scrap order
type ScrapOrderItem struct {
	BaseModel
	ScrapOrderID uint64  `gorm:"column:scrap_order_id;not null;index" json:"scrapOrderId"`
	BoxCode      string  `gorm:"column:box_code;type:varchar(100);not null" json:"boxCode"`
	ProductID    uint64  `gorm:"column:product_id;not null" json:"productId"`
	ProductCode  string  `gorm:"column:product_code;type:varchar(50)" json:"productCode"`
	ProductName  string  `gorm:"column:product_name;type:varchar(100)" json:"productName"`
	BatchNo      string  `gorm:"column:batch_no;type:varchar(50)" json:"batchNo"`
	Quantity     int     `gorm:"column:quantity;not null" json:"quantity"`
	Reason       string  `gorm:"column:reason;type:varchar(20);not null" json:"reason"`
	ReasonDetail string  `gorm:"column:reason_detail;type:varchar(500)" json:"reasonDetail"`
	LocationID   *uint64 `gorm:"column:location_id" json:"locationId"`
	LocationName string  `gorm:"column:location_name;type:varchar(100)" json:"locationName"`
}

// TableName specifies the table name for ScrapOrderItem model
func (ScrapOrderItem) TableName() string {
	return "scrap_order_items"
}

// IsValidScrapReason checks if the scrap reason is valid
func IsValidScrapReason(reason string) bool {
	switch reason {
	case ScrapReasonDamaged, ScrapReasonExpired, ScrapReasonQuality, ScrapReasonOther:
		return true
	default:
		return false
	}
}
