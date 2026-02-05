package model

// User represents a system user
type User struct {
	BaseModel
	Username string `gorm:"column:username;type:varchar(50);not null;uniqueIndex" json:"username"`
	Password string `gorm:"column:password;type:varchar(255);not null" json:"-"` // Password is not exposed in JSON
	Name     string `gorm:"column:name;type:varchar(50);not null" json:"name"`
	Phone    string `gorm:"column:phone;type:varchar(20)" json:"phone"`
	Status   int8   `gorm:"column:status;type:tinyint;not null;default:1" json:"status"` // 1: enabled, 0: disabled
}

// TableName specifies the table name for User model
func (User) TableName() string {
	return "users"
}

// UserStatus constants
const (
	UserStatusDisabled = 0
	UserStatusEnabled  = 1
)

// IsEnabled checks if the user is enabled
func (u *User) IsEnabled() bool {
	return u.Status == UserStatusEnabled
}
