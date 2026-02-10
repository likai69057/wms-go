package model

// SupplierType represents the type of supplier
type SupplierType string

const (
	SupplierTypePaper         SupplierType = "paper"
	SupplierTypeInk           SupplierType = "ink"
	SupplierTypeAuxiliary     SupplierType = "auxiliary"
	SupplierTypeComprehensive SupplierType = "comprehensive"
)

// SupplierGrade represents the grade of supplier
type SupplierGrade string

const (
	SupplierGradeA SupplierGrade = "A"
	SupplierGradeB SupplierGrade = "B"
	SupplierGradeC SupplierGrade = "C"
	SupplierGradeD SupplierGrade = "D"
)

// SupplierStatus represents the status of supplier
type SupplierStatus string

const (
	SupplierStatusQualified SupplierStatus = "qualified"
	SupplierStatusPending   SupplierStatus = "pending"
	SupplierStatusBlacklist SupplierStatus = "blacklist"
)

// Supplier represents a supplier in the ERP system
type Supplier struct {
	BaseModel
	Code          string         `gorm:"column:code;type:varchar(50);not null" json:"code"`
	Name          string         `gorm:"column:name;type:varchar(200);not null" json:"name"`
	ShortName     string         `gorm:"column:short_name;type:varchar(100)" json:"shortName"`
	Type          SupplierType   `gorm:"column:type;type:enum('paper','ink','auxiliary','comprehensive');not null" json:"type"`
	ContactPerson string         `gorm:"column:contact_person;type:varchar(100)" json:"contactPerson"`
	Phone         string         `gorm:"column:phone;type:varchar(50)" json:"phone"`
	Email         string         `gorm:"column:email;type:varchar(100)" json:"email"`
	Address       string         `gorm:"column:address;type:varchar(500)" json:"address"`
	BankName      string         `gorm:"column:bank_name;type:varchar(200)" json:"bankName"`
	BankAccount   string         `gorm:"column:bank_account;type:varchar(100)" json:"bankAccount"`
	TaxNumber     string         `gorm:"column:tax_number;type:varchar(50)" json:"taxNumber"`
	Grade         SupplierGrade  `gorm:"column:grade;type:enum('A','B','C','D');default:'C'" json:"grade"`
	Status        SupplierStatus `gorm:"column:status;type:enum('qualified','pending','blacklist');default:'pending'" json:"status"`
	Qualification string         `gorm:"column:qualification;type:text" json:"qualification"` // JSON format
	PaymentTerms  int            `gorm:"column:payment_terms;default:30" json:"paymentTerms"` // 付款期(天)
	Remark        string         `gorm:"column:remark;type:text" json:"remark"`
}

// TableName specifies the table name for Supplier model
func (Supplier) TableName() string {
	return "suppliers"
}
