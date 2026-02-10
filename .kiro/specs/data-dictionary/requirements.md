# Requirements Document

## Introduction

本文档定义了印刷ERP系统中数据字典管理模块的需求。数据字典用于管理系统中各种下拉选项的自定义配置，支持字典类型分组管理和字典项的增删改查操作，使前端下拉框能够从数据字典动态获取选项，而不是硬编码。

## Glossary

- **Dictionary_System**: 数据字典管理系统，负责管理字典类型和字典项的核心模块
- **Dictionary_Type**: 字典类型，用于对字典项进行分组管理（如纸张类型、油墨类型等）
- **Dictionary_Item**: 字典项，属于某个字典类型下的具体选项值
- **Type_Code**: 字典类型编码，唯一标识一个字典类型的字符串
- **Item_Code**: 字典项编码，在同一字典类型下唯一标识一个字典项的字符串
- **Sort_Order**: 排序序号，用于控制字典项在下拉列表中的显示顺序
- **Status**: 状态，表示字典项是否启用（enabled/disabled）

## Requirements

### Requirement 1: Dictionary Type Management

**User Story:** As a system administrator, I want to manage dictionary types, so that I can organize different categories of dropdown options in the system.

#### Acceptance Criteria

1. THE Dictionary_System SHALL display a list of all dictionary types with their code, name, description, and item count
2. WHEN an administrator creates a new dictionary type, THE Dictionary_System SHALL validate that the Type_Code is unique and save the type
3. WHEN an administrator updates a dictionary type, THE Dictionary_System SHALL validate the changes and update the type information
4. WHEN an administrator deletes a dictionary type that has no dictionary items, THE Dictionary_System SHALL remove the type from the system
5. IF an administrator attempts to delete a dictionary type that has dictionary items, THEN THE Dictionary_System SHALL reject the deletion and display an error message
6. THE Dictionary_System SHALL support searching dictionary types by code or name

### Requirement 2: Dictionary Item Management

**User Story:** As a system administrator, I want to manage dictionary items within each type, so that I can configure the specific options available in dropdown menus.

#### Acceptance Criteria

1. WHEN a dictionary type is selected, THE Dictionary_System SHALL display all dictionary items belonging to that type
2. WHEN an administrator creates a new dictionary item, THE Dictionary_System SHALL validate that the Item_Code is unique within the type and save the item
3. WHEN an administrator updates a dictionary item, THE Dictionary_System SHALL validate the changes and update the item information
4. WHEN an administrator deletes a dictionary item, THE Dictionary_System SHALL remove the item from the system
5. THE Dictionary_System SHALL support enabling and disabling dictionary items without deleting them
6. THE Dictionary_System SHALL support sorting dictionary items by Sort_Order

### Requirement 3: Dictionary Item Sorting

**User Story:** As a system administrator, I want to adjust the display order of dictionary items, so that I can control how options appear in dropdown menus.

#### Acceptance Criteria

1. THE Dictionary_System SHALL display dictionary items in ascending order by Sort_Order
2. WHEN an administrator updates the Sort_Order of a dictionary item, THE Dictionary_System SHALL persist the new order
3. WHEN a new dictionary item is created without specifying Sort_Order, THE Dictionary_System SHALL assign the next available Sort_Order value

### Requirement 4: Dictionary Options API

**User Story:** As a frontend developer, I want to retrieve dictionary options via API, so that I can populate dropdown menus dynamically.

#### Acceptance Criteria

1. WHEN a frontend component requests options for a specific Type_Code, THE Dictionary_System SHALL return only enabled dictionary items for that type
2. THE Dictionary_System SHALL return dictionary options sorted by Sort_Order in ascending order
3. THE Dictionary_System SHALL return each option with its Item_Code as value and name as label
4. IF the requested Type_Code does not exist, THEN THE Dictionary_System SHALL return an empty list

### Requirement 5: Preset Dictionary Types

**User Story:** As a system administrator, I want the system to have preset dictionary types for common printing industry categories, so that I can start using the system immediately.

#### Acceptance Criteria

1. THE Dictionary_System SHALL include preset dictionary types: paper_type (纸张类型), ink_type (油墨类型), auxiliary_type (辅料类型), supplier_grade (供应商等级), equipment_type (设备类型), process_type (工序类型)
2. THE Dictionary_System SHALL include sample dictionary items for each preset type
3. THE Dictionary_System SHALL allow administrators to modify or delete preset dictionary types and items

### Requirement 6: Data Validation

**User Story:** As a system administrator, I want the system to validate my inputs, so that I can maintain data integrity.

#### Acceptance Criteria

1. WHEN creating or updating a dictionary type, THE Dictionary_System SHALL validate that Type_Code contains only lowercase letters, numbers, and underscores
2. WHEN creating or updating a dictionary type, THE Dictionary_System SHALL validate that Type_Code length is between 2 and 50 characters
3. WHEN creating or updating a dictionary item, THE Dictionary_System SHALL validate that Item_Code length is between 1 and 50 characters
4. WHEN creating or updating a dictionary item, THE Dictionary_System SHALL validate that name length is between 1 and 100 characters
5. IF validation fails, THEN THE Dictionary_System SHALL return a descriptive error message

### Requirement 7: User Interface

**User Story:** As a system administrator, I want a user-friendly interface to manage dictionaries, so that I can efficiently configure system options.

#### Acceptance Criteria

1. THE Dictionary_System SHALL display a split-panel layout with dictionary types on the left and dictionary items on the right
2. WHEN a dictionary type is selected on the left panel, THE Dictionary_System SHALL display its items on the right panel
3. THE Dictionary_System SHALL provide dialog forms for creating and editing dictionary types and items
4. THE Dictionary_System SHALL display confirmation dialogs before deleting dictionary types or items
5. THE Dictionary_System SHALL display success or error messages after each operation
