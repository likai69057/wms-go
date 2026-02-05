package model

import (
	"time"

	"gorm.io/gorm"

	ctxpkg "wms/internal/pkg/context"
)

// BaseModel contains common audit fields for all models
// All business data tables should embed this struct to support audit tracking
type BaseModel struct {
	ID        uint64         `gorm:"primaryKey" json:"id"`
	CreatedBy uint64         `gorm:"column:created_by;not null;default:0" json:"createdBy"`
	CreatedAt time.Time      `gorm:"column:created_at;not null" json:"createdAt"`
	UpdatedBy uint64         `gorm:"column:updated_by;not null;default:0" json:"updatedBy"`
	UpdatedAt time.Time      `gorm:"column:updated_at;not null" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeCreate hook to set audit fields on record creation
// Automatically sets created_by, created_at, updated_by, and updated_at
// User ID is retrieved from the context (set by JWT middleware)
func (b *BaseModel) BeforeCreate(tx *gorm.DB) error {
	now := time.Now()
	b.CreatedAt = now
	b.UpdatedAt = now

	// Get user ID from context
	if tx.Statement.Context != nil {
		userID := ctxpkg.GetUserID(tx.Statement.Context)
		if userID > 0 {
			b.CreatedBy = userID
			b.UpdatedBy = userID
		}
	}

	return nil
}

// BeforeUpdate hook to set audit fields on record update
// Automatically sets updated_by and updated_at
// User ID is retrieved from the context (set by JWT middleware)
func (b *BaseModel) BeforeUpdate(tx *gorm.DB) error {
	// Set updated_at
	tx.Statement.SetColumn("updated_at", time.Now())

	// Get user ID from context and set updated_by
	if tx.Statement.Context != nil {
		userID := ctxpkg.GetUserID(tx.Statement.Context)
		if userID > 0 {
			tx.Statement.SetColumn("updated_by", userID)
		}
	}

	return nil
}

// AuditInfo represents the audit information for display purposes
type AuditInfo struct {
	CreatedByID   uint64    `json:"createdById"`
	CreatedByName string    `json:"createdByName"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedByID   uint64    `json:"updatedById"`
	UpdatedByName string    `json:"updatedByName"`
	UpdatedAt     time.Time `json:"updatedAt"`
}
