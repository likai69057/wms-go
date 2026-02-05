package model

// ProductCategory represents a product category
type ProductCategory struct {
	BaseModel
	Name string `gorm:"column:name;type:varchar(50);not null" json:"name"`
	Sort int    `gorm:"column:sort;type:int;not null;default:0" json:"sort"`
}

// TableName specifies the table name for ProductCategory model
func (ProductCategory) TableName() string {
	return "product_categories"
}
