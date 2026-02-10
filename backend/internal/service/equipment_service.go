package service

import (
	"context"
	"errors"
	"time"

	"wms/internal/model"
	"wms/internal/repository"

	"gorm.io/gorm"
)

var (
	ErrEquipmentNotFound   = errors.New("设备不存在")
	ErrEquipmentCodeExists = errors.New("设备编码已存在")
	ErrEquipmentInUse      = errors.New("设备已被使用，无法删除")
)

// EquipmentService handles equipment business logic
type EquipmentService struct {
	equipmentRepo *repository.EquipmentRepository
	userRepo      *repository.UserRepository
}

// NewEquipmentService creates a new EquipmentService
func NewEquipmentService() *EquipmentService {
	return &EquipmentService{
		equipmentRepo: repository.NewEquipmentRepository(),
		userRepo:      repository.NewUserRepository(),
	}
}

// EquipmentListRequest represents the request for listing equipment
type EquipmentListRequest struct {
	Code          string `form:"code"`
	Name          string `form:"name"`
	EquipmentType string `form:"equipmentType"`
	Status        string `form:"status"`
	Page          int    `form:"page,default=1"`
	PageSize      int    `form:"pageSize,default=10"`
}

// EquipmentListResponse represents equipment in the list response
type EquipmentListResponse struct {
	ID            uint64   `json:"id"`
	Code          string   `json:"code"`
	Name          string   `json:"name"`
	EquipmentType string   `json:"equipmentType"`
	Model         string   `json:"model"`
	DailyCapacity *float64 `json:"dailyCapacity"`
	MaxColors     *int     `json:"maxColors"`
	Status        string   `json:"status"`
	Location      string   `json:"location"`
	CreatedAt     string   `json:"createdAt"`
}

// List returns a paginated list of equipment
func (s *EquipmentService) List(ctx context.Context, req *EquipmentListRequest) ([]EquipmentListResponse, int64, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 10
	}

	query := &repository.EquipmentListQuery{
		Code:          req.Code,
		Name:          req.Name,
		EquipmentType: req.EquipmentType,
		Status:        req.Status,
		Page:          req.Page,
		PageSize:      req.PageSize,
	}

	equipments, total, err := s.equipmentRepo.List(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	result := make([]EquipmentListResponse, len(equipments))
	for i, e := range equipments {
		result[i] = EquipmentListResponse{
			ID:            e.ID,
			Code:          e.Code,
			Name:          e.Name,
			EquipmentType: e.EquipmentType,
			Model:         e.Model,
			DailyCapacity: e.DailyCapacity,
			MaxColors:     e.MaxColors,
			Status:        string(e.Status),
			Location:      e.Location,
			CreatedAt:     e.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	return result, total, nil
}

// CreateEquipmentRequest represents the request for creating equipment
type CreateEquipmentRequest struct {
	Code              string   `json:"code" binding:"required,min=1,max=50"`
	Name              string   `json:"name" binding:"required,min=1,max=200"`
	EquipmentType     string   `json:"equipmentType" binding:"required,max=50"`
	Model             string   `json:"model" binding:"max=100"`
	DailyCapacity     *float64 `json:"dailyCapacity"`
	MaxWidth          *float64 `json:"maxWidth"`
	MaxLength         *float64 `json:"maxLength"`
	MaxColors         *int     `json:"maxColors"`
	Status            string   `json:"status" binding:"omitempty,oneof=normal maintenance disabled"`
	Location          string   `json:"location" binding:"max=200"`
	PurchaseDate      string   `json:"purchaseDate"`
	PurchasePrice     *float64 `json:"purchasePrice"`
	DepreciationYears *int     `json:"depreciationYears"`
	Remark            string   `json:"remark"`
}

// Create creates new equipment
func (s *EquipmentService) Create(ctx context.Context, req *CreateEquipmentRequest) (*model.Equipment, error) {
	exists, err := s.equipmentRepo.ExistsByCode(ctx, req.Code, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrEquipmentCodeExists
	}

	status := model.EquipmentStatus(req.Status)
	if status == "" {
		status = model.EquipmentStatusNormal
	}

	equipment := &model.Equipment{
		Code:              req.Code,
		Name:              req.Name,
		EquipmentType:     req.EquipmentType,
		Model:             req.Model,
		DailyCapacity:     req.DailyCapacity,
		MaxWidth:          req.MaxWidth,
		MaxLength:         req.MaxLength,
		MaxColors:         req.MaxColors,
		Status:            status,
		Location:          req.Location,
		PurchasePrice:     req.PurchasePrice,
		DepreciationYears: req.DepreciationYears,
		Remark:            req.Remark,
	}

	if req.PurchaseDate != "" {
		purchaseDate, err := time.Parse("2006-01-02", req.PurchaseDate)
		if err == nil {
			equipment.PurchaseDate = &purchaseDate
		}
	}

	if err := s.equipmentRepo.Create(ctx, equipment); err != nil {
		return nil, err
	}

	return equipment, nil
}

// EquipmentDetailResponse represents the detailed equipment response
type EquipmentDetailResponse struct {
	ID                uint64   `json:"id"`
	Code              string   `json:"code"`
	Name              string   `json:"name"`
	EquipmentType     string   `json:"equipmentType"`
	Model             string   `json:"model"`
	DailyCapacity     *float64 `json:"dailyCapacity"`
	MaxWidth          *float64 `json:"maxWidth"`
	MaxLength         *float64 `json:"maxLength"`
	MaxColors         *int     `json:"maxColors"`
	Status            string   `json:"status"`
	Location          string   `json:"location"`
	PurchaseDate      string   `json:"purchaseDate"`
	PurchasePrice     *float64 `json:"purchasePrice"`
	DepreciationYears *int     `json:"depreciationYears"`
	Remark            string   `json:"remark"`
	CreatedBy         string   `json:"createdBy"`
	CreatedAt         string   `json:"createdAt"`
	UpdatedBy         string   `json:"updatedBy"`
	UpdatedAt         string   `json:"updatedAt"`
}

// GetByID returns equipment by ID
func (s *EquipmentService) GetByID(ctx context.Context, id uint64) (*EquipmentDetailResponse, error) {
	equipment, err := s.equipmentRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrEquipmentNotFound
		}
		return nil, err
	}

	createdByName := ""
	if user, err := s.userRepo.FindByID(ctx, equipment.CreatedBy); err == nil {
		createdByName = user.Name
	}
	updatedByName := ""
	if user, err := s.userRepo.FindByID(ctx, equipment.UpdatedBy); err == nil {
		updatedByName = user.Name
	}

	resp := &EquipmentDetailResponse{
		ID:                equipment.ID,
		Code:              equipment.Code,
		Name:              equipment.Name,
		EquipmentType:     equipment.EquipmentType,
		Model:             equipment.Model,
		DailyCapacity:     equipment.DailyCapacity,
		MaxWidth:          equipment.MaxWidth,
		MaxLength:         equipment.MaxLength,
		MaxColors:         equipment.MaxColors,
		Status:            string(equipment.Status),
		Location:          equipment.Location,
		PurchasePrice:     equipment.PurchasePrice,
		DepreciationYears: equipment.DepreciationYears,
		Remark:            equipment.Remark,
		CreatedBy:         createdByName,
		CreatedAt:         equipment.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedBy:         updatedByName,
		UpdatedAt:         equipment.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	if equipment.PurchaseDate != nil {
		resp.PurchaseDate = equipment.PurchaseDate.Format("2006-01-02")
	}

	return resp, nil
}

// UpdateEquipmentRequest represents the request for updating equipment
type UpdateEquipmentRequest struct {
	Code              string   `json:"code" binding:"required,min=1,max=50"`
	Name              string   `json:"name" binding:"required,min=1,max=200"`
	EquipmentType     string   `json:"equipmentType" binding:"required,max=50"`
	Model             string   `json:"model" binding:"max=100"`
	DailyCapacity     *float64 `json:"dailyCapacity"`
	MaxWidth          *float64 `json:"maxWidth"`
	MaxLength         *float64 `json:"maxLength"`
	MaxColors         *int     `json:"maxColors"`
	Status            string   `json:"status" binding:"omitempty,oneof=normal maintenance disabled"`
	Location          string   `json:"location" binding:"max=200"`
	PurchaseDate      string   `json:"purchaseDate"`
	PurchasePrice     *float64 `json:"purchasePrice"`
	DepreciationYears *int     `json:"depreciationYears"`
	Remark            string   `json:"remark"`
}

// Update updates equipment
func (s *EquipmentService) Update(ctx context.Context, id uint64, req *UpdateEquipmentRequest) error {
	equipment, err := s.equipmentRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrEquipmentNotFound
		}
		return err
	}

	if req.Code != equipment.Code {
		exists, err := s.equipmentRepo.ExistsByCode(ctx, req.Code, id)
		if err != nil {
			return err
		}
		if exists {
			return ErrEquipmentCodeExists
		}
	}

	equipment.Code = req.Code
	equipment.Name = req.Name
	equipment.EquipmentType = req.EquipmentType
	equipment.Model = req.Model
	equipment.DailyCapacity = req.DailyCapacity
	equipment.MaxWidth = req.MaxWidth
	equipment.MaxLength = req.MaxLength
	equipment.MaxColors = req.MaxColors
	if req.Status != "" {
		equipment.Status = model.EquipmentStatus(req.Status)
	}
	equipment.Location = req.Location
	equipment.PurchasePrice = req.PurchasePrice
	equipment.DepreciationYears = req.DepreciationYears
	equipment.Remark = req.Remark

	if req.PurchaseDate != "" {
		purchaseDate, err := time.Parse("2006-01-02", req.PurchaseDate)
		if err == nil {
			equipment.PurchaseDate = &purchaseDate
		}
	} else {
		equipment.PurchaseDate = nil
	}

	return s.equipmentRepo.Update(ctx, equipment)
}

// Delete deletes equipment
func (s *EquipmentService) Delete(ctx context.Context, id uint64) error {
	_, err := s.equipmentRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrEquipmentNotFound
		}
		return err
	}

	inUse, err := s.equipmentRepo.IsInUse(ctx, id)
	if err != nil {
		return err
	}
	if inUse {
		return ErrEquipmentInUse
	}

	return s.equipmentRepo.Delete(ctx, id)
}

// EquipmentOption represents equipment option for dropdown
type EquipmentOption struct {
	ID            uint64   `json:"id"`
	Code          string   `json:"code"`
	Name          string   `json:"name"`
	EquipmentType string   `json:"equipmentType"`
	DailyCapacity *float64 `json:"dailyCapacity"`
}

// GetAllOptions returns all equipment for dropdown
func (s *EquipmentService) GetAllOptions(ctx context.Context, equipmentType string) ([]EquipmentOption, error) {
	equipments, err := s.equipmentRepo.GetAll(ctx, equipmentType)
	if err != nil {
		return nil, err
	}

	result := make([]EquipmentOption, len(equipments))
	for i, e := range equipments {
		result[i] = EquipmentOption{
			ID:            e.ID,
			Code:          e.Code,
			Name:          e.Name,
			EquipmentType: e.EquipmentType,
			DailyCapacity: e.DailyCapacity,
		}
	}

	return result, nil
}

// MaintenanceRecordResponse represents a maintenance record in the response
type MaintenanceRecordResponse struct {
	ID                  uint64  `json:"id"`
	EquipmentID         uint64  `json:"equipmentId"`
	MaintenanceType     string  `json:"maintenanceType"`
	MaintenanceDate     string  `json:"maintenanceDate"`
	Description         string  `json:"description"`
	Cost                float64 `json:"cost"`
	PerformedBy         string  `json:"performedBy"`
	NextMaintenanceDate string  `json:"nextMaintenanceDate"`
	Remark              string  `json:"remark"`
}

// GetMaintenanceRecords returns maintenance records for equipment
func (s *EquipmentService) GetMaintenanceRecords(ctx context.Context, equipmentID uint64) ([]MaintenanceRecordResponse, error) {
	records, err := s.equipmentRepo.ListMaintenanceRecords(ctx, equipmentID)
	if err != nil {
		return nil, err
	}

	result := make([]MaintenanceRecordResponse, len(records))
	for i, r := range records {
		result[i] = MaintenanceRecordResponse{
			ID:              r.ID,
			EquipmentID:     r.EquipmentID,
			MaintenanceType: string(r.MaintenanceType),
			MaintenanceDate: r.MaintenanceDate.Format("2006-01-02"),
			Description:     r.Description,
			Cost:            r.Cost,
			PerformedBy:     r.PerformedBy,
			Remark:          r.Remark,
		}
		if r.NextMaintenanceDate != nil {
			result[i].NextMaintenanceDate = r.NextMaintenanceDate.Format("2006-01-02")
		}
	}

	return result, nil
}

// CreateMaintenanceRecordRequest represents the request for creating a maintenance record
type CreateMaintenanceRecordRequest struct {
	MaintenanceType     string  `json:"maintenanceType" binding:"required,oneof=routine repair overhaul"`
	MaintenanceDate     string  `json:"maintenanceDate" binding:"required"`
	Description         string  `json:"description"`
	Cost                float64 `json:"cost"`
	PerformedBy         string  `json:"performedBy"`
	NextMaintenanceDate string  `json:"nextMaintenanceDate"`
	Remark              string  `json:"remark"`
}

// CreateMaintenanceRecord creates a new maintenance record
func (s *EquipmentService) CreateMaintenanceRecord(ctx context.Context, equipmentID uint64, req *CreateMaintenanceRecordRequest) error {
	_, err := s.equipmentRepo.FindByID(ctx, equipmentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrEquipmentNotFound
		}
		return err
	}

	maintenanceDate, err := time.Parse("2006-01-02", req.MaintenanceDate)
	if err != nil {
		return errors.New("无效的维护日期格式")
	}

	record := &model.EquipmentMaintenanceRecord{
		EquipmentID:     equipmentID,
		MaintenanceType: model.MaintenanceType(req.MaintenanceType),
		MaintenanceDate: maintenanceDate,
		Description:     req.Description,
		Cost:            req.Cost,
		PerformedBy:     req.PerformedBy,
		Remark:          req.Remark,
	}

	if req.NextMaintenanceDate != "" {
		nextDate, err := time.Parse("2006-01-02", req.NextMaintenanceDate)
		if err == nil {
			record.NextMaintenanceDate = &nextDate
		}
	}

	return s.equipmentRepo.CreateMaintenanceRecord(ctx, record)
}
