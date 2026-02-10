package model

// Unit represents a measurement unit
type Unit struct {
	ID              uint64 `gorm:"primaryKey" json:"id"`
	Code            string `gorm:"column:code;type:varchar(20);not null" json:"code"`
	Name            string `gorm:"column:name;type:varchar(50);not null" json:"name"`
	Symbol          string `gorm:"column:symbol;type:varchar(10)" json:"symbol"`
	PrecisionDigits int    `gorm:"column:precision_digits;default:2" json:"precisionDigits"`
	CreatedAt       string `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt       string `gorm:"column:updated_at" json:"updatedAt"`
}

// TableName specifies the table name for Unit model
func (Unit) TableName() string {
	return "units"
}

// UnitConversion represents a conversion between two units
type UnitConversion struct {
	ID             uint64  `gorm:"primaryKey" json:"id"`
	FromUnitID     uint64  `gorm:"column:from_unit_id;not null" json:"fromUnitId"`
	ToUnitID       uint64  `gorm:"column:to_unit_id;not null" json:"toUnitId"`
	ConversionRate float64 `gorm:"column:conversion_rate;type:decimal(18,6);not null" json:"conversionRate"`
	CreatedAt      string  `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt      string  `gorm:"column:updated_at" json:"updatedAt"`
	// Relations
	FromUnit *Unit `gorm:"foreignKey:FromUnitID" json:"fromUnit,omitempty"`
	ToUnit   *Unit `gorm:"foreignKey:ToUnitID" json:"toUnit,omitempty"`
}

// TableName specifies the table name for UnitConversion model
func (UnitConversion) TableName() string {
	return "unit_conversions"
}
