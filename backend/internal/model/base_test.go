package model

import (
	"context"
	"testing"
	"time"

	"gorm.io/gorm"

	ctxpkg "wms/internal/pkg/context"
)

// mockStatement is a minimal mock for testing
type mockStatement struct {
	Context context.Context
	columns map[string]interface{}
}

func (m *mockStatement) SetColumn(name string, value interface{}) {
	if m.columns == nil {
		m.columns = make(map[string]interface{})
	}
	m.columns[name] = value
}

func TestBaseModel_BeforeCreate_WithUserID(t *testing.T) {
	// Create context with user ID
	ctx := ctxpkg.WithUserID(context.Background(), 123)

	// Create a BaseModel instance
	base := &BaseModel{}

	// Create a mock gorm.DB with context
	tx := &gorm.DB{
		Statement: &gorm.Statement{
			Context: ctx,
		},
	}

	// Call BeforeCreate
	err := base.BeforeCreate(tx)
	if err != nil {
		t.Fatalf("BeforeCreate returned error: %v", err)
	}

	// Verify created_by and updated_by are set
	if base.CreatedBy != 123 {
		t.Errorf("Expected CreatedBy to be 123, got %d", base.CreatedBy)
	}
	if base.UpdatedBy != 123 {
		t.Errorf("Expected UpdatedBy to be 123, got %d", base.UpdatedBy)
	}

	// Verify timestamps are set
	if base.CreatedAt.IsZero() {
		t.Error("Expected CreatedAt to be set")
	}
	if base.UpdatedAt.IsZero() {
		t.Error("Expected UpdatedAt to be set")
	}
}

func TestBaseModel_BeforeCreate_WithoutUserID(t *testing.T) {
	// Create context without user ID
	ctx := context.Background()

	// Create a BaseModel instance
	base := &BaseModel{}

	// Create a mock gorm.DB with context
	tx := &gorm.DB{
		Statement: &gorm.Statement{
			Context: ctx,
		},
	}

	// Call BeforeCreate
	err := base.BeforeCreate(tx)
	if err != nil {
		t.Fatalf("BeforeCreate returned error: %v", err)
	}

	// Verify created_by and updated_by are 0 (default)
	if base.CreatedBy != 0 {
		t.Errorf("Expected CreatedBy to be 0, got %d", base.CreatedBy)
	}
	if base.UpdatedBy != 0 {
		t.Errorf("Expected UpdatedBy to be 0, got %d", base.UpdatedBy)
	}

	// Verify timestamps are still set
	if base.CreatedAt.IsZero() {
		t.Error("Expected CreatedAt to be set")
	}
	if base.UpdatedAt.IsZero() {
		t.Error("Expected UpdatedAt to be set")
	}
}

func TestBaseModel_BeforeCreate_TimestampsAreRecent(t *testing.T) {
	ctx := context.Background()
	base := &BaseModel{}

	tx := &gorm.DB{
		Statement: &gorm.Statement{
			Context: ctx,
		},
	}

	beforeCreate := time.Now()
	err := base.BeforeCreate(tx)
	afterCreate := time.Now()

	if err != nil {
		t.Fatalf("BeforeCreate returned error: %v", err)
	}

	// Verify timestamps are within the expected range
	if base.CreatedAt.Before(beforeCreate) || base.CreatedAt.After(afterCreate) {
		t.Errorf("CreatedAt %v is not within expected range [%v, %v]",
			base.CreatedAt, beforeCreate, afterCreate)
	}
	if base.UpdatedAt.Before(beforeCreate) || base.UpdatedAt.After(afterCreate) {
		t.Errorf("UpdatedAt %v is not within expected range [%v, %v]",
			base.UpdatedAt, beforeCreate, afterCreate)
	}
}
