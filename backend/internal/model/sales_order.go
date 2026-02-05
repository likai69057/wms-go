package model

import (
	"time"
)

// SalesOrderStatus constants
const (
	SalesOrderStatusPending   = "pending"   // 待出库
	SalesOrderStatusPartial   = "partial"   // 部分出库
	SalesOrderStatusCompleted = "completed" // 已完成
	SalesOrderStatusCancelled = "cancelled" // 已取消
)

// SalesOrder represents a sales order in the system
type SalesOrder struct {
	BaseModel
	OrderNo     string           `gorm:"column:order_no;type:varchar(50);not null;uniqueIndex" json:"orderNo"`
	CustomerID  uint64           `gorm:"column:customer_id;not null" json:"customerId"`
	Status      string           `gorm:"column:status;type:varchar(20);not null;default:pending" json:"status"`
	TotalAmount float64          `gorm:"column:total_amount;type:decimal(12,2);default:0.00" json:"totalAmount"`
	Remark      string           `gorm:"column:remark;type:varchar(200)" json:"remark"`
	CustomerPO  string           `gorm:"column:customer_po;type:varchar(100)" json:"customerPo"`
	OrderDate   time.Time        `gorm:"column:order_date;type:date;not null" json:"orderDate"`
	Items       []SalesOrderItem `gorm:"foreignKey:SalesOrderID" json:"items,omitempty"`
}

// TableName specifies the table name for SalesOrder model
func (SalesOrder) TableName() string {
	return "sales_orders"
}

// IsPending checks if the order is pending
func (o *SalesOrder) IsPending() bool {
	return o.Status == SalesOrderStatusPending
}

// IsPartial checks if the order is partially shipped
func (o *SalesOrder) IsPartial() bool {
	return o.Status == SalesOrderStatusPartial
}

// IsCompleted checks if the order is completed
func (o *SalesOrder) IsCompleted() bool {
	return o.Status == SalesOrderStatusCompleted
}

// IsCancelled checks if the order is cancelled
func (o *SalesOrder) IsCancelled() bool {
	return o.Status == SalesOrderStatusCancelled
}

// CanBeDeleted checks if the order can be deleted
func (o *SalesOrder) CanBeDeleted() bool {
	return o.Status == SalesOrderStatusPending
}

// SalesOrderItem represents an item in a sales order
type SalesOrderItem struct {
	ID              uint64     `gorm:"primaryKey" json:"id"`
	SalesOrderID    uint64     `gorm:"column:sales_order_id;not null" json:"salesOrderId"`
	ProductID       uint64     `gorm:"column:product_id;not null" json:"productId"`
	Quantity        int        `gorm:"column:quantity;not null" json:"quantity"`
	UnitPrice       float64    `gorm:"column:unit_price;type:decimal(10,4);default:0.0000" json:"unitPrice"`
	Amount          float64    `gorm:"column:amount;type:decimal(12,2);default:0.00" json:"amount"`
	ShippedQuantity int        `gorm:"column:shipped_quantity;not null;default:0" json:"shippedQuantity"`
	DeliveryDate    *time.Time `gorm:"column:delivery_date;type:date" json:"deliveryDate"`
	CustomerPO      string     `gorm:"column:customer_po;type:varchar(100)" json:"customerPo"`
	CreatedBy       uint64     `gorm:"column:created_by;not null;default:0" json:"createdBy"`
	CreatedAt       time.Time  `gorm:"column:created_at;not null" json:"createdAt"`
}

// TableName specifies the table name for SalesOrderItem model
func (SalesOrderItem) TableName() string {
	return "sales_order_items"
}

// GetEffectivePO returns the effective PO number (item PO if set, otherwise order PO)
func (i *SalesOrderItem) GetEffectivePO(orderPO string) string {
	if i.CustomerPO != "" {
		return i.CustomerPO
	}
	return orderPO
}

// IsFullyShipped checks if the item is fully shipped
func (i *SalesOrderItem) IsFullyShipped() bool {
	return i.ShippedQuantity >= i.Quantity
}

// RemainingQuantity returns the remaining quantity to be shipped
func (i *SalesOrderItem) RemainingQuantity() int {
	remaining := i.Quantity - i.ShippedQuantity
	if remaining < 0 {
		return 0
	}
	return remaining
}
