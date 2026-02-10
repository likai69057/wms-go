package service

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/repository"
)

var (
	ErrProcessNotFound   = errors.New("工序不存在")
	ErrProcessCodeExists = errors.New("工序编码已存在")
	ErrProcessInUse      = errors.New("工序已被使用，无法删除")
)

// ProcessService handles process business logic
type ProcessService struct {
	processRepo *repository.ProcessRepository
	userRepo    *repository.UserRepository
}

// NewProcessService creates a new ProcessService
func NewProcessService() *ProcessService {
	return &ProcessService{
		processRepo: repository.NewProcessRepository(),
		userRepo:    repository.NewUserRepository(),
	}
}

// ProcessListRequest represents the request for listing processes
type ProcessListRequest struct {
	Code        string `form:"code"`
	Name        string `form:"name"`
	ProcessType string `form:"processType"`
	Page        int    `form:"page,default=1"`
	PageSize    int    `form:"pageSize,default=10"`
}

// ProcessListResponse represents a process in the list response
type ProcessListResponse struct {
	ID               uint64   `json:"id"`
	Code             string   `json:"code"`
	Name             string   `json:"name"`
	ProcessType      string   `json:"processType"`
	StandardTime     *float64 `json:"standardTime"`
	StandardLossRate float64  `json:"standardLossRate"`
	PricingMethod    string   `json:"pricingMethod"`
	UnitPrice        float64  `json:"unitPrice"`
	EquipmentType    string   `json:"equipmentType"`
	CanOutsource     bool     `json:"canOutsource"`
	CreatedAt        string   `json:"createdAt"`
}

// List returns a paginated list of processes
func (s *ProcessService) List(ctx context.Context, req *ProcessListRequest) ([]ProcessListResponse, int64, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}

	query := &repository.ProcessListQuery{
		Code:        req.Code,
		Name:        req.Name,
		ProcessType: req.ProcessType,
		Page:        req.Page,
		PageSize:    req.PageSize,
	}

	processes, total, err := s.processRepo.List(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	result := make([]ProcessListResponse, len(processes))
	for i, p := range processes {
		result[i] = ProcessListResponse{
			ID:               p.ID,
			Code:             p.Code,
			Name:             p.Name,
			ProcessType:      p.ProcessType,
			StandardTime:     p.StandardTime,
			StandardLossRate: p.StandardLossRate,
			PricingMethod:    string(p.PricingMethod),
			UnitPrice:        p.UnitPrice,
			EquipmentType:    p.EquipmentType,
			CanOutsource:     p.CanOutsource,
			CreatedAt:        p.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	return result, total, nil
}

// CreateProcessRequest represents the request for creating a process
type CreateProcessRequest struct {
	Code             string   `json:"code" binding:"required,min=1,max=50"`
	Name             string   `json:"name" binding:"required,min=1,max=100"`
	ProcessType      string   `json:"processType" binding:"max=50"`
	StandardTime     *float64 `json:"standardTime"`
	StandardLossRate float64  `json:"standardLossRate"`
	PricingMethod    string   `json:"pricingMethod" binding:"omitempty,oneof=piece area color"`
	UnitPrice        float64  `json:"unitPrice"`
	EquipmentType    string   `json:"equipmentType" binding:"max=50"`
	CanOutsource     bool     `json:"canOutsource"`
	Remark           string   `json:"remark"`
}

// Create creates a new process
func (s *ProcessService) Create(ctx context.Context, req *CreateProcessRequest) (*model.Process, error) {
	exists, err := s.processRepo.ExistsByCode(ctx, req.Code, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrProcessCodeExists
	}

	pricingMethod := model.PricingMethod(req.PricingMethod)
	if pricingMethod == "" {
		pricingMethod = model.PricingMethodPiece
	}

	process := &model.Process{
		Code:             req.Code,
		Name:             req.Name,
		ProcessType:      req.ProcessType,
		StandardTime:     req.StandardTime,
		StandardLossRate: req.StandardLossRate,
		PricingMethod:    pricingMethod,
		UnitPrice:        req.UnitPrice,
		EquipmentType:    req.EquipmentType,
		CanOutsource:     req.CanOutsource,
		Remark:           req.Remark,
	}

	if err := s.processRepo.Create(ctx, process); err != nil {
		return nil, err
	}

	return process, nil
}

// ProcessDetailResponse represents the detailed process response
type ProcessDetailResponse struct {
	ID               uint64   `json:"id"`
	Code             string   `json:"code"`
	Name             string   `json:"name"`
	ProcessType      string   `json:"processType"`
	StandardTime     *float64 `json:"standardTime"`
	StandardLossRate float64  `json:"standardLossRate"`
	PricingMethod    string   `json:"pricingMethod"`
	UnitPrice        float64  `json:"unitPrice"`
	EquipmentType    string   `json:"equipmentType"`
	CanOutsource     bool     `json:"canOutsource"`
	Remark           string   `json:"remark"`
	CreatedBy        string   `json:"createdBy"`
	CreatedAt        string   `json:"createdAt"`
	UpdatedBy        string   `json:"updatedBy"`
	UpdatedAt        string   `json:"updatedAt"`
}

// GetByID returns a process by ID
func (s *ProcessService) GetByID(ctx context.Context, id uint64) (*ProcessDetailResponse, error) {
	process, err := s.processRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProcessNotFound
		}
		return nil, err
	}

	createdByName := ""
	if user, err := s.userRepo.FindByID(ctx, process.CreatedBy); err == nil {
		createdByName = user.Name
	}
	updatedByName := ""
	if user, err := s.userRepo.FindByID(ctx, process.UpdatedBy); err == nil {
		updatedByName = user.Name
	}

	return &ProcessDetailResponse{
		ID:               process.ID,
		Code:             process.Code,
		Name:             process.Name,
		ProcessType:      process.ProcessType,
		StandardTime:     process.StandardTime,
		StandardLossRate: process.StandardLossRate,
		PricingMethod:    string(process.PricingMethod),
		UnitPrice:        process.UnitPrice,
		EquipmentType:    process.EquipmentType,
		CanOutsource:     process.CanOutsource,
		Remark:           process.Remark,
		CreatedBy:        createdByName,
		CreatedAt:        process.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedBy:        updatedByName,
		UpdatedAt:        process.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

// UpdateProcessRequest represents the request for updating a process
type UpdateProcessRequest struct {
	Code             string   `json:"code" binding:"required,min=1,max=50"`
	Name             string   `json:"name" binding:"required,min=1,max=100"`
	ProcessType      string   `json:"processType" binding:"max=50"`
	StandardTime     *float64 `json:"standardTime"`
	StandardLossRate float64  `json:"standardLossRate"`
	PricingMethod    string   `json:"pricingMethod" binding:"omitempty,oneof=piece area color"`
	UnitPrice        float64  `json:"unitPrice"`
	EquipmentType    string   `json:"equipmentType" binding:"max=50"`
	CanOutsource     bool     `json:"canOutsource"`
	Remark           string   `json:"remark"`
}

// Update updates a process
func (s *ProcessService) Update(ctx context.Context, id uint64, req *UpdateProcessRequest) error {
	process, err := s.processRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrProcessNotFound
		}
		return err
	}

	if req.Code != process.Code {
		exists, err := s.processRepo.ExistsByCode(ctx, req.Code, id)
		if err != nil {
			return err
		}
		if exists {
			return ErrProcessCodeExists
		}
	}

	process.Code = req.Code
	process.Name = req.Name
	process.ProcessType = req.ProcessType
	process.StandardTime = req.StandardTime
	process.StandardLossRate = req.StandardLossRate
	if req.PricingMethod != "" {
		process.PricingMethod = model.PricingMethod(req.PricingMethod)
	}
	process.UnitPrice = req.UnitPrice
	process.EquipmentType = req.EquipmentType
	process.CanOutsource = req.CanOutsource
	process.Remark = req.Remark

	return s.processRepo.Update(ctx, process)
}

// Delete deletes a process
func (s *ProcessService) Delete(ctx context.Context, id uint64) error {
	_, err := s.processRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrProcessNotFound
		}
		return err
	}

	inUse, err := s.processRepo.IsInUse(ctx, id)
	if err != nil {
		return err
	}
	if inUse {
		return ErrProcessInUse
	}

	return s.processRepo.Delete(ctx, id)
}

// ProcessOption represents a process option for dropdown
type ProcessOption struct {
	ID            uint64 `json:"id"`
	Code          string `json:"code"`
	Name          string `json:"name"`
	ProcessType   string `json:"processType"`
	EquipmentType string `json:"equipmentType"`
}

// GetAllOptions returns all processes for dropdown
func (s *ProcessService) GetAllOptions(ctx context.Context) ([]ProcessOption, error) {
	processes, err := s.processRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]ProcessOption, len(processes))
	for i, p := range processes {
		result[i] = ProcessOption{
			ID:            p.ID,
			Code:          p.Code,
			Name:          p.Name,
			ProcessType:   p.ProcessType,
			EquipmentType: p.EquipmentType,
		}
	}

	return result, nil
}
