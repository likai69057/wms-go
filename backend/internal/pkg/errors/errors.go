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
	ErrInvalidCredentials:     "用户名或密码错误",
	ErrUserDisabled:           "用户已被禁用",
	ErrTokenExpired:           "登录已过期，请重新登录",
	ErrTokenInvalid:           "无效的登录凭证",
	ErrOldPasswordWrong:       "原密码错误",
	ErrProductCodeExists:      "成品编码已存在",
	ErrProductHasStock:        "成品存在库存，无法删除",
	ErrWarehouseCodeExists:    "仓库编码已存在",
	ErrWarehouseHasLocations:  "仓库存在库位，无法删除",
	ErrLocationCodeExists:     "库位编码已存在",
	ErrLocationHasStock:       "库位存在库存，无法删除",
	ErrRoleNameExists:         "角色名称已存在",
	ErrRoleHasUsers:           "角色已分配给用户，无法删除",
	ErrCustomerCodeExists:     "客户编码已存在",
	ErrCustomerHasOrders:      "客户已关联销售订单，无法删除",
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
}

// GetErrorMessage returns the error message for a given code
func GetErrorMessage(code int) string {
	if msg, ok := ErrorMessages[code]; ok {
		return msg
	}
	return "未知错误"
}
