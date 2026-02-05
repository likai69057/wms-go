package database

import (
	"context"

	"gorm.io/gorm"
)

// WithContext returns a new DB instance with the given context
// This is used to pass user information from the request context to GORM hooks
// for automatic audit field population
func WithContext(ctx context.Context) *gorm.DB {
	if DB == nil {
		return nil
	}
	return DB.WithContext(ctx)
}

// GetDBWithContext returns the database instance with context
// This should be used in handlers to ensure audit fields are properly set
func GetDBWithContext(ctx context.Context) *gorm.DB {
	return WithContext(ctx)
}
