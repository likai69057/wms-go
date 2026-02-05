package model

// LabelTemplate represents a label template for printing
type LabelTemplate struct {
	BaseModel
	Name          string  `gorm:"column:name;type:varchar(100);not null" json:"name"`
	Code          string  `gorm:"column:code;type:varchar(50);not null;uniqueIndex" json:"code"`
	Width         int     `gorm:"column:width;not null" json:"width"`
	Height        int     `gorm:"column:height;not null" json:"height"`
	TemplateData  string  `gorm:"column:template_data;type:json;not null" json:"templateData"`
	FieldsConfig  *string `gorm:"column:fields_config;type:json" json:"fieldsConfig"`                      // 字段配置JSON
	BarcodeType   string  `gorm:"column:barcode_type;type:varchar(20);default:code128" json:"barcodeType"` // code128, qrcode, both
	QRCodeContent *string `gorm:"column:qrcode_content;type:varchar(500)" json:"qrcodeContent"`            // 二维码内容模板
	CustomerID    *uint64 `gorm:"column:customer_id" json:"customerId"`                                    // 关联客户ID
	IsDefault     int8    `gorm:"column:is_default;type:tinyint;not null;default:0" json:"isDefault"`
	Status        int8    `gorm:"column:status;type:tinyint;not null;default:1" json:"status"`
}

// TableName specifies the table name for LabelTemplate model
func (LabelTemplate) TableName() string {
	return "label_templates"
}

// IsEnabled checks if the template is enabled
func (t *LabelTemplate) IsEnabled() bool {
	return t.Status == 1
}

// LabelFieldConfig 标签字段配置
type LabelFieldConfig struct {
	Field   string `json:"field"`   // 字段名
	Label   string `json:"label"`   // 显示标签
	Enabled bool   `json:"enabled"` // 是否启用
	Order   int    `json:"order"`   // 排序
}

// BarcodeType 条码类型常量
const (
	BarcodeTypeCode128 = "code128" // 一维码
	BarcodeTypeQRCode  = "qrcode"  // 二维码
	BarcodeTypeBoth    = "both"    // 两者都有
)
