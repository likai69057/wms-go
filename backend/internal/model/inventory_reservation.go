package model

// InventoryReservation 库存占用记录
// 记录销售订单明细对库存的逻辑占用
type InventoryReservation struct {
	BaseModel
	SalesOrderID     uint64 `gorm:"column:sales_order_id;not null;index" json:"salesOrderId"`
	SalesOrderItemID uint64 `gorm:"column:sales_order_item_id;not null;uniqueIndex" json:"salesOrderItemId"`
	ProductID        uint64 `gorm:"column:product_id;not null;index" json:"productId"`
	ReservedQuantity int    `gorm:"column:reserved_quantity;not null;default:0" json:"reservedQuantity"`
}

// TableName specifies the table name for InventoryReservation model
func (InventoryReservation) TableName() string {
	return "inventory_reservations"
}

// ReservationInfo 库存占用信息（响应DTO）
// 用于返回订单明细的库存占用详情
type ReservationInfo struct {
	ItemID               uint64 `json:"itemId"`               // 订单明细ID
	OrderQuantity        int    `json:"orderQuantity"`        // 订单数量
	ReservedQuantity     int    `json:"reservedQuantity"`     // 占用库存数量（从通用库存池占用）
	PreAllocatedQuantity int    `json:"preAllocatedQuantity"` // 预分配入库数量（直发区库存）
	AvailableStock       int    `json:"availableStock"`       // 实际库存数量（通用库存池）
	PendingProduction    int    `json:"pendingProduction"`    // 待生产数量
	ShippedQuantity      int    `json:"shippedQuantity"`      // 已出库数量
}

// SalesOrderItemWithReservation 带占用信息的订单明细
// 用于按交期优先级排序和分配库存
type SalesOrderItemWithReservation struct {
	SalesOrderItem
	ReservedQuantity int `json:"reservedQuantity"` // 已占用的通用库存数量
	PreAllocatedQty  int `json:"preAllocatedQty"`  // 预分配库存数量（直发区）
}
