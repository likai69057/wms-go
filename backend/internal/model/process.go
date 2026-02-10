package model

// PricingMethod represents the pricing method for a process
type PricingMethod string

const (
	PricingMethodPiece PricingMethod = "piece"
	PricingMethodArea  PricingMethod = "area"
	PricingMethodColor PricingMethod = "color"
)

// Process represents a manufacturing process in the ERP system
type Process struct {
	BaseModel
	Code             string        `gorm:"column:code;type:varchar(50);not null" json:"code"`
	Name             string        `gorm:"column:name;type:varchar(100);not null" json:"name"`
	ProcessType      string        `gorm:"column:process_type;type:varchar(50)" json:"processType"`
	StandardTime     *float64      `gorm:"column:standard_time;type:decimal(10,2)" json:"standardTime"`
	StandardLossRate float64       `gorm:"column:standard_loss_rate;type:decimal(5,2);default:0" json:"standardLossRate"`
	PricingMethod    PricingMethod `gorm:"column:pricing_method;type:enum('piece','area','color');default:'piece'" json:"pricingMethod"`
	UnitPrice        float64       `gorm:"column:unit_price;type:decimal(18,4);default:0" json:"unitPrice"`
	EquipmentType    string        `gorm:"column:equipment_type;type:varchar(50)" json:"equipmentType"`
	CanOutsource     bool          `gorm:"column:can_outsource;default:false" json:"canOutsource"`
	Remark           string        `gorm:"column:remark;type:text" json:"remark"`
}

// TableName specifies the table name for Process model
func (Process) TableName() string {
	return "processes"
}
