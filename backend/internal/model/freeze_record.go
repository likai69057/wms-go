package model

// FreezeAction constants
const (
	FreezeActionFreeze   = "freeze"   // 冻结
	FreezeActionUnfreeze = "unfreeze" // 解冻
)

// FreezeRecord represents a freeze/unfreeze operation record for a box code
type FreezeRecord struct {
	BaseModel
	BoxCode      string `gorm:"column:box_code;type:varchar(100);not null;index" json:"boxCode"`
	Action       string `gorm:"column:action;type:varchar(20);not null" json:"action"` // freeze/unfreeze
	Reason       string `gorm:"column:reason;type:varchar(500)" json:"reason"`
	OperatorID   uint64 `gorm:"column:operator_id;not null" json:"operatorId"`
	OperatorName string `gorm:"column:operator_name;type:varchar(50)" json:"operatorName"`
}

// TableName specifies the table name for FreezeRecord model
func (FreezeRecord) TableName() string {
	return "freeze_records"
}

// IsFreeze checks if the action is freeze
func (f *FreezeRecord) IsFreeze() bool {
	return f.Action == FreezeActionFreeze
}

// IsUnfreeze checks if the action is unfreeze
func (f *FreezeRecord) IsUnfreeze() bool {
	return f.Action == FreezeActionUnfreeze
}
