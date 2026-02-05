package model

// QualityChangeRecord represents a quality status change record for a box code
type QualityChangeRecord struct {
	BaseModel
	BoxCode      string `gorm:"column:box_code;type:varchar(100);not null;index" json:"boxCode"`
	OldStatus    string `gorm:"column:old_status;type:varchar(20);not null" json:"oldStatus"`
	NewStatus    string `gorm:"column:new_status;type:varchar(20);not null" json:"newStatus"`
	Reason       string `gorm:"column:reason;type:varchar(500)" json:"reason"`
	OperatorID   uint64 `gorm:"column:operator_id;not null" json:"operatorId"`
	OperatorName string `gorm:"column:operator_name;type:varchar(50)" json:"operatorName"`
}

// TableName specifies the table name for QualityChangeRecord model
func (QualityChangeRecord) TableName() string {
	return "quality_change_records"
}

// IsValidQualityStatus checks if the quality status is valid
func IsValidQualityStatus(status string) bool {
	switch status {
	case QualityStatusGood, QualityStatusDefective, QualityStatusPendingCheck:
		return true
	default:
		return false
	}
}
