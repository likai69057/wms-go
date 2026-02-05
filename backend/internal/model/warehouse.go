package model

// Warehouse represents a warehouse in the system
type Warehouse struct {
	BaseModel
	Code    string  `gorm:"column:code;type:varchar(50);not null;uniqueIndex" json:"code"`
	Name    string  `gorm:"column:name;type:varchar(100);not null" json:"name"`
	Address *string `gorm:"column:address;type:varchar(200)" json:"address"`
	Manager *string `gorm:"column:manager;type:varchar(50)" json:"manager"`
	Status  int8    `gorm:"column:status;type:tinyint;not null;default:1" json:"status"` // 1: enabled, 0: disabled
}

// TableName specifies the table name for Warehouse model
func (Warehouse) TableName() string {
	return "warehouses"
}

// WarehouseStatus constants
const (
	WarehouseStatusDisabled = 0
	WarehouseStatusEnabled  = 1
)

// IsEnabled checks if the warehouse is enabled
func (w *Warehouse) IsEnabled() bool {
	return w.Status == WarehouseStatusEnabled
}
