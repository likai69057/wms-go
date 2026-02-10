package service

import (
	"context"
	"fmt"
	"testing"
	"time"
	"wms/internal/model"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// Feature: paper-type-management
// This file contains property-based tests for Material-PaperType association

// =============================================================================
// Mock Material Service for Association Testing
// =============================================================================

// MockMaterialForAssociation represents a simplified material for association testing
type MockMaterialForAssociation struct {
	ID            uint64
	Code          string
	Name          string
	MaterialType  model.MaterialType
	PaperTypeID   *uint64
	PaperGrammage *float64
	PaperBrand    string
	BaseUnitID    uint64
}

// MockMaterialAssociationRepo is a mock repository for material association testing
type MockMaterialAssociationRepo struct {
	materials map[uint64]*MockMaterialForAssociation
	byCode    map[string]*MockMaterialForAssociation
	nextID    uint64
}

// NewMockMaterialAssociationRepo creates a new mock material repository
func NewMockMaterialAssociationRepo() *MockMaterialAssociationRepo {
	return &MockMaterialAssociationRepo{
		materials: make(map[uint64]*MockMaterialForAssociation),
		byCode:    make(map[string]*MockMaterialForAssociation),
		nextID:    1,
	}
}

// Create adds a material to the mock repository
func (r *MockMaterialAssociationRepo) Create(m *MockMaterialForAssociation) error {
	if _, exists := r.byCode[m.Code]; exists {
		return ErrMaterialCodeExists
	}
	m.ID = r.nextID
	r.nextID++
	r.materials[m.ID] = m
	r.byCode[m.Code] = m
	return nil
}

// FindByID finds a material by ID
func (r *MockMaterialAssociationRepo) FindByID(id uint64) (*MockMaterialForAssociation, error) {
	if m, ok := r.materials[id]; ok {
		return m, nil
	}
	return nil, ErrMaterialNotFound
}

// GetByPaperTypeID returns all materials associated with a paper type
func (r *MockMaterialAssociationRepo) GetByPaperTypeID(paperTypeID uint64) []*MockMaterialForAssociation {
	var result []*MockMaterialForAssociation
	for _, m := range r.materials {
		if m.PaperTypeID != nil && *m.PaperTypeID == paperTypeID {
			result = append(result, m)
		}
	}
	return result
}

// HasMaterialsForPaperType checks if any materials are associated with a paper type
func (r *MockMaterialAssociationRepo) HasMaterialsForPaperType(paperTypeID uint64) bool {
	for _, m := range r.materials {
		if m.PaperTypeID != nil && *m.PaperTypeID == paperTypeID {
			return true
		}
	}
	return false
}

// =============================================================================
// MockMaterialAssociationService simulates the material service's paper type
// association logic using in-memory mock data structures.
// =============================================================================

type MockMaterialAssociationService struct {
	materialRepo *MockMaterialAssociationRepo
	paperTypeSvc *MockPaperTypeService
}

// NewMockMaterialAssociationService creates a new mock material association service
func NewMockMaterialAssociationService() *MockMaterialAssociationService {
	return &MockMaterialAssociationService{
		materialRepo: NewMockMaterialAssociationRepo(),
		paperTypeSvc: NewMockPaperTypeService(),
	}
}

// CreateMaterialWithPaperType creates a material associated with a paper type.
// This mirrors the logic in MaterialService.Create:
// - Validates paper type exists and is enabled (Requirement 1.5)
// - Inherits grammage and brand from paper type (Requirement 4.2)
func (s *MockMaterialAssociationService) CreateMaterialWithPaperType(
	ctx context.Context,
	code, name string,
	paperTypeID uint64,
) (*MockMaterialForAssociation, error) {
	// Check paper type exists and is enabled (mirrors CheckPaperTypeEnabled)
	pt, err := s.paperTypeSvc.repo.FindByID(ctx, paperTypeID)
	if err != nil {
		return nil, ErrPaperTypeNotFound
	}
	if !pt.IsEnabled() {
		return nil, ErrPaperTypeDisabled
	}

	// Inherit grammage and brand from paper type (Requirement 4.2)
	grammage := pt.Grammage
	brand := pt.Brand

	material := &MockMaterialForAssociation{
		Code:          code,
		Name:          name,
		MaterialType:  model.MaterialTypePaper,
		PaperTypeID:   &paperTypeID,
		PaperGrammage: &grammage,
		PaperBrand:    brand,
		BaseUnitID:    1,
	}

	if err := s.materialRepo.Create(material); err != nil {
		return nil, err
	}

	return material, nil
}

// DeletePaperType attempts to delete a paper type, checking for associated materials first.
// This mirrors the logic in PaperTypeService.DeletePaperType (Requirement 4.4)
func (s *MockMaterialAssociationService) DeletePaperType(ctx context.Context, id uint64) error {
	// Check paper type exists
	_, err := s.paperTypeSvc.repo.FindByID(ctx, id)
	if err != nil {
		return ErrPaperTypeNotFound
	}

	// Check if paper type has associated materials
	if s.materialRepo.HasMaterialsForPaperType(id) {
		return ErrPaperTypeHasMaterials
	}

	// Delete paper type
	return s.paperTypeSvc.repo.Delete(ctx, id)
}

// =============================================================================
// Generators for Material Association Property Tests
// =============================================================================

// genMaterialCode generates valid material codes
func genMaterialCode() gopter.Gen {
	return gen.IntRange(1, 999999).Map(func(n int) string {
		return fmt.Sprintf("MAT%06d", n)
	})
}

// genMaterialName generates valid material names
func genMaterialName() gopter.Gen {
	return gen.IntRange(1, 999).Map(func(n int) string {
		return fmt.Sprintf("物料%03d", n)
	})
}

// genBrand generates brand names for testing
func genBrand() gopter.Gen {
	return gen.OneConstOf("地龙", "金东", "太阳", "晨鸣", "博汇")
}

// =============================================================================
// Property 4: 禁用纸质不可关联
// Feature: paper-type-management, Property 4: 禁用纸质不可关联
// **Validates: Requirements 1.5**
// For any paper type with disabled status, when attempting to associate it
// with a new material, the operation should be rejected and return an error.
// =============================================================================

// TestProperty_4_DisabledPaperTypeCannotBeAssociated tests that disabled paper types
// cannot be associated with new materials.
// Feature: paper-type-management, Property 4: 禁用纸质不可关联
// Validates: Requirements 1.5
func TestProperty_4_DisabledPaperTypeCannotBeAssociated(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property 4.1: Creating a material with a disabled paper type should fail
	properties.Property("Disabled paper type cannot be associated with new material", prop.ForAll(
		func(ptName string, grammage float64, brand string, matCode string, matName string) bool {
			svc := NewMockMaterialAssociationService()
			ctx := context.Background()
			catID := svc.paperTypeSvc.categoryRepo.AddCategory("TestCategory")

			// Create a paper type and then disable it
			pt, err := svc.paperTypeSvc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       ptName,
				CategoryID: catID,
				Grammage:   grammage,
				Brand:      brand,
			})
			if err != nil {
				return false
			}

			// Disable the paper type
			err = svc.paperTypeSvc.UpdatePaperType(ctx, pt.ID, &UpdatePaperTypeRequest{
				Name:       ptName,
				CategoryID: catID,
				Grammage:   grammage,
				Brand:      brand,
				Status:     "disabled",
			})
			if err != nil {
				return false
			}

			// Attempt to create a material with the disabled paper type
			_, err = svc.CreateMaterialWithPaperType(ctx, matCode, matName, pt.ID)

			// Should fail with ErrPaperTypeDisabled
			return err == ErrPaperTypeDisabled
		},
		genValidPaperTypeName(),
		genValidGrammage(),
		genBrand(),
		genMaterialCode(),
		genMaterialName(),
	))

	// Property 4.2: Creating a material with an enabled paper type should succeed
	properties.Property("Enabled paper type can be associated with new material", prop.ForAll(
		func(ptName string, grammage float64, brand string, matCode string, matName string) bool {
			svc := NewMockMaterialAssociationService()
			ctx := context.Background()
			catID := svc.paperTypeSvc.categoryRepo.AddCategory("TestCategory")

			// Create an enabled paper type
			pt, err := svc.paperTypeSvc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       ptName,
				CategoryID: catID,
				Grammage:   grammage,
				Brand:      brand,
			})
			if err != nil {
				return false
			}

			// Create a material with the enabled paper type - should succeed
			mat, err := svc.CreateMaterialWithPaperType(ctx, matCode, matName, pt.ID)
			if err != nil {
				return false
			}

			return mat != nil && mat.PaperTypeID != nil && *mat.PaperTypeID == pt.ID
		},
		genValidPaperTypeName(),
		genValidGrammage(),
		genBrand(),
		genMaterialCode(),
		genMaterialName(),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 11: 物料关联属性继承
// Feature: paper-type-management, Property 11: 物料关联属性继承
// **Validates: Requirements 4.2**
// For any material association with a paper type, the material's grammage
// and brand should match the paper type's grammage and brand after association.
// =============================================================================

// TestProperty_11_MaterialInheritsFromPaperType tests that materials inherit
// grammage and brand from the associated paper type.
// Feature: paper-type-management, Property 11: 物料关联属性继承
// Validates: Requirements 4.2
func TestProperty_11_MaterialInheritsFromPaperType(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property 11.1: Material grammage matches paper type grammage after association
	properties.Property("Material grammage matches paper type grammage", prop.ForAll(
		func(ptName string, grammage float64, brand string, matCode string, matName string) bool {
			svc := NewMockMaterialAssociationService()
			ctx := context.Background()
			catID := svc.paperTypeSvc.categoryRepo.AddCategory("TestCategory")

			// Create paper type with specific grammage
			pt, err := svc.paperTypeSvc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       ptName,
				CategoryID: catID,
				Grammage:   grammage,
				Brand:      brand,
			})
			if err != nil {
				return false
			}

			// Create material associated with the paper type
			mat, err := svc.CreateMaterialWithPaperType(ctx, matCode, matName, pt.ID)
			if err != nil {
				return false
			}

			// Material grammage should match paper type grammage
			return mat.PaperGrammage != nil && *mat.PaperGrammage == pt.Grammage
		},
		genValidPaperTypeName(),
		genValidGrammage(),
		genBrand(),
		genMaterialCode(),
		genMaterialName(),
	))

	// Property 11.2: Material brand matches paper type brand after association
	properties.Property("Material brand matches paper type brand", prop.ForAll(
		func(ptName string, grammage float64, brand string, matCode string, matName string) bool {
			svc := NewMockMaterialAssociationService()
			ctx := context.Background()
			catID := svc.paperTypeSvc.categoryRepo.AddCategory("TestCategory")

			// Create paper type with specific brand
			pt, err := svc.paperTypeSvc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       ptName,
				CategoryID: catID,
				Grammage:   grammage,
				Brand:      brand,
			})
			if err != nil {
				return false
			}

			// Create material associated with the paper type
			mat, err := svc.CreateMaterialWithPaperType(ctx, matCode, matName, pt.ID)
			if err != nil {
				return false
			}

			// Material brand should match paper type brand
			return mat.PaperBrand == pt.Brand
		},
		genValidPaperTypeName(),
		genValidGrammage(),
		genBrand(),
		genMaterialCode(),
		genMaterialName(),
	))

	// Property 11.3: Both grammage and brand are inherited together
	properties.Property("Both grammage and brand are inherited together", prop.ForAll(
		func(grammage float64, brand string, matCode string) bool {
			svc := NewMockMaterialAssociationService()
			ctx := context.Background()
			catID := svc.paperTypeSvc.categoryRepo.AddCategory("TestCategory")

			pt, err := svc.paperTypeSvc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       "TestPaper",
				CategoryID: catID,
				Grammage:   grammage,
				Brand:      brand,
			})
			if err != nil {
				return false
			}

			mat, err := svc.CreateMaterialWithPaperType(ctx, matCode, "TestMaterial", pt.ID)
			if err != nil {
				return false
			}

			// Both grammage and brand should be inherited
			grammageMatch := mat.PaperGrammage != nil && *mat.PaperGrammage == pt.Grammage
			brandMatch := mat.PaperBrand == pt.Brand
			return grammageMatch && brandMatch
		},
		genValidGrammage(),
		genBrand(),
		genMaterialCode(),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 12: 纸质更新不影响已关联物料
// Feature: paper-type-management, Property 12: 纸质更新不影响已关联物料
// **Validates: Requirements 4.3**
// For any paper type that has associated materials, when the paper type's
// grammage or brand is updated, the associated materials' grammage and brand
// should remain unchanged.
// =============================================================================

// TestProperty_12_PaperTypeUpdateDoesNotAffectMaterials tests that updating a paper
// type's grammage or brand does not change already-associated materials.
// Feature: paper-type-management, Property 12: 纸质更新不影响已关联物料
// Validates: Requirements 4.3
func TestProperty_12_PaperTypeUpdateDoesNotAffectMaterials(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property 12.1: Updating paper type grammage does not change material grammage
	properties.Property("Updating paper type grammage does not change material grammage", prop.ForAll(
		func(origGrammage, newGrammage float64, brand string, matCode string) bool {
			svc := NewMockMaterialAssociationService()
			ctx := context.Background()
			catID := svc.paperTypeSvc.categoryRepo.AddCategory("TestCategory")

			// Create paper type with original grammage
			pt, err := svc.paperTypeSvc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       "TestPaper",
				CategoryID: catID,
				Grammage:   origGrammage,
				Brand:      brand,
			})
			if err != nil {
				return false
			}

			// Create material associated with the paper type
			mat, err := svc.CreateMaterialWithPaperType(ctx, matCode, "TestMaterial", pt.ID)
			if err != nil {
				return false
			}

			// Record material's grammage before paper type update
			grammBefore := *mat.PaperGrammage

			// Update paper type grammage to a new value
			err = svc.paperTypeSvc.UpdatePaperType(ctx, pt.ID, &UpdatePaperTypeRequest{
				Name:       "TestPaper",
				CategoryID: catID,
				Grammage:   newGrammage,
				Brand:      brand,
			})
			if err != nil {
				return false
			}

			// Material grammage should remain unchanged
			updatedMat, err := svc.materialRepo.FindByID(mat.ID)
			if err != nil {
				return false
			}
			return updatedMat.PaperGrammage != nil && *updatedMat.PaperGrammage == grammBefore
		},
		genValidGrammage(),
		genValidGrammage(),
		genBrand(),
		genMaterialCode(),
	))

	// Property 12.2: Updating paper type brand does not change material brand
	properties.Property("Updating paper type brand does not change material brand", prop.ForAll(
		func(grammage float64, origBrand, newBrand string, matCode string) bool {
			svc := NewMockMaterialAssociationService()
			ctx := context.Background()
			catID := svc.paperTypeSvc.categoryRepo.AddCategory("TestCategory")

			// Create paper type with original brand
			pt, err := svc.paperTypeSvc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       "TestPaper",
				CategoryID: catID,
				Grammage:   grammage,
				Brand:      origBrand,
			})
			if err != nil {
				return false
			}

			// Create material associated with the paper type
			mat, err := svc.CreateMaterialWithPaperType(ctx, matCode, "TestMaterial", pt.ID)
			if err != nil {
				return false
			}

			// Record material's brand before paper type update
			brandBefore := mat.PaperBrand

			// Update paper type brand to a new value
			err = svc.paperTypeSvc.UpdatePaperType(ctx, pt.ID, &UpdatePaperTypeRequest{
				Name:       "TestPaper",
				CategoryID: catID,
				Grammage:   grammage,
				Brand:      newBrand,
			})
			if err != nil {
				return false
			}

			// Material brand should remain unchanged
			updatedMat, err := svc.materialRepo.FindByID(mat.ID)
			if err != nil {
				return false
			}
			return updatedMat.PaperBrand == brandBefore
		},
		genValidGrammage(),
		genBrand(),
		genBrand(),
		genMaterialCode(),
	))

	// Property 12.3: Updating both grammage and brand does not affect any associated materials
	properties.Property("Updating both grammage and brand does not affect associated materials", prop.ForAll(
		func(materialCount int, origGrammage, newGrammage float64, origBrand, newBrand string) bool {
			svc := NewMockMaterialAssociationService()
			ctx := context.Background()
			catID := svc.paperTypeSvc.categoryRepo.AddCategory("TestCategory")

			// Create paper type
			pt, err := svc.paperTypeSvc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       "TestPaper",
				CategoryID: catID,
				Grammage:   origGrammage,
				Brand:      origBrand,
			})
			if err != nil {
				return false
			}

			// Create multiple materials associated with the paper type
			type snapshot struct {
				id       uint64
				grammage float64
				brand    string
			}
			var snapshots []snapshot
			for i := 0; i < materialCount; i++ {
				mat, err := svc.CreateMaterialWithPaperType(
					ctx,
					fmt.Sprintf("MAT%06d", i+1),
					fmt.Sprintf("Material%d", i),
					pt.ID,
				)
				if err != nil {
					return false
				}
				snapshots = append(snapshots, snapshot{
					id:       mat.ID,
					grammage: *mat.PaperGrammage,
					brand:    mat.PaperBrand,
				})
			}

			// Update paper type with new grammage and brand
			err = svc.paperTypeSvc.UpdatePaperType(ctx, pt.ID, &UpdatePaperTypeRequest{
				Name:       "TestPaper",
				CategoryID: catID,
				Grammage:   newGrammage,
				Brand:      newBrand,
			})
			if err != nil {
				return false
			}

			// All materials should retain their original grammage and brand
			for _, snap := range snapshots {
				mat, err := svc.materialRepo.FindByID(snap.id)
				if err != nil {
					return false
				}
				if mat.PaperGrammage == nil || *mat.PaperGrammage != snap.grammage {
					return false
				}
				if mat.PaperBrand != snap.brand {
					return false
				}
			}
			return true
		},
		gen.IntRange(1, 5),
		genValidGrammage(),
		genValidGrammage(),
		genBrand(),
		genBrand(),
	))

	properties.TestingRun(t)
}

// =============================================================================
// Property 13: 有关联物料时删除保护
// Feature: paper-type-management, Property 13: 有关联物料时删除保护
// **Validates: Requirements 4.4**
// For any paper type that has associated materials, the delete operation
// should be rejected and return an error.
// =============================================================================

// TestProperty_13_DeleteProtectionWithAssociatedMaterials tests that paper types
// with associated materials cannot be deleted.
// Feature: paper-type-management, Property 13: 有关联物料时删除保护
// Validates: Requirements 4.4
func TestProperty_13_DeleteProtectionWithAssociatedMaterials(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.Rng.Seed(time.Now().UnixNano())

	properties := gopter.NewProperties(parameters)

	// Property 13.1: Paper type with associated materials cannot be deleted
	properties.Property("Paper type with associated materials cannot be deleted", prop.ForAll(
		func(ptName string, grammage float64, brand string, materialCount int) bool {
			svc := NewMockMaterialAssociationService()
			ctx := context.Background()
			catID := svc.paperTypeSvc.categoryRepo.AddCategory("TestCategory")

			// Create paper type
			pt, err := svc.paperTypeSvc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       ptName,
				CategoryID: catID,
				Grammage:   grammage,
				Brand:      brand,
			})
			if err != nil {
				return false
			}

			// Create materials associated with the paper type
			for i := 0; i < materialCount; i++ {
				_, err := svc.CreateMaterialWithPaperType(
					ctx,
					fmt.Sprintf("MAT%06d", i+1),
					fmt.Sprintf("Material%d", i),
					pt.ID,
				)
				if err != nil {
					return false
				}
			}

			// Attempt to delete the paper type - should fail
			err = svc.DeletePaperType(ctx, pt.ID)
			return err == ErrPaperTypeHasMaterials
		},
		genValidPaperTypeName(),
		genValidGrammage(),
		genBrand(),
		gen.IntRange(1, 5),
	))

	// Property 13.2: Paper type without associated materials can be deleted
	properties.Property("Paper type without associated materials can be deleted", prop.ForAll(
		func(ptName string, grammage float64, brand string) bool {
			svc := NewMockMaterialAssociationService()
			ctx := context.Background()
			catID := svc.paperTypeSvc.categoryRepo.AddCategory("TestCategory")

			// Create paper type with no associated materials
			pt, err := svc.paperTypeSvc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       ptName,
				CategoryID: catID,
				Grammage:   grammage,
				Brand:      brand,
			})
			if err != nil {
				return false
			}

			// Delete should succeed since no materials are associated
			err = svc.DeletePaperType(ctx, pt.ID)
			return err == nil
		},
		genValidPaperTypeName(),
		genValidGrammage(),
		genBrand(),
	))

	// Property 13.3: Delete protection applies regardless of number of associated materials
	properties.Property("Delete protection applies for any number of associated materials", prop.ForAll(
		func(materialCount int) bool {
			svc := NewMockMaterialAssociationService()
			ctx := context.Background()
			catID := svc.paperTypeSvc.categoryRepo.AddCategory("TestCategory")

			pt, err := svc.paperTypeSvc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       "TestPaper",
				CategoryID: catID,
				Grammage:   100.0,
				Brand:      "TestBrand",
			})
			if err != nil {
				return false
			}

			// Create the specified number of materials
			for i := 0; i < materialCount; i++ {
				_, err := svc.CreateMaterialWithPaperType(
					ctx,
					fmt.Sprintf("MAT%06d", i+1),
					fmt.Sprintf("Material%d", i),
					pt.ID,
				)
				if err != nil {
					return false
				}
			}

			// Delete should always fail when there are associated materials
			err = svc.DeletePaperType(ctx, pt.ID)
			return err == ErrPaperTypeHasMaterials
		},
		gen.IntRange(1, 10),
	))

	properties.TestingRun(t)
}
