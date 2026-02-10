package model

// DictItemStatus represents the status of a dictionary item
type DictItemStatus string

// DictItemStatus constants
const (
	DictItemStatusEnabled  DictItemStatus = "enabled"
	DictItemStatusDisabled DictItemStatus = "disabled"
)

// DictionaryItem represents a dictionary item belonging to a dictionary type
// Dictionary items are the actual options displayed in dropdown menus
type DictionaryItem struct {
	BaseModel
	TypeID    uint64         `gorm:"column:type_id;not null" json:"typeId"`
	TypeCode  string         `gorm:"column:type_code;type:varchar(50);not null" json:"typeCode"`
	Code      string         `gorm:"column:code;type:varchar(50);not null" json:"code"`
	Name      string         `gorm:"column:name;type:varchar(100);not null" json:"name"`
	SortOrder int            `gorm:"column:sort_order;not null;default:0" json:"sortOrder"`
	Status    DictItemStatus `gorm:"column:status;type:enum('enabled','disabled');default:'enabled'" json:"status"`
	Remark    string         `gorm:"column:remark;type:varchar(500)" json:"remark"`
}

// TableName specifies the table name for DictionaryItem model
func (DictionaryItem) TableName() string {
	return "dictionary_items"
}

// IsEnabled checks if the dictionary item is enabled
func (d *DictionaryItem) IsEnabled() bool {
	return d.Status == DictItemStatusEnabled
}

// IsDisabled checks if the dictionary item is disabled
func (d *DictionaryItem) IsDisabled() bool {
	return d.Status == DictItemStatusDisabled
}
