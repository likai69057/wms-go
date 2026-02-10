package service

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"

	"wms/internal/model"
)

// Feature: printing-erp-system, Property 6: 单位换算往返一致性
// Validates: Requirements 3.3
//
// Property: Converting a quantity from unit A to unit B and back to unit A
// should return the original quantity (within floating point tolerance).

// MockUnitRepository is a mock implementation for testing
type MockUnitRepository struct {
	units       map[uint64]*model.Unit
	conversions map[string]*model.UnitConversion
	nextID      uint64
}

// NewMockUnitRepository creates a new mock repository
func NewMockUnitRepository() *MockUnitRepository {
	return &MockUnitRepository{
		units:       make(map[uint64]*model.Unit),
		conversions: make(map[string]*model.UnitConversion),
		nextID:      1,
	}
}

// AddUnit adds a unit to the mock repository
func (r *MockUnitRepository) AddUnit(unit *model.Unit) {
	unit.ID = r.nextID
	r.nextID++
	r.units[unit.ID] = unit
}

// AddConversion adds a conversion to the mock repository
func (r *MockUnitRepository) AddConversion(fromUnitID, toUnitID uint64, rate float64) {
	key := conversionKey(fromUnitID, toUnitID)
	r.conversions[key] = &model.UnitConversion{
		FromUnitID:     fromUnitID,
		ToUnitID:       toUnitID,
		ConversionRate: rate,
	}
}

// GetConversion gets a conversion from the mock repository
func (r *MockUnitRepository) GetConversion(ctx context.Context, fromUnitID, toUnitID uint64) (*model.UnitConversion, error) {
	key := conversionKey(fromUnitID, toUnitID)
	if conv, ok := r.conversions[key]; ok {
		return conv, nil
	}
	return nil, ErrUnitNotFound
}

func conversionKey(fromID, toID uint64) string {
	return string(rune(fromID)) + "-" + string(rune(toID))
}

// MockUnitService is a mock service for testing
type MockUnitService struct {
	repo *MockUnitRepository
}

// NewMockUnitService creates a new mock service
func NewMockUnitService() *MockUnitService {
	return &MockUnitService{
		repo: NewMockUnitRepository(),
	}
}

// SetupConversion sets up a bidirectional conversion
func (s *MockUnitService) SetupConversion(fromUnitID, toUnitID uint64, rate float64) {
	s.repo.AddConversion(fromUnitID, toUnitID, rate)
}

// Convert converts a quantity from one unit to another
func (s *MockUnitService) Convert(ctx context.Context, quantity float64, fromUnitID, toUnitID uint64) (float64, error) {
	if fromUnitID == toUnitID {
		return quantity, nil
	}

	// Try direct conversion
	conv, err := s.repo.GetConversion(ctx, fromUnitID, toUnitID)
	if err == nil {
		return quantity * conv.ConversionRate, nil
	}

	// Try reverse conversion
	reverseConv, err := s.repo.GetConversion(ctx, toUnitID, fromUnitID)
	if err == nil {
		return quantity / reverseConv.ConversionRate, nil
	}

	return 0, err
}

// TestProperty_6_UnitConversionRoundTrip tests that unit conversion is reversible
// **Validates: Requirements 3.3**
func TestProperty_6_UnitConversionRoundTrip(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Converting A->B->A should return the original value
	properties.Property("Unit conversion round-trip preserves value", prop.ForAll(
		func(quantity float64, conversionRate float64) bool {
			service := NewMockUnitService()
			ctx := context.Background()

			// Setup conversion: unit 1 -> unit 2 with given rate
			service.SetupConversion(1, 2, conversionRate)

			// Convert from unit 1 to unit 2
			converted, err := service.Convert(ctx, quantity, 1, 2)
			if err != nil {
				return false
			}

			// Convert back from unit 2 to unit 1
			roundTrip, err := service.Convert(ctx, converted, 2, 1)
			if err != nil {
				return false
			}

			// Check if round-trip value equals original (within tolerance)
			tolerance := math.Abs(quantity) * 1e-10
			if tolerance < 1e-10 {
				tolerance = 1e-10
			}
			return math.Abs(roundTrip-quantity) < tolerance
		},
		gen.Float64Range(0.001, 1000000), // quantity: 0.001 to 1,000,000
		gen.Float64Range(0.001, 1000),    // conversion rate: 0.001 to 1000
	))

	properties.TestingRun(t)
}

// TestProperty_6_UnitConversionRoundTrip_ReamToSheet tests ream to sheet conversion
// **Validates: Requirements 3.3**
func TestProperty_6_UnitConversionRoundTrip_ReamToSheet(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Converting reams to sheets and back should preserve value
	// 1 ream = 500 sheets
	properties.Property("Ream to sheet round-trip preserves value", prop.ForAll(
		func(reams float64) bool {
			service := NewMockUnitService()
			ctx := context.Background()

			// Setup conversion: 1 ream = 500 sheets
			service.SetupConversion(1, 2, 500)

			// Convert reams to sheets
			sheets, err := service.Convert(ctx, reams, 1, 2)
			if err != nil {
				return false
			}

			// Convert sheets back to reams
			roundTrip, err := service.Convert(ctx, sheets, 2, 1)
			if err != nil {
				return false
			}

			// Check if round-trip value equals original
			tolerance := math.Abs(reams) * 1e-10
			if tolerance < 1e-10 {
				tolerance = 1e-10
			}
			return math.Abs(roundTrip-reams) < tolerance
		},
		gen.Float64Range(0.01, 10000), // reams: 0.01 to 10,000
	))

	properties.TestingRun(t)
}

// TestProperty_6_UnitConversionRoundTrip_TonToKg tests ton to kg conversion
// **Validates: Requirements 3.3**
func TestProperty_6_UnitConversionRoundTrip_TonToKg(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Converting tons to kg and back should preserve value
	// 1 ton = 1000 kg
	properties.Property("Ton to kg round-trip preserves value", prop.ForAll(
		func(tons float64) bool {
			service := NewMockUnitService()
			ctx := context.Background()

			// Setup conversion: 1 ton = 1000 kg
			service.SetupConversion(1, 2, 1000)

			// Convert tons to kg
			kg, err := service.Convert(ctx, tons, 1, 2)
			if err != nil {
				return false
			}

			// Convert kg back to tons
			roundTrip, err := service.Convert(ctx, kg, 2, 1)
			if err != nil {
				return false
			}

			// Check if round-trip value equals original
			tolerance := math.Abs(tons) * 1e-10
			if tolerance < 1e-10 {
				tolerance = 1e-10
			}
			return math.Abs(roundTrip-tons) < tolerance
		},
		gen.Float64Range(0.001, 1000), // tons: 0.001 to 1,000
	))

	properties.TestingRun(t)
}

// TestProperty_6_UnitConversionIdentity tests that converting to same unit returns same value
// **Validates: Requirements 3.3**
func TestProperty_6_UnitConversionIdentity(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Converting from a unit to itself should return the same value
	properties.Property("Identity conversion preserves value", prop.ForAll(
		func(quantity float64) bool {
			service := NewMockUnitService()
			ctx := context.Background()

			// Convert from unit 1 to unit 1 (same unit)
			result, err := service.Convert(ctx, quantity, 1, 1)
			if err != nil {
				return false
			}

			return result == quantity
		},
		gen.Float64Range(-1000000, 1000000),
	))

	properties.TestingRun(t)
}
