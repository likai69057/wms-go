package model

// Customer represents a customer in the system
type Customer struct {
	BaseModel
	Code    string `gorm:"column:code;type:varchar(50);not null;uniqueIndex" json:"code"`
	Name    string `gorm:"column:name;type:varchar(100);not null" json:"name"`
	Contact string `gorm:"column:contact;type:varchar(50)" json:"contact"`
	Phone   string `gorm:"column:phone;type:varchar(20)" json:"phone"`
	Address string `gorm:"column:address;type:varchar(200)" json:"address"`
}

// TableName specifies the table name for Customer model
func (Customer) TableName() string {
	return "customers"
}
