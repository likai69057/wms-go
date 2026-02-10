package errors

// Business error codes
const (
	// Auth errors (50001-50099)
	ErrInvalidCredentials = 50001
	ErrUserDisabled       = 50002
	ErrTokenExpired       = 50003
	ErrTokenInvalid       = 50004
	ErrOldPasswordWrong   = 50005

	// Product errors (10001-10099)
	ErrProductCodeExists = 10001
	ErrProductHasStock   = 10002

	// Warehouse errors (10003-10099)
	ErrWarehouseCodeExists   = 10003
	ErrWarehouseHasLocations = 10004

	// Location errors (10005-10099)
	ErrLocationCodeExists = 10005
	ErrLocationHasStock   = 10006

	// Role errors (10007-10099)
	ErrRoleNameExists = 10007
	ErrRoleHasUsers   = 10008

	// Customer errors (10009-10099)
	ErrCustomerCodeExists = 10009
	ErrCustomerHasOrders  = 10010

	// Supplier errors (10011-10020)
	ErrSupplierCodeExists        = 10011
	ErrSupplierHasPurchaseOrders = 10012
	ErrSupplierHasMaterials      = 10013

	// Material errors (10021-10030)
	ErrMaterialCodeExists   = 10021
	ErrMaterialHasStock     = 10022
	ErrMaterialHasUsage     = 10023
	ErrMaterialCategoryUsed = 10024

	// Material Category errors (10071-10080)
	ErrMaterialCategoryCodeExists     = 10071
	ErrMaterialCategoryHasChildren    = 10072
	ErrMaterialCategoryHasMaterials   = 10073
	ErrMaterialCategoryCircularRef    = 10074
	ErrMaterialCategoryParentDisabled = 10075
	ErrMaterialCategoryInvalidPricing = 10076

	// Paper Type errors (10081-10090)
	ErrPaperTypeNotFound     = 10081
	ErrPaperTypeCodeExists   = 10082
	ErrPaperTypeHasMaterials = 10083
	ErrPaperTypeDisabled     = 10084
	ErrPaperTypeNameExists   = 10085

	// Unit errors (10031-10040)
	ErrUnitCodeExists = 10031
	ErrUnitInUse      = 10032

	// Process errors (10041-10050)
	ErrProcessCodeExists = 10041
	ErrProcessInUse      = 10042

	// Equipment errors (10051-10060)
	ErrEquipmentCodeExists = 10051
	ErrEquipmentInUse      = 10052

	// BoxCode errors (20001-20099)
	ErrBoxCodeNotFound       = 20001
	ErrBoxCodeAlreadyPutaway = 20002
	ErrBoxCodeAlreadyPicked  = 20003
	ErrBoxCodeFrozen         = 20004
	ErrBoxCodeExpired        = 20005
	ErrBoxCodeQualityIssue   = 20006
	ErrInsufficientStock     = 20007

	// Order errors (30001-30099)
	ErrOrderNotFound         = 30001
	ErrOrderStatusInvalid    = 30002
	ErrOrderHasOutbound      = 30003
	ErrOrderStatusNotAllowed = 30004

	// Operation errors (40001-40099)
	ErrOperationTimeout       = 40001
	ErrAdjustmentNeedApproval = 40002

	// Dictionary errors (10061-10070)
	ErrDictTypeNotFound   = 10061
	ErrDictTypeCodeExists = 10062
	ErrDictTypeHasItems   = 10063
	ErrDictItemNotFound   = 10064
	ErrDictItemCodeExists = 10065
	ErrInvalidTypeCode    = 10066
	ErrValidationFailed   = 10067
)

// BizError represents a business error
type BizError struct {
	Code    int
	Message string
}

func (e *BizError) Error() string {
	return e.Message
}

// NewBizError creates a new business error
func NewBizError(code int, message string) *BizError {
	return &BizError{
		Code:    code,
		Message: message,
	}
}

// Error messages mapping
var ErrorMessages = map[int]string{
	ErrInvalidCredentials:        "用户名或密码错误",
	ErrUserDisabled:              "用户已被禁用",
	ErrTokenExpired:              "登录已过期，请重新登录",
	ErrTokenInvalid:              "无效的登录凭证",
	ErrOldPasswordWrong:          "原密码错误",
	ErrProductCodeExists:         "成品编码已存在",
	ErrProductHasStock:           "成品存在库存，无法删除",
	ErrWarehouseCodeExists:       "仓库编码已存在",
	ErrWarehouseHasLocations:     "仓库存在库位，无法删除",
	ErrLocationCodeExists:        "库位编码已存在",
	ErrLocationHasStock:          "库位存在库存，无法删除",
	ErrRoleNameExists:            "角色名称已存在",
	ErrRoleHasUsers:              "角色已分配给用户，无法删除",
	ErrCustomerCodeExists:        "客户编码已存在",
	ErrCustomerHasOrders:         "客户已关联销售订单，无法删除",
	ErrSupplierCodeExists:        "供应商编码已存在",
	ErrSupplierHasPurchaseOrders: "供应商已关联采购订单，无法删除",
	ErrSupplierHasMaterials:      "供应商已关联物料，无法删除",
	ErrMaterialCodeExists:        "物料编码已存在",
	ErrMaterialHasStock:          "物料存在库存，无法删除",
	ErrMaterialHasUsage:          "物料已被使用，无法删除",
	ErrMaterialCategoryUsed:      "物料分类已被使用，无法删除",
	// Material Category errors
	ErrMaterialCategoryCodeExists:     "类别编码已存在",
	ErrMaterialCategoryHasChildren:    "该类别下存在子类别，无法删除",
	ErrMaterialCategoryHasMaterials:   "该类别下存在关联物料，无法删除",
	ErrMaterialCategoryCircularRef:    "不能将类别移动到其子类别下",
	ErrMaterialCategoryParentDisabled: "父级类别已禁用，无法启用当前类别",
	ErrMaterialCategoryInvalidPricing: "无效的计价方式",
	// Paper Type errors
	ErrPaperTypeNotFound:      "纸质不存在",
	ErrPaperTypeCodeExists:    "纸质编码已存在",
	ErrPaperTypeHasMaterials:  "该纸质下存在关联物料，无法删除",
	ErrPaperTypeDisabled:      "纸质已禁用，无法关联",
	ErrPaperTypeNameExists:    "纸质名称已存在",
	ErrUnitCodeExists:         "单位编码已存在",
	ErrUnitInUse:              "单位已被使用，无法删除",
	ErrProcessCodeExists:      "工序编码已存在",
	ErrProcessInUse:           "工序已被使用，无法删除",
	ErrEquipmentCodeExists:    "设备编码已存在",
	ErrEquipmentInUse:         "设备已被使用，无法删除",
	ErrBoxCodeNotFound:        "箱码不存在",
	ErrBoxCodeAlreadyPutaway:  "箱码已上架",
	ErrBoxCodeAlreadyPicked:   "箱码已出库",
	ErrBoxCodeFrozen:          "箱码已冻结",
	ErrBoxCodeExpired:         "箱码已过期",
	ErrBoxCodeQualityIssue:    "箱码质量状态异常",
	ErrInsufficientStock:      "库存不足",
	ErrOrderNotFound:          "订单不存在",
	ErrOrderStatusInvalid:     "订单状态不允许操作",
	ErrOrderHasOutbound:       "订单已有出库记录，无法删除",
	ErrOrderStatusNotAllowed:  "订单状态不允许此操作",
	ErrOperationTimeout:       "操作已超时，无法撤销",
	ErrAdjustmentNeedApproval: "调整数量超过阈值，需审批",
	ErrDictTypeNotFound:       "字典类型不存在",
	ErrDictTypeCodeExists:     "字典类型编码已存在",
	ErrDictTypeHasItems:       "字典类型下存在字典项，无法删除",
	ErrDictItemNotFound:       "字典项不存在",
	ErrDictItemCodeExists:     "字典项编码已存在",
	ErrInvalidTypeCode:        "类型编码格式无效",
	ErrValidationFailed:       "参数验证失败",
}

// GetErrorMessage returns the error message for a given code
func GetErrorMessage(code int) string {
	if msg, ok := ErrorMessages[code]; ok {
		return msg
	}
	return "未知错误"
}
