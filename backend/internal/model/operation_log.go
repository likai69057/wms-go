package model

import (
	"time"
)

// OperationType constants for operation log types
const (
	OperationTypeLogin         = "login"
	OperationTypeLogout        = "logout"
	OperationTypeCreate        = "create"
	OperationTypeUpdate        = "update"
	OperationTypeDelete        = "delete"
	OperationTypeInbound       = "inbound"
	OperationTypeOutbound      = "outbound"
	OperationTypePutaway       = "putaway"
	OperationTypePick          = "pick"
	OperationTypeTransfer      = "transfer"
	OperationTypeSplit         = "split"
	OperationTypeScrap         = "scrap"
	OperationTypeInventory     = "inventory"
	OperationTypeAdjustment    = "adjustment"
	OperationTypeFreeze        = "freeze"
	OperationTypeUnfreeze      = "unfreeze"
	OperationTypeQualityChange = "quality_change"
)

// OperationLog represents an operation log entry
// This table is append-only and cannot be modified or deleted (Requirements 15.4)
type OperationLog struct {
	ID               uint64    `gorm:"primaryKey" json:"id"`
	UserID           uint64    `gorm:"column:user_id" json:"userId"`
	Username         string    `gorm:"column:username;type:varchar(50)" json:"username"`
	OperationType    string    `gorm:"column:operation_type;type:varchar(50);not null" json:"operationType"`
	OperationContent string    `gorm:"column:operation_content;type:text" json:"operationContent"`
	IPAddress        string    `gorm:"column:ip_address;type:varchar(50)" json:"ipAddress"`
	UserAgent        string    `gorm:"column:user_agent;type:varchar(500)" json:"userAgent"`
	RequestURL       string    `gorm:"column:request_url;type:varchar(500)" json:"requestUrl"`
	RequestMethod    string    `gorm:"column:request_method;type:varchar(10)" json:"requestMethod"`
	RequestParams    string    `gorm:"column:request_params;type:text" json:"requestParams"`
	ResponseCode     int       `gorm:"column:response_code" json:"responseCode"`
	Duration         int       `gorm:"column:duration" json:"duration"` // in milliseconds
	CreatedAt        time.Time `gorm:"column:created_at;not null" json:"createdAt"`
}

// TableName specifies the table name for OperationLog model
func (OperationLog) TableName() string {
	return "operation_logs"
}
