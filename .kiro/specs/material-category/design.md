# Design Document: Material Category Management

## Overview

物料类别管理模块为印刷ERP系统提供多级树形分类管理功能。该模块采用经典的树形数据结构设计，使用 `path` 字段实现高效的子孙节点查询，支持无限层级深度。

核心设计决策：
1. **路径编码方案**: 使用 `/1/3/7/` 格式的路径字符串，支持 `LIKE '/1/3/%'` 快速查询所有后代节点
2. **级联状态管理**: 禁用父类别时自动禁用所有子孙类别，确保数据一致性
3. **可扩展配置**: 使用 JSON 字段存储类别专属配置，便于未来扩展
4. **前后端分离**: 后端提供 RESTful API，前端使用 Vue 3 + Element Plus 实现树形交互

## Architecture

```mermaid
graph TB
    subgraph Frontend["前端 (Vue 3 + Element Plus)"]
        TV[TreeView 树形展示]
        DF[DetailForm 详情表单]
        TS[TreeSelector 选择器组件]
    end
    
    subgraph Backend["后端 (Go + Gin)"]
        H[Handler 处理器]
        S[Service 业务逻辑]
        R[Repository 数据访问]
    end
    
    subgraph Database["数据库 (MySQL)"]
        MC[(material_categories)]
        M[(materials)]
    end
    
    TV --> H
    DF --> H
    TS --> H
    H --> S
    S --> R
    R --> MC
    R --> M
```

### 请求流程

```mermaid
sequenceDiagram
    participant C as Client
    participant H as Handler
    participant S as Service
    participant R as Repository
    participant DB as MySQL
    
    C->>H: POST /api/material-categories
    H->>H: 参数验证
    H->>S: CreateCategory(req)
    S->>R: ExistsByCode(code)
    R->>DB: SELECT COUNT(*)
    DB-->>R: count
    R-->>S: exists
    S->>S: 计算 level 和 path
    S->>R: Create(category)
    R->>DB: INSERT
    DB-->>R: result
    R-->>S: category
    S-->>H: category
    H-->>C: 201 Created
```

## Components and Interfaces

### Backend Components

#### 1. Model Layer (`backend/internal/model/material_category.go`)

```go
// CategoryStatus 类别状态
type CategoryStatus string

const (
    CategoryStatusEnabled  CategoryStatus = "enabled"
    CategoryStatusDisabled CategoryStatus = "disabled"
)

// PricingMethod 计价方式
type PricingMethod string

const (
    PricingMethodByQuantity PricingMethod = "by_quantity"
    PricingMethodByWeight   PricingMethod = "by_weight"
    PricingMethodByArea     PricingMethod = "by_area"
)

// CategoryConfig 类别专属配置
type CategoryConfig struct {
    MaterialCodePrefix  string        `json:"materialCodePrefix"`  // 物料编码前缀
    PricingMethod       PricingMethod `json:"pricingMethod"`       // 计价方式
    EnableStockWarning  bool          `json:"enableStockWarning"`  // 是否启用库存预警
    ExtendedConfig      map[string]any `json:"extendedConfig"`     // 扩展配置
}

// MaterialCategory 物料类别
type MaterialCategory struct {
    BaseModel
    Code      string         `gorm:"column:code;type:varchar(50);not null;uniqueIndex" json:"code"`
    Name      string         `gorm:"column:name;type:varchar(100);not null" json:"name"`
    ParentID  *uint64        `gorm:"column:parent_id;index" json:"parentId"`
    Level     int            `gorm:"column:level;not null;default:1" json:"level"`
    Path      string         `gorm:"column:path;type:varchar(500);not null;index" json:"path"`
    SortOrder int            `gorm:"column:sort_order;not null;default:0" json:"sortOrder"`
    Status    CategoryStatus `gorm:"column:status;type:enum('enabled','disabled');default:'enabled'" json:"status"`
    Remark    string         `gorm:"column:remark;type:varchar(500)" json:"remark"`
    Config    *CategoryConfig `gorm:"column:config;type:json" json:"config"`
    
    // Relations
    Parent   *MaterialCategory   `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
    Children []MaterialCategory  `gorm:"foreignKey:ParentID" json:"children,omitempty"`
}
```

#### 2. Repository Layer (`backend/internal/repository/material_category_repository.go`)

```go
type MaterialCategoryRepository interface {
    // CRUD
    Create(ctx context.Context, category *model.MaterialCategory) error
    Update(ctx context.Context, category *model.MaterialCategory) error
    Delete(ctx context.Context, id uint64) error
    FindByID(ctx context.Context, id uint64) (*model.MaterialCategory, error)
    
    // Query
    FindByCode(ctx context.Context, code string) (*model.MaterialCategory, error)
    ExistsByCode(ctx context.Context, code string, excludeID uint64) (bool, error)
    FindChildren(ctx context.Context, parentID *uint64) ([]model.MaterialCategory, error)
    FindDescendants(ctx context.Context, path string) ([]model.MaterialCategory, error)
    FindAll(ctx context.Context) ([]model.MaterialCategory, error)
    
    // Business
    HasChildren(ctx context.Context, id uint64) (bool, error)
    HasMaterials(ctx context.Context, id uint64) (bool, error)
    UpdateDescendantPaths(ctx context.Context, oldPath, newPath string, levelDiff int) error
    BatchUpdateSortOrder(ctx context.Context, updates []SortOrderUpdate) error
    DisableDescendants(ctx context.Context, path string) error
}
```

#### 3. Service Layer (`backend/internal/service/material_category_service.go`)

```go
type MaterialCategoryService interface {
    // CRUD
    CreateCategory(ctx context.Context, req *CreateCategoryRequest) (*model.MaterialCategory, error)
    UpdateCategory(ctx context.Context, id uint64, req *UpdateCategoryRequest) error
    DeleteCategory(ctx context.Context, id uint64) error
    GetCategory(ctx context.Context, id uint64) (*model.MaterialCategory, error)
    
    // Tree Operations
    GetTree(ctx context.Context, keyword string) ([]CategoryTreeNode, error)
    GetChildren(ctx context.Context, parentID uint64) ([]model.MaterialCategory, error)
    MoveCategory(ctx context.Context, id uint64, req *MoveCategoryRequest) error
    
    // Options
    GetOptions(ctx context.Context, enabledOnly bool) ([]CategoryOption, error)
    
    // Status
    ToggleStatus(ctx context.Context, id uint64) error
}
```

#### 4. Handler Layer (`backend/internal/handler/material_category_handler.go`)

```go
type MaterialCategoryHandler struct {
    service *service.MaterialCategoryService
}

// Routes
// GET    /api/material-categories/tree        获取完整树形结构
// GET    /api/material-categories/:id/children 获取子节点
// GET    /api/material-categories/:id         获取单个类别
// POST   /api/material-categories             创建类别
// PUT    /api/material-categories/:id         更新类别
// DELETE /api/material-categories/:id         删除类别
// PUT    /api/material-categories/:id/move    移动类别
// GET    /api/material-categories/options     获取下拉选项
```

### Frontend Components

#### 1. API Layer (`frontend-pc/src/api/materialCategory.ts`)

```typescript
// 类别树节点
interface CategoryTreeNode {
  id: number
  code: string
  name: string
  parentId: number | null
  level: number
  path: string
  sortOrder: number
  status: 'enabled' | 'disabled'
  remark: string
  config: CategoryConfig | null
  children: CategoryTreeNode[]
}

// 类别配置
interface CategoryConfig {
  materialCodePrefix: string
  pricingMethod: 'by_quantity' | 'by_weight' | 'by_area'
  enableStockWarning: boolean
  extendedConfig: Record<string, any>
}

// API Functions
export function getCategoryTree(keyword?: string): Promise<CategoryTreeNode[]>
export function getCategoryChildren(id: number): Promise<CategoryTreeNode[]>
export function getCategory(id: number): Promise<CategoryTreeNode>
export function createCategory(data: CreateCategoryRequest): Promise<CategoryTreeNode>
export function updateCategory(id: number, data: UpdateCategoryRequest): Promise<void>
export function deleteCategory(id: number): Promise<void>
export function moveCategory(id: number, data: MoveCategoryRequest): Promise<void>
export function getCategoryOptions(enabledOnly?: boolean): Promise<CategoryOption[]>
```

#### 2. View Component (`frontend-pc/src/views/basic/material-category/index.vue`)

左右分栏布局：
- 左侧：树形结构展示，支持搜索、展开/折叠、拖拽排序
- 右侧：选中类别的详情表单和配置编辑

#### 3. Selector Component (`frontend-pc/src/components/MaterialCategorySelector.vue`)

可复用的树形选择器组件，供物料管理等模块使用。

## Data Models

### Database Schema

```sql
CREATE TABLE material_categories (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    code VARCHAR(50) NOT NULL UNIQUE COMMENT '类别编码',
    name VARCHAR(100) NOT NULL COMMENT '类别名称',
    parent_id BIGINT UNSIGNED NULL COMMENT '父级类别ID',
    level INT NOT NULL DEFAULT 1 COMMENT '层级深度',
    path VARCHAR(500) NOT NULL COMMENT '路径（如 /1/3/7/）',
    sort_order INT NOT NULL DEFAULT 0 COMMENT '排序序号',
    status ENUM('enabled', 'disabled') NOT NULL DEFAULT 'enabled' COMMENT '状态',
    remark VARCHAR(500) NULL COMMENT '备注',
    config JSON NULL COMMENT '类别专属配置',
    created_by BIGINT UNSIGNED NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL,
    updated_by BIGINT UNSIGNED NOT NULL DEFAULT 0,
    updated_at DATETIME NOT NULL,
    deleted_at DATETIME NULL,
    
    INDEX idx_parent_id (parent_id),
    INDEX idx_path (path),
    INDEX idx_status (status),
    FOREIGN KEY (parent_id) REFERENCES material_categories(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='物料类别表';
```

### Path Calculation Algorithm

```go
// 计算类别路径
func calculatePath(parentPath string, categoryID uint64) string {
    if parentPath == "" {
        return fmt.Sprintf("/%d/", categoryID)
    }
    return fmt.Sprintf("%s%d/", parentPath, categoryID)
}

// 计算层级深度
func calculateLevel(parentLevel int) int {
    return parentLevel + 1
}

// 查询所有后代节点
// SELECT * FROM material_categories WHERE path LIKE '/1/3/%'
```

### Request/Response DTOs

```go
// CreateCategoryRequest 创建类别请求
type CreateCategoryRequest struct {
    Code     string          `json:"code" binding:"required,min=1,max=50"`
    Name     string          `json:"name" binding:"required,min=1,max=100"`
    ParentID *uint64         `json:"parentId"`
    Remark   string          `json:"remark" binding:"max=500"`
    Config   *CategoryConfig `json:"config"`
}

// UpdateCategoryRequest 更新类别请求
type UpdateCategoryRequest struct {
    Name      string          `json:"name" binding:"required,min=1,max=100"`
    SortOrder int             `json:"sortOrder"`
    Status    string          `json:"status" binding:"omitempty,oneof=enabled disabled"`
    Remark    string          `json:"remark" binding:"max=500"`
    Config    *CategoryConfig `json:"config"`
}

// MoveCategoryRequest 移动类别请求
type MoveCategoryRequest struct {
    TargetParentID *uint64 `json:"targetParentId"`           // 目标父节点ID
    TargetIndex    int     `json:"targetIndex"`              // 目标位置索引
}

// CategoryTreeNode 树节点响应
type CategoryTreeNode struct {
    ID        uint64             `json:"id"`
    Code      string             `json:"code"`
    Name      string             `json:"name"`
    ParentID  *uint64            `json:"parentId"`
    Level     int                `json:"level"`
    Path      string             `json:"path"`
    SortOrder int                `json:"sortOrder"`
    Status    string             `json:"status"`
    Remark    string             `json:"remark"`
    Config    *CategoryConfig    `json:"config"`
    Children  []CategoryTreeNode `json:"children"`
}

// CategoryOption 下拉选项
type CategoryOption struct {
    ID       uint64 `json:"id"`
    Code     string `json:"code"`
    Name     string `json:"name"`
    FullPath string `json:"fullPath"` // 完整路径名称，如 "原纸 / 白板纸 / 300g白板纸"
}
```



## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

Based on the prework analysis, the following correctness properties have been identified:

### Property 1: Level and Path Auto-Calculation

*For any* category creation with a valid parent, the system SHALL automatically set:
- `level = parent.level + 1` (or `level = 1` for root categories)
- `path = parent.path + category.id + "/"` (or `path = "/" + category.id + "/"` for root categories)

**Validates: Requirements 1.2, 1.3**

### Property 2: Code Uniqueness

*For any* two categories in the system, their codes SHALL be different. Attempting to create a category with an existing code SHALL result in an error.

**Validates: Requirements 1.4, 3.1**

### Property 3: Code Immutability

*For any* category, once created, its code field SHALL remain unchanged regardless of update operations. Update requests that attempt to change the code SHALL either be rejected or have the code change ignored.

**Validates: Requirements 1.6, 3.3**

### Property 4: Config Persistence Round-Trip

*For any* valid CategoryConfig object, storing it in a category and then retrieving the category SHALL return an equivalent config object. This includes materialCodePrefix, pricingMethod, enableStockWarning, and extendedConfig fields.

**Validates: Requirements 2.1, 2.2, 2.3, 2.4**

### Property 5: Deletion Constraints

*For any* category that has child categories OR has associated materials, attempting to delete it SHALL fail with an appropriate error. Only categories with no children AND no associated materials can be deleted.

**Validates: Requirements 3.4, 3.5**

### Property 6: Cascade Disable

*For any* category tree, when a parent category is disabled, ALL of its descendant categories (found via path LIKE query) SHALL also be disabled.

**Validates: Requirements 4.2**

### Property 7: Enable Validation

*For any* category with disabled ancestors, attempting to enable it SHALL fail. A category can only be enabled if ALL of its ancestor categories are already enabled.

**Validates: Requirements 4.4**

### Property 8: Options Filtering

*For any* call to the options API with enabledOnly=true, the returned list SHALL contain ONLY categories with status='enabled'. No disabled categories SHALL appear in the result.

**Validates: Requirements 4.3, 8.3**

### Property 9: Tree Structure Correctness

*For any* category tree returned by the tree API:
- Each node's children array SHALL contain only its direct children (where child.parentId == node.id)
- The tree SHALL include all categories in the database
- Each category SHALL appear exactly once in the tree

**Validates: Requirements 5.1, 5.2, 5.3**

### Property 10: Sort Order Consistency

*For any* list of sibling categories (same parentId), they SHALL be ordered by sortOrder in ascending order. After a reorder operation, the relative order of unaffected siblings SHALL be preserved.

**Validates: Requirements 5.5, 6.1**

### Property 11: Move Operation Correctness

*For any* category move operation to a new parent:
- The moved category's parentId SHALL be updated to the new parent's ID
- The moved category's level SHALL be recalculated as newParent.level + 1
- The moved category's path SHALL be recalculated as newParent.path + category.id + "/"
- ALL descendants of the moved category SHALL have their level and path recalculated accordingly

**Validates: Requirements 6.2, 6.4**

### Property 12: Circular Reference Prevention

*For any* move operation, if the target parent is a descendant of the category being moved (target.path contains "/" + category.id + "/"), the operation SHALL fail with an error.

**Validates: Requirements 6.3**

## Error Handling

### Error Types and Messages

```go
var (
    // 类别不存在
    ErrCategoryNotFound = errors.New("物料类别不存在")
    
    // 编码已存在
    ErrCategoryCodeExists = errors.New("类别编码已存在")
    
    // 父类别不存在
    ErrParentCategoryNotFound = errors.New("父级类别不存在")
    
    // 有子类别无法删除
    ErrCategoryHasChildren = errors.New("该类别下存在子类别，无法删除")
    
    // 有关联物料无法删除
    ErrCategoryHasMaterials = errors.New("该类别下存在关联物料，无法删除")
    
    // 循环引用
    ErrCircularReference = errors.New("不能将类别移动到其子类别下")
    
    // 父类别已禁用
    ErrParentCategoryDisabled = errors.New("父级类别已禁用，无法启用当前类别")
    
    // 编码不可修改
    ErrCodeImmutable = errors.New("类别编码创建后不可修改")
    
    // 无效的计价方式
    ErrInvalidPricingMethod = errors.New("无效的计价方式")
)
```

### HTTP Response Codes

| Scenario | HTTP Code | Error Code |
|----------|-----------|------------|
| 创建成功 | 201 | - |
| 更新/删除成功 | 200 | - |
| 参数验证失败 | 400 | VALIDATION_ERROR |
| 类别不存在 | 404 | CATEGORY_NOT_FOUND |
| 编码已存在 | 409 | CODE_EXISTS |
| 有子类别无法删除 | 409 | HAS_CHILDREN |
| 有关联物料无法删除 | 409 | HAS_MATERIALS |
| 循环引用 | 400 | CIRCULAR_REFERENCE |
| 父类别已禁用 | 400 | PARENT_DISABLED |

## Testing Strategy

### Dual Testing Approach

本模块采用单元测试和属性测试相结合的测试策略：

1. **单元测试**: 验证具体示例、边界情况和错误条件
2. **属性测试**: 验证跨所有输入的通用属性

### Property-Based Testing Configuration

- **测试库**: 使用 `github.com/leanovate/gopter` 进行 Go 属性测试
- **迭代次数**: 每个属性测试至少运行 100 次
- **标签格式**: `Feature: material-category, Property N: {property_text}`

### Test Categories

#### 1. Unit Tests (单元测试)

- 创建根类别
- 创建子类别
- 更新类别信息
- 删除空类别
- 获取树形结构
- 搜索过滤

#### 2. Property Tests (属性测试)

每个 Correctness Property 对应一个属性测试：

| Property | Test Description |
|----------|------------------|
| Property 1 | 验证 level 和 path 自动计算 |
| Property 2 | 验证编码唯一性约束 |
| Property 3 | 验证编码不可修改 |
| Property 4 | 验证配置存储的往返一致性 |
| Property 5 | 验证删除约束 |
| Property 6 | 验证级联禁用 |
| Property 7 | 验证启用验证 |
| Property 8 | 验证选项过滤 |
| Property 9 | 验证树结构正确性 |
| Property 10 | 验证排序一致性 |
| Property 11 | 验证移动操作正确性 |
| Property 12 | 验证循环引用防护 |

#### 3. Integration Tests (集成测试)

- API 端点可用性测试
- 前后端数据格式一致性测试
- 并发操作测试

### Test Data Generation

```go
// 生成随机类别编码
func genCategoryCode() gopter.Gen {
    return gen.AlphaNumString().Map(func(s string) string {
        if len(s) < 2 {
            return "CAT" + s
        }
        if len(s) > 50 {
            return s[:50]
        }
        return s
    })
}

// 生成随机类别配置
func genCategoryConfig() gopter.Gen {
    return gen.Struct(reflect.TypeOf(CategoryConfig{}), map[string]gopter.Gen{
        "MaterialCodePrefix": gen.AlphaString().Map(func(s string) string {
            if len(s) > 10 {
                return s[:10]
            }
            return s
        }),
        "PricingMethod": gen.OneConstOf(
            PricingMethodByQuantity,
            PricingMethodByWeight,
            PricingMethodByArea,
        ),
        "EnableStockWarning": gen.Bool(),
    })
}
```
