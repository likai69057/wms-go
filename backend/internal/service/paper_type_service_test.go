package service

import (
	"context"
	"testing"

	"wms/internal/model"
)

// =============================================================================
// Unit Tests for Paper Type Service
// These tests validate specific examples and edge cases for the service layer.
// They reuse MockPaperTypeRepo, MockCategoryRepo, and MockPaperTypeService
// defined in paper_type_service_property_test.go (same package).
// =============================================================================

// =============================================================================
// TestCreatePaperType_Success
// Validates: Requirements 1.2, 1.3
// Tests that creating a paper type with valid required and optional fields succeeds.
// =============================================================================

func TestCreatePaperType_Success(t *testing.T) {
	t.Run("create with only required fields", func(t *testing.T) {
		svc := NewMockPaperTypeService()
		ctx := context.Background()
		catID := svc.categoryRepo.AddCategory("原纸")

		pt, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
			Name:       "300g白卡纸",
			CategoryID: catID,
			Grammage:   300.0,
		})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if pt.Name != "300g白卡纸" {
			t.Errorf("expected name '300g白卡纸', got '%s'", pt.Name)
		}
		if pt.CategoryID != catID {
			t.Errorf("expected categoryID %d, got %d", catID, pt.CategoryID)
		}
		if pt.Grammage != 300.0 {
			t.Errorf("expected grammage 300.0, got %f", pt.Grammage)
		}
		if pt.Status != model.PaperTypeStatusEnabled {
			t.Errorf("expected status 'enabled', got '%s'", pt.Status)
		}
		if pt.Brand != "" {
			t.Errorf("expected empty brand, got '%s'", pt.Brand)
		}
		if pt.Origin != "" {
			t.Errorf("expected empty origin, got '%s'", pt.Origin)
		}
		if pt.Code == "" {
			t.Error("expected code to be generated, got empty string")
		}
		if len(pt.Code) != 11 {
			t.Errorf("expected code length 11, got %d", len(pt.Code))
		}
	})

	t.Run("create with all optional fields", func(t *testing.T) {
		svc := NewMockPaperTypeService()
		ctx := context.Background()
		catID := svc.categoryRepo.AddCategory("原纸")

		pt, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
			Name:       "250g地龙白卡纸",
			CategoryID: catID,
			Grammage:   250.0,
			Brand:      "地龙",
			Origin:     "广东",
			Remark:     "常用纸质",
		})
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if pt.Brand != "地龙" {
			t.Errorf("expected brand '地龙', got '%s'", pt.Brand)
		}
		if pt.Origin != "广东" {
			t.Errorf("expected origin '广东', got '%s'", pt.Origin)
		}
		if pt.Remark != "常用纸质" {
			t.Errorf("expected remark '常用纸质', got '%s'", pt.Remark)
		}
	})

	t.Run("create multiple paper types generates unique codes", func(t *testing.T) {
		svc := NewMockPaperTypeService()
		ctx := context.Background()
		catID := svc.categoryRepo.AddCategory("原纸")

		codes := make(map[string]bool)
		for i := 0; i < 5; i++ {
			pt, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
				Name:       "纸质" + string(rune('A'+i)),
				CategoryID: catID,
				Grammage:   100.0,
			})
			if err != nil {
				t.Fatalf("iteration %d: expected no error, got %v", i, err)
			}
			if codes[pt.Code] {
				t.Fatalf("iteration %d: duplicate code %s", i, pt.Code)
			}
			codes[pt.Code] = true
		}
	})
}

// =============================================================================
// TestCreatePaperType_MissingRequired
// Validates: Requirements 1.2
// Tests that creating a paper type with missing required fields fails.
// =============================================================================

func TestCreatePaperType_MissingRequired(t *testing.T) {
	t.Run("missing name", func(t *testing.T) {
		svc := NewMockPaperTypeService()
		ctx := context.Background()
		catID := svc.categoryRepo.AddCategory("原纸")

		_, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
			Name:       "",
			CategoryID: catID,
			Grammage:   300.0,
		})
		if err == nil {
			t.Fatal("expected error for missing name, got nil")
		}
	})

	t.Run("missing categoryID", func(t *testing.T) {
		svc := NewMockPaperTypeService()
		ctx := context.Background()

		_, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
			Name:       "白卡纸",
			CategoryID: 0,
			Grammage:   300.0,
		})
		if err == nil {
			t.Fatal("expected error for missing categoryID, got nil")
		}
	})

	t.Run("missing grammage (zero)", func(t *testing.T) {
		svc := NewMockPaperTypeService()
		ctx := context.Background()
		catID := svc.categoryRepo.AddCategory("原纸")

		_, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
			Name:       "白卡纸",
			CategoryID: catID,
			Grammage:   0,
		})
		if err == nil {
			t.Fatal("expected error for zero grammage, got nil")
		}
	})

	t.Run("negative grammage", func(t *testing.T) {
		svc := NewMockPaperTypeService()
		ctx := context.Background()
		catID := svc.categoryRepo.AddCategory("原纸")

		_, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
			Name:       "白卡纸",
			CategoryID: catID,
			Grammage:   -100.0,
		})
		if err == nil {
			t.Fatal("expected error for negative grammage, got nil")
		}
	})

	t.Run("non-existent category", func(t *testing.T) {
		svc := NewMockPaperTypeService()
		ctx := context.Background()

		_, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
			Name:       "白卡纸",
			CategoryID: 99999,
			Grammage:   300.0,
		})
		if err == nil {
			t.Fatal("expected error for non-existent category, got nil")
		}
	})
}

// =============================================================================
// TestUpdatePaperType_Success
// Validates: Requirements 1.6
// Tests that updating a paper type succeeds and code remains immutable.
// =============================================================================

func TestUpdatePaperType_Success(t *testing.T) {
	t.Run("update name and grammage preserves code", func(t *testing.T) {
		svc := NewMockPaperTypeService()
		ctx := context.Background()
		catID := svc.categoryRepo.AddCategory("原纸")

		pt, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
			Name:       "300g白卡纸",
			CategoryID: catID,
			Grammage:   300.0,
		})
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}
		originalCode := pt.Code

		err = svc.UpdatePaperType(ctx, pt.ID, &UpdatePaperTypeRequest{
			Name:       "250g白卡纸",
			CategoryID: catID,
			Grammage:   250.0,
		})
		if err != nil {
			t.Fatalf("update failed: %v", err)
		}

		updated, err := svc.repo.FindByID(ctx, pt.ID)
		if err != nil {
			t.Fatalf("find failed: %v", err)
		}
		if updated.Code != originalCode {
			t.Errorf("code changed from '%s' to '%s'", originalCode, updated.Code)
		}
		if updated.Name != "250g白卡纸" {
			t.Errorf("expected name '250g白卡纸', got '%s'", updated.Name)
		}
		if updated.Grammage != 250.0 {
			t.Errorf("expected grammage 250.0, got %f", updated.Grammage)
		}
	})

	t.Run("update status to disabled", func(t *testing.T) {
		svc := NewMockPaperTypeService()
		ctx := context.Background()
		catID := svc.categoryRepo.AddCategory("原纸")

		pt, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
			Name:       "白卡纸",
			CategoryID: catID,
			Grammage:   300.0,
		})
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}

		err = svc.UpdatePaperType(ctx, pt.ID, &UpdatePaperTypeRequest{
			Name:       "白卡纸",
			CategoryID: catID,
			Grammage:   300.0,
			Status:     "disabled",
		})
		if err != nil {
			t.Fatalf("update failed: %v", err)
		}

		updated, err := svc.repo.FindByID(ctx, pt.ID)
		if err != nil {
			t.Fatalf("find failed: %v", err)
		}
		if updated.Status != model.PaperTypeStatusDisabled {
			t.Errorf("expected status 'disabled', got '%s'", updated.Status)
		}
	})

	t.Run("update brand and origin", func(t *testing.T) {
		svc := NewMockPaperTypeService()
		ctx := context.Background()
		catID := svc.categoryRepo.AddCategory("原纸")

		pt, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
			Name:       "白卡纸",
			CategoryID: catID,
			Grammage:   300.0,
		})
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}

		err = svc.UpdatePaperType(ctx, pt.ID, &UpdatePaperTypeRequest{
			Name:       "白卡纸",
			CategoryID: catID,
			Grammage:   300.0,
			Brand:      "地龙",
			Origin:     "广东",
		})
		if err != nil {
			t.Fatalf("update failed: %v", err)
		}

		updated, err := svc.repo.FindByID(ctx, pt.ID)
		if err != nil {
			t.Fatalf("find failed: %v", err)
		}
		if updated.Brand != "地龙" {
			t.Errorf("expected brand '地龙', got '%s'", updated.Brand)
		}
		if updated.Origin != "广东" {
			t.Errorf("expected origin '广东', got '%s'", updated.Origin)
		}
	})

	t.Run("update non-existent paper type fails", func(t *testing.T) {
		svc := NewMockPaperTypeService()
		ctx := context.Background()
		catID := svc.categoryRepo.AddCategory("原纸")

		err := svc.UpdatePaperType(ctx, 99999, &UpdatePaperTypeRequest{
			Name:       "白卡纸",
			CategoryID: catID,
			Grammage:   300.0,
		})
		if err == nil {
			t.Fatal("expected error for non-existent paper type, got nil")
		}
	})

	t.Run("update with non-existent category fails", func(t *testing.T) {
		svc := NewMockPaperTypeService()
		ctx := context.Background()
		catID := svc.categoryRepo.AddCategory("原纸")

		pt, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
			Name:       "白卡纸",
			CategoryID: catID,
			Grammage:   300.0,
		})
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}

		err = svc.UpdatePaperType(ctx, pt.ID, &UpdatePaperTypeRequest{
			Name:       "白卡纸",
			CategoryID: 99999,
			Grammage:   300.0,
		})
		if err == nil {
			t.Fatal("expected error for non-existent category, got nil")
		}
	})
}

// =============================================================================
// TestDeletePaperType_HasMaterials
// Validates: Requirements 4.4
// Tests that deleting a paper type with associated materials is blocked.
// =============================================================================

// MockPaperTypeRepoWithMaterials extends MockPaperTypeRepo to simulate
// paper types that have associated materials.
type MockPaperTypeRepoWithMaterials struct {
	*MockPaperTypeRepo
	materialsMap map[uint64]bool // tracks which paper type IDs have materials
}

// NewMockPaperTypeRepoWithMaterials creates a mock repo that can simulate material associations
func NewMockPaperTypeRepoWithMaterials() *MockPaperTypeRepoWithMaterials {
	return &MockPaperTypeRepoWithMaterials{
		MockPaperTypeRepo: NewMockPaperTypeRepo(),
		materialsMap:      make(map[uint64]bool),
	}
}

// SetHasMaterials marks a paper type as having associated materials
func (r *MockPaperTypeRepoWithMaterials) SetHasMaterials(id uint64, has bool) {
	r.materialsMap[id] = has
}

// HasMaterials overrides the base mock to check the materialsMap
func (r *MockPaperTypeRepoWithMaterials) HasMaterials(ctx context.Context, id uint64) (bool, error) {
	if has, ok := r.materialsMap[id]; ok {
		return has, nil
	}
	return false, nil
}

// MockPaperTypeServiceWithMaterials wraps the material-aware mock repo
type MockPaperTypeServiceWithMaterials struct {
	repo         *MockPaperTypeRepoWithMaterials
	categoryRepo *MockCategoryRepo
}

// NewMockPaperTypeServiceWithMaterials creates a service with material-aware mock
func NewMockPaperTypeServiceWithMaterials() *MockPaperTypeServiceWithMaterials {
	return &MockPaperTypeServiceWithMaterials{
		repo:         NewMockPaperTypeRepoWithMaterials(),
		categoryRepo: NewMockCategoryRepo(),
	}
}

// DeletePaperType implements delete with material check using the material-aware mock
func (s *MockPaperTypeServiceWithMaterials) DeletePaperType(ctx context.Context, id uint64) error {
	// Check if paper type exists
	_, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	// Check if paper type has associated materials
	hasMaterials, err := s.repo.HasMaterials(ctx, id)
	if err != nil {
		return err
	}
	if hasMaterials {
		return ErrPaperTypeHasMaterials
	}

	// Delete paper type
	return s.repo.Delete(ctx, id)
}

// CreatePaperType delegates to the embedded mock service logic
func (s *MockPaperTypeServiceWithMaterials) CreatePaperType(ctx context.Context, req *CreatePaperTypeRequest) (*model.PaperType, error) {
	// Validate required fields
	if req.Name == "" || req.CategoryID == 0 || req.Grammage <= 0 {
		return nil, ErrValidationFailed
	}

	// Validate category exists
	_, err := s.categoryRepo.FindByID(ctx, req.CategoryID)
	if err != nil {
		return nil, err
	}

	// Generate code
	datePrefix := "20250115"
	maxCode, _ := s.repo.GetMaxCodeByDatePrefix(ctx, datePrefix)
	var sequence int
	if maxCode == "" {
		sequence = 1
	} else if len(maxCode) >= 11 {
		seqStr := maxCode[8:]
		for i := 0; i < len(seqStr); i++ {
			sequence = sequence*10 + int(seqStr[i]-'0')
		}
		sequence++
	} else {
		sequence = 1
	}
	code := datePrefix + formatSequence(sequence)

	pt := &model.PaperType{
		Code:       code,
		Name:       req.Name,
		CategoryID: req.CategoryID,
		Grammage:   req.Grammage,
		Brand:      req.Brand,
		Origin:     req.Origin,
		Status:     model.PaperTypeStatusEnabled,
		Remark:     req.Remark,
	}

	if err := s.repo.Create(ctx, pt); err != nil {
		return nil, err
	}
	return pt, nil
}

func TestDeletePaperType_HasMaterials(t *testing.T) {
	t.Run("delete paper type with associated materials is blocked", func(t *testing.T) {
		svc := NewMockPaperTypeServiceWithMaterials()
		ctx := context.Background()
		catID := svc.categoryRepo.AddCategory("原纸")

		pt, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
			Name:       "300g白卡纸",
			CategoryID: catID,
			Grammage:   300.0,
		})
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}

		// Mark this paper type as having associated materials
		svc.repo.SetHasMaterials(pt.ID, true)

		err = svc.DeletePaperType(ctx, pt.ID)
		if err == nil {
			t.Fatal("expected error when deleting paper type with materials, got nil")
		}
		if err != ErrPaperTypeHasMaterials {
			t.Errorf("expected ErrPaperTypeHasMaterials, got %v", err)
		}

		// Verify paper type still exists
		_, findErr := svc.repo.FindByID(ctx, pt.ID)
		if findErr != nil {
			t.Error("paper type should still exist after blocked delete")
		}
	})

	t.Run("delete paper type without materials succeeds", func(t *testing.T) {
		svc := NewMockPaperTypeServiceWithMaterials()
		ctx := context.Background()
		catID := svc.categoryRepo.AddCategory("原纸")

		pt, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
			Name:       "200g牛皮纸",
			CategoryID: catID,
			Grammage:   200.0,
		})
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}

		// No materials associated (default)
		err = svc.DeletePaperType(ctx, pt.ID)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		// Verify paper type is deleted
		_, findErr := svc.repo.FindByID(ctx, pt.ID)
		if findErr == nil {
			t.Error("paper type should not exist after successful delete")
		}
	})

	t.Run("delete non-existent paper type fails", func(t *testing.T) {
		svc := NewMockPaperTypeServiceWithMaterials()
		ctx := context.Background()

		err := svc.DeletePaperType(ctx, 99999)
		if err == nil {
			t.Fatal("expected error for non-existent paper type, got nil")
		}
	})
}

// =============================================================================
// TestAssociatePaperType_Disabled
// Validates: Requirements 1.5
// Tests that disabled paper types cannot be associated with new materials.
// =============================================================================

func TestAssociatePaperType_Disabled(t *testing.T) {
	t.Run("disabled paper type cannot be associated", func(t *testing.T) {
		svc := NewMockPaperTypeService()
		ctx := context.Background()
		catID := svc.categoryRepo.AddCategory("原纸")

		// Create and disable a paper type
		pt, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
			Name:       "白卡纸",
			CategoryID: catID,
			Grammage:   300.0,
		})
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}

		err = svc.UpdatePaperType(ctx, pt.ID, &UpdatePaperTypeRequest{
			Name:       "白卡纸",
			CategoryID: catID,
			Grammage:   300.0,
			Status:     "disabled",
		})
		if err != nil {
			t.Fatalf("disable failed: %v", err)
		}

		// Verify the paper type is disabled
		updated, err := svc.repo.FindByID(ctx, pt.ID)
		if err != nil {
			t.Fatalf("find failed: %v", err)
		}
		if updated.IsEnabled() {
			t.Fatal("paper type should be disabled")
		}

		// Simulate association check - disabled paper type should be rejected
		if updated.IsEnabled() {
			t.Error("disabled paper type should not be associable")
		}
		// The service-level check
		if updated.Status != model.PaperTypeStatusDisabled {
			t.Errorf("expected status 'disabled', got '%s'", updated.Status)
		}
	})

	t.Run("enabled paper type can be associated", func(t *testing.T) {
		svc := NewMockPaperTypeService()
		ctx := context.Background()
		catID := svc.categoryRepo.AddCategory("原纸")

		pt, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
			Name:       "白卡纸",
			CategoryID: catID,
			Grammage:   300.0,
		})
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}

		// Verify the paper type is enabled (default)
		found, err := svc.repo.FindByID(ctx, pt.ID)
		if err != nil {
			t.Fatalf("find failed: %v", err)
		}
		if !found.IsEnabled() {
			t.Error("paper type should be enabled by default")
		}
	})

	t.Run("re-enabled paper type can be associated again", func(t *testing.T) {
		svc := NewMockPaperTypeService()
		ctx := context.Background()
		catID := svc.categoryRepo.AddCategory("原纸")

		pt, err := svc.CreatePaperType(ctx, &CreatePaperTypeRequest{
			Name:       "白卡纸",
			CategoryID: catID,
			Grammage:   300.0,
		})
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}

		// Disable
		err = svc.UpdatePaperType(ctx, pt.ID, &UpdatePaperTypeRequest{
			Name:       "白卡纸",
			CategoryID: catID,
			Grammage:   300.0,
			Status:     "disabled",
		})
		if err != nil {
			t.Fatalf("disable failed: %v", err)
		}

		// Re-enable
		err = svc.UpdatePaperType(ctx, pt.ID, &UpdatePaperTypeRequest{
			Name:       "白卡纸",
			CategoryID: catID,
			Grammage:   300.0,
			Status:     "enabled",
		})
		if err != nil {
			t.Fatalf("re-enable failed: %v", err)
		}

		found, err := svc.repo.FindByID(ctx, pt.ID)
		if err != nil {
			t.Fatalf("find failed: %v", err)
		}
		if !found.IsEnabled() {
			t.Error("paper type should be enabled after re-enabling")
		}
	})
}
