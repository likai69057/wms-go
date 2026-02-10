package model

// MaterialType represents the type of material
type MaterialType string

const (
	MaterialTypePaper     MaterialType = "paper"
	MaterialTypeInk       MaterialType = "ink"
	MaterialTypeAuxiliary MaterialType = "auxiliary"
	MaterialTypePackaging MaterialType = "packaging"
)

// InkColorType represents the color type of ink
type InkColorType string

const (
	InkColorTypeCMYK InkColorType = "CMYK"
	InkColorTypeSpot InkColorType = "spot"
)

// Material represents a material in the ERP system
type Material struct {
	BaseModel
	Code              string       `gorm:"column:code;type:varchar(50);not null" json:"code"`
	Name              string       `gorm:"column:name;type:varchar(200);not null" json:"name"`
	Spec              string       `gorm:"column:spec;type:varchar(200)" json:"spec"`
	CategoryID        *uint64      `gorm:"column:category_id" json:"categoryId"`
	PaperTypeID       *uint64      `gorm:"column:paper_type_id;index" json:"paperTypeId"`
	BaseUnitID        uint64       `gorm:"column:base_unit_id;not null" json:"baseUnitId"`
	MaterialType      MaterialType `gorm:"column:material_type;type:enum('paper','ink','auxiliary','packaging');not null" json:"materialType"`
	DefaultSupplierID *uint64      `gorm:"column:default_supplier_id" json:"defaultSupplierId"`
	LeadTime          int          `gorm:"column:lead_time;default:0" json:"leadTime"`
	SafetyStockMin    float64      `gorm:"column:safety_stock_min;type:decimal(18,4);default:0" json:"safetyStockMin"`
	SafetyStockMax    float64      `gorm:"column:safety_stock_max;type:decimal(18,4);default:0" json:"safetyStockMax"`
	// Paper specific fields
	PaperGrammage *float64 `gorm:"column:paper_grammage;type:decimal(10,2)" json:"paperGrammage"`
	PaperLength   *float64 `gorm:"column:paper_length;type:decimal(10,2)" json:"paperLength"`
	PaperWidth    *float64 `gorm:"column:paper_width;type:decimal(10,2)" json:"paperWidth"`
	PaperType     string   `gorm:"column:paper_type;type:varchar(50)" json:"paperType"`
	PaperBrand    string   `gorm:"column:paper_brand;type:varchar(100)" json:"paperBrand"`
	PaperOrigin   string   `gorm:"column:paper_origin;type:varchar(100)" json:"paperOrigin"`
	// Ink specific fields
	InkColorType *InkColorType `gorm:"column:ink_color_type;type:enum('CMYK','spot')" json:"inkColorType"`
	InkColorCode string        `gorm:"column:ink_color_code;type:varchar(50)" json:"inkColorCode"`
	InkBrand     string        `gorm:"column:ink_brand;type:varchar(100)" json:"inkBrand"`
	InkSeries    string        `gorm:"column:ink_series;type:varchar(100)" json:"inkSeries"`
	InkPantone   string        `gorm:"column:ink_pantone;type:varchar(50)" json:"inkPantone"`
	InkFormula   string        `gorm:"column:ink_formula;type:text" json:"inkFormula"`
	// Film specific fields
	FilmType      string   `gorm:"column:film_type;type:varchar(50)" json:"filmType"`
	FilmThickness *float64 `gorm:"column:film_thickness;type:decimal(10,4)" json:"filmThickness"`
	FilmWidth     *float64 `gorm:"column:film_width;type:decimal(10,2)" json:"filmWidth"`
	// Auxiliary specific fields
	AuxiliaryType string `gorm:"column:auxiliary_type;type:varchar(50)" json:"auxiliaryType"`
	Remark        string `gorm:"column:remark;type:text" json:"remark"`
	// Relations
	Category      *MaterialCategory `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	PaperTypeInfo *PaperType        `gorm:"foreignKey:PaperTypeID" json:"paperTypeInfo,omitempty"`
	Unit          *Unit             `gorm:"foreignKey:BaseUnitID" json:"unit,omitempty"`
	Supplier      *Supplier         `gorm:"foreignKey:DefaultSupplierID" json:"supplier,omitempty"`
}

// TableName specifies the table name for Material model
func (Material) TableName() string {
	return "materials"
}
