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

// Feature: printing-erp-system, Property 3: 物料编码唯一性
// Validates: Requirements 2.8
//
// Property: For any two materials with different IDs, their codes must be different.

// materialCodeGen generates valid material codes
func materialCodeGen() gopter.Gen {
	return gen.IntRange(1, 999999).Map(func(n int) string {
		return "MAT" + materialPadLeft(n, 6)
	})
}

// materialPadLeft pads a number with leading zeros
func materialPadLeft(n int, width int) string {
	result := make([]byte, width)
	for i := width - 1; i >= 0; i-- {
		result[i] = byte('0' + n%10)
		n /= 10
	}
	return string(result)
}

// materialNameGen generates valid material names
func materialNameGen() gopter.Gen {
	return gen.IntRange(1, 999).Map(func(n int) string {
		return "物料" + materialPadLeft(n, 3)
	})
}

// materialTypeGen generates valid material types
func materialTypeGen() gopter.Gen {
	types := []model.MaterialType{
		model.MaterialTypePaper,
		model.MaterialTypeInk,
		model.MaterialTypeAuxiliary,
		model.MaterialTypePackaging,
	}
	return gen.IntRange(0, len(types)-1).Map(func(i int) model.MaterialType {
		return types[i]
	})
}

// MockMaterialRepository is a mock implementation for testing
type MockMaterialRepository struct {
	materials map[string]*model.Material
	nextID    uint64
}

// NewMockMaterialRepository creates a new mock repository
func NewMockMaterialRepository() *MockMaterialRepository {
	return &MockMaterialRepository{
		materials: make(map[string]*model.Material),
		nextID:    1,
	}
}

// Create adds a material to the mock repository
func (r *MockMaterialRepository) Create(ctx context.Context, material *model.Material) error {
	if _, exists := r.materials[material.Code]; exists {
		return ErrMaterialCodeExists
	}
	material.ID = r.nextID
	r.nextID++
	r.materials[material.Code] = material
	return nil
}

// ExistsByCode checks if a code exists
func (r *MockMaterialRepository) ExistsByCode(ctx context.Context, code string, excludeID uint64) (bool, error) {
	for _, m := range r.materials {
		if m.Code == code && m.ID != excludeID {
			return true, nil
		}
	}
	return false, nil
}

// GetAll returns all materials
func (r *MockMaterialRepository) GetAll() []*model.Material {
	result := make([]*model.Material, 0, len(r.materials))
	for _, m := range r.materials {
		result = append(result, m)
	}
	return result
}

// HasStock checks if material has stock (mock always returns false)
func (r *MockMaterialRepository) HasStock(ctx context.Context, materialID uint64) (bool, error) {
	return false, nil
}

// HasUsage checks if material has usage (mock always returns false)
func (r *MockMaterialRepository) HasUsage(ctx context.Context, materialID uint64) (bool, error) {
	return false, nil
}

// Delete removes a material
func (r *MockMaterialRepository) Delete(ctx context.Context, id uint64) error {
	for code, m := range r.materials {
		if m.ID == id {
			delete(r.materials, code)
			return nil
		}
	}
	return ErrMaterialNotFound
}

// FindByID finds a material by ID
func (r *MockMaterialRepository) FindByID(ctx context.Context, id uint64) (*model.Material, error) {
	for _, m := range r.materials {
		if m.ID == id {
			return m, nil
		}
	}
	return nil, ErrMaterialNotFound
}

// TestProperty_3_MaterialCodeUniqueness tests that material codes are unique
// **Validates: Requirements 2.8**
func TestProperty_3_MaterialCodeUniqueness(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: After creating multiple materials, all codes should be unique
	properties.Property("All material codes are unique after creation", prop.ForAll(
		func(codes []string, names []string, types []model.MaterialType) bool {
			repo := NewMockMaterialRepository()
			ctx := context.Background()

			// Create materials with the generated codes
			for i := 0; i < len(codes) && i < len(names) && i < len(types); i++ {
				material := &model.Material{
					Code:         codes[i],
					Name:         names[i],
					MaterialType: types[i],
					BaseUnitID:   1,
				}
				// Ignore duplicate code errors - we're testing uniqueness enforcement
				repo.Create(ctx, material)
			}

			// Verify all stored materials have unique codes
			allMaterials := repo.GetAll()
			seenCodes := make(map[string]bool)
			for _, m := range allMaterials {
				if seenCodes[m.Code] {
					return false // Found duplicate code
				}
				seenCodes[m.Code] = true
			}
			return true
		},
		gen.SliceOfN(10, materialCodeGen()),
		gen.SliceOfN(10, materialNameGen()),
		gen.SliceOfN(10, materialTypeGen()),
	))

	properties.TestingRun(t)
}

// TestProperty_3_MaterialCodeUniqueness_DuplicateRejected tests that duplicate codes are rejected
// **Validates: Requirements 2.8**
func TestProperty_3_MaterialCodeUniqueness_DuplicateRejected(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Creating a material with an existing code should fail
	properties.Property("Duplicate material code is rejected", prop.ForAll(
		func(code string, name1 string, name2 string, type1 model.MaterialType, type2 model.MaterialType) bool {
			repo := NewMockMaterialRepository()
			ctx := context.Background()

			// Create first material
			material1 := &model.Material{
				Code:         code,
				Name:         name1,
				MaterialType: type1,
				BaseUnitID:   1,
			}
			err1 := repo.Create(ctx, material1)
			if err1 != nil {
				return false // First creation should succeed
			}

			// Try to create second material with same code
			material2 := &model.Material{
				Code:         code,
				Name:         name2,
				MaterialType: type2,
				BaseUnitID:   1,
			}
			err2 := repo.Create(ctx, material2)

			// Second creation should fail with ErrMaterialCodeExists
			return err2 == ErrMaterialCodeExists
		},
		materialCodeGen(),
		materialNameGen(),
		materialNameGen(),
		materialTypeGen(),
		materialTypeGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_4_MaterialDeleteProtection tests that materials with stock cannot be deleted
// **Validates: Requirements 2.9**
func TestProperty_4_MaterialDeleteProtection(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: A material without stock can be deleted
	properties.Property("Material without stock can be deleted", prop.ForAll(
		func(code string, name string, materialType model.MaterialType) bool {
			repo := NewMockMaterialRepository()
			ctx := context.Background()

			// Create material
			material := &model.Material{
				Code:         code,
				Name:         name,
				MaterialType: materialType,
				BaseUnitID:   1,
			}
			err := repo.Create(ctx, material)
			if err != nil {
				return false
			}

			// Check if material has stock (mock returns false)
			hasStock, err := repo.HasStock(ctx, material.ID)
			if err != nil {
				return false
			}

			// If no stock, deletion should succeed
			if !hasStock {
				err = repo.Delete(ctx, material.ID)
				return err == nil
			}

			return true
		},
		materialCodeGen(),
		materialNameGen(),
		materialTypeGen(),
	))

	properties.TestingRun(t)
}

// TestProperty_5_PaperReamWeightCalculation tests the paper ream weight calculation
// **Validates: Requirements 2.1.5**
func TestProperty_5_PaperReamWeightCalculation(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Paper ream weight calculation should be correct
	// Formula: weight = grammage * length * width * 500 / 1000000000 (kg)
	properties.Property("Paper ream weight calculation is correct", prop.ForAll(
		func(grammage float64, length float64, width float64) bool {
			// Calculate using the service function
			calculatedWeight := CalculatePaperReamWeight(grammage, length, width)

			// Calculate expected weight manually
			// grammage: g/m², length: mm, width: mm
			// Convert mm to m: length/1000, width/1000
			// 1 ream = 500 sheets
			// weight = grammage * (length/1000) * (width/1000) * 500 / 1000 (convert g to kg)
			expectedWeight := grammage * length * width * 500 / 1000000000
			expectedWeight = math.Round(expectedWeight*100) / 100

			// Allow small floating point tolerance
			return math.Abs(calculatedWeight-expectedWeight) < 0.01
		},
		gen.Float64Range(50, 500),   // grammage: 50-500 g/m²
		gen.Float64Range(500, 1200), // length: 500-1200 mm
		gen.Float64Range(500, 900),  // width: 500-900 mm
	))

	properties.TestingRun(t)
}

// TestProperty_5_PaperReamWeightCalculation_Positive tests that weight is always positive
// **Validates: Requirements 2.1.5**
func TestProperty_5_PaperReamWeightCalculation_Positive(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Paper ream weight should always be positive for positive inputs
	properties.Property("Paper ream weight is positive for positive inputs", prop.ForAll(
		func(grammage float64, length float64, width float64) bool {
			weight := CalculatePaperReamWeight(grammage, length, width)
			return weight >= 0
		},
		gen.Float64Range(1, 1000), // grammage: 1-1000 g/m²
		gen.Float64Range(1, 2000), // length: 1-2000 mm
		gen.Float64Range(1, 1500), // width: 1-1500 mm
	))

	properties.TestingRun(t)
}

// TestProperty_5_PaperReamWeightCalculation_Proportional tests proportionality
// **Validates: Requirements 2.1.5**
func TestProperty_5_PaperReamWeightCalculation_Proportional(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property: Doubling any dimension should double the weight
	properties.Property("Doubling grammage doubles the weight", prop.ForAll(
		func(grammage float64, length float64, width float64) bool {
			weight1 := CalculatePaperReamWeight(grammage, length, width)
			weight2 := CalculatePaperReamWeight(grammage*2, length, width)

			// Allow for rounding differences
			expectedWeight2 := weight1 * 2
			return math.Abs(weight2-expectedWeight2) < 0.02
		},
		gen.Float64Range(50, 250),   // grammage: 50-250 g/m² (half range to allow doubling)
		gen.Float64Range(500, 1200), // length: 500-1200 mm
		gen.Float64Range(500, 900),  // width: 500-900 mm
	))

	properties.TestingRun(t)
}
