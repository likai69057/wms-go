# Requirements Document

## Introduction

物料类别管理模块是印刷ERP系统的基础数据模块，用于管理物料的分类体系。该模块支持多级树形分类结构（如：原纸 → 白板纸 → 300g白板纸），提供类别的增删改查、拖拽排序、状态管理等功能，并为其他模块（如物料管理）提供类别选择器组件。

## Glossary

- **Material_Category_System**: 物料类别管理系统，负责管理物料分类的完整生命周期
- **Category_Tree**: 类别树形结构，支持无限层级深度的分类体系
- **Category_Node**: 类别节点，树形结构中的单个类别实体
- **Category_Path**: 类别路径，用于快速查询子孙节点的路径字符串（如 /1/3/7/）
- **Category_Config**: 类别专属配置，包含物料编码前缀、计价方式等可扩展配置
- **Pricing_Method**: 计价方式，包括按数量、按重量、按面积三种方式
- **Category_Selector**: 类别选择器组件，供其他模块使用的树形选择器

## Requirements

### Requirement 1: 树形类别数据结构

**User Story:** As a 系统管理员, I want 管理多级物料分类, so that 我可以按照业务需求组织物料的分类体系。

#### Acceptance Criteria

1. THE Material_Category_System SHALL support unlimited hierarchy depth for category tree structure
2. WHEN a new category is created, THE Material_Category_System SHALL automatically calculate and store the level depth
3. WHEN a new category is created, THE Material_Category_System SHALL automatically generate the path string in format /parent_id/.../current_id/
4. THE Material_Category_System SHALL store unique category code for each category
5. THE Material_Category_System SHALL store category name, parent_id, sort_order, status, and remark for each category
6. WHEN a category code is created, THE Material_Category_System SHALL prevent modification of the code

### Requirement 2: 类别专属配置

**User Story:** As a 系统管理员, I want 为不同类别配置专属属性, so that 物料可以继承类别的配置信息。

#### Acceptance Criteria

1. THE Material_Category_System SHALL support configuring material code prefix for each category (e.g., YZ- for raw paper, FC- for auxiliary materials)
2. THE Material_Category_System SHALL support configuring pricing method for each category with options: by_quantity, by_weight, by_area
3. THE Material_Category_System SHALL support configuring inventory warning flag for each category
4. THE Material_Category_System SHALL support storing extensible configuration as JSON for future requirements

### Requirement 3: 类别CRUD操作

**User Story:** As a 系统管理员, I want 对物料类别进行增删改查操作, so that 我可以维护完整的分类体系。

#### Acceptance Criteria

1. WHEN creating a category, THE Material_Category_System SHALL validate that the code is unique across all categories
2. WHEN creating a category, THE Material_Category_System SHALL validate that the parent category exists if parent_id is provided
3. WHEN updating a category, THE Material_Category_System SHALL prevent modification of the category code
4. WHEN deleting a category, THE Material_Category_System SHALL check if the category has child categories and reject deletion if children exist
5. WHEN deleting a category, THE Material_Category_System SHALL check if the category has associated materials and reject deletion if materials exist
6. IF a category has children or associated materials, THEN THE Material_Category_System SHALL return a descriptive error message

### Requirement 4: 类别状态管理

**User Story:** As a 系统管理员, I want 管理类别的启用/禁用状态, so that 我可以控制类别的可用性。

#### Acceptance Criteria

1. THE Material_Category_System SHALL support two status values: enabled and disabled
2. WHEN a parent category is disabled, THE Material_Category_System SHALL automatically disable all descendant categories
3. WHEN a category is disabled, THE Material_Category_System SHALL exclude it from category selection dropdowns
4. WHEN enabling a category, THE Material_Category_System SHALL check if all ancestor categories are enabled and reject if any ancestor is disabled

### Requirement 5: 树形结构查询

**User Story:** As a 系统用户, I want 查询完整的类别树形结构, so that 我可以浏览和选择物料类别。

#### Acceptance Criteria

1. THE Material_Category_System SHALL provide an API to retrieve the complete category tree structure
2. THE Material_Category_System SHALL provide an API to retrieve direct children of a specified category
3. THE Material_Category_System SHALL provide an API to retrieve all descendants of a specified category using the path field
4. THE Material_Category_System SHALL support filtering categories by keyword matching code or name
5. WHEN retrieving category tree, THE Material_Category_System SHALL return categories sorted by sort_order within each level

### Requirement 6: 拖拽排序

**User Story:** As a 系统管理员, I want 通过拖拽调整类别的顺序和层级, so that 我可以灵活地组织分类结构。

#### Acceptance Criteria

1. WHEN a category is dragged to a new position within the same parent, THE Material_Category_System SHALL update the sort_order of affected categories
2. WHEN a category is dragged to a different parent, THE Material_Category_System SHALL update the parent_id, level, and path of the category and all its descendants
3. WHEN moving a category, THE Material_Category_System SHALL validate that the target position does not create a circular reference
4. WHEN moving a category, THE Material_Category_System SHALL recalculate paths for all affected descendant categories

### Requirement 7: 前端树形展示

**User Story:** As a 系统用户, I want 在界面上查看和操作类别树形结构, so that 我可以直观地管理物料分类。

#### Acceptance Criteria

1. THE Material_Category_System SHALL display categories in a tree structure on the left panel
2. THE Material_Category_System SHALL display selected category details and configuration on the right panel
3. THE Material_Category_System SHALL support expanding and collapsing tree nodes
4. THE Material_Category_System SHALL support searching categories by code or name with real-time filtering
5. THE Material_Category_System SHALL highlight the currently selected category in the tree

### Requirement 8: 类别选择器组件

**User Story:** As a 开发者, I want 使用可复用的类别选择器组件, so that 其他模块可以方便地选择物料类别。

#### Acceptance Criteria

1. THE Material_Category_System SHALL provide a reusable tree selector component for other modules
2. THE Material_Category_System SHALL support single selection mode for the selector component
3. THE Material_Category_System SHALL support filtering only enabled categories in the selector
4. THE Material_Category_System SHALL provide an API to get category options for dropdown menus with id, code, name, and full path

### Requirement 9: API接口规范

**User Story:** As a 开发者, I want 使用标准化的API接口, so that 前后端可以高效协作。

#### Acceptance Criteria

1. THE Material_Category_System SHALL provide GET /api/material-categories/tree endpoint to retrieve complete tree structure
2. THE Material_Category_System SHALL provide GET /api/material-categories/:id/children endpoint to retrieve direct children
3. THE Material_Category_System SHALL provide POST /api/material-categories endpoint to create a new category
4. THE Material_Category_System SHALL provide PUT /api/material-categories/:id endpoint to update a category
5. THE Material_Category_System SHALL provide DELETE /api/material-categories/:id endpoint to delete a category
6. THE Material_Category_System SHALL provide PUT /api/material-categories/:id/move endpoint to move a category (drag and drop)
7. THE Material_Category_System SHALL provide GET /api/material-categories/options endpoint to get category options for dropdowns
