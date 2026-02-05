package service

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/repository"
)

var (
	// ErrOperationLogNotFound is returned when operation log is not found
	ErrOperationLogNotFound = errors.New("操作日志不存在")
)

// OperationLogService handles operation log business logic
type OperationLogService struct {
	logRepo *repository.OperationLogRepository
}

// NewOperationLogService creates a new OperationLogService
func NewOperationLogService() *OperationLogService {
	return &OperationLogService{
		logRepo: repository.NewOperationLogRepository(),
	}
}

// OperationLogListRequest represents the request for listing operation logs
type OperationLogListRequest struct {
	UserID        *uint64 `form:"userId"`
	Username      string  `form:"username"`
	OperationType string  `form:"operationType"`
	StartTime     string  `form:"startTime"`
	EndTime       string  `form:"endTime"`
	Page          int     `form:"page,default=1"`
	PageSize      int     `form:"pageSize,default=10"`
}

// OperationLogListResponse represents an operation log in the list response
type OperationLogListResponse struct {
	ID               uint64 `json:"id"`
	UserID           uint64 `json:"userId"`
	Username         string `json:"username"`
	OperationType    string `json:"operationType"`
	OperationContent string `json:"operationContent"`
	IPAddress        string `json:"ipAddress"`
	RequestURL       string `json:"requestUrl"`
	RequestMethod    string `json:"requestMethod"`
	ResponseCode     int    `json:"responseCode"`
	Duration         int    `json:"duration"`
	CreatedAt        string `json:"createdAt"`
}

// List returns a paginated list of operation logs
func (s *OperationLogService) List(ctx context.Context, req *OperationLogListRequest) ([]OperationLogListResponse, int64, error) {
	// Validate pagination
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}

	query := &repository.OperationLogListQuery{
		UserID:        req.UserID,
		Username:      req.Username,
		OperationType: req.OperationType,
		Page:          req.Page,
		PageSize:      req.PageSize,
	}

	// Parse time filters
	if req.StartTime != "" {
		t, err := time.ParseInLocation("2006-01-02 15:04:05", req.StartTime, time.Local)
		if err == nil {
			query.StartTime = &t
		}
	}
	if req.EndTime != "" {
		t, err := time.ParseInLocation("2006-01-02 15:04:05", req.EndTime, time.Local)
		if err == nil {
			query.EndTime = &t
		}
	}

	logs, total, err := s.logRepo.List(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	// Convert to response
	result := make([]OperationLogListResponse, len(logs))
	for i, log := range logs {
		result[i] = OperationLogListResponse{
			ID:               log.ID,
			UserID:           log.UserID,
			Username:         log.Username,
			OperationType:    log.OperationType,
			OperationContent: log.OperationContent,
			IPAddress:        log.IPAddress,
			RequestURL:       log.RequestURL,
			RequestMethod:    log.RequestMethod,
			ResponseCode:     log.ResponseCode,
			Duration:         log.Duration,
			CreatedAt:        log.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	return result, total, nil
}

// OperationLogDetailResponse represents the detailed operation log response
type OperationLogDetailResponse struct {
	ID               uint64 `json:"id"`
	UserID           uint64 `json:"userId"`
	Username         string `json:"username"`
	OperationType    string `json:"operationType"`
	OperationContent string `json:"operationContent"`
	IPAddress        string `json:"ipAddress"`
	UserAgent        string `json:"userAgent"`
	RequestURL       string `json:"requestUrl"`
	RequestMethod    string `json:"requestMethod"`
	RequestParams    string `json:"requestParams"`
	ResponseCode     int    `json:"responseCode"`
	Duration         int    `json:"duration"`
	CreatedAt        string `json:"createdAt"`
}

// GetByID returns an operation log by ID
func (s *OperationLogService) GetByID(ctx context.Context, id uint64) (*OperationLogDetailResponse, error) {
	log, err := s.logRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOperationLogNotFound
		}
		return nil, err
	}

	return &OperationLogDetailResponse{
		ID:               log.ID,
		UserID:           log.UserID,
		Username:         log.Username,
		OperationType:    log.OperationType,
		OperationContent: log.OperationContent,
		IPAddress:        log.IPAddress,
		UserAgent:        log.UserAgent,
		RequestURL:       log.RequestURL,
		RequestMethod:    log.RequestMethod,
		RequestParams:    log.RequestParams,
		ResponseCode:     log.ResponseCode,
		Duration:         log.Duration,
		CreatedAt:        log.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// CreateLog creates a new operation log entry
func (s *OperationLogService) CreateLog(ctx context.Context, log *model.OperationLog) error {
	return s.logRepo.Create(ctx, log)
}

// GetOperationTypes returns all available operation types
func (s *OperationLogService) GetOperationTypes() []map[string]string {
	return []map[string]string{
		{"value": model.OperationTypeLogin, "label": "登录"},
		{"value": model.OperationTypeLogout, "label": "登出"},
		{"value": model.OperationTypeCreate, "label": "新增"},
		{"value": model.OperationTypeUpdate, "label": "修改"},
		{"value": model.OperationTypeDelete, "label": "删除"},
		{"value": model.OperationTypeInbound, "label": "入库"},
		{"value": model.OperationTypeOutbound, "label": "出库"},
		{"value": model.OperationTypePutaway, "label": "上架"},
		{"value": model.OperationTypePick, "label": "拣货"},
		{"value": model.OperationTypeTransfer, "label": "调拨"},
		{"value": model.OperationTypeSplit, "label": "拆箱"},
		{"value": model.OperationTypeScrap, "label": "报损"},
		{"value": model.OperationTypeInventory, "label": "盘点"},
		{"value": model.OperationTypeAdjustment, "label": "调整"},
		{"value": model.OperationTypeFreeze, "label": "冻结"},
		{"value": model.OperationTypeUnfreeze, "label": "解冻"},
		{"value": model.OperationTypeQualityChange, "label": "质量状态变更"},
	}
}
