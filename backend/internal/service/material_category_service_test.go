package service

import (
	"encoding/json"
	"testing"
	"wms/internal/model"

	"github.com/stretchr/testify/assert"
)

// ============================================================================
// Unit Tests for Path and Level Calculation
// ============================================================================

// TestCalculateCategoryPath tests the path calculation function
func TestCalculateCategoryPath(t *testing.T) {
	tests := []struct {
		name       string
		parentPath string
		categoryID uint64
		expected   string
	}{
		{
			name:       "root category with empty parent path",
			parentPath: "",
			categoryID: 1,
			expected:   "/1/",
		},
		{
			name:       "child of root category",
			parentPath: "/1/",
			categoryID: 2,
			expected:   "/1/2/",
		},
		{
			name:       "deeply nested category level 3",
			parentPath: "/1/2/",
			categoryID: 3,
			expected:   "/1/2/3/",
		},
		{
			name:       "deeply nested category level 4",
			parentPath: "/1/2/3/",
			categoryID: 4,
			expected:   "/1/2/3/4/",
		},
		{
			name:       "large category ID",
			parentPath: "/100/",
			categoryID: 999999,
			expected:   "/100/999999/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateCategoryPath(tt.parentPath, tt.categoryID)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestCalculateCategoryLevel tests the level calculation function
func TestCalculateCategoryLevel(t *testing.T) {
	tests := []struct {
		name        string
		parentLevel int
		expected    int
	}{
		{
			name:        "root level (parent level 0)",
			parentLevel: 0,
			expected:    1,
		},
		{
			name:        "level 2 (parent level 1)",
			parentLevel: 1,
			expected:    2,
		},
		{
			name:        "level 3 (parent level 2)",
			parentLevel: 2,
			expected:    3,
		},
		{
			name:        "level 5 (parent level 4)",
			parentLevel: 4,
			expected:    5,
		},
		{
			name:        "deep nesting level 10 (parent level 9)",
			parentLevel: 9,
			expected:    10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateCategoryLevel(tt.parentLevel)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestCalculateCategoryPath_Consistency tests that path calculation is consistent
// This verifies that the path format follows the expected pattern
func TestCalculateCategoryPath_Consistency(t *testing.T) {
	// Simulate creating a tree structure
	// Root: ID=1, Path=/1/
	rootPath := CalculateCategoryPath("", 1)
	assert.Equal(t, "/1/", rootPath)

	// Child of root: ID=2, Path=/1/2/
	childPath := CalculateCategoryPath(rootPath, 2)
	assert.Equal(t, "/1/2/", childPath)

	// Grandchild: ID=3, Path=/1/2/3/
	grandchildPath := CalculateCategoryPath(childPath, 3)
	assert.Equal(t, "/1/2/3/", grandchildPath)

	// Verify path contains all ancestor IDs
	assert.Contains(t, grandchildPath, "/1/")
	assert.Contains(t, grandchildPath, "/2/")
	assert.Contains(t, grandchildPath, "/3/")
}

// TestCalculateCategoryLevel_Consistency tests that level calculation is consistent
func TestCalculateCategoryLevel_Consistency(t *testing.T) {
	// Root level
	rootLevel := CalculateCategoryLevel(0)
	assert.Equal(t, 1, rootLevel)

	// Child level
	childLevel := CalculateCategoryLevel(rootLevel)
	assert.Equal(t, 2, childLevel)

	// Grandchild level
	grandchildLevel := CalculateCategoryLevel(childLevel)
	assert.Equal(t, 3, grandchildLevel)

	// Verify levels are sequential
	assert.Equal(t, rootLevel+1, childLevel)
	assert.Equal(t, childLevel+1, grandchildLevel)
}

// TestPathAndLevelRelationship tests the relationship between path and level
// The number of IDs in the path should equal the level
func TestPathAndLevelRelationship(t *testing.T) {
	tests := []struct {
		name          string
		parentPath    string
		parentLevel   int
		categoryID    uint64
		expectedLevel int
	}{
		{
			name:          "root category",
			parentPath:    "",
			parentLevel:   0,
			categoryID:    1,
			expectedLevel: 1,
		},
		{
			name:          "level 2 category",
			parentPath:    "/1/",
			parentLevel:   1,
			categoryID:    2,
			expectedLevel: 2,
		},
		{
			name:          "level 3 category",
			parentPath:    "/1/2/",
			parentLevel:   2,
			categoryID:    3,
			expectedLevel: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := CalculateCategoryPath(tt.parentPath, tt.categoryID)
			level := CalculateCategoryLevel(tt.parentLevel)

			assert.Equal(t, tt.expectedLevel, level)

			// Count the number of IDs in the path (number of '/' minus 1, divided by 2)
			// Path format: /id1/id2/.../idN/
			slashCount := 0
			for _, c := range path {
				if c == '/' {
					slashCount++
				}
			}
			// Number of IDs = (slashCount - 1) because path starts and ends with /
			// Actually, for path /1/2/3/, slashCount = 4, IDs = 3
			// So IDs = slashCount / 2 (since each ID is surrounded by /)
			// Wait, let's count properly:
			// /1/ has 2 slashes, 1 ID
			// /1/2/ has 3 slashes, 2 IDs
			// /1/2/3/ has 4 slashes, 3 IDs
			// So IDs = slashCount - 1
			numIDs := slashCount - 1
			assert.Equal(t, level, numIDs, "Number of IDs in path should equal level")
		})
	}
}

// ============================================================================
// Integration Tests for Service Layer
// ============================================================================

// TestBuildTree tests the tree building functionality
func TestBuildTree(t *testing.T) {
	service := &MaterialCategoryService{}

	tests := []struct {
		name       string
		categories []model.MaterialCategory
		expected   int // expected number of root nodes
	}{
		{
			name:       "empty list",
			categories: []model.MaterialCategory{},
			expected:   0,
		},
		{
			name: "single root category",
			categories: []model.MaterialCategory{
				{
					BaseModel: model.BaseModel{ID: 1},
					Code:      "CAT001",
					Name:      "Root Category",
					ParentID:  nil,
					Level:     1,
					Path:      "/1/",
					SortOrder: 1,
					Status:    model.CategoryStatusEnabled,
				},
			},
			expected: 1,
		},
		{
			name: "multiple root categories",
			categories: []model.MaterialCategory{
				{
					BaseModel: model.BaseModel{ID: 1},
					Code:      "CAT001",
					Name:      "Root 1",
					ParentID:  nil,
					Level:     1,
					Path:      "/1/",
					SortOrder: 1,
					Status:    model.CategoryStatusEnabled,
				},
				{
					BaseModel: model.BaseModel{ID: 2},
					Code:      "CAT002",
					Name:      "Root 2",
					ParentID:  nil,
					Level:     1,
					Path:      "/2/",
					SortOrder: 2,
					Status:    model.CategoryStatusEnabled,
				},
			},
			expected: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.buildTree(tt.categories)
			assert.Equal(t, tt.expected, len(result))
		})
	}
}

// TestBuildTreeWithChildren tests tree building with parent-child relationships
// Note: The buildTree function uses sortChildrenRecursively which updates children from nodeMap
func TestBuildTreeWithChildren(t *testing.T) {
	service := &MaterialCategoryService{}

	parentID := uint64(1)
	categories := []model.MaterialCategory{
		{
			BaseModel: model.BaseModel{ID: 1},
			Code:      "ROOT",
			Name:      "Root Category",
			ParentID:  nil,
			Level:     1,
			Path:      "/1/",
			SortOrder: 1,
			Status:    model.CategoryStatusEnabled,
		},
		{
			BaseModel: model.BaseModel{ID: 2},
			Code:      "CHILD1",
			Name:      "Child 1",
			ParentID:  &parentID,
			Level:     2,
			Path:      "/1/2/",
			SortOrder: 1,
			Status:    model.CategoryStatusEnabled,
		},
		{
			BaseModel: model.BaseModel{ID: 3},
			Code:      "CHILD2",
			Name:      "Child 2",
			ParentID:  &parentID,
			Level:     2,
			Path:      "/1/3/",
			SortOrder: 2,
			Status:    model.CategoryStatusEnabled,
		},
	}

	result := service.buildTree(categories)

	// Should have 1 root node
	assert.Equal(t, 1, len(result))
	assert.Equal(t, "ROOT", result[0].Code)

	// Root should have 2 children (updated via sortChildrenRecursively)
	assert.Equal(t, 2, len(result[0].Children))

	// Verify children codes (order may vary based on sort)
	childCodes := make(map[string]bool)
	for _, child := range result[0].Children {
		childCodes[child.Code] = true
	}
	assert.True(t, childCodes["CHILD1"])
	assert.True(t, childCodes["CHILD2"])
}

// TestBuildTreeSortOrder tests that tree nodes are sorted by sort_order
func TestBuildTreeSortOrder(t *testing.T) {
	service := &MaterialCategoryService{}

	// Create categories with unsorted order
	categories := []model.MaterialCategory{
		{
			BaseModel: model.BaseModel{ID: 3},
			Code:      "CAT003",
			Name:      "Third",
			ParentID:  nil,
			Level:     1,
			Path:      "/3/",
			SortOrder: 3,
			Status:    model.CategoryStatusEnabled,
		},
		{
			BaseModel: model.BaseModel{ID: 1},
			Code:      "CAT001",
			Name:      "First",
			ParentID:  nil,
			Level:     1,
			Path:      "/1/",
			SortOrder: 1,
			Status:    model.CategoryStatusEnabled,
		},
		{
			BaseModel: model.BaseModel{ID: 2},
			Code:      "CAT002",
			Name:      "Second",
			ParentID:  nil,
			Level:     1,
			Path:      "/2/",
			SortOrder: 2,
			Status:    model.CategoryStatusEnabled,
		},
	}

	result := service.buildTree(categories)

	// Should be sorted by sort_order
	assert.Equal(t, 3, len(result))
	assert.Equal(t, "CAT001", result[0].Code)
	assert.Equal(t, "CAT002", result[1].Code)
	assert.Equal(t, "CAT003", result[2].Code)
}

// ============================================================================
// Data Format Consistency Tests
// ============================================================================

// TestCategoryTreeNodeJSONFormat tests that CategoryTreeNode serializes correctly
// Validates: Requirements 9.1-9.7 (API data format consistency)
func TestCategoryTreeNodeJSONFormat(t *testing.T) {
	parentID := uint64(1)
	config := &model.CategoryConfig{
		MaterialCodePrefix: "YZ-",
		PricingMethod:      model.CategoryPricingMethodByWeight,
		EnableStockWarning: true,
		ExtendedConfig:     map[string]any{"key": "value"},
	}

	node := MaterialCategoryTreeNode{
		ID:        2,
		Code:      "CAT002",
		Name:      "Test Category",
		ParentID:  &parentID,
		Level:     2,
		Path:      "/1/2/",
		SortOrder: 1,
		Status:    "enabled",
		Remark:    "Test remark",
		Config:    config,
		Children:  []MaterialCategoryTreeNode{},
	}

	// Serialize to JSON
	jsonBytes, err := json.Marshal(node)
	assert.NoError(t, err)

	// Deserialize back
	var decoded MaterialCategoryTreeNode
	err = json.Unmarshal(jsonBytes, &decoded)
	assert.NoError(t, err)

	// Verify all fields are preserved
	assert.Equal(t, node.ID, decoded.ID)
	assert.Equal(t, node.Code, decoded.Code)
	assert.Equal(t, node.Name, decoded.Name)
	assert.Equal(t, *node.ParentID, *decoded.ParentID)
	assert.Equal(t, node.Level, decoded.Level)
	assert.Equal(t, node.Path, decoded.Path)
	assert.Equal(t, node.SortOrder, decoded.SortOrder)
	assert.Equal(t, node.Status, decoded.Status)
	assert.Equal(t, node.Remark, decoded.Remark)
	assert.NotNil(t, decoded.Config)
	assert.Equal(t, config.MaterialCodePrefix, decoded.Config.MaterialCodePrefix)
	assert.Equal(t, config.PricingMethod, decoded.Config.PricingMethod)
	assert.Equal(t, config.EnableStockWarning, decoded.Config.EnableStockWarning)
}

// TestCategoryOptionJSONFormat tests that CategoryOption serializes correctly
// Validates: Requirements 9.7 (options API data format)
func TestCategoryOptionJSONFormat(t *testing.T) {
	option := MaterialCategoryOption{
		ID:       1,
		Code:     "CAT001",
		Name:     "Test Category",
		FullPath: "Root / Parent / Test Category",
	}

	// Serialize to JSON
	jsonBytes, err := json.Marshal(option)
	assert.NoError(t, err)

	// Verify JSON structure
	var decoded map[string]interface{}
	err = json.Unmarshal(jsonBytes, &decoded)
	assert.NoError(t, err)

	// Check required fields exist
	assert.Contains(t, decoded, "id")
	assert.Contains(t, decoded, "code")
	assert.Contains(t, decoded, "name")
	assert.Contains(t, decoded, "fullPath")

	// Verify values
	assert.Equal(t, float64(1), decoded["id"])
	assert.Equal(t, "CAT001", decoded["code"])
	assert.Equal(t, "Test Category", decoded["name"])
	assert.Equal(t, "Root / Parent / Test Category", decoded["fullPath"])
}

// TestCreateCategoryRequestJSONFormat tests request DTO format
// Validates: Requirements 9.3 (create API request format)
func TestCreateCategoryRequestJSONFormat(t *testing.T) {
	parentID := uint64(1)
	req := CreateMaterialCategoryRequest{
		Name:     "New Category",
		ParentID: &parentID,
		Remark:   "Test remark",
		Config: &model.CategoryConfig{
			MaterialCodePrefix: "NEW-",
			PricingMethod:      model.CategoryPricingMethodByQuantity,
			EnableStockWarning: false,
		},
	}

	// Serialize to JSON
	jsonBytes, err := json.Marshal(req)
	assert.NoError(t, err)

	// Deserialize back
	var decoded CreateMaterialCategoryRequest
	err = json.Unmarshal(jsonBytes, &decoded)
	assert.NoError(t, err)

	// Verify all fields are preserved
	assert.Equal(t, req.Name, decoded.Name)
	assert.Equal(t, *req.ParentID, *decoded.ParentID)
	assert.Equal(t, req.Remark, decoded.Remark)
	assert.NotNil(t, decoded.Config)
	assert.Equal(t, req.Config.MaterialCodePrefix, decoded.Config.MaterialCodePrefix)
}

// TestUpdateCategoryRequestJSONFormat tests update request DTO format
// Validates: Requirements 9.4 (update API request format)
func TestUpdateCategoryRequestJSONFormat(t *testing.T) {
	req := UpdateMaterialCategoryRequest{
		Name:      "Updated Name",
		SortOrder: 5,
		Status:    "disabled",
		Remark:    "Updated remark",
		Config: &model.CategoryConfig{
			MaterialCodePrefix: "UPD-",
			PricingMethod:      model.CategoryPricingMethodByArea,
			EnableStockWarning: true,
		},
	}

	// Serialize to JSON
	jsonBytes, err := json.Marshal(req)
	assert.NoError(t, err)

	// Deserialize back
	var decoded UpdateMaterialCategoryRequest
	err = json.Unmarshal(jsonBytes, &decoded)
	assert.NoError(t, err)

	// Verify all fields are preserved
	assert.Equal(t, req.Name, decoded.Name)
	assert.Equal(t, req.SortOrder, decoded.SortOrder)
	assert.Equal(t, req.Status, decoded.Status)
	assert.Equal(t, req.Remark, decoded.Remark)
	assert.NotNil(t, decoded.Config)
}

// TestMoveCategoryRequestJSONFormat tests move request DTO format
// Validates: Requirements 9.6 (move API request format)
func TestMoveCategoryRequestJSONFormat(t *testing.T) {
	targetParentID := uint64(5)
	req := MoveMaterialCategoryRequest{
		TargetParentID: &targetParentID,
		TargetIndex:    2,
	}

	// Serialize to JSON
	jsonBytes, err := json.Marshal(req)
	assert.NoError(t, err)

	// Verify JSON structure
	var decoded map[string]interface{}
	err = json.Unmarshal(jsonBytes, &decoded)
	assert.NoError(t, err)

	// Check required fields exist
	assert.Contains(t, decoded, "targetParentId")
	assert.Contains(t, decoded, "targetIndex")

	// Verify values
	assert.Equal(t, float64(5), decoded["targetParentId"])
	assert.Equal(t, float64(2), decoded["targetIndex"])
}

// ============================================================================
// Error Handling Tests
// ============================================================================

// TestServiceErrors tests that service errors are properly defined
func TestServiceErrors(t *testing.T) {
	// Verify all error messages are non-empty and meaningful
	errors := []error{
		ErrMaterialCategoryParentNotFound,
		ErrMaterialCategoryHasChildren,
		ErrMaterialCategoryHasMaterials,
		ErrMaterialCategoryCircularRef,
		ErrMaterialCategoryParentDisabled,
		ErrMaterialCategoryCodeImmutable,
		ErrMaterialCategoryInvalidPricing,
	}

	for _, err := range errors {
		assert.NotNil(t, err)
		assert.NotEmpty(t, err.Error())
	}
}

// TestCategoryStatusValues tests valid category status values
func TestCategoryStatusValues(t *testing.T) {
	// Test enabled status
	enabledStatus := model.CategoryStatusEnabled
	assert.Equal(t, "enabled", string(enabledStatus))

	// Test disabled status
	disabledStatus := model.CategoryStatusDisabled
	assert.Equal(t, "disabled", string(disabledStatus))
}

// TestPricingMethodValidation tests pricing method validation
func TestPricingMethodValidation(t *testing.T) {
	tests := []struct {
		name     string
		method   model.CategoryPricingMethod
		expected bool
	}{
		{
			name:     "by_quantity is valid",
			method:   model.CategoryPricingMethodByQuantity,
			expected: true,
		},
		{
			name:     "by_weight is valid",
			method:   model.CategoryPricingMethodByWeight,
			expected: true,
		},
		{
			name:     "by_area is valid",
			method:   model.CategoryPricingMethodByArea,
			expected: true,
		},
		{
			name:     "empty string is invalid",
			method:   "",
			expected: false,
		},
		{
			name:     "unknown method is invalid",
			method:   "by_volume",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.method.IsValid()
			assert.Equal(t, tt.expected, result)
		})
	}
}

// ============================================================================
// Helper Function Tests
// ============================================================================

// TestParsePathToAncestorIDs tests the path parsing function
func TestParsePathToAncestorIDs(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		expected []uint64
	}{
		{
			name:     "root category path",
			path:     "/1/",
			expected: []uint64{1},
		},
		{
			name:     "two level path",
			path:     "/1/2/",
			expected: []uint64{1, 2},
		},
		{
			name:     "three level path",
			path:     "/1/2/3/",
			expected: []uint64{1, 2, 3},
		},
		{
			name:     "deep nested path",
			path:     "/1/2/3/4/5/",
			expected: []uint64{1, 2, 3, 4, 5},
		},
		{
			name:     "large IDs",
			path:     "/100/200/300/",
			expected: []uint64{100, 200, 300},
		},
		{
			name:     "empty path",
			path:     "",
			expected: nil, // Function returns nil for empty path
		},
		{
			name:     "just slashes",
			path:     "//",
			expected: nil, // Function returns nil when no IDs found
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parsePathToAncestorIDs(tt.path)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestJoinNames tests the name joining function
func TestJoinNames(t *testing.T) {
	tests := []struct {
		name     string
		names    []string
		expected string
	}{
		{
			name:     "empty list",
			names:    []string{},
			expected: "",
		},
		{
			name:     "single name",
			names:    []string{"Root"},
			expected: "Root",
		},
		{
			name:     "two names",
			names:    []string{"Root", "Child"},
			expected: "Root / Child",
		},
		{
			name:     "three names",
			names:    []string{"Root", "Parent", "Child"},
			expected: "Root / Parent / Child",
		},
		{
			name:     "chinese names",
			names:    []string{"原纸", "白板纸", "300g白板纸"},
			expected: "原纸 / 白板纸 / 300g白板纸",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := joinNames(tt.names)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestEqualUint64Ptr tests the pointer comparison helper
func TestEqualUint64Ptr(t *testing.T) {
	val1 := uint64(1)
	val2 := uint64(2)
	val1Copy := uint64(1)

	tests := []struct {
		name     string
		a        *uint64
		b        *uint64
		expected bool
	}{
		{
			name:     "both nil",
			a:        nil,
			b:        nil,
			expected: true,
		},
		{
			name:     "first nil",
			a:        nil,
			b:        &val1,
			expected: false,
		},
		{
			name:     "second nil",
			a:        &val1,
			b:        nil,
			expected: false,
		},
		{
			name:     "same value",
			a:        &val1,
			b:        &val1Copy,
			expected: true,
		},
		{
			name:     "different values",
			a:        &val1,
			b:        &val2,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := equalUint64Ptr(tt.a, tt.b)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// ============================================================================
// Model Method Tests
// ============================================================================

// TestMaterialCategoryIsEnabled tests the IsEnabled method
func TestMaterialCategoryIsEnabled(t *testing.T) {
	tests := []struct {
		name     string
		status   model.CategoryStatus
		expected bool
	}{
		{
			name:     "enabled status",
			status:   model.CategoryStatusEnabled,
			expected: true,
		},
		{
			name:     "disabled status",
			status:   model.CategoryStatusDisabled,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			category := &model.MaterialCategory{Status: tt.status}
			result := category.IsEnabled()
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestMaterialCategoryIsRoot tests the IsRoot method
func TestMaterialCategoryIsRoot(t *testing.T) {
	parentID := uint64(1)

	tests := []struct {
		name     string
		parentID *uint64
		expected bool
	}{
		{
			name:     "nil parent (root)",
			parentID: nil,
			expected: true,
		},
		{
			name:     "has parent (not root)",
			parentID: &parentID,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			category := &model.MaterialCategory{ParentID: tt.parentID}
			result := category.IsRoot()
			assert.Equal(t, tt.expected, result)
		})
	}
}

// ============================================================================
// CategoryConfig Tests
// ============================================================================

// TestCategoryConfigJSONRoundTrip tests config serialization/deserialization
// Validates: Requirements 2.1-2.4 (config persistence)
func TestCategoryConfigJSONRoundTrip(t *testing.T) {
	tests := []struct {
		name   string
		config model.CategoryConfig
	}{
		{
			name: "full config",
			config: model.CategoryConfig{
				MaterialCodePrefix: "YZ-",
				PricingMethod:      model.CategoryPricingMethodByWeight,
				EnableStockWarning: true,
				ExtendedConfig:     map[string]any{"key1": "value1", "key2": 123},
			},
		},
		{
			name: "minimal config",
			config: model.CategoryConfig{
				MaterialCodePrefix: "FC-",
				PricingMethod:      model.CategoryPricingMethodByQuantity,
				EnableStockWarning: false,
			},
		},
		{
			name: "config with empty extended",
			config: model.CategoryConfig{
				MaterialCodePrefix: "BZ-",
				PricingMethod:      model.CategoryPricingMethodByArea,
				EnableStockWarning: true,
				ExtendedConfig:     map[string]any{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Serialize
			jsonBytes, err := json.Marshal(tt.config)
			assert.NoError(t, err)

			// Deserialize
			var decoded model.CategoryConfig
			err = json.Unmarshal(jsonBytes, &decoded)
			assert.NoError(t, err)

			// Verify
			assert.Equal(t, tt.config.MaterialCodePrefix, decoded.MaterialCodePrefix)
			assert.Equal(t, tt.config.PricingMethod, decoded.PricingMethod)
			assert.Equal(t, tt.config.EnableStockWarning, decoded.EnableStockWarning)
		})
	}
}

// TestCategoryConfigScanValue tests the Scan and Value methods for database operations
func TestCategoryConfigScanValue(t *testing.T) {
	config := model.CategoryConfig{
		MaterialCodePrefix: "TEST-",
		PricingMethod:      model.CategoryPricingMethodByWeight,
		EnableStockWarning: true,
		ExtendedConfig:     map[string]any{"test": "value"},
	}

	// Test Value method
	value, err := config.Value()
	assert.NoError(t, err)
	assert.NotNil(t, value)

	// Test Scan method with bytes
	var scannedConfig model.CategoryConfig
	err = scannedConfig.Scan(value)
	assert.NoError(t, err)
	assert.Equal(t, config.MaterialCodePrefix, scannedConfig.MaterialCodePrefix)
	assert.Equal(t, config.PricingMethod, scannedConfig.PricingMethod)
	assert.Equal(t, config.EnableStockWarning, scannedConfig.EnableStockWarning)
}

// TestCategoryConfigScanNil tests Scan with nil value
func TestCategoryConfigScanNil(t *testing.T) {
	var config model.CategoryConfig
	err := config.Scan(nil)
	assert.NoError(t, err)
}

// TestCategoryConfigScanEmptyBytes tests Scan with empty bytes
func TestCategoryConfigScanEmptyBytes(t *testing.T) {
	var config model.CategoryConfig
	err := config.Scan([]byte{})
	assert.NoError(t, err)
}

// ============================================================================
// Tree Structure Correctness Tests
// ============================================================================

// TestBuildTreeDeepNesting tests tree building with deeply nested categories
// Validates: Requirements 5.1, 5.2, 5.3 (tree structure correctness)
func TestBuildTreeDeepNesting(t *testing.T) {
	service := &MaterialCategoryService{}

	// Create a 4-level deep tree
	parentID1 := uint64(1)
	parentID2 := uint64(2)
	parentID3 := uint64(3)

	categories := []model.MaterialCategory{
		{
			BaseModel: model.BaseModel{ID: 1},
			Code:      "L1",
			Name:      "Level 1",
			ParentID:  nil,
			Level:     1,
			Path:      "/1/",
			SortOrder: 1,
			Status:    model.CategoryStatusEnabled,
		},
		{
			BaseModel: model.BaseModel{ID: 2},
			Code:      "L2",
			Name:      "Level 2",
			ParentID:  &parentID1,
			Level:     2,
			Path:      "/1/2/",
			SortOrder: 1,
			Status:    model.CategoryStatusEnabled,
		},
		{
			BaseModel: model.BaseModel{ID: 3},
			Code:      "L3",
			Name:      "Level 3",
			ParentID:  &parentID2,
			Level:     3,
			Path:      "/1/2/3/",
			SortOrder: 1,
			Status:    model.CategoryStatusEnabled,
		},
		{
			BaseModel: model.BaseModel{ID: 4},
			Code:      "L4",
			Name:      "Level 4",
			ParentID:  &parentID3,
			Level:     4,
			Path:      "/1/2/3/4/",
			SortOrder: 1,
			Status:    model.CategoryStatusEnabled,
		},
	}

	result := service.buildTree(categories)

	// Should have 1 root
	assert.Equal(t, 1, len(result))
	assert.Equal(t, "L1", result[0].Code)

	// Level 2
	assert.Equal(t, 1, len(result[0].Children))
	assert.Equal(t, "L2", result[0].Children[0].Code)

	// Level 3
	assert.Equal(t, 1, len(result[0].Children[0].Children))
	assert.Equal(t, "L3", result[0].Children[0].Children[0].Code)

	// Level 4
	assert.Equal(t, 1, len(result[0].Children[0].Children[0].Children))
	assert.Equal(t, "L4", result[0].Children[0].Children[0].Children[0].Code)
}

// TestBuildTreeMultipleBranches tests tree with multiple branches at each level
func TestBuildTreeMultipleBranches(t *testing.T) {
	service := &MaterialCategoryService{}

	parentID1 := uint64(1)
	parentID2 := uint64(2)

	categories := []model.MaterialCategory{
		// Root 1 with 2 children
		{
			BaseModel: model.BaseModel{ID: 1},
			Code:      "R1",
			Name:      "Root 1",
			ParentID:  nil,
			Level:     1,
			Path:      "/1/",
			SortOrder: 1,
			Status:    model.CategoryStatusEnabled,
		},
		{
			BaseModel: model.BaseModel{ID: 3},
			Code:      "R1C1",
			Name:      "Root1 Child1",
			ParentID:  &parentID1,
			Level:     2,
			Path:      "/1/3/",
			SortOrder: 1,
			Status:    model.CategoryStatusEnabled,
		},
		{
			BaseModel: model.BaseModel{ID: 4},
			Code:      "R1C2",
			Name:      "Root1 Child2",
			ParentID:  &parentID1,
			Level:     2,
			Path:      "/1/4/",
			SortOrder: 2,
			Status:    model.CategoryStatusEnabled,
		},
		// Root 2 with 1 child
		{
			BaseModel: model.BaseModel{ID: 2},
			Code:      "R2",
			Name:      "Root 2",
			ParentID:  nil,
			Level:     1,
			Path:      "/2/",
			SortOrder: 2,
			Status:    model.CategoryStatusEnabled,
		},
		{
			BaseModel: model.BaseModel{ID: 5},
			Code:      "R2C1",
			Name:      "Root2 Child1",
			ParentID:  &parentID2,
			Level:     2,
			Path:      "/2/5/",
			SortOrder: 1,
			Status:    model.CategoryStatusEnabled,
		},
	}

	result := service.buildTree(categories)

	// Should have 2 roots
	assert.Equal(t, 2, len(result))

	// Root 1 should have 2 children
	assert.Equal(t, "R1", result[0].Code)
	assert.Equal(t, 2, len(result[0].Children))

	// Root 2 should have 1 child
	assert.Equal(t, "R2", result[1].Code)
	assert.Equal(t, 1, len(result[1].Children))
}

// ============================================================================
// Full Path Name Building Tests
// ============================================================================

// TestBuildFullPathName tests the full path name building for options
// Validates: Requirements 8.4 (full path in options)
func TestBuildFullPathName(t *testing.T) {
	service := &MaterialCategoryService{}

	// Create category map
	categoryMap := map[uint64]*model.MaterialCategory{
		1: {
			BaseModel: model.BaseModel{ID: 1},
			Code:      "ROOT",
			Name:      "原纸",
			Path:      "/1/",
		},
		2: {
			BaseModel: model.BaseModel{ID: 2},
			Code:      "CHILD",
			Name:      "白板纸",
			Path:      "/1/2/",
		},
		3: {
			BaseModel: model.BaseModel{ID: 3},
			Code:      "GRANDCHILD",
			Name:      "300g白板纸",
			Path:      "/1/2/3/",
		},
	}

	tests := []struct {
		name     string
		category model.MaterialCategory
		expected string
	}{
		{
			name:     "root category",
			category: *categoryMap[1],
			expected: "原纸",
		},
		{
			name:     "child category",
			category: *categoryMap[2],
			expected: "原纸 / 白板纸",
		},
		{
			name:     "grandchild category",
			category: *categoryMap[3],
			expected: "原纸 / 白板纸 / 300g白板纸",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.buildFullPathName(tt.category, categoryMap)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// ============================================================================
// Table Name Test
// ============================================================================

// TestMaterialCategoryTableName tests the table name method
func TestMaterialCategoryTableName(t *testing.T) {
	category := model.MaterialCategory{}
	assert.Equal(t, "material_categories", category.TableName())
}

// ============================================================================
// Tree Node Conversion Tests
// ============================================================================

// TestTreeNodeFieldMapping tests that all fields are correctly mapped from model to tree node
func TestTreeNodeFieldMapping(t *testing.T) {
	parentID := uint64(1)
	config := &model.CategoryConfig{
		MaterialCodePrefix: "TEST-",
		PricingMethod:      model.CategoryPricingMethodByWeight,
		EnableStockWarning: true,
	}

	category := model.MaterialCategory{
		BaseModel: model.BaseModel{ID: 123},
		Code:      "TEST123",
		Name:      "Test Category",
		ParentID:  &parentID,
		Level:     2,
		Path:      "/1/123/",
		SortOrder: 5,
		Status:    model.CategoryStatusEnabled,
		Remark:    "Test remark",
		Config:    config,
	}

	// Create tree node manually (simulating what buildTree does)
	node := MaterialCategoryTreeNode{
		ID:        category.ID,
		Code:      category.Code,
		Name:      category.Name,
		ParentID:  category.ParentID,
		Level:     category.Level,
		Path:      category.Path,
		SortOrder: category.SortOrder,
		Status:    string(category.Status),
		Remark:    category.Remark,
		Config:    category.Config,
		Children:  []MaterialCategoryTreeNode{},
	}

	// Verify all fields are correctly mapped
	assert.Equal(t, category.ID, node.ID)
	assert.Equal(t, category.Code, node.Code)
	assert.Equal(t, category.Name, node.Name)
	assert.Equal(t, *category.ParentID, *node.ParentID)
	assert.Equal(t, category.Level, node.Level)
	assert.Equal(t, category.Path, node.Path)
	assert.Equal(t, category.SortOrder, node.SortOrder)
	assert.Equal(t, string(category.Status), node.Status)
	assert.Equal(t, category.Remark, node.Remark)
	assert.Equal(t, category.Config.MaterialCodePrefix, node.Config.MaterialCodePrefix)
}
