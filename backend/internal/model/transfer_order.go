package model

import (
	"time"
)

// TransferOrderStatus constants
const (
	TransferOrderStatusDraft     = "draft"     // 草稿
	TransferOrderStatusConfirmed = "confirmed" // 已确认
)

// TransferOrder represents a transfer order for moving inventory between locations
type TransferOrder struct {
	BaseModel
	OrderNo       string              `gorm:"column:order_no;type:varchar(50);not null;uniqueIndex" json:"orderNo"`
	Status        string              `gorm:"column:status;type:varchar(20);not null;default:draft" json:"status"`
	SourceLocID   uint64              `gorm:"column:source_loc_id;not null" json:"sourceLocId"`
	SourceLocName string              `gorm:"column:source_loc_name;type:varchar(100)" json:"sourceLocName"`
	TargetLocID   uint64              `gorm:"column:target_loc_id;not null" json:"targetLocId"`
	TargetLocName string              `gorm:"column:target_loc_name;type:varchar(100)" json:"targetLocName"`
	TotalQty      int                 `gorm:"column:total_qty;not null;default:0" json:"totalQty"`
	Remark        string              `gorm:"column:remark;type:varchar(500)" json:"remark"`
	OperatorID    uint64              `gorm:"column:operator_id;not null" json:"operatorId"`
	OperatorName  string              `gorm:"column:operator_name;type:varchar(50)" json:"operatorName"`
	ConfirmedAt   *time.Time          `gorm:"column:confirmed_at" json:"confirmedAt"`
	Items         []TransferOrderItem `gorm:"foreignKey:TransferOrderID" json:"items"`
}

// TableName specifies the table name for TransferOrder model
func (TransferOrder) TableName() string {
	return "transfer_orders"
}

// IsDraft checks if the transfer order is in draft status
func (t *TransferOrder) IsDraft() bool {
	return t.Status == TransferOrderStatusDraft
}

// IsConfirmed checks if the transfer order is confirmed
func (t *TransferOrder) IsConfirmed() bool {
	return t.Status == TransferOrderStatusConfirmed
}

// TransferOrderItem represents an item in a transfer order
type TransferOrderItem struct {
	BaseModel
	TransferOrderID uint64 `gorm:"column:transfer_order_id;not null;index" json:"transferOrderId"`
	BoxCode         string `gorm:"column:box_code;type:varchar(100);not null" json:"boxCode"`
	ProductID       uint64 `gorm:"column:product_id;not null" json:"productId"`
	ProductCode     string `gorm:"column:product_code;type:varchar(50)" json:"productCode"`
	ProductName     string `gorm:"column:product_name;type:varchar(100)" json:"productName"`
	BatchNo         string `gorm:"column:batch_no;type:varchar(50)" json:"batchNo"`
	Quantity        int    `gorm:"column:quantity;not null" json:"quantity"`
}

// TableName specifies the table name for TransferOrderItem model
func (TransferOrderItem) TableName() string {
	return "transfer_order_items"
}
