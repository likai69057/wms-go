# Design Document: Data Dictionary Management

## Overview

数据字典管理模块为印刷ERP系统提供统一的下拉选项配置管理功能。该模块采用前后端分离架构，后端使用Go + Gin + GORM + MySQL技术栈，前端使用Vue 3 + Element Plus + TypeScript。

系统支持两级数据结构：字典类型（Dictionary Type）和字典项（Dictionary Item）。字典类型用于分组管理，字典项是具体的选项值。前端下拉框通过API动态获取选项，实现配置的灵活性。

## Architecture

```mermaid
graph TB
    subgraph Frontend["前端 (Vue 3 + Element Plus)"]
        UI[数据字典管理页面]
        API_Client[API 客户端]
        Store[Pinia Store]
    end
    
    subgraph Backend["后端 (Go + Gin)"]
        Handler[Dictionary Handler]
        Service[Dictionary Service]
        Repository[Dictionary Repository]
    end
    
    subgraph Database["数据库 (MySQL)"]
        DictType[(dictionary_types)]
        DictItem[(dictionary_items)]
    end
    
    UI --> API_Client
    API_Client --> Handler
    Handler --> Service
    Service --> Repository
    Repository --> DictType
    Repository --> DictItem
    DictItem -->|belongs_to| DictType
```

### 分层架构

1. **Handler层**: 处理HTTP请求，参数验证，调用Service层
2. **Service层**: 业务逻辑处理，数据转换
3. **Repository层**: 数据库访问，CRUD操作
4. **Model层**: 数据模型定义

## Components and Interfaces

### Backend Components

#### 1. Dictionary Handler (`backend/internal/handler/dictionary_handler.go`)

```go
type DictionaryHandler struct {
    dictionaryService *service.DictionaryService
}

// Dictionary Type APIs
func (h *DictionaryHandler) ListTypes(c *gin.Context)      // GET /api/dictionaries/types
func (h *DictionaryHandler) CreateType(c *gin.Context)     // POST /api/dictionaries/types
func (h *DictionaryHandler) UpdateType(c *gin.Context)     // PUT /api/dictionaries/types/:id
func (h *DictionaryHandler) DeleteType(c *gin.Context)     // DELETE /api/dictionaries/types/:id

// Dictionary Item APIs
func (h *DictionaryHandler) ListItems(c *gin.Context)      // GET /api/dictionaries/items
func (h *DictionaryHandler) CreateItem(c *gin.Context)     // POST /api/dictionaries/items
func (h *DictionaryHandler) UpdateItem(c *gin.Context)     // PUT /api/dictionaries/items/:id
func (h *DictionaryHandler) DeleteItem(c *gin.Context)     // DELETE /api/dictionaries/items/:id

// Options API (for dropdowns)
func (h *DictionaryHandler) GetOptions(c *gin.Context)     // GET /api/dictionaries/options/:typeCode
```

#### 2. Dictionary Service (`backend/internal/service/dictionary_service.go`)

```go
type DictionaryService struct {
    dictTypeRepo *repository.DictionaryTypeRepository
    dictItemRepo *repository.DictionaryItemRepository
}

// Type operations
func (s *DictionaryService) ListTypes(ctx context.Context, req *TypeListRequest) ([]TypeListResponse, int64, error)
func (s *DictionaryService) CreateType(ctx context.Context, req *CreateTypeRequest) (*model.DictionaryType, error)
func (s *DictionaryService) UpdateType(ctx context.Context, id uint64, req *UpdateTypeRequest) error
func (s *DictionaryService) DeleteType(ctx context.Context, id uint64) error

// Item operations
func (s *DictionaryService) ListItems(ctx context.Context, typeCode string) ([]ItemListResponse, error)
func (s *DictionaryService) CreateItem(ctx context.Context, req *CreateItemRequest) (*model.DictionaryItem, error)
func (s *DictionaryService) UpdateItem(ctx context.Context, id uint64, req *UpdateItemRequest) error
func (s *DictionaryService) DeleteItem(ctx context.Context, id uint64) error

// Options API
func (s *DictionaryService) GetOptions(ctx context.Context, typeCode string) ([]OptionResponse, error)
```

#### 3. Dictionary Repository (`backend/internal/repository/dictionary_repository.go`)

```go
type DictionaryTypeRepository struct {
    db *gorm.DB
}

func (r *DictionaryTypeRepository) List(ctx context.Context, query *TypeListQuery) ([]model.DictionaryType, int64, error)
func (r *DictionaryTypeRepository) FindByID(ctx context.Context, id uint64) (*model.DictionaryType, error)
func (r *DictionaryTypeRepository) FindByCode(ctx context.Context, code string) (*model.DictionaryType, error)
func (r *DictionaryTypeRepository) Create(ctx context.Context, dictType *model.DictionaryType) error
func (r *DictionaryTypeRepository) Update(ctx context.Context, dictType *model.DictionaryType) error
func (r *DictionaryTypeRepository) Delete(ctx context.Context, id uint64) error
func (r *DictionaryTypeRepository) ExistsByCode(ctx context.Context, code string, excludeID uint64) (bool, error)
func (r *DictionaryTypeRepository) GetItemCount(ctx context.Context, typeID uint64) (int64, error)

type DictionaryItemRepository struct {
    db *gorm.DB
}

func (r *DictionaryItemRepository) ListByTypeCode(ctx context.Context, typeCode string) ([]model.DictionaryItem, error)
func (r *DictionaryItemRepository) ListEnabledByTypeCode(ctx context.Context, typeCode string) ([]model.DictionaryItem, error)
func (r *DictionaryItemRepository) FindByID(ctx context.Context, id uint64) (*model.DictionaryItem, error)
func (r *DictionaryItemRepository) Create(ctx context.Context, item *model.DictionaryItem) error
func (r *DictionaryItemRepository) Update(ctx context.Context, item *model.DictionaryItem) error
func (r *DictionaryItemRepository) Delete(ctx context.Context, id uint64) error
func (r *DictionaryItemRepository) ExistsByCode(ctx context.Context, typeID uint64, code string, excludeID uint64) (bool, error)
func (r *DictionaryItemRepository) GetMaxSortOrder(ctx context.Context, typeID uint64) (int, error)
```

### Frontend Components

#### 1. API Module (`frontend-pc/src/api/dictionary.ts`)

```typescript
// Types
export interface DictionaryType {
  id: number
  code: string
  name: string
  description: string
  itemCount: number
  createdAt: string
}

export interface DictionaryItem {
  id: number
  typeId: number
  typeCode: string
  code: string
  name: string
  sortOrder: number
  status: 'enabled' | 'disabled'
  remark: string
  createdAt: string
}

export interface DictionaryOption {
  value: string
  label: string
}

// API functions
export function getDictionaryTypes(params?: TypeQueryParams): Promise<PageResponse<DictionaryType>>
export function createDictionaryType(data: CreateTypeRequest): Promise<Response>
export function updateDictionaryType(id: number, data: UpdateTypeRequest): Promise<Response>
export function deleteDictionaryType(id: number): Promise<Response>

export function getDictionaryItems(typeCode: string): Promise<Response<DictionaryItem[]>>
export function createDictionaryItem(data: CreateItemRequest): Promise<Response>
export function updateDictionaryItem(id: number, data: UpdateItemRequest): Promise<Response>
export function deleteDictionaryItem(id: number): Promise<Response>

export function getDictionaryOptions(typeCode: string): Promise<Response<DictionaryOption[]>>
```

#### 2. Dictionary Management Page (`frontend-pc/src/views/system/dictionary/index.vue`)

左右分栏布局：
- 左侧面板：字典类型列表，支持搜索、新增、编辑、删除
- 右侧面板：选中类型的字典项列表，支持新增、编辑、删除、启用/停用

## Data Models

### Database Schema

```sql
-- 字典类型表
CREATE TABLE dictionary_types (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    code VARCHAR(50) NOT NULL UNIQUE COMMENT '类型编码',
    name VARCHAR(100) NOT NULL COMMENT '类型名称',
    description VARCHAR(500) COMMENT '描述',
    created_by BIGINT UNSIGNED NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL,
    updated_by BIGINT UNSIGNED NOT NULL DEFAULT 0,
    updated_at DATETIME NOT NULL,
    deleted_at DATETIME DEFAULT NULL,
    INDEX idx_code (code),
    INDEX idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='数据字典类型表';

-- 字典项表
CREATE TABLE dictionary_items (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    type_id BIGINT UNSIGNED NOT NULL COMMENT '字典类型ID',
    type_code VARCHAR(50) NOT NULL COMMENT '字典类型编码(冗余)',
    code VARCHAR(50) NOT NULL COMMENT '字典项编码',
    name VARCHAR(100) NOT NULL COMMENT '字典项名称',
    sort_order INT NOT NULL DEFAULT 0 COMMENT '排序序号',
    status ENUM('enabled', 'disabled') NOT NULL DEFAULT 'enabled' COMMENT '状态',
    remark VARCHAR(500) COMMENT '备注',
    created_by BIGINT UNSIGNED NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL,
    updated_by BIGINT UNSIGNED NOT NULL DEFAULT 0,
    updated_at DATETIME NOT NULL,
    deleted_at DATETIME DEFAULT NULL,
    INDEX idx_type_id (type_id),
    INDEX idx_type_code (type_code),
    INDEX idx_status (status),
    INDEX idx_sort_order (sort_order),
    INDEX idx_deleted_at (deleted_at),
    UNIQUE KEY uk_type_code (type_id, code, deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='数据字典项表';
```

### Go Models

```go
// DictionaryType represents a dictionary type
type DictionaryType struct {
    BaseModel
    Code        string `gorm:"column:code;type:varchar(50);not null;uniqueIndex" json:"code"`
    Name        string `gorm:"column:name;type:varchar(100);not null" json:"name"`
    Description string `gorm:"column:description;type:varchar(500)" json:"description"`
}

// DictionaryItem represents a dictionary item
type DictionaryItem struct {
    BaseModel
    TypeID    uint64           `gorm:"column:type_id;not null" json:"typeId"`
    TypeCode  string           `gorm:"column:type_code;type:varchar(50);not null" json:"typeCode"`
    Code      string           `gorm:"column:code;type:varchar(50);not null" json:"code"`
    Name      string           `gorm:"column:name;type:varchar(100);not null" json:"name"`
    SortOrder int              `gorm:"column:sort_order;not null;default:0" json:"sortOrder"`
    Status    DictItemStatus   `gorm:"column:status;type:enum('enabled','disabled');default:'enabled'" json:"status"`
    Remark    string           `gorm:"column:remark;type:varchar(500)" json:"remark"`
}

type DictItemStatus string

const (
    DictItemStatusEnabled  DictItemStatus = "enabled"
    DictItemStatusDisabled DictItemStatus = "disabled"
)
```

### TypeScript Types

```typescript
export interface DictionaryType {
  id: number
  code: string
  name: string
  description: string
  itemCount?: number
  createdBy: string
  createdAt: string
  updatedBy: string
  updatedAt: string
}

export interface DictionaryItem {
  id: number
  typeId: number
  typeCode: string
  code: string
  name: string
  sortOrder: number
  status: 'enabled' | 'disabled'
  remark: string
  createdBy: string
  createdAt: string
  updatedBy: string
  updatedAt: string
}

export interface DictionaryOption {
  value: string  // item code
  label: string  // item name
}
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*


### Property 1: Type Code Uniqueness

*For any* two dictionary types in the system, if they have the same code, the second creation attempt SHALL fail with a duplicate code error.

**Validates: Requirements 1.2**

### Property 2: Item Code Uniqueness Within Type

*For any* dictionary type and any two dictionary items within that type, if they have the same item code, the second creation attempt SHALL fail with a duplicate code error.

**Validates: Requirements 2.2**

### Property 3: Type Deletion Constraint

*For any* dictionary type, deletion SHALL succeed if and only if the type has zero dictionary items. If the type has one or more items, deletion SHALL fail.

**Validates: Requirements 1.4, 1.5**

### Property 4: Items Filtered By Type

*For any* dictionary type code, listing items for that type SHALL return only items where typeCode matches the requested code, and SHALL return all such items.

**Validates: Requirements 2.1**

### Property 5: Items Sorted By Sort Order

*For any* list of dictionary items returned by the system (either by ListItems or GetOptions), the items SHALL be sorted in ascending order by sortOrder field.

**Validates: Requirements 2.6, 3.1, 4.2**

### Property 6: Options Return Only Enabled Items

*For any* dictionary type code, the GetOptions API SHALL return only items with status='enabled', excluding all items with status='disabled'.

**Validates: Requirements 4.1**

### Property 7: Options Format Correctness

*For any* dictionary option returned by GetOptions, the value field SHALL equal the item's code, and the label field SHALL equal the item's name.

**Validates: Requirements 4.3**

### Property 8: Auto-Assign Sort Order

*For any* new dictionary item created without specifying sortOrder, the system SHALL assign a sortOrder value equal to (max existing sortOrder in that type + 1), or 1 if no items exist.

**Validates: Requirements 3.3**

### Property 9: Status Toggle Preserves Item

*For any* dictionary item, toggling its status between 'enabled' and 'disabled' SHALL preserve all other fields (id, typeId, code, name, sortOrder, remark) unchanged.

**Validates: Requirements 2.5**

### Property 10: Type Code Validation

*For any* type code string, creation/update SHALL succeed only if the code matches the pattern `^[a-z0-9_]{2,50}$` (lowercase letters, numbers, underscores, length 2-50).

**Validates: Requirements 6.1, 6.2**

### Property 11: Item Field Validation

*For any* dictionary item, creation/update SHALL succeed only if: item code length is 1-50 characters, and name length is 1-100 characters.

**Validates: Requirements 6.3, 6.4**

## Error Handling

### Backend Error Handling

| Error Scenario | Error Code | HTTP Status | Message |
|----------------|------------|-------------|---------|
| Type not found | ERR_DICT_TYPE_NOT_FOUND | 404 | 字典类型不存在 |
| Type code exists | ERR_DICT_TYPE_CODE_EXISTS | 409 | 字典类型编码已存在 |
| Type has items | ERR_DICT_TYPE_HAS_ITEMS | 409 | 字典类型下存在字典项，无法删除 |
| Item not found | ERR_DICT_ITEM_NOT_FOUND | 404 | 字典项不存在 |
| Item code exists | ERR_DICT_ITEM_CODE_EXISTS | 409 | 字典项编码已存在 |
| Invalid type code format | ERR_INVALID_TYPE_CODE | 400 | 类型编码格式无效 |
| Validation failed | ERR_VALIDATION_FAILED | 400 | 参数验证失败 |

### Error Response Format

```go
type ErrorResponse struct {
    Code    int    `json:"code"`
    Message string `json:"message"`
}
```

### Frontend Error Handling

- Display error messages using Element Plus ElMessage component
- Show confirmation dialogs before destructive operations (delete)
- Disable submit buttons during API calls to prevent double submission
- Handle network errors with retry suggestions

## Testing Strategy

### Unit Tests

Unit tests focus on specific examples and edge cases:

1. **Repository Tests**
   - Test CRUD operations with mock database
   - Test query filters and pagination
   - Test unique constraint violations

2. **Service Tests**
   - Test business logic validation
   - Test error handling paths
   - Test data transformation

3. **Handler Tests**
   - Test request parameter binding
   - Test response formatting
   - Test authentication/authorization

### Property-Based Tests

Property-based tests validate universal properties using the `testing/quick` package in Go:

**Configuration:**
- Minimum 100 iterations per property test
- Use `rapid` library for Go property-based testing
- Tag format: **Feature: data-dictionary, Property {number}: {property_text}**

**Property Tests to Implement:**

1. **Property 1 Test**: Generate random type codes, verify uniqueness constraint
2. **Property 2 Test**: Generate random items within a type, verify code uniqueness
3. **Property 3 Test**: Generate types with/without items, verify deletion behavior
4. **Property 4 Test**: Generate items across types, verify filtering correctness
5. **Property 5 Test**: Generate items with random sort orders, verify ordering
6. **Property 6 Test**: Generate items with mixed statuses, verify options filtering
7. **Property 7 Test**: Generate items, verify options format
8. **Property 8 Test**: Create items without sort order, verify auto-assignment
9. **Property 9 Test**: Toggle item status, verify field preservation
10. **Property 10 Test**: Generate random strings, verify type code validation
11. **Property 11 Test**: Generate random strings, verify item field validation

### Integration Tests

- Test complete API flows from handler to database
- Test preset data migration
- Test concurrent operations

### Frontend Tests

- Component unit tests with Vitest
- E2E tests with Cypress (optional)
