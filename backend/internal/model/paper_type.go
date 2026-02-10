package model

// PaperTypeStatus 纸质状态
type PaperTypeStatus string

const (
	PaperTypeStatusEnabled  PaperTypeStatus = "enabled"
	PaperTypeStatusDisabled PaperTypeStatus = "disabled"
)

// IsValid checks if the paper type status is valid
func (s PaperTypeStatus) IsValid() bool {
	switch s {
	case PaperTypeStatusEnabled, PaperTypeStatusDisabled:
		return true
	default:
		return false
	}
}

// PaperKind 纸张类型
type PaperKind string

const (
	PaperKindCoated     PaperKind = "coated"     // 铜版纸
	PaperKindWhiteboard PaperKind = "whiteboard" // 白卡纸
	PaperKindKraft      PaperKind = "kraft"      // 牛皮纸
	PaperKindCorrugated PaperKind = "corrugated" // 瓦楞纸
	PaperKindOffset     PaperKind = "offset"     // 胶版纸
	PaperKindNewsprint  PaperKind = "newsprint"  // 新闻纸
	PaperKindOther      PaperKind = "other"      // 其他
)

// IsValid checks if the paper kind is valid
func (k PaperKind) IsValid() bool {
	switch k {
	case PaperKindCoated, PaperKindWhiteboard, PaperKindKraft, PaperKindCorrugated, PaperKindOffset, PaperKindNewsprint, PaperKindOther:
		return true
	default:
		return false
	}
}

// PaperType 纸质实体
// 纸质是物料类别和物料之间的中间层，用于统一管理同一纸质的基本属性
type PaperType struct {
	BaseModel
	Code       string          `gorm:"column:code;type:varchar(50);not null;uniqueIndex" json:"code"`
	Name       string          `gorm:"column:name;type:varchar(200);not null;uniqueIndex" json:"name"`
	CategoryID uint64          `gorm:"column:category_id;not null;index" json:"categoryId"`
	PaperKind  PaperKind       `gorm:"column:paper_kind;type:enum('coated','whiteboard','kraft','corrugated','offset','newsprint','other');not null;default:'other'" json:"paperKind"`
	Grammage   float64         `gorm:"column:grammage;type:decimal(10,2);not null" json:"grammage"`
	Brand      string          `gorm:"column:brand;type:varchar(100)" json:"brand"`
	Origin     string          `gorm:"column:origin;type:varchar(100)" json:"origin"`
	Status     PaperTypeStatus `gorm:"column:status;type:enum('enabled','disabled');default:'enabled'" json:"status"`
	Remark     string          `gorm:"column:remark;type:varchar(500)" json:"remark"`

	// Relations
	Category *MaterialCategory `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}

// TableName specifies the table name for PaperType model
func (PaperType) TableName() string {
	return "paper_types"
}

// IsEnabled checks if the paper type is enabled
func (p *PaperType) IsEnabled() bool {
	return p.Status == PaperTypeStatusEnabled
}
