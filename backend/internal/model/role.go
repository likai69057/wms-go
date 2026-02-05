package model

// Role represents a system role
type Role struct {
	BaseModel
	Name        string `gorm:"column:name;type:varchar(50);not null;uniqueIndex" json:"name"`
	Description string `gorm:"column:description;type:varchar(200)" json:"description"`
}

// TableName specifies the table name for Role model
func (Role) TableName() string {
	return "roles"
}

// Permission represents a system permission
type Permission struct {
	ID       uint64  `gorm:"primaryKey" json:"id"`
	Code     string  `gorm:"column:code;type:varchar(100);not null;uniqueIndex" json:"code"`
	Name     string  `gorm:"column:name;type:varchar(100);not null" json:"name"`
	Type     string  `gorm:"column:type;type:varchar(20);not null" json:"type"` // menu/button
	ParentID *uint64 `gorm:"column:parent_id" json:"parentId"`
	Path     string  `gorm:"column:path;type:varchar(200)" json:"path"`
	Icon     string  `gorm:"column:icon;type:varchar(50)" json:"icon"`
	Sort     int     `gorm:"column:sort;not null;default:0" json:"sort"`
}

// TableName specifies the table name for Permission model
func (Permission) TableName() string {
	return "permissions"
}

// PermissionType constants
const (
	PermissionTypeMenu   = "menu"
	PermissionTypeButton = "button"
)

// UserRole represents the user-role association
type UserRole struct {
	ID     uint64 `gorm:"primaryKey" json:"id"`
	UserID uint64 `gorm:"column:user_id;not null" json:"userId"`
	RoleID uint64 `gorm:"column:role_id;not null" json:"roleId"`
}

// TableName specifies the table name for UserRole model
func (UserRole) TableName() string {
	return "user_roles"
}

// RolePermission represents the role-permission association
type RolePermission struct {
	ID           uint64 `gorm:"primaryKey" json:"id"`
	RoleID       uint64 `gorm:"column:role_id;not null" json:"roleId"`
	PermissionID uint64 `gorm:"column:permission_id;not null" json:"permissionId"`
}

// TableName specifies the table name for RolePermission model
func (RolePermission) TableName() string {
	return "role_permissions"
}
