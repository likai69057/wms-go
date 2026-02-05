package model

import (
	"fmt"
)

// Location represents a storage location in a warehouse
// Location code format: {Zone}-{Row}-{Shelf}-{Level} (e.g., A-01-02-03)
type Location struct {
	BaseModel
	WarehouseID uint64 `gorm:"column:warehouse_id;not null;index" json:"warehouseId"`
	Code        string `gorm:"column:code;type:varchar(50);not null;index:idx_warehouse_code,unique" json:"code"`
	Zone        string `gorm:"column:zone;type:varchar(10);not null" json:"zone"`
	Row         string `gorm:"column:row_num;type:varchar(10);not null" json:"row"`
	Shelf       string `gorm:"column:shelf;type:varchar(10);not null" json:"shelf"`
	Level       string `gorm:"column:level;type:varchar(10);not null" json:"level"`
	Barcode     string `gorm:"column:barcode;type:varchar(100)" json:"barcode"`
	Status      int8   `gorm:"column:status;type:tinyint;not null;default:1" json:"status"` // 1: enabled, 0: disabled

	// Associations
	Warehouse *Warehouse `gorm:"foreignKey:WarehouseID" json:"warehouse,omitempty"`
}

// TableName specifies the table name for Location model
func (Location) TableName() string {
	return "locations"
}

// LocationStatus constants
const (
	LocationStatusDisabled = 0
	LocationStatusEnabled  = 1
)

// IsEnabled checks if the location is enabled
func (l *Location) IsEnabled() bool {
	return l.Status == LocationStatusEnabled
}

// GenerateCode generates the location code from zone, row, shelf, and level
// Format: {Zone}-{Row}-{Shelf}-{Level} (e.g., A-01-02-03)
func GenerateLocationCode(zone, row, shelf, level string) string {
	return fmt.Sprintf("%s-%s-%s-%s", zone, row, shelf, level)
}

// GenerateBarcode generates the barcode for the location
// The barcode contains the location code for PDA scanning
func (l *Location) GenerateBarcode() string {
	return fmt.Sprintf("LOC:%s", l.Code)
}
