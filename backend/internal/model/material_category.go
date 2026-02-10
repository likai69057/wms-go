package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
)

// CategoryStatus 类别状态
type CategoryStatus string

const (
	CategoryStatusEnabled  CategoryStatus = "enabled"
	CategoryStatusDisabled CategoryStatus = "disabled"
)

// CategoryPricingMethod 类别计价方式
type CategoryPricingMethod string

const (
	CategoryPricingMethodByQuantity CategoryPricingMethod = "by_quantity"
	CategoryPricingMethodByWeight   CategoryPricingMethod = "by_weight"
	CategoryPricingMethodByArea     CategoryPricingMethod = "by_area"
)

// CategoryType 类别类型
type CategoryType string

const (
	CategoryTypePaper     CategoryType = "paper"     // 纸张
	CategoryTypeInk       CategoryType = "ink"       // 油墨
	CategoryTypeAuxiliary CategoryType = "auxiliary" // 辅料
	CategoryTypePackaging CategoryType = "packaging" // 包装材料
	CategoryTypeOther     CategoryType = "other"     // 其他
)

// IsValid checks if the category type is valid
func (t CategoryType) IsValid() bool {
	switch t {
	case CategoryTypePaper, CategoryTypeInk, CategoryTypeAuxiliary, CategoryTypePackaging, CategoryTypeOther:
		return true
	default:
		return false
	}
}

// IsValid checks if the pricing method is valid
func (p CategoryPricingMethod) IsValid() bool {
	switch p {
	case CategoryPricingMethodByQuantity, CategoryPricingMethodByWeight, CategoryPricingMethodByArea:
		return true
	default:
		return false
	}
}

// CategoryConfig 类别专属配置
type CategoryConfig struct {
	MaterialCodePrefix string                `json:"materialCodePrefix"` // 物料编码前缀
	PricingMethod      CategoryPricingMethod `json:"pricingMethod"`      // 计价方式
	EnableStockWarning bool                  `json:"enableStockWarning"` // 是否启用库存预警
	ExtendedConfig     map[string]any        `json:"extendedConfig"`     // 扩展配置
}

// Scan implements the sql.Scanner interface for CategoryConfig
func (c *CategoryConfig) Scan(value interface{}) error {
	if value == nil {
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return errors.New("failed to scan CategoryConfig: unsupported type")
	}

	if len(bytes) == 0 {
		return nil
	}

	return json.Unmarshal(bytes, c)
}

// Value implements the driver.Valuer interface for CategoryConfig
func (c CategoryConfig) Value() (driver.Value, error) {
	if c.MaterialCodePrefix == "" && c.PricingMethod == "" && !c.EnableStockWarning && len(c.ExtendedConfig) == 0 {
		return nil, nil
	}
	return json.Marshal(c)
}

// MaterialCategory 物料类别
type MaterialCategory struct {
	BaseModel
	Code         string          `gorm:"column:code;type:varchar(50);not null;uniqueIndex" json:"code"`
	Name         string          `gorm:"column:name;type:varchar(100);not null" json:"name"`
	CategoryType *CategoryType   `gorm:"column:category_type;type:enum('paper','ink','auxiliary','packaging','other')" json:"categoryType"`
	ParentID     *uint64         `gorm:"column:parent_id;index" json:"parentId"`
	Level        int             `gorm:"column:level;not null;default:1" json:"level"`
	Path         string          `gorm:"column:path;type:varchar(500);not null;index" json:"path"`
	SortOrder    int             `gorm:"column:sort_order;not null;default:0" json:"sortOrder"`
	Status       CategoryStatus  `gorm:"column:status;type:enum('enabled','disabled');default:'enabled'" json:"status"`
	Remark       string          `gorm:"column:remark;type:varchar(500)" json:"remark"`
	Config       *CategoryConfig `gorm:"column:config;type:json" json:"config"`

	// Relations
	Parent   *MaterialCategory  `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Children []MaterialCategory `gorm:"foreignKey:ParentID" json:"children,omitempty"`
}

// TableName specifies the table name for MaterialCategory model
func (MaterialCategory) TableName() string {
	return "material_categories"
}

// IsEnabled checks if the category is enabled
func (c *MaterialCategory) IsEnabled() bool {
	return c.Status == CategoryStatusEnabled
}

// IsRoot checks if the category is a root category (no parent)
func (c *MaterialCategory) IsRoot() bool {
	return c.ParentID == nil
}
