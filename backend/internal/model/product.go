package model

// Product represents a finished product in the warehouse
type Product struct {
	BaseModel
	Code          string  `gorm:"column:code;type:varchar(50);not null;uniqueIndex" json:"code"`
	CategoryID    *uint64 `gorm:"column:category_id" json:"categoryId"`
	Name          string  `gorm:"column:name;type:varchar(100);not null" json:"name"`
	Spec          string  `gorm:"column:spec;type:varchar(100)" json:"spec"`
	Unit          string  `gorm:"column:unit;type:varchar(20);not null" json:"unit"`
	Barcode       string  `gorm:"column:barcode;type:varchar(50)" json:"barcode"`
	Version       string  `gorm:"column:version;type:varchar(100)" json:"version"`
	Description   string  `gorm:"column:description;type:text" json:"description"`
	ShelfLifeDays *int    `gorm:"column:shelf_life_days" json:"shelfLifeDays"`
	WarningDays   *int    `gorm:"column:warning_days" json:"warningDays"`
	MinStock      *int    `gorm:"column:min_stock" json:"minStock"`
	MaxStock      *int    `gorm:"column:max_stock" json:"maxStock"`
	Status        int8    `gorm:"column:status;type:tinyint;not null;default:1" json:"status"` // 1: enabled, 0: disabled
}

// TableName specifies the table name for Product model
func (Product) TableName() string {
	return "products"
}

// ProductStatus constants
const (
	ProductStatusDisabled = 0
	ProductStatusEnabled  = 1
)

// IsEnabled checks if the product is enabled
func (p *Product) IsEnabled() bool {
	return p.Status == ProductStatusEnabled
}
