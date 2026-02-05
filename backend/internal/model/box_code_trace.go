package model

import (
	"time"
)

// BoxCodeTraceAction constants for box code trace records
const (
	BoxCodeTraceActionInbound       = "inbound"        // 入库
	BoxCodeTraceActionPutaway       = "putaway"        // 上架
	BoxCodeTraceActionTransfer      = "transfer"       // 调拨
	BoxCodeTraceActionSplit         = "split"          // 拆箱
	BoxCodeTraceActionQualityChange = "quality_change" // 质量变更
	BoxCodeTraceActionFreeze        = "freeze"         // 冻结
	BoxCodeTraceActionUnfreeze      = "unfreeze"       // 解冻
	BoxCodeTraceActionPick          = "pick"           // 出库
	BoxCodeTraceActionScrap         = "scrap"          // 报损
	BoxCodeTraceActionCancelPick    = "cancel_pick"    // 取消拣货
)

// TraceType aliases for backward compatibility with design document
const (
	TraceTypeInbound       = BoxCodeTraceActionInbound
	TraceTypePutaway       = BoxCodeTraceActionPutaway
	TraceTypeTransfer      = BoxCodeTraceActionTransfer
	TraceTypeSplit         = BoxCodeTraceActionSplit
	TraceTypeQualityChange = BoxCodeTraceActionQualityChange
	TraceTypeFreeze        = BoxCodeTraceActionFreeze
	TraceTypeUnfreeze      = BoxCodeTraceActionUnfreeze
	TraceTypePick          = BoxCodeTraceActionPick
	TraceTypeScrap         = BoxCodeTraceActionScrap
)

// BoxCodeTrace represents a trace record for box code operations
type BoxCodeTrace struct {
	ID             uint64    `gorm:"primaryKey" json:"id"`
	BoxCode        string    `gorm:"column:box_code;type:varchar(100);not null;index" json:"boxCode"`
	Action         string    `gorm:"column:action;type:varchar(50);not null" json:"action"`
	FromLocationID *uint64   `gorm:"column:from_location_id" json:"fromLocationId"`
	ToLocationID   *uint64   `gorm:"column:to_location_id" json:"toLocationId"`
	QuantityChange *int      `gorm:"column:quantity_change" json:"quantityChange"`
	QuantityBefore *int      `gorm:"column:quantity_before" json:"quantityBefore"`
	QuantityAfter  *int      `gorm:"column:quantity_after" json:"quantityAfter"`
	RelatedOrderNo string    `gorm:"column:related_order_no;type:varchar(50)" json:"relatedOrderNo"`
	OperatorID     *uint64   `gorm:"column:operator_id" json:"operatorId"`
	Remark         string    `gorm:"column:remark;type:varchar(200)" json:"remark"`
	CreatedAt      time.Time `gorm:"column:created_at;not null" json:"createdAt"`
}

// TableName specifies the table name for BoxCodeTrace model
func (BoxCodeTrace) TableName() string {
	return "box_code_traces"
}

// IsValidTraceAction checks if the trace action is valid
func IsValidTraceAction(action string) bool {
	switch action {
	case BoxCodeTraceActionInbound, BoxCodeTraceActionPutaway, BoxCodeTraceActionTransfer,
		BoxCodeTraceActionSplit, BoxCodeTraceActionQualityChange, BoxCodeTraceActionFreeze,
		BoxCodeTraceActionUnfreeze, BoxCodeTraceActionPick, BoxCodeTraceActionScrap,
		BoxCodeTraceActionCancelPick:
		return true
	default:
		return false
	}
}
