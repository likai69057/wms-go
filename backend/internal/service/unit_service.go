package service

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/repository"
)

var (
	ErrUnitNotFound   = errors.New("单位不存在")
	ErrUnitCodeExists = errors.New("单位编码已存在")
	ErrUnitInUse      = errors.New("单位已被使用，无法删除")
)

// UnitService handles unit business logic
type UnitService struct {
	unitRepo *repository.UnitRepository
}

// NewUnitService creates a new UnitService
func NewUnitService() *UnitService {
	return &UnitService{
		unitRepo: repository.NewUnitRepository(),
	}
}

// UnitResponse represents a unit in the response
type UnitResponse struct {
	ID              uint64 `json:"id"`
	Code            string `json:"code"`
	Name            string `json:"name"`
	Symbol          string `json:"symbol"`
	PrecisionDigits int    `json:"precisionDigits"`
}

// UnitOption represents a unit option for dropdown selection
type UnitOption struct {
	ID   uint64 `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// GetOptions returns all units as options for dropdown selection
func (s *UnitService) GetOptions(ctx context.Context) ([]UnitOption, error) {
	units, err := s.unitRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]UnitOption, len(units))
	for i, u := range units {
		result[i] = UnitOption{
			ID:   u.ID,
			Code: u.Code,
			Name: u.Name,
		}
	}

	return result, nil
}

// List returns all units
func (s *UnitService) List(ctx context.Context) ([]UnitResponse, error) {
	units, err := s.unitRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]UnitResponse, len(units))
	for i, u := range units {
		result[i] = UnitResponse{
			ID:              u.ID,
			Code:            u.Code,
			Name:            u.Name,
			Symbol:          u.Symbol,
			PrecisionDigits: u.PrecisionDigits,
		}
	}

	return result, nil
}

// CreateUnitRequest represents the request for creating a unit
type CreateUnitRequest struct {
	Code            string `json:"code" binding:"required,min=1,max=20"`
	Name            string `json:"name" binding:"required,min=1,max=50"`
	Symbol          string `json:"symbol" binding:"max=10"`
	PrecisionDigits int    `json:"precisionDigits"`
}

// Create creates a new unit
func (s *UnitService) Create(ctx context.Context, req *CreateUnitRequest) (*model.Unit, error) {
	exists, err := s.unitRepo.ExistsByCode(ctx, req.Code, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrUnitCodeExists
	}

	unit := &model.Unit{
		Code:            req.Code,
		Name:            req.Name,
		Symbol:          req.Symbol,
		PrecisionDigits: req.PrecisionDigits,
	}

	if err := s.unitRepo.Create(ctx, unit); err != nil {
		return nil, err
	}

	return unit, nil
}

// GetByID returns a unit by ID
func (s *UnitService) GetByID(ctx context.Context, id uint64) (*UnitResponse, error) {
	unit, err := s.unitRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUnitNotFound
		}
		return nil, err
	}

	return &UnitResponse{
		ID:              unit.ID,
		Code:            unit.Code,
		Name:            unit.Name,
		Symbol:          unit.Symbol,
		PrecisionDigits: unit.PrecisionDigits,
	}, nil
}

// UpdateUnitRequest represents the request for updating a unit
type UpdateUnitRequest struct {
	Code            string `json:"code" binding:"required,min=1,max=20"`
	Name            string `json:"name" binding:"required,min=1,max=50"`
	Symbol          string `json:"symbol" binding:"max=10"`
	PrecisionDigits int    `json:"precisionDigits"`
}

// Update updates a unit
func (s *UnitService) Update(ctx context.Context, id uint64, req *UpdateUnitRequest) error {
	unit, err := s.unitRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUnitNotFound
		}
		return err
	}

	if req.Code != unit.Code {
		exists, err := s.unitRepo.ExistsByCode(ctx, req.Code, id)
		if err != nil {
			return err
		}
		if exists {
			return ErrUnitCodeExists
		}
	}

	unit.Code = req.Code
	unit.Name = req.Name
	unit.Symbol = req.Symbol
	unit.PrecisionDigits = req.PrecisionDigits

	return s.unitRepo.Update(ctx, unit)
}

// Delete deletes a unit
func (s *UnitService) Delete(ctx context.Context, id uint64) error {
	_, err := s.unitRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUnitNotFound
		}
		return err
	}

	inUse, err := s.unitRepo.IsInUse(ctx, id)
	if err != nil {
		return err
	}
	if inUse {
		return ErrUnitInUse
	}

	return s.unitRepo.Delete(ctx, id)
}

// ConversionResponse represents a unit conversion in the response
type ConversionResponse struct {
	ID             uint64  `json:"id"`
	FromUnitID     uint64  `json:"fromUnitId"`
	FromUnitName   string  `json:"fromUnitName"`
	ToUnitID       uint64  `json:"toUnitId"`
	ToUnitName     string  `json:"toUnitName"`
	ConversionRate float64 `json:"conversionRate"`
}

// ListConversions returns all unit conversions
func (s *UnitService) ListConversions(ctx context.Context) ([]ConversionResponse, error) {
	conversions, err := s.unitRepo.ListConversions(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]ConversionResponse, len(conversions))
	for i, c := range conversions {
		result[i] = ConversionResponse{
			ID:             c.ID,
			FromUnitID:     c.FromUnitID,
			ToUnitID:       c.ToUnitID,
			ConversionRate: c.ConversionRate,
		}
		if c.FromUnit != nil {
			result[i].FromUnitName = c.FromUnit.Name
		}
		if c.ToUnit != nil {
			result[i].ToUnitName = c.ToUnit.Name
		}
	}

	return result, nil
}

// CreateConversionRequest represents the request for creating a unit conversion
type CreateConversionRequest struct {
	FromUnitID     uint64  `json:"fromUnitId" binding:"required"`
	ToUnitID       uint64  `json:"toUnitId" binding:"required"`
	ConversionRate float64 `json:"conversionRate" binding:"required,gt=0"`
}

// CreateConversion creates a new unit conversion
func (s *UnitService) CreateConversion(ctx context.Context, req *CreateConversionRequest) (*model.UnitConversion, error) {
	conversion := &model.UnitConversion{
		FromUnitID:     req.FromUnitID,
		ToUnitID:       req.ToUnitID,
		ConversionRate: req.ConversionRate,
	}

	if err := s.unitRepo.CreateConversion(ctx, conversion); err != nil {
		return nil, err
	}

	return conversion, nil
}

// Convert converts a quantity from one unit to another
func (s *UnitService) Convert(ctx context.Context, quantity float64, fromUnitID, toUnitID uint64) (float64, error) {
	if fromUnitID == toUnitID {
		return quantity, nil
	}

	conversion, err := s.unitRepo.GetConversion(ctx, fromUnitID, toUnitID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Try reverse conversion
			reverseConversion, err := s.unitRepo.GetConversion(ctx, toUnitID, fromUnitID)
			if err != nil {
				return 0, errors.New("单位换算关系不存在")
			}
			return quantity / reverseConversion.ConversionRate, nil
		}
		return 0, err
	}

	return quantity * conversion.ConversionRate, nil
}
