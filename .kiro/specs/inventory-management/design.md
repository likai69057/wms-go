# 设计文档：库存管理模块

## 概述

本设计文档描述库存管理模块的技术实现方案。该模块基于现有的箱码（BoxCode）数据结构，实现库存查询、效期管理、质量状态管理、拆箱管理、报损管理、箱码追溯等功能。

## 架构设计

```
┌─────────────────────────────────────────────────────────────────┐
│                        前端层 (Vue3 + TypeScript)                │
├─────────────────────────────────────────────────────────────────┤
│  PC端                              │  PDA端                      │
│  - 库存查询页面                     │  - 箱码查询页面              │
│  - 效期预警页面                     │  - 拆箱操作页面              │
│  - 报损管理页面                     │  - 质量状态修改页面          │
│  - 箱码追溯页面                     │  - 调拨操作页面              │
│  - 库存预警页面                     │  - 报损操作页面              │
│  - 调拨管理页面                     │  - 箱码追溯页面              │
└─────────────────────────────────────────────────────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────┐
│                        API层 (Gin Router)                        │
├─────────────────────────────────────────────────────────────────┤
│  /api/v1/inventory/*          │  /api/v1/pda/inventory/*        │
│  - GET  /stock                │  - GET  /box/:code              │
│  - GET  /stock/export         │  - POST /split                  │
│  - GET  /expiry/warning       │  - POST /quality-status         │
│  - GET  /expiry/expired       │  - POST /freeze                 │
│  - POST /freeze               │  - POST /unfreeze               │
│  - POST /unfreeze             │  - POST /scrap                  │
│  - POST /quality-status       │  - POST /transfer               │
│  - POST /split                │  - GET  /trace/:code            │
│  - POST /scrap                │                                 │
│  - GET  /scrap                │                                 │
│  - GET  /trace/:code          │                                 │
│  - POST /transfer             │                                 │
│  - GET  /transfer             │                                 │
│  - GET  /warning              │                                 │
└─────────────────────────────────────────────────────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Service层 (业务逻辑)                        │
├─────────────────────────────────────────────────────────────────┤
│  InventoryService             │  BoxCodeTraceService            │
│  - QueryStock()               │  - GetTraceByCode()             │
│  - GetExpiryWarning()         │  - GetTraceByBatch()            │
│  - GetExpiredList()           │  - RecordTrace()                │
│  - FreezeBoxCode()            │                                 │
│  - UnfreezeBoxCode()          │  ScrapService                   │
│  - UpdateQualityStatus()      │  - CreateScrapOrder()           │
│  - SplitBoxCode()             │  - ConfirmScrap()               │
│                               │  - GetScrapList()               │
│  TransferService              │                                 │
│  - CreateTransfer()           │  WarningService                 │
│  - ConfirmTransfer()          │  - GetStockWarning()            │
│  - GetTransferList()          │  - SetSafetyStock()             │
└─────────────────────────────────────────────────────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────┐
│                    Repository层 (数据访问)                       │
├─────────────────────────────────────────────────────────────────┤
│  BoxCodeRepository (扩展)      │  BoxCodeTraceRepository         │
│  - QueryStock()               │  - Create()                     │
│  - GetExpiryWarning()         │  - FindByCode()                 │
│  - GetExpiredList()           │  - FindByBatch()                │
│  - UpdateFrozenStatus()       │                                 │
│  - UpdateQualityStatus()      │  ScrapOrderRepository           │
│  - SplitBoxCode()             │  - Create()                     │
│                               │  - FindByID()                   │
│  TransferOrderRepository      │  - List()                       │
│  - Create()                   │                                 │
│  - FindByID()                 │                                 │
│  - List()                     │                                 │
└─────────────────────────────────────────────────────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────┐
│                      数据库层 (MySQL)                            │
├─────────────────────────────────────────────────────────────────┤
│  box_codes (已有)              │  box_code_traces (新增)         │
│  scrap_orders (新增)          │  scrap_order_items (新增)       │
│  transfer_orders (新增)       │  transfer_order_items (新增)    │
│  freeze_records (新增)        │  quality_change_records (新增)  │
└─────────────────────────────────────────────────────────────────┘
```

## 组件与接口

### InventoryService

库存查询与操作的核心服务。

```go
type InventoryService interface {
    // 库存查询
    QueryStock(ctx context.Context, req *StockQueryRequest) (*StockQueryResponse, error)
    ExportStock(ctx context.Context, req *StockQueryRequest) ([]byte, error)
    GetBoxCodeDetail(ctx context.Context, code string) (*BoxCodeDetailResponse, error)
    
    // 效期管理
    GetExpiryWarning(ctx context.Context, req *ExpiryQueryRequest) (*ExpiryListResponse, error)
    GetExpiredList(ctx context.Context, req *ExpiryQueryRequest) (*ExpiryListResponse, error)
    
    // 冻结/解冻
    FreezeBoxCodes(ctx context.Context, req *FreezeRequest) error
    UnfreezeBoxCodes(ctx context.Context, req *UnfreezeRequest) error
    
    // 质量状态
    UpdateQualityStatus(ctx context.Context, req *QualityStatusRequest) error
    
    // 拆箱
    SplitBoxCode(ctx context.Context, req *SplitRequest) (*SplitResponse, error)
}
```

### ScrapService

报损管理服务。

```go
type ScrapService interface {
    CreateScrapOrder(ctx context.Context, req *CreateScrapOrderRequest) (*ScrapOrder, error)
    AddScrapItem(ctx context.Context, orderID uint64, req *AddScrapItemRequest) error
    ConfirmScrap(ctx context.Context, orderID uint64) error
    ListScrapOrders(ctx context.Context, req *ScrapOrderQueryRequest) (*ScrapOrderListResponse, error)
    ExportScrapReport(ctx context.Context, req *ScrapOrderQueryRequest) ([]byte, error)
}
```

### TransferService

库存调拨服务。

```go
type TransferService interface {
    CreateTransferOrder(ctx context.Context, req *CreateTransferOrderRequest) (*TransferOrder, error)
    AddTransferItem(ctx context.Context, orderID uint64, req *AddTransferItemRequest) error
    ConfirmTransfer(ctx context.Context, orderID uint64) error
    ListTransferOrders(ctx context.Context, req *TransferOrderQueryRequest) (*TransferOrderListResponse, error)
}
```


### BoxCodeTraceService

箱码追溯服务。

```go
type BoxCodeTraceService interface {
    GetTraceByCode(ctx context.Context, code string) ([]BoxCodeTrace, error)
    GetTraceByBatch(ctx context.Context, batchNo string) ([]BoxCodeTrace, error)
    RecordTrace(ctx context.Context, trace *BoxCodeTrace) error
    ExportTraceReport(ctx context.Context, code string) ([]byte, error)
}
```

### WarningService

库存预警服务。

```go
type WarningService interface {
    GetStockWarning(ctx context.Context) (*StockWarningResponse, error)
    SetSafetyStock(ctx context.Context, productID uint64, minStock, maxStock *int) error
    GetWarningStats(ctx context.Context) (*WarningStatsResponse, error)
    ExportWarningReport(ctx context.Context) ([]byte, error)
}
```

## 数据模型

### 箱码追溯记录 (BoxCodeTrace)

```go
// TraceType 追溯类型常量
const (
    TraceTypeInbound       = "inbound"        // 入库
    TraceTypePutaway       = "putaway"        // 上架
    TraceTypeTransfer      = "transfer"       // 调拨
    TraceTypeSplit         = "split"          // 拆箱
    TraceTypeQualityChange = "quality_change" // 质量变更
    TraceTypeFreeze        = "freeze"         // 冻结
    TraceTypeUnfreeze      = "unfreeze"       // 解冻
    TraceTypePick          = "pick"           // 出库
    TraceTypeScrap         = "scrap"          // 报损
)

type BoxCodeTrace struct {
    BaseModel
    BoxCode      string    `gorm:"column:box_code;type:varchar(100);not null;index" json:"boxCode"`
    BatchNo      string    `gorm:"column:batch_no;type:varchar(50);not null;index" json:"batchNo"`
    TraceType    string    `gorm:"column:trace_type;type:varchar(30);not null" json:"traceType"`
    Description  string    `gorm:"column:description;type:varchar(500)" json:"description"`
    OperatorID   uint64    `gorm:"column:operator_id;not null" json:"operatorId"`
    OperatorName string    `gorm:"column:operator_name;type:varchar(50)" json:"operatorName"`
    RefID        *uint64   `gorm:"column:ref_id" json:"refId"`
    RefType      string    `gorm:"column:ref_type;type:varchar(30)" json:"refType"`
    OldValue     string    `gorm:"column:old_value;type:varchar(200)" json:"oldValue"`
    NewValue     string    `gorm:"column:new_value;type:varchar(200)" json:"newValue"`
}
```

### 报损单 (ScrapOrder)

```go
const (
    ScrapReasonDamaged  = "damaged"  // 破损
    ScrapReasonExpired  = "expired"  // 过期
    ScrapReasonQuality  = "quality"  // 质量问题
    ScrapReasonOther    = "other"    // 其他
)

const (
    ScrapOrderStatusDraft     = "draft"     // 草稿
    ScrapOrderStatusConfirmed = "confirmed" // 已确认
)

type ScrapOrder struct {
    BaseModel
    OrderNo      string     `gorm:"column:order_no;type:varchar(50);not null;uniqueIndex" json:"orderNo"`
    Status       string     `gorm:"column:status;type:varchar(20);not null;default:draft" json:"status"`
    TotalQty     int        `gorm:"column:total_qty;not null;default:0" json:"totalQty"`
    Remark       string     `gorm:"column:remark;type:varchar(500)" json:"remark"`
    OperatorID   uint64     `gorm:"column:operator_id;not null" json:"operatorId"`
    OperatorName string     `gorm:"column:operator_name;type:varchar(50)" json:"operatorName"`
    ConfirmedAt  *time.Time `gorm:"column:confirmed_at" json:"confirmedAt"`
    Items        []ScrapOrderItem `gorm:"foreignKey:ScrapOrderID" json:"items"`
}

type ScrapOrderItem struct {
    BaseModel
    ScrapOrderID uint64  `gorm:"column:scrap_order_id;not null;index" json:"scrapOrderId"`
    BoxCode      string  `gorm:"column:box_code;type:varchar(100);not null" json:"boxCode"`
    ProductID    uint64  `gorm:"column:product_id;not null" json:"productId"`
    ProductCode  string  `gorm:"column:product_code;type:varchar(50)" json:"productCode"`
    ProductName  string  `gorm:"column:product_name;type:varchar(100)" json:"productName"`
    BatchNo      string  `gorm:"column:batch_no;type:varchar(50)" json:"batchNo"`
    Quantity     int     `gorm:"column:quantity;not null" json:"quantity"`
    Reason       string  `gorm:"column:reason;type:varchar(20);not null" json:"reason"`
    ReasonDetail string  `gorm:"column:reason_detail;type:varchar(500)" json:"reasonDetail"`
    LocationID   *uint64 `gorm:"column:location_id" json:"locationId"`
    LocationName string  `gorm:"column:location_name;type:varchar(100)" json:"locationName"`
}
```

### 调拨单 (TransferOrder)

```go
const (
    TransferOrderStatusDraft     = "draft"
    TransferOrderStatusConfirmed = "confirmed"
)

type TransferOrder struct {
    BaseModel
    OrderNo       string     `gorm:"column:order_no;type:varchar(50);not null;uniqueIndex" json:"orderNo"`
    Status        string     `gorm:"column:status;type:varchar(20);not null;default:draft" json:"status"`
    SourceLocID   uint64     `gorm:"column:source_loc_id;not null" json:"sourceLocId"`
    SourceLocName string     `gorm:"column:source_loc_name;type:varchar(100)" json:"sourceLocName"`
    TargetLocID   uint64     `gorm:"column:target_loc_id;not null" json:"targetLocId"`
    TargetLocName string     `gorm:"column:target_loc_name;type:varchar(100)" json:"targetLocName"`
    TotalQty      int        `gorm:"column:total_qty;not null;default:0" json:"totalQty"`
    Remark        string     `gorm:"column:remark;type:varchar(500)" json:"remark"`
    OperatorID    uint64     `gorm:"column:operator_id;not null" json:"operatorId"`
    OperatorName  string     `gorm:"column:operator_name;type:varchar(50)" json:"operatorName"`
    ConfirmedAt   *time.Time `gorm:"column:confirmed_at" json:"confirmedAt"`
    Items         []TransferOrderItem `gorm:"foreignKey:TransferOrderID" json:"items"`
}

type TransferOrderItem struct {
    BaseModel
    TransferOrderID uint64 `gorm:"column:transfer_order_id;not null;index" json:"transferOrderId"`
    BoxCode         string `gorm:"column:box_code;type:varchar(100);not null" json:"boxCode"`
    ProductID       uint64 `gorm:"column:product_id;not null" json:"productId"`
    ProductCode     string `gorm:"column:product_code;type:varchar(50)" json:"productCode"`
    ProductName     string `gorm:"column:product_name;type:varchar(100)" json:"productName"`
    BatchNo         string `gorm:"column:batch_no;type:varchar(50)" json:"batchNo"`
    Quantity        int    `gorm:"column:quantity;not null" json:"quantity"`
}
```

### 冻结记录 (FreezeRecord)

```go
type FreezeRecord struct {
    BaseModel
    BoxCode      string `gorm:"column:box_code;type:varchar(100);not null;index" json:"boxCode"`
    Action       string `gorm:"column:action;type:varchar(20);not null" json:"action"` // freeze/unfreeze
    Reason       string `gorm:"column:reason;type:varchar(500)" json:"reason"`
    OperatorID   uint64 `gorm:"column:operator_id;not null" json:"operatorId"`
    OperatorName string `gorm:"column:operator_name;type:varchar(50)" json:"operatorName"`
}
```

### 质量状态变更记录 (QualityChangeRecord)

```go
type QualityChangeRecord struct {
    BaseModel
    BoxCode      string `gorm:"column:box_code;type:varchar(100);not null;index" json:"boxCode"`
    OldStatus    string `gorm:"column:old_status;type:varchar(20);not null" json:"oldStatus"`
    NewStatus    string `gorm:"column:new_status;type:varchar(20);not null" json:"newStatus"`
    Reason       string `gorm:"column:reason;type:varchar(500)" json:"reason"`
    OperatorID   uint64 `gorm:"column:operator_id;not null" json:"operatorId"`
    OperatorName string `gorm:"column:operator_name;type:varchar(50)" json:"operatorName"`
}
```


## API 设计

### PC端 API

#### 库存查询

```
GET /api/v1/inventory/stock
```

请求参数：
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| productCode | string | 否 | 成品编码（模糊匹配） |
| productName | string | 否 | 成品名称（模糊匹配） |
| warehouseId | uint64 | 否 | 仓库ID |
| locationId | uint64 | 否 | 库位ID |
| batchNo | string | 否 | 批次号 |
| qualityStatus | string | 否 | 质量状态 |
| status | string | 否 | 箱码状态 |
| page | int | 否 | 页码，默认1 |
| pageSize | int | 否 | 每页数量，默认20 |

响应：
```json
{
  "code": 0,
  "data": {
    "list": [{
      "productId": 1,
      "productCode": "CP001",
      "productName": "成品A",
      "totalQty": 1000,
      "availableQty": 800,
      "frozenQty": 100,
      "preAllocatedQty": 100,
      "boxCodes": [...]
    }],
    "total": 100,
    "summary": {
      "totalQty": 10000,
      "availableQty": 8000,
      "frozenQty": 1000,
      "preAllocatedQty": 1000
    }
  }
}
```

#### 冻结/解冻箱码

```
POST /api/v1/inventory/freeze
POST /api/v1/inventory/unfreeze
```

请求体：
```json
{
  "boxCodes": ["CP001-20240101-001", "CP001-20240101-002"],
  "reason": "质量问题待检"
}
```

#### 修改质量状态

```
POST /api/v1/inventory/quality-status
```

请求体：
```json
{
  "boxCodes": ["CP001-20240101-001"],
  "qualityStatus": "defective",
  "reason": "外观破损"
}
```

#### 拆箱

```
POST /api/v1/inventory/split
```

请求体：
```json
{
  "boxCode": "CP001-20240101-001",
  "splitQty": 50
}
```

响应：
```json
{
  "code": 0,
  "data": {
    "newBoxCode": "CP001-20240101-001-S1",
    "newQty": 50,
    "remainingQty": 50
  }
}
```

#### 效期预警查询

```
GET /api/v1/inventory/expiry/warning
GET /api/v1/inventory/expiry/expired
```

请求参数：
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| warningDays | int | 否 | 临期天数 |
| minDays | int | 否 | 最小天数 |
| maxDays | int | 否 | 最大天数 |
| page | int | 否 | 页码 |
| pageSize | int | 否 | 每页数量 |

#### 报损单管理

```
POST /api/v1/inventory/scrap              # 创建报损单
POST /api/v1/inventory/scrap/:id/item     # 添加报损明细
POST /api/v1/inventory/scrap/:id/confirm  # 确认报损
GET  /api/v1/inventory/scrap              # 查询报损单列表
GET  /api/v1/inventory/scrap/:id          # 查询报损单详情
GET  /api/v1/inventory/scrap/export       # 导出报损报表
```

#### 调拨单管理

```
POST /api/v1/inventory/transfer              # 创建调拨单
POST /api/v1/inventory/transfer/:id/item     # 添加调拨明细
POST /api/v1/inventory/transfer/:id/confirm  # 确认调拨
GET  /api/v1/inventory/transfer              # 查询调拨单列表
GET  /api/v1/inventory/transfer/:id          # 查询调拨单详情
```

#### 箱码追溯

```
GET /api/v1/inventory/trace/:code         # 按箱码查询追溯
GET /api/v1/inventory/trace/batch/:batchNo # 按批次查询追溯
GET /api/v1/inventory/trace/:code/export  # 导出追溯报告
```

#### 库存预警

```
GET  /api/v1/inventory/warning            # 获取预警列表
GET  /api/v1/inventory/warning/stats      # 获取预警统计
POST /api/v1/inventory/warning/safety     # 设置安全库存
GET  /api/v1/inventory/warning/export     # 导出预警报表
```

### PDA端 API

```
GET  /api/v1/pda/inventory/box/:code      # 扫码查询箱码信息
POST /api/v1/pda/inventory/split          # 扫码拆箱
POST /api/v1/pda/inventory/quality-status # 扫码修改质量状态
POST /api/v1/pda/inventory/freeze         # 扫码冻结
POST /api/v1/pda/inventory/unfreeze       # 扫码解冻
POST /api/v1/pda/inventory/scrap          # 扫码报损
POST /api/v1/pda/inventory/transfer       # 扫码调拨
GET  /api/v1/pda/inventory/trace/:code    # 扫码查询追溯
```


## 正确性属性

*正确性属性是指在系统所有有效执行中都应保持为真的特性或行为——本质上是关于系统应该做什么的形式化陈述。属性作为人类可读规范和机器可验证正确性保证之间的桥梁。*

### Property 1: 可拣货排除属性

*对于任意*箱码，如果满足以下任一条件，则该箱码不应出现在可拣货列表中：
- 箱码已冻结（is_frozen = 1）
- 质量状态为"待检"或"次品"
- 箱码已过期

**验证: 需求 2.4, 3.4, 4.5**

### Property 2: 拆箱数量守恒属性

*对于任意*拆箱操作，原箱码剩余数量 + 新箱码数量 = 原箱码操作前数量。

**验证: 需求 5.3, 5.4**

### Property 3: 拆箱属性继承属性

*对于任意*拆箱操作生成的新箱码，其批次号、生产日期、过期日期、库位应与原箱码一致。

**验证: 需求 5.8**

### Property 4: 报损后状态属性

*对于任意*已确认的报损单中的箱码，其状态应为"已报损"（scrapped）。

**验证: 需求 6.6**

### Property 5: 调拨后库位属性

*对于任意*已确认的调拨单中的箱码，其库位应更新为目标库位。

**验证: 需求 9.5**

### Property 6: 追溯完整性属性

*对于任意*箱码的状态变更操作（冻结/解冻、质量变更、拆箱、调拨、报损），系统应记录对应的追溯记录。

**验证: 需求 2.8, 4.7, 5.6, 7.2, 9.7**

### Property 7: 库存预警准确性属性

*对于任意*设置了安全库存下限的成品，当其可用库存数量低于下限时，应出现在低库存预警列表中；当其可用库存数量高于上限时，应出现在高库存预警列表中。

**验证: 需求 8.3, 8.4**

### Property 8: 库存汇总一致性属性

*对于任意*成品的库存汇总，总数量应等于各状态数量之和：
- 可用数量 = 已上架且未冻结且良品且未预分配的箱码数量之和
- 冻结数量 = 已冻结的箱码数量之和
- 预分配数量 = 已预分配的箱码数量之和

**验证: 需求 1.6**

### Property 9: 冻结/解冻操作属性

*对于任意*冻结操作，操作后箱码的is_frozen字段应为1；*对于任意*解冻操作，操作后箱码的is_frozen字段应为0。

**验证: 需求 2.1, 2.6**

### Property 10: 质量状态有效性属性

*对于任意*质量状态修改操作，新状态只能是"良品"、"次品"或"待检"三种之一。

**验证: 需求 4.1**

## 错误处理

### 业务错误码

| 错误码 | 说明 |
|--------|------|
| 40001 | 箱码不存在 |
| 40002 | 箱码已冻结 |
| 40003 | 箱码已报损 |
| 40004 | 箱码已出库 |
| 40005 | 拆箱数量超过剩余数量 |
| 40006 | 报损单不存在 |
| 40007 | 报损单已确认，不可修改 |
| 40008 | 调拨单不存在 |
| 40009 | 调拨单已确认，不可修改 |
| 40010 | 源库位与目标库位相同 |
| 40011 | 箱码不在指定库位 |
| 40012 | 冻结原因不能为空 |
| 40013 | 质量状态变更原因不能为空 |
| 40014 | 无效的质量状态 |
| 40015 | 无效的报损原因 |

### 并发控制

- 使用数据库行锁（SELECT FOR UPDATE）保证并发操作的数据一致性
- 拆箱、报损、调拨等操作需要在事务中完成
- 批量操作时按箱码排序加锁，避免死锁

## 测试策略

### 单元测试

- 测试各Service层方法的业务逻辑
- 测试边界条件（如拆箱数量等于剩余数量）
- 测试错误处理（如箱码不存在、已报损等）

### 属性测试

使用 `gopter` 库进行属性测试，每个属性测试运行至少100次迭代。

测试标签格式：**Feature: inventory-management, Property {number}: {property_text}**

1. **Property 1 测试**: 生成随机的箱码集合（包含冻结、非良品、过期箱码），验证可拣货列表排除这些箱码
2. **Property 2 测试**: 生成随机的拆箱操作，验证数量守恒
3. **Property 3 测试**: 生成随机的拆箱操作，验证属性继承
4. **Property 6 测试**: 生成随机的状态变更操作，验证追溯记录生成
5. **Property 8 测试**: 生成随机的库存数据，验证汇总一致性

### 集成测试

- 测试完整的报损流程（创建→添加明细→确认）
- 测试完整的调拨流程（创建→添加明细→确认）
- 测试PDA扫码操作流程
