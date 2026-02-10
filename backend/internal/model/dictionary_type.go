package model

// DictionaryType represents a dictionary type for grouping dictionary items
// Dictionary types are used to organize dropdown options in the system
type DictionaryType struct {
	BaseModel
	Code        string `gorm:"column:code;type:varchar(50);not null;uniqueIndex" json:"code"`
	Name        string `gorm:"column:name;type:varchar(100);not null" json:"name"`
	Description string `gorm:"column:description;type:varchar(500)" json:"description"`
}

// TableName specifies the table name for DictionaryType model
func (DictionaryType) TableName() string {
	return "dictionary_types"
}
