package model

import "time"

// EquipmentStatus represents the status of equipment
type EquipmentStatus string

const (
	EquipmentStatusNormal      EquipmentStatus = "normal"
	EquipmentStatusMaintenance EquipmentStatus = "maintenance"
	EquipmentStatusDisabled    EquipmentStatus = "disabled"
)

// MaintenanceType represents the type of maintenance
type MaintenanceType string

const (
	MaintenanceTypeRoutine  MaintenanceType = "routine"
	MaintenanceTypeRepair   MaintenanceType = "repair"
	MaintenanceTypeOverhaul MaintenanceType = "overhaul"
)

// Equipment represents a piece of equipment in the ERP system
type Equipment struct {
	BaseModel
	Code              string          `gorm:"column:code;type:varchar(50);not null" json:"code"`
	Name              string          `gorm:"column:name;type:varchar(200);not null" json:"name"`
	EquipmentType     string          `gorm:"column:equipment_type;type:varchar(50);not null" json:"equipmentType"`
	Model             string          `gorm:"column:model;type:varchar(100)" json:"model"`
	DailyCapacity     *float64        `gorm:"column:daily_capacity;type:decimal(18,2)" json:"dailyCapacity"`
	MaxWidth          *float64        `gorm:"column:max_width;type:decimal(10,2)" json:"maxWidth"`
	MaxLength         *float64        `gorm:"column:max_length;type:decimal(10,2)" json:"maxLength"`
	MaxColors         *int            `gorm:"column:max_colors" json:"maxColors"`
	Status            EquipmentStatus `gorm:"column:status;type:enum('normal','maintenance','disabled');default:'normal'" json:"status"`
	Location          string          `gorm:"column:location;type:varchar(200)" json:"location"`
	PurchaseDate      *time.Time      `gorm:"column:purchase_date;type:date" json:"purchaseDate"`
	PurchasePrice     *float64        `gorm:"column:purchase_price;type:decimal(18,2)" json:"purchasePrice"`
	DepreciationYears *int            `gorm:"column:depreciation_years" json:"depreciationYears"`
	Remark            string          `gorm:"column:remark;type:text" json:"remark"`
}

// TableName specifies the table name for Equipment model
func (Equipment) TableName() string {
	return "equipments"
}

// EquipmentMaintenanceRecord represents a maintenance record for equipment
type EquipmentMaintenanceRecord struct {
	ID                  uint64          `gorm:"primaryKey" json:"id"`
	EquipmentID         uint64          `gorm:"column:equipment_id;not null" json:"equipmentId"`
	MaintenanceType     MaintenanceType `gorm:"column:maintenance_type;type:enum('routine','repair','overhaul');not null" json:"maintenanceType"`
	MaintenanceDate     time.Time       `gorm:"column:maintenance_date;type:date;not null" json:"maintenanceDate"`
	Description         string          `gorm:"column:description;type:text" json:"description"`
	Cost                float64         `gorm:"column:cost;type:decimal(18,2);default:0" json:"cost"`
	PerformedBy         string          `gorm:"column:performed_by;type:varchar(100)" json:"performedBy"`
	NextMaintenanceDate *time.Time      `gorm:"column:next_maintenance_date;type:date" json:"nextMaintenanceDate"`
	Remark              string          `gorm:"column:remark;type:text" json:"remark"`
	CreatedBy           uint64          `gorm:"column:created_by" json:"createdBy"`
	CreatedAt           time.Time       `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt           time.Time       `gorm:"column:updated_at" json:"updatedAt"`
	// Relations
	Equipment *Equipment `gorm:"foreignKey:EquipmentID" json:"equipment,omitempty"`
}

// TableName specifies the table name for EquipmentMaintenanceRecord model
func (EquipmentMaintenanceRecord) TableName() string {
	return "equipment_maintenance_records"
}
