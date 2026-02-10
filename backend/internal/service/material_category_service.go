package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"gorm.io/gorm"

	"wms/internal/model"
	"wms/internal/repository"
)

// Material category service specific errors
// Note: ErrMaterialCategoryNotFound and ErrMaterialCategoryCodeExists are defined in material_service.go
var (
	// ErrMaterialCategoryParentNotFound is returned when parent category is not found
	ErrMaterialCategoryParentNotFound = errors.New("父级类别不存在")
	// ErrMaterialCategoryHasChildren is returned when trying to delete a category that has children
	ErrMaterialCategoryHasChildren = errors.New("该类别下存在子类别，无法删除")
	// ErrMaterialCategoryHasMaterials is returned when trying to delete a category that has materials
	ErrMaterialCategoryHasMaterials = errors.New("该类别下存在关联物料，无法删除")
	// ErrMaterialCategoryCircularRef is returned when moving a category would create a circular reference
	ErrMaterialCategoryCircularRef = errors.New("不能将类别移动到其子类别下")
	// ErrMaterialCategoryParentDisabled is returned when trying to enable a category with disabled parent
	ErrMaterialCategoryParentDisabled = errors.New("父级类别已禁用，无法启用当前类别")
	// ErrMaterialCategoryCodeImmutable is returned when trying to modify category code
	ErrMaterialCategoryCodeImmutable = errors.New("类别编码创建后不可修改")
	// ErrMaterialCategoryInvalidPricing is returned when pricing method is invalid
	ErrMaterialCategoryInvalidPricing = errors.New("无效的计价方式")
)

// ========== Request/Response DTOs ==========

// CreateMaterialCategoryRequest represents the request for creating a material category
type CreateMaterialCategoryRequest struct {
	Name         string                `json:"name" binding:"required,min=1,max=100"`
	CategoryType string                `json:"categoryType" binding:"omitempty,oneof=paper ink auxiliary packaging other"`
	ParentID     *uint64               `json:"parentId"`
	Remark       string                `json:"remark" binding:"max=500"`
	Config       *model.CategoryConfig `json:"config"`
}

// UpdateMaterialCategoryRequest represents the request for updating a material category
type UpdateMaterialCategoryRequest struct {
	Name         string                `json:"name" binding:"required,min=1,max=100"`
	CategoryType string                `json:"categoryType" binding:"omitempty,oneof=paper ink auxiliary packaging other"`
	ParentID     *uint64               `json:"parentId"` // New parent ID (nil = root, use special value -1 to indicate "change to root")
	SortOrder    int                   `json:"sortOrder"`
	Status       string                `json:"status" binding:"omitempty,oneof=enabled disabled"`
	Remark       string                `json:"remark" binding:"max=500"`
	Config       *model.CategoryConfig `json:"config"`
}

// MoveMaterialCategoryRequest represents the request for moving a material category
type MoveMaterialCategoryRequest struct {
	TargetParentID *uint64 `json:"targetParentId"` // Target parent node ID
	TargetIndex    int     `json:"targetIndex"`    // Target position index
}

// MaterialCategoryTreeNode represents a tree node in the response
type MaterialCategoryTreeNode struct {
	ID           uint64                     `json:"id"`
	Code         string                     `json:"code"`
	Name         string                     `json:"name"`
	CategoryType string                     `json:"categoryType"`
	ParentID     *uint64                    `json:"parentId"`
	Level        int                        `json:"level"`
	Path         string                     `json:"path"`
	SortOrder    int                        `json:"sortOrder"`
	Status       string                     `json:"status"`
	Remark       string                     `json:"remark"`
	Config       *model.CategoryConfig      `json:"config"`
	Children     []MaterialCategoryTreeNode `json:"children"`
}

// MaterialCategoryOption represents a category option for dropdown menus
type MaterialCategoryOption struct {
	ID           uint64 `json:"id"`
	Code         string `json:"code"`
	Name         string `json:"name"`
	CategoryType string `json:"categoryType"`
	FullPath     string `json:"fullPath"` // Full path name, e.g., "原纸 / 白板纸 / 300g白板纸"
}

// ========== Service ==========

// MaterialCategoryService handles material category business logic
type MaterialCategoryService struct {
	repo *repository.MaterialCategoryRepo
}

// NewMaterialCategoryService creates a new MaterialCategoryService
func NewMaterialCategoryService() *MaterialCategoryService {
	return &MaterialCategoryService{
		repo: repository.NewMaterialCategoryRepo(),
	}
}

// NewMaterialCategoryServiceWithRepo creates a new MaterialCategoryService with a specific repository
// This is useful for testing with a mock repository
func NewMaterialCategoryServiceWithRepo(repo *repository.MaterialCategoryRepo) *MaterialCategoryService {
	return &MaterialCategoryService{
		repo: repo,
	}
}

// ========== Path and Level Calculation ==========

// CalculateCategoryPath calculates the category path
// For root categories: /categoryID/
// For child categories: parentPath + categoryID/
func CalculateCategoryPath(parentPath string, categoryID uint64) string {
	if parentPath == "" {
		return fmt.Sprintf("/%d/", categoryID)
	}
	return fmt.Sprintf("%s%d/", parentPath, categoryID)
}

// CalculateCategoryLevel calculates the level depth
// Root categories have level 1, children have parent.level + 1
func CalculateCategoryLevel(parentLevel int) int {
	return parentLevel + 1
}

// ========== CRUD Operations ==========

// CreateCategory creates a new material category
// Automatically calculates level and path based on parent
// Automatically generates code in format: YYYYMMDD + 3-digit sequence (e.g., 20260207001)
// Validates: Requirements 1.2, 1.3, 3.1, 3.2
func (s *MaterialCategoryService) CreateCategory(ctx context.Context, req *CreateMaterialCategoryRequest) (*model.MaterialCategory, error) {
	// Generate code automatically
	code, err := s.generateCategoryCode(ctx)
	if err != nil {
		return nil, err
	}

	// Validate config pricing method if provided
	if req.Config != nil && req.Config.PricingMethod != "" {
		if !req.Config.PricingMethod.IsValid() {
			return nil, ErrMaterialCategoryInvalidPricing
		}
	}

	// Initialize category with basic fields
	category := &model.MaterialCategory{
		Code:   code,
		Name:   req.Name,
		Remark: req.Remark,
		Config: req.Config,
		Status: model.CategoryStatusEnabled, // Default to enabled
	}

	// Set category type if provided
	if req.CategoryType != "" {
		categoryType := model.CategoryType(req.CategoryType)
		if !categoryType.IsValid() {
			return nil, errors.New("无效的类别类型")
		}
		category.CategoryType = &categoryType
	}

	// Calculate level and path based on parent
	var parentPath string
	if req.ParentID != nil {
		// Validate parent exists
		parent, err := s.repo.FindByID(ctx, *req.ParentID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, ErrMaterialCategoryParentNotFound
			}
			return nil, err
		}

		category.ParentID = req.ParentID
		category.Level = CalculateCategoryLevel(parent.Level)
		parentPath = parent.Path

		// If category type not set, inherit from parent
		if category.CategoryType == nil && parent.CategoryType != nil {
			category.CategoryType = parent.CategoryType
		}
	} else {
		// Root category
		category.Level = 1
		parentPath = ""
	}

	// Get max sort order for siblings and set new sort order
	maxSortOrder, err := s.repo.GetMaxSortOrder(ctx, req.ParentID)
	if err != nil {
		return nil, err
	}
	category.SortOrder = maxSortOrder + 1

	// Set a temporary path (will be updated after we get the ID)
	category.Path = "/"

	// Create the category first to get the ID
	if err := s.repo.Create(ctx, category); err != nil {
		return nil, err
	}

	// Now calculate the final path with the category ID
	category.Path = CalculateCategoryPath(parentPath, category.ID)

	// Update the path in database
	if err := s.repo.Update(ctx, category); err != nil {
		return nil, err
	}

	return category, nil
}

// generateCategoryCode generates a unique category code in format: YYYYMMDD + 3-digit sequence
// e.g., 20260207001, 20260207002, etc.
func (s *MaterialCategoryService) generateCategoryCode(ctx context.Context) (string, error) {
	// Get today's date prefix
	datePrefix := time.Now().Format("20060102")

	// Get the max code with this date prefix
	maxCode, err := s.repo.GetMaxCodeByDatePrefix(ctx, datePrefix)
	if err != nil {
		return "", err
	}

	var sequence int
	if maxCode == "" {
		// First code of the day
		sequence = 1
	} else {
		// Extract the sequence number from the max code
		if len(maxCode) >= 11 {
			seqStr := maxCode[8:] // Get the sequence part after YYYYMMDD
			seq, err := strconv.Atoi(seqStr)
			if err != nil {
				sequence = 1
			} else {
				sequence = seq + 1
			}
		} else {
			sequence = 1
		}
	}

	// Format: YYYYMMDD + 3-digit sequence (e.g., 20260207001)
	return fmt.Sprintf("%s%03d", datePrefix, sequence), nil
}

// UpdateCategory updates an existing material category
// Code field is immutable and cannot be changed
// Validates: Requirements 1.6, 3.3
func (s *MaterialCategoryService) UpdateCategory(ctx context.Context, id uint64, req *UpdateMaterialCategoryRequest) error {
	// Find existing category
	category, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrMaterialCategoryNotFound
		}
		return err
	}

	// Validate config pricing method if provided
	if req.Config != nil && req.Config.PricingMethod != "" {
		if !req.Config.PricingMethod.IsValid() {
			return ErrMaterialCategoryInvalidPricing
		}
	}

	// Check if parent is being changed
	parentChanged := !equalUint64Ptr(category.ParentID, req.ParentID)
	if parentChanged {
		// Use MoveCategory logic to handle parent change
		moveReq := &MoveMaterialCategoryRequest{
			TargetParentID: req.ParentID,
			TargetIndex:    0, // Add to the end of siblings
		}
		if err := s.MoveCategory(ctx, id, moveReq); err != nil {
			return err
		}
		// Reload category after move
		category, err = s.repo.FindByID(ctx, id)
		if err != nil {
			return err
		}
	}

	// Update allowed fields (code is NOT updated - it's immutable)
	category.Name = req.Name
	if !parentChanged {
		category.SortOrder = req.SortOrder
	}
	category.Remark = req.Remark
	category.Config = req.Config

	// Update category type if provided
	if req.CategoryType != "" {
		categoryType := model.CategoryType(req.CategoryType)
		if !categoryType.IsValid() {
			return errors.New("无效的类别类型")
		}
		category.CategoryType = &categoryType
	} else {
		category.CategoryType = nil
	}

	// Update status if provided
	if req.Status != "" {
		category.Status = model.CategoryStatus(req.Status)
	}

	return s.repo.Update(ctx, category)
}

// DeleteCategory deletes a material category
// Validates that category has no children and no associated materials
// Validates: Requirements 3.4, 3.5, 3.6
func (s *MaterialCategoryService) DeleteCategory(ctx context.Context, id uint64) error {
	// Check if category exists
	_, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrMaterialCategoryNotFound
		}
		return err
	}

	// Check if category has children
	hasChildren, err := s.repo.HasChildren(ctx, id)
	if err != nil {
		return err
	}
	if hasChildren {
		return ErrMaterialCategoryHasChildren
	}

	// Check if category has associated materials
	hasMaterials, err := s.repo.HasMaterials(ctx, id)
	if err != nil {
		return err
	}
	if hasMaterials {
		return ErrMaterialCategoryHasMaterials
	}

	return s.repo.Delete(ctx, id)
}

// GetCategory retrieves a material category by ID
func (s *MaterialCategoryService) GetCategory(ctx context.Context, id uint64) (*model.MaterialCategory, error) {
	category, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrMaterialCategoryNotFound
		}
		return nil, err
	}
	return category, nil
}

// ========== Tree Operations ==========

// GetTree retrieves the complete category tree structure
// Supports optional keyword filtering by code or name
// Returns categories sorted by sort_order within each level
// Validates: Requirements 5.1, 5.4, 5.5
func (s *MaterialCategoryService) GetTree(ctx context.Context, keyword string) ([]MaterialCategoryTreeNode, error) {
	var categories []model.MaterialCategory
	var err error

	// Fetch categories based on keyword filter
	if keyword != "" {
		categories, err = s.repo.FindByKeyword(ctx, keyword)
	} else {
		categories, err = s.repo.FindAll(ctx)
	}

	if err != nil {
		return nil, err
	}

	// Build tree structure from flat list
	return s.buildTree(categories), nil
}

// buildTree converts a flat list of categories into a tree structure
// Categories are organized by parent-child relationships
// Each level is sorted by sort_order
func (s *MaterialCategoryService) buildTree(categories []model.MaterialCategory) []MaterialCategoryTreeNode {
	if len(categories) == 0 {
		return []MaterialCategoryTreeNode{}
	}

	// Create a map for quick lookup by ID
	nodeMap := make(map[uint64]*MaterialCategoryTreeNode)

	// First pass: create all nodes
	for _, cat := range categories {
		categoryType := ""
		if cat.CategoryType != nil {
			categoryType = string(*cat.CategoryType)
		}
		node := &MaterialCategoryTreeNode{
			ID:           cat.ID,
			Code:         cat.Code,
			Name:         cat.Name,
			CategoryType: categoryType,
			ParentID:     cat.ParentID,
			Level:        cat.Level,
			Path:         cat.Path,
			SortOrder:    cat.SortOrder,
			Status:       string(cat.Status),
			Remark:       cat.Remark,
			Config:       cat.Config,
			Children:     []MaterialCategoryTreeNode{},
		}
		nodeMap[cat.ID] = node
	}

	// Second pass: build parent-child relationships
	var roots []MaterialCategoryTreeNode
	for _, cat := range categories {
		node := nodeMap[cat.ID]
		if cat.ParentID == nil {
			// Root node
			roots = append(roots, *node)
		} else {
			// Child node - add to parent's children
			if parent, exists := nodeMap[*cat.ParentID]; exists {
				parent.Children = append(parent.Children, *node)
			} else {
				// Parent not in result set (e.g., filtered out by keyword)
				// Treat as root in the filtered result
				roots = append(roots, *node)
			}
		}
	}

	// Sort roots by sort_order (children are already sorted from DB query)
	sortTreeNodes(roots)

	// Recursively sort children at each level
	for i := range roots {
		sortChildrenRecursively(&roots[i], nodeMap)
	}

	return roots
}

// sortTreeNodes sorts tree nodes by sort_order in ascending order
func sortTreeNodes(nodes []MaterialCategoryTreeNode) {
	for i := 0; i < len(nodes)-1; i++ {
		for j := i + 1; j < len(nodes); j++ {
			if nodes[i].SortOrder > nodes[j].SortOrder {
				nodes[i], nodes[j] = nodes[j], nodes[i]
			}
		}
	}
}

// sortChildrenRecursively sorts children at each level of the tree
func sortChildrenRecursively(node *MaterialCategoryTreeNode, nodeMap map[uint64]*MaterialCategoryTreeNode) {
	// Update children from nodeMap to get the latest children list
	if mapNode, exists := nodeMap[node.ID]; exists {
		node.Children = mapNode.Children
	}

	if len(node.Children) == 0 {
		return
	}

	sortTreeNodes(node.Children)

	for i := range node.Children {
		sortChildrenRecursively(&node.Children[i], nodeMap)
	}
}

// GetChildren retrieves direct children of a specified category
// If parentID is 0, returns root categories (categories without a parent)
// Returns categories sorted by sort_order
// Validates: Requirements 5.2, 5.5
func (s *MaterialCategoryService) GetChildren(ctx context.Context, parentID uint64) ([]model.MaterialCategory, error) {
	var parentIDPtr *uint64
	if parentID > 0 {
		// Verify parent exists
		_, err := s.repo.FindByID(ctx, parentID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, ErrMaterialCategoryNotFound
			}
			return nil, err
		}
		parentIDPtr = &parentID
	}
	// parentIDPtr is nil for root categories (parentID == 0)

	return s.repo.FindChildren(ctx, parentIDPtr)
}

// MoveCategory moves a category to a new position
// Updates parent_id, level, path, and sort_order as needed
// Validates circular reference to prevent moving a category under its own descendants
// Validates: Requirements 6.1, 6.2, 6.3, 6.4
func (s *MaterialCategoryService) MoveCategory(ctx context.Context, id uint64, req *MoveMaterialCategoryRequest) error {
	// Get the category to be moved
	category, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrMaterialCategoryNotFound
		}
		return err
	}

	// Check if moving to a different parent
	isParentChange := !equalUint64Ptr(category.ParentID, req.TargetParentID)

	// If moving to a different parent, validate and update hierarchy
	if isParentChange {
		// Validate target parent exists (if not moving to root)
		var newParentPath string
		var newLevel int

		if req.TargetParentID != nil {
			// Check for circular reference
			// Cannot move a category to one of its descendants
			isCircular, err := s.repo.CheckCircularReference(ctx, id, *req.TargetParentID)
			if err != nil {
				return err
			}
			if isCircular {
				return ErrMaterialCategoryCircularRef
			}

			// Get new parent
			newParent, err := s.repo.FindByID(ctx, *req.TargetParentID)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ErrMaterialCategoryParentNotFound
				}
				return err
			}

			newParentPath = newParent.Path
			newLevel = newParent.Level + 1
		} else {
			// Moving to root
			newParentPath = ""
			newLevel = 1
		}

		// Calculate level difference for descendants
		levelDiff := newLevel - category.Level

		// Calculate new path for the moved category
		oldPath := category.Path
		newPath := CalculateCategoryPath(newParentPath, category.ID)

		// Update the category's parent, level, and path
		category.ParentID = req.TargetParentID
		category.Level = newLevel
		category.Path = newPath

		// Update all descendants' paths and levels
		if err := s.repo.UpdateDescendantPaths(ctx, oldPath, newPath, levelDiff); err != nil {
			return err
		}
	}

	// Update sort order for the category and affected siblings
	if err := s.updateSortOrders(ctx, category, req.TargetParentID, req.TargetIndex, isParentChange); err != nil {
		return err
	}

	// Save the category changes
	return s.repo.Update(ctx, category)
}

// updateSortOrders updates the sort order of the moved category and affected siblings
func (s *MaterialCategoryService) updateSortOrders(ctx context.Context, category *model.MaterialCategory, targetParentID *uint64, targetIndex int, isParentChange bool) error {
	// Get siblings at the target location
	siblings, err := s.repo.FindChildren(ctx, targetParentID)
	if err != nil {
		return err
	}

	// Filter out the moved category from siblings if it's already there
	var filteredSiblings []model.MaterialCategory
	for _, sibling := range siblings {
		if sibling.ID != category.ID {
			filteredSiblings = append(filteredSiblings, sibling)
		}
	}

	// Prepare sort order updates
	var updates []repository.SortOrderUpdate

	// Ensure targetIndex is within valid range
	if targetIndex < 0 {
		targetIndex = 0
	}
	if targetIndex > len(filteredSiblings) {
		targetIndex = len(filteredSiblings)
	}

	// Assign new sort orders
	sortOrder := 0
	for i, sibling := range filteredSiblings {
		if i == targetIndex {
			// Insert the moved category at this position
			category.SortOrder = sortOrder
			sortOrder++
		}

		// Update sibling's sort order if changed
		if sibling.SortOrder != sortOrder {
			updates = append(updates, repository.SortOrderUpdate{
				ID:        sibling.ID,
				SortOrder: sortOrder,
			})
		}
		sortOrder++
	}

	// If targetIndex is at the end
	if targetIndex >= len(filteredSiblings) {
		category.SortOrder = sortOrder
	}

	// Batch update sort orders
	if len(updates) > 0 {
		if err := s.repo.BatchUpdateSortOrder(ctx, updates); err != nil {
			return err
		}
	}

	return nil
}

// equalUint64Ptr compares two *uint64 pointers for equality
func equalUint64Ptr(a, b *uint64) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

// ========== Status Management ==========

// ToggleStatus toggles the status of a category between enabled and disabled
// When disabling: automatically disables all descendant categories (cascade disable)
// When enabling: validates that all ancestor categories are enabled first
// Validates: Requirements 4.1, 4.2, 4.4
func (s *MaterialCategoryService) ToggleStatus(ctx context.Context, id uint64) error {
	// Find the category
	category, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrMaterialCategoryNotFound
		}
		return err
	}

	// Determine the new status
	var newStatus model.CategoryStatus
	if category.Status == model.CategoryStatusEnabled {
		newStatus = model.CategoryStatusDisabled
	} else {
		newStatus = model.CategoryStatusEnabled
	}

	// If enabling, check that all ancestors are enabled
	if newStatus == model.CategoryStatusEnabled {
		// Find all ancestors
		ancestors, err := s.repo.FindAncestors(ctx, category.Path)
		if err != nil {
			return err
		}

		// Check if any ancestor is disabled
		for _, ancestor := range ancestors {
			if ancestor.Status == model.CategoryStatusDisabled {
				return ErrMaterialCategoryParentDisabled
			}
		}
	}

	// Update the category status
	if err := s.repo.UpdateStatus(ctx, id, newStatus); err != nil {
		return err
	}

	// If disabling, cascade disable all descendants
	if newStatus == model.CategoryStatusDisabled {
		if err := s.repo.DisableDescendants(ctx, category.Path); err != nil {
			return err
		}
	}

	return nil
}

// ========== Options ==========

// GetOptions retrieves category options for dropdown menus
// If enabledOnly is true, only returns enabled categories
// Returns options with full path names (e.g., "原纸 / 白板纸 / 300g白板纸")
// Validates: Requirements 4.3, 8.3, 8.4
func (s *MaterialCategoryService) GetOptions(ctx context.Context, enabledOnly bool) ([]MaterialCategoryOption, error) {
	var categories []model.MaterialCategory
	var err error

	// Fetch categories based on filter
	if enabledOnly {
		categories, err = s.repo.FindEnabledCategories(ctx)
	} else {
		categories, err = s.repo.FindAll(ctx)
	}

	if err != nil {
		return nil, err
	}

	// Build a map for quick lookup by ID (for building full paths)
	categoryMap := make(map[uint64]*model.MaterialCategory)
	for i := range categories {
		categoryMap[categories[i].ID] = &categories[i]
	}

	// Convert to options with full path names
	options := make([]MaterialCategoryOption, 0, len(categories))
	for _, cat := range categories {
		fullPath := s.buildFullPathName(cat, categoryMap)
		categoryType := ""
		if cat.CategoryType != nil {
			categoryType = string(*cat.CategoryType)
		}
		options = append(options, MaterialCategoryOption{
			ID:           cat.ID,
			Code:         cat.Code,
			Name:         cat.Name,
			CategoryType: categoryType,
			FullPath:     fullPath,
		})
	}

	return options, nil
}

// buildFullPathName builds the full path name for a category
// e.g., "原纸 / 白板纸 / 300g白板纸"
func (s *MaterialCategoryService) buildFullPathName(category model.MaterialCategory, categoryMap map[uint64]*model.MaterialCategory) string {
	// Parse the path to get ancestor IDs
	ancestorIDs := parsePathToAncestorIDs(category.Path)

	// Build the full path name
	var names []string
	for _, id := range ancestorIDs {
		if cat, exists := categoryMap[id]; exists {
			names = append(names, cat.Name)
		}
	}

	// Join with " / " separator
	if len(names) == 0 {
		return category.Name
	}

	return joinNames(names)
}

// parsePathToAncestorIDs extracts category IDs from a path string
// e.g., "/1/3/7/" -> [1, 3, 7]
func parsePathToAncestorIDs(path string) []uint64 {
	var ids []uint64
	var currentID uint64

	for _, char := range path {
		if char >= '0' && char <= '9' {
			currentID = currentID*10 + uint64(char-'0')
		} else if char == '/' && currentID > 0 {
			ids = append(ids, currentID)
			currentID = 0
		}
	}

	return ids
}

// joinNames joins category names with " / " separator
func joinNames(names []string) string {
	if len(names) == 0 {
		return ""
	}
	if len(names) == 1 {
		return names[0]
	}

	result := names[0]
	for i := 1; i < len(names); i++ {
		result += " / " + names[i]
	}
	return result
}
