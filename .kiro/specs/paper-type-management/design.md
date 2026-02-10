# Design Document: 纸质管理模块

## Overview

纸质管理模块为印刷ERP系统提供纸质（PaperType）的管理功能，作为物料类别和物料之间的中间层。该模块实现纸质的增删改查以及物料与纸质的关联管理。

> 注意：报价功能已移至采购模块的供应商报价管理中，按"供应商+物料/纸质+日期"维度管理。

### 核心功能
- 纸质基本信息的CRUD操作
- 物料与纸质的关联管理

### 技术栈
- 后端：Go + Gin + GORM + MySQL
- 前端：Vue 3 + Element Plus + TypeScript

## Architecture

### 系统架构图

```mermaid
graph TB
    subgraph Frontend["前端 (Vue 3 + Element Plus)"]
        PaperTypeList[纸质列表页面]
        PaperTypeForm[纸质表单组件]
        PaperTypeSelector[纸质选择器组件]
        MaterialForm[物料表单]
    end
    
    subgraph Backend["后端 (Go + Gin)"]
        PaperTypeHandler[PaperTypeHandler]
        PaperTypeService[PaperTypeService]
        PaperTypeRepo[PaperTypeRepository]
    end
    
    subgraph Database["数据库 (MySQL)"]
        PaperTypeTable[(paper_types)]
        MaterialTable[(materials)]
        CategoryTable[(material_categories)]
    end
    
    PaperTypeList --> PaperTypeHandler
    PaperTypeForm --> PaperTypeHandler
    PaperTypeSelector --> PaperTypeHandler
    MaterialForm --> PaperTypeHandler
    
    PaperTypeHandler --> PaperTypeService
    PaperTypeService --> PaperTypeRepo
    
    PaperTypeRepo --> PaperTypeTable
    PaperTypeRepo --> MaterialTable
    PaperTypeRepo --> CategoryTable
```

### 数据流图

```mermaid
sequenceDiagram
    participant User as 用户
    participant UI as 前端界面
    participant Handler as PaperTypeHandler
    participant Service as PaperTypeService
    participant Repo as PaperTypeRepository
    participant DB as MySQL
    
    User->>UI: 创建纸质
    UI->>Handler: POST /paper-types
    Handler->>Service: CreatePaperType(req)
    Service->>Service: 生成编码
    Service->>Repo: Create(paperType)
    Repo->>DB: INSERT
    DB-->>Repo: OK
    Repo-->>Service: paperType
    Service-->>Handler: paperType
    Handler-->>UI: 201 Created
    UI-->>User: 显示成功
```

## Components and Interfaces

### 后端组件

#### 1. PaperType Model (`backend/internal/model/paper_type.go`)

```go
// PaperTypeStatus 纸质状态
type PaperTypeStatus string

const (
    PaperTypeStatusEnabled  PaperTypeStatus = "enabled"
    PaperTypeStatusDisabled PaperTypeStatus = "disabled"
)

// PaperType 纸质实体
type PaperType struct {
    BaseModel
    Code       string          `gorm:"column:code;type:varchar(50);not null;uniqueIndex" json:"code"`
    Name       string          `gorm:"column:name;type:varchar(200);not null" json:"name"`
    CategoryID uint64          `gorm:"column:category_id;not null;index" json:"categoryId"`
    Grammage   float64         `gorm:"column:grammage;type:decimal(10,2);not null" json:"grammage"`
    Brand      string          `gorm:"column:brand;type:varchar(100)" json:"brand"`
    Origin     string          `gorm:"column:origin;type:varchar(100)" json:"origin"`
    Status     PaperTypeStatus `gorm:"column:status;type:enum('enabled','disabled');default:'enabled'" json:"status"`
    Remark     string          `gorm:"column:remark;type:varchar(500)" json:"remark"`
    
    // Relations
    Category *MaterialCategory `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
}
```

#### 2. PaperTypeRepository (`backend/internal/repository/paper_type_repository.go`)

```go
type PaperTypeRepo struct {
    db *gorm.DB
}

// 核心方法
func (r *PaperTypeRepo) Create(ctx context.Context, pt *model.PaperType) error
func (r *PaperTypeRepo) Update(ctx context.Context, pt *model.PaperType) error
func (r *PaperTypeRepo) Delete(ctx context.Context, id uint64) error
func (r *PaperTypeRepo) FindByID(ctx context.Context, id uint64) (*model.PaperType, error)
func (r *PaperTypeRepo) FindByCode(ctx context.Context, code string) (*model.PaperType, error)
func (r *PaperTypeRepo) FindAll(ctx context.Context, params *PaperTypeQueryParams) ([]model.PaperType, int64, error)
func (r *PaperTypeRepo) GetMaxCodeByDatePrefix(ctx context.Context, prefix string) (string, error)
func (r *PaperTypeRepo) HasMaterials(ctx context.Context, id uint64) (bool, error)
func (r *PaperTypeRepo) FindEnabledOptions(ctx context.Context) ([]model.PaperType, error)
```

#### 3. PaperTypeService (`backend/internal/service/paper_type_service.go`)

```go
type PaperTypeService struct {
    repo *repository.PaperTypeRepo
}

// CRUD 操作
func (s *PaperTypeService) CreatePaperType(ctx context.Context, req *CreatePaperTypeRequest) (*model.PaperType, error)
func (s *PaperTypeService) UpdatePaperType(ctx context.Context, id uint64, req *UpdatePaperTypeRequest) error
func (s *PaperTypeService) DeletePaperType(ctx context.Context, id uint64) error
func (s *PaperTypeService) GetPaperType(ctx context.Context, id uint64) (*model.PaperType, error)
func (s *PaperTypeService) ListPaperTypes(ctx context.Context, params *PaperTypeQueryParams) (*PaperTypeListResponse, error)
func (s *PaperTypeService) GetOptions(ctx context.Context) ([]PaperTypeOption, error)

// 编码生成
func (s *PaperTypeService) generateCode(ctx context.Context) (string, error)
```

#### 4. PaperTypeHandler (`backend/internal/handler/paper_type_handler.go`)

```go
type PaperTypeHandler struct {
    service *service.PaperTypeService
}

// API 端点
// POST   /api/paper-types              创建纸质
// GET    /api/paper-types              获取纸质列表
// GET    /api/paper-types/:id          获取纸质详情
// PUT    /api/paper-types/:id          更新纸质
// DELETE /api/paper-types/:id          删除纸质
// GET    /api/paper-types/options      获取纸质选项（下拉框）
```

### 前端组件

#### 1. API 接口 (`frontend-pc/src/api/paperType.ts`)

```typescript
// 类型定义
export interface PaperType {
  id: number
  code: string
  name: string
  categoryId: number
  categoryName: string
  grammage: number
  brand: string
  origin: string
  status: 'enabled' | 'disabled'
  remark: string
  createdAt: string
  updatedAt: string
}

export interface PaperTypeOption {
  id: number
  code: string
  name: string
  grammage: number
  brand: string
}

// API 函数
export function getPaperTypeList(params: PaperTypeQueryParams): Promise<PageResult<PaperType>>
export function getPaperTypeDetail(id: number): Promise<PaperType>
export function createPaperType(data: CreatePaperTypeParams): Promise<{ id: number; code: string }>
export function updatePaperType(id: number, data: UpdatePaperTypeParams): Promise<void>
export function deletePaperType(id: number): Promise<void>
export function getPaperTypeOptions(): Promise<PaperTypeOption[]>
```

#### 2. 纸质列表页面 (`frontend-pc/src/views/basic/paper-type/index.vue`)

- 表格展示纸质列表
- 搜索栏：名称搜索、类别筛选、状态筛选、品牌筛选
- 操作按钮：新增、编辑、删除、启用/禁用
- 分页组件

#### 3. 纸质表单组件 (`frontend-pc/src/views/basic/paper-type/components/PaperTypeForm.vue`)

- 表单字段：名称、类别、克重、品牌、产地、备注
- 表单验证
- 新增/编辑模式切换

#### 4. 纸质选择器组件 (`frontend-pc/src/components/PaperTypeSelector.vue`)

- 下拉选择器
- 显示纸质名称、克重、品牌
- 选中后触发事件传递纸质信息

## Data Models

### 数据库表结构

#### paper_types 表

```sql
CREATE TABLE `paper_types` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `code` varchar(50) NOT NULL COMMENT '纸质编码',
  `name` varchar(200) NOT NULL COMMENT '纸质名称',
  `category_id` bigint unsigned NOT NULL COMMENT '所属类别ID',
  `grammage` decimal(10,2) NOT NULL COMMENT '克重(g/m²)',
  `brand` varchar(100) DEFAULT NULL COMMENT '品牌',
  `origin` varchar(100) DEFAULT NULL COMMENT '产地',
  `status` enum('enabled','disabled') NOT NULL DEFAULT 'enabled' COMMENT '状态',
  `remark` varchar(500) DEFAULT NULL COMMENT '备注',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_code` (`code`),
  KEY `idx_category_id` (`category_id`),
  KEY `idx_status` (`status`),
  KEY `idx_deleted_at` (`deleted_at`),
  CONSTRAINT `fk_paper_types_category` FOREIGN KEY (`category_id`) REFERENCES `material_categories` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='纸质表';
```

#### materials 表修改

```sql
-- 添加 paper_type_id 外键字段
ALTER TABLE `materials` 
ADD COLUMN `paper_type_id` bigint unsigned DEFAULT NULL COMMENT '关联纸质ID' AFTER `category_id`,
ADD KEY `idx_paper_type_id` (`paper_type_id`),
ADD CONSTRAINT `fk_materials_paper_type` FOREIGN KEY (`paper_type_id`) REFERENCES `paper_types` (`id`);
```

### DTO 定义

#### 请求 DTO

```go
// CreatePaperTypeRequest 创建纸质请求
type CreatePaperTypeRequest struct {
    Name       string  `json:"name" binding:"required,min=1,max=200"`
    CategoryID uint64  `json:"categoryId" binding:"required"`
    Grammage   float64 `json:"grammage" binding:"required,gt=0"`
    Brand      string  `json:"brand" binding:"max=100"`
    Origin     string  `json:"origin" binding:"max=100"`
    Remark     string  `json:"remark" binding:"max=500"`
}

// UpdatePaperTypeRequest 更新纸质请求
type UpdatePaperTypeRequest struct {
    Name       string  `json:"name" binding:"required,min=1,max=200"`
    CategoryID uint64  `json:"categoryId" binding:"required"`
    Grammage   float64 `json:"grammage" binding:"required,gt=0"`
    Brand      string  `json:"brand" binding:"max=100"`
    Origin     string  `json:"origin" binding:"max=100"`
    Status     string  `json:"status" binding:"omitempty,oneof=enabled disabled"`
    Remark     string  `json:"remark" binding:"max=500"`
}

// PaperTypeQueryParams 查询参数
type PaperTypeQueryParams struct {
    Name       string `form:"name"`
    CategoryID uint64 `form:"categoryId"`
    Status     string `form:"status"`
    Brand      string `form:"brand"`
    Page       int    `form:"page" binding:"required,min=1"`
    PageSize   int    `form:"pageSize" binding:"required,min=1,max=100"`
}
```

#### 响应 DTO

```go
// PaperTypeListResponse 纸质列表响应
type PaperTypeListResponse struct {
    List     []PaperTypeListItem `json:"list"`
    Total    int64               `json:"total"`
    Page     int                 `json:"page"`
    PageSize int                 `json:"pageSize"`
}

// PaperTypeListItem 纸质列表项
type PaperTypeListItem struct {
    ID           uint64  `json:"id"`
    Code         string  `json:"code"`
    Name         string  `json:"name"`
    CategoryID   uint64  `json:"categoryId"`
    CategoryName string  `json:"categoryName"`
    Grammage     float64 `json:"grammage"`
    Brand        string  `json:"brand"`
    Origin       string  `json:"origin"`
    Status       string  `json:"status"`
    CreatedAt    string  `json:"createdAt"`
    UpdatedAt    string  `json:"updatedAt"`
}

// PaperTypeOption 纸质选项
type PaperTypeOption struct {
    ID       uint64  `json:"id"`
    Code     string  `json:"code"`
    Name     string  `json:"name"`
    Grammage float64 `json:"grammage"`
    Brand    string  `json:"brand"`
}
```


## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: 编码生成格式正确性

*For any* 创建纸质请求，生成的编码格式必须为 YYYYMMDD + 3位流水号（如 20250115001），且同一天内的流水号递增。

**Validates: Requirements 1.1**

### Property 2: 创建请求字段验证

*For any* 创建纸质请求，如果缺少名称、类别ID或克重任一必填字段，则请求应被拒绝；如果只包含必填字段而不包含可选字段（品牌、产地、备注），请求应成功。

**Validates: Requirements 1.2, 1.3**

### Property 3: 编码不可变性

*For any* 纸质更新操作，无论请求中是否包含编码字段，更新后的纸质编码应与创建时的编码保持一致。

**Validates: Requirements 1.6**

### Property 4: 禁用纸质不可关联

*For any* 状态为禁用的纸质，当尝试将其关联到新物料时，操作应被拒绝并返回错误。

**Validates: Requirements 1.5**

### Property 5: 物料关联属性继承

*For any* 物料关联纸质的操作，关联后物料的克重和品牌应与纸质的克重和品牌一致。

**Validates: Requirements 2.2**

### Property 6: 纸质更新不影响已关联物料

*For any* 已关联物料的纸质，当更新纸质的克重或品牌时，已关联物料的克重和品牌应保持不变。

**Validates: Requirements 2.3**

### Property 7: 有关联物料时删除保护

*For any* 有关联物料的纸质，删除操作应被拒绝并返回错误。

**Validates: Requirements 2.4**

### Property 8: 列表查询筛选功能

*For any* 纸质列表查询，当指定筛选条件时，返回的所有纸质都应满足该筛选条件：名称包含搜索关键词、类别ID匹配、状态匹配、品牌匹配。

**Validates: Requirements 3.1, 3.2, 3.3, 3.4**

### Property 9: 分页结果正确性

*For any* 分页查询请求，返回的 total 应等于满足条件的总记录数，page 和 pageSize 应与请求参数一致，list 长度应不超过 pageSize。

**Validates: Requirements 3.5**

### Property 10: 选项只返回启用状态

*For any* 获取纸质选项的请求，返回的所有纸质选项的状态都应为启用状态。

**Validates: Requirements 5.3**

## Error Handling

### 业务错误

| 错误码 | 错误消息 | 触发条件 |
|--------|----------|----------|
| `PAPER_TYPE_NOT_FOUND` | 纸质不存在 | 查询、更新、删除不存在的纸质 |
| `PAPER_TYPE_CODE_EXISTS` | 纸质编码已存在 | 创建时编码重复（理论上不会发生，因为自动生成） |
| `PAPER_TYPE_HAS_MATERIALS` | 该纸质下存在关联物料，无法删除 | 删除有关联物料的纸质 |
| `PAPER_TYPE_DISABLED` | 纸质已禁用，无法关联 | 尝试关联禁用状态的纸质 |
| `CATEGORY_NOT_FOUND` | 物料类别不存在 | 创建或更新时指定的类别不存在 |

### 验证错误

| 字段 | 验证规则 | 错误消息 |
|------|----------|----------|
| `name` | 必填，1-200字符 | 纸质名称不能为空 / 纸质名称长度不能超过200字符 |
| `categoryId` | 必填，必须存在 | 所属类别不能为空 / 所属类别不存在 |
| `grammage` | 必填，大于0 | 克重不能为空 / 克重必须大于0 |
| `brand` | 可选，最多100字符 | 品牌长度不能超过100字符 |
| `origin` | 可选，最多100字符 | 产地长度不能超过100字符 |
| `remark` | 可选，最多500字符 | 备注长度不能超过500字符 |

### HTTP 状态码

| 状态码 | 使用场景 |
|--------|----------|
| 200 | 查询、更新、删除成功 |
| 201 | 创建成功 |
| 400 | 请求参数验证失败 |
| 404 | 资源不存在 |
| 409 | 业务冲突（如删除有关联物料的纸质） |
| 500 | 服务器内部错误 |

## Testing Strategy

### 测试方法

本模块采用双重测试策略：

1. **单元测试**：验证具体示例、边界情况和错误条件
2. **属性测试**：验证所有输入的通用属性

### 属性测试配置

- 使用 `github.com/leanovate/gopter` 作为 Go 属性测试库
- 每个属性测试运行最少 100 次迭代
- 每个测试用注释标记对应的设计文档属性

### 测试覆盖范围

#### 属性测试

| 属性 | 测试文件 | 测试函数 |
|------|----------|----------|
| Property 1 | `paper_type_service_property_test.go` | `TestProperty_CodeGenerationFormat` |
| Property 2 | `paper_type_service_property_test.go` | `TestProperty_CreateRequestValidation` |
| Property 3 | `paper_type_service_property_test.go` | `TestProperty_CodeImmutability` |
| Property 8 | `paper_type_service_property_test.go` | `TestProperty_ListFilterCorrectness` |
| Property 9 | `paper_type_service_property_test.go` | `TestProperty_PaginationCorrectness` |
| Property 10 | `paper_type_service_property_test.go` | `TestProperty_OptionsOnlyEnabled` |

#### 单元测试

| 测试场景 | 测试文件 | 测试函数 |
|----------|----------|----------|
| 创建纸质成功 | `paper_type_service_test.go` | `TestCreatePaperType_Success` |
| 创建纸质缺少必填字段 | `paper_type_service_test.go` | `TestCreatePaperType_MissingRequired` |
| 更新纸质成功 | `paper_type_service_test.go` | `TestUpdatePaperType_Success` |
| 删除有关联物料的纸质 | `paper_type_service_test.go` | `TestDeletePaperType_HasMaterials` |
| 禁用纸质不可关联 | `paper_type_service_test.go` | `TestAssociatePaperType_Disabled` |

### 测试标签格式

每个属性测试必须包含以下注释：

```go
// Feature: paper-type-management, Property N: [Property Title]
// Validates: Requirements X.Y
```
