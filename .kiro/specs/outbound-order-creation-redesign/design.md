# 设计文档

## 概述

本设计文档描述出库单创建流程重新设计的技术实现方案。系统将支持两种出库模式：

1. **PC端待出库池 + 智能合单模式**：展示所有待出库产品的汇总视图，支持批量选择和智能合单生成出库单
2. **PDA端扫码驱动出库模式**：通过扫描箱码自动匹配订单，支持跨订单合并生成出库单

核心改进：
- 出库单支持关联多个销售订单（同一客户）
- 待出库池提供全局视图，展示库存可用性
- 智能合单自动按客户分组生成出库单
- PDA扫码自动匹配最紧急的待出库订单

## 架构

### 系统架构图

```mermaid
graph TB
    subgraph "前端层"
        PC[PC端 Vue3 + Element Plus]
        PDA[PDA端 Vue3 + Vant]
    end
    
    subgraph "API层"
        API[Gin REST API]
    end
    
    subgraph "服务层"
        POS[PendingOutboundPoolService]
        SMS[SmartMergeService]
        SSS[ScanSessionService]
        OOS[OutboundOrderService]
    end
    
    subgraph "数据层"
        DB[(MySQL)]
        Cache[(Redis - 可选)]
    end
    
    PC --> API
    PDA --> API
    API --> POS
    API --> SMS
    API --> SSS
    API --> OOS
    POS --> DB
    SMS --> DB
    SSS --> DB
    SSS --> Cache
    OOS --> DB
```

### 模块交互流程

```mermaid
sequenceDiagram
    participant U as 用户
    participant PC as PC前端
    participant API as API层
    participant Pool as 待出库池服务
    participant Merge as 智能合单服务
    participant Order as 出库单服务
    participant DB as 数据库
    
    U->>PC: 访问待出库池
    PC->>API: GET /pending-outbound-pool
    API->>Pool: GetPoolItems()
    Pool->>DB: 查询销售订单明细+库存
    DB-->>Pool: 返回数据
    Pool-->>API: 返回待出库池数据
    API-->>PC: 返回JSON
    
    U->>PC: 勾选产品，点击生成出库单
    PC->>API: POST /outbound-orders/smart-merge
    API->>Merge: GenerateOrders()
    Merge->>DB: 按客户分组创建出库单
    DB-->>Merge: 返回创建结果
    Merge-->>API: 返回出库单列表
    API-->>PC: 返回JSON
```

## 组件与接口

### 后端组件

#### 1. PendingOutboundPoolService（待出库池服务）

```go
// PendingOutboundPoolService 待出库池服务
type PendingOutboundPoolService struct {
    salesOrderRepo    *repository.SalesOrderRepository
    salesOrderItemRepo *repository.SalesOrderItemRepository
    productRepo       *repository.ProductRepository
    customerRepo      *repository.CustomerRepository
    boxCodeRepo       *repository.BoxCodeRepository
}

// PoolItem 待出库池明细项
type PoolItem struct {
    SalesOrderID      uint64    `json:"salesOrderId"`
    SalesOrderNo      string    `json:"salesOrderNo"`
    SalesOrderItemID  uint64    `json:"salesOrderItemId"`
    CustomerID        uint64    `json:"customerId"`
    CustomerName      string    `json:"customerName"`
    CustomerPO        string    `json:"customerPo"`
    ProductID         uint64    `json:"productId"`
    ProductCode       string    `json:"productCode"`
    ProductName       string    `json:"productName"`
    OrderQuantity     int       `json:"orderQuantity"`
    ShippedQuantity   int       `json:"shippedQuantity"`
    PendingQuantity   int       `json:"pendingQuantity"`
    StockQuantity     int       `json:"stockQuantity"`
    StockStatus       string    `json:"stockStatus"` // sufficient, insufficient, none
    DeliveryDate      *time.Time `json:"deliveryDate"`
    IsUrgent          bool      `json:"isUrgent"`
}

// PoolListRequest 待出库池查询请求
type PoolListRequest struct {
    CustomerID    *uint64 `form:"customerId"`
    ProductID     *uint64 `form:"productId"`
    DeliveryStart string  `form:"deliveryStart"`
    DeliveryEnd   string  `form:"deliveryEnd"`
    StockStatus   string  `form:"stockStatus"` // all, sufficient, insufficient
    GroupBy       string  `form:"groupBy"`     // customer, delivery_date, product
    Page          int     `form:"page,default=1"`
    PageSize      int     `form:"pageSize,default=50"`
}

// GetPoolItems 获取待出库池数据
func (s *PendingOutboundPoolService) GetPoolItems(ctx context.Context, req *PoolListRequest) ([]PoolItem, int64, error)

// GetPoolSummary 获取待出库池汇总统计
func (s *PendingOutboundPoolService) GetPoolSummary(ctx context.Context, req *PoolListRequest) (*PoolSummary, error)
```

#### 2. SmartMergeService（智能合单服务）

```go
// SmartMergeService 智能合单服务
type SmartMergeService struct {
    outboundOrderRepo *repository.OutboundOrderRepository
    salesOrderRepo    *repository.SalesOrderRepository
    productRepo       *repository.ProductRepository
}

// MergeRequest 合单请求
type MergeRequest struct {
    Items []MergeItem `json:"items" binding:"required,min=1"`
}

// MergeItem 合单明细项
type MergeItem struct {
    SalesOrderItemID uint64 `json:"salesOrderItemId" binding:"required"`
    Quantity         int    `json:"quantity" binding:"required,min=1"`
}

// MergeResult 合单结果
type MergeResult struct {
    Orders       []CreatedOrder `json:"orders"`
    TotalOrders  int            `json:"totalOrders"`
    TotalItems   int            `json:"totalItems"`
    TotalQuantity int           `json:"totalQuantity"`
}

// CreatedOrder 创建的出库单
type CreatedOrder struct {
    OrderID      uint64 `json:"orderId"`
    OrderNo      string `json:"orderNo"`
    CustomerID   uint64 `json:"customerId"`
    CustomerName string `json:"customerName"`
    ItemCount    int    `json:"itemCount"`
    TotalQuantity int   `json:"totalQuantity"`
}

// GenerateOrders 智能合单生成出库单
func (s *SmartMergeService) GenerateOrders(ctx context.Context, req *MergeRequest, userID uint64) (*MergeResult, error)

// ValidateMergeItems 验证合单明细
func (s *SmartMergeService) ValidateMergeItems(ctx context.Context, items []MergeItem) error
```

#### 3. ScanSessionService（扫码会话服务）

```go
// ScanSessionService 扫码会话服务
type ScanSessionService struct {
    boxCodeRepo       *repository.BoxCodeRepository
    salesOrderRepo    *repository.SalesOrderRepository
    outboundOrderRepo *repository.OutboundOrderRepository
    sessions          map[string]*ScanSession // 内存存储，可改为Redis
    mu                sync.RWMutex
}

// ScanSession 扫码会话
type ScanSession struct {
    SessionID   string           `json:"sessionId"`
    OperatorID  uint64           `json:"operatorId"`
    StartedAt   time.Time        `json:"startedAt"`
    ScannedBoxes []ScannedBox    `json:"scannedBoxes"`
    MatchedItems []MatchedItem   `json:"matchedItems"`
}

// ScannedBox 已扫描的箱码
type ScannedBox struct {
    BoxCode      string    `json:"boxCode"`
    ProductID    uint64    `json:"productId"`
    ProductCode  string    `json:"productCode"`
    ProductName  string    `json:"productName"`
    Quantity     int       `json:"quantity"`
    LocationCode string    `json:"locationCode"`
    ScannedAt    time.Time `json:"scannedAt"`
}

// MatchedItem 匹配到的订单明细
type MatchedItem struct {
    SalesOrderID     uint64 `json:"salesOrderId"`
    SalesOrderNo     string `json:"salesOrderNo"`
    SalesOrderItemID uint64 `json:"salesOrderItemId"`
    CustomerID       uint64 `json:"customerId"`
    CustomerName     string `json:"customerName"`
    ProductID        uint64 `json:"productId"`
    MatchedQuantity  int    `json:"matchedQuantity"`
    DeliveryDate     *time.Time `json:"deliveryDate"`
}

// CreateSession 创建扫码会话
func (s *ScanSessionService) CreateSession(ctx context.Context, operatorID uint64) (*ScanSession, error)

// ScanBox 扫描箱码
func (s *ScanSessionService) ScanBox(ctx context.Context, sessionID string, boxCode string) (*ScanResult, error)

// RemoveBox 移除已扫描的箱码
func (s *ScanSessionService) RemoveBox(ctx context.Context, sessionID string, boxCode string) error

// GetSession 获取会话信息
func (s *ScanSessionService) GetSession(ctx context.Context, sessionID string) (*ScanSession, error)

// GenerateOrders 根据扫码会话生成出库单
func (s *ScanSessionService) GenerateOrders(ctx context.Context, sessionID string) (*MergeResult, error)

// CloseSession 关闭会话
func (s *ScanSessionService) CloseSession(ctx context.Context, sessionID string) error
```

#### 4. OrderMatchingService（订单匹配服务）

```go
// OrderMatchingService 订单匹配服务
type OrderMatchingService struct {
    salesOrderRepo     *repository.SalesOrderRepository
    salesOrderItemRepo *repository.SalesOrderItemRepository
}

// MatchResult 匹配结果
type MatchResult struct {
    Matched      bool          `json:"matched"`
    MatchedItems []MatchedItem `json:"matchedItems"`
    Message      string        `json:"message"`
}

// MatchOrdersForProduct 为产品匹配待出库订单
// 优先级：1. 交货日期最早 2. 订单创建时间最早（FIFO）
func (s *OrderMatchingService) MatchOrdersForProduct(ctx context.Context, productID uint64, quantity int) (*MatchResult, error)
```

### API接口设计

#### PC端接口

```
# 待出库池
GET    /api/v1/pending-outbound-pool          # 获取待出库池列表
GET    /api/v1/pending-outbound-pool/summary  # 获取待出库池汇总

# 智能合单
POST   /api/v1/outbound-orders/smart-merge    # 智能合单生成出库单
POST   /api/v1/outbound-orders/smart-merge/validate  # 验证合单数据
```

#### PDA端接口

```
# 扫码会话
POST   /api/v1/pda/scan-sessions              # 创建扫码会话
GET    /api/v1/pda/scan-sessions/:id          # 获取会话信息
DELETE /api/v1/pda/scan-sessions/:id          # 关闭会话

# 扫码操作
POST   /api/v1/pda/scan-sessions/:id/scan     # 扫描箱码
DELETE /api/v1/pda/scan-sessions/:id/boxes/:code  # 移除箱码

# 生成出库单
POST   /api/v1/pda/scan-sessions/:id/generate # 生成出库单
```

### 前端组件

#### PC端组件

```
frontend-pc/src/views/outbound/
├── pool/                          # 待出库池模块
│   ├── index.vue                  # 待出库池主页面
│   ├── components/
│   │   ├── PoolTable.vue          # 待出库池表格
│   │   ├── PoolFilter.vue         # 筛选条件组件
│   │   ├── PoolSummary.vue        # 汇总统计组件
│   │   └── MergeDialog.vue        # 合单确认对话框
│   └── composables/
│       └── usePool.ts             # 待出库池逻辑
```

#### PDA端组件

```
frontend-pda/src/views/
├── scan-outbound/                 # 扫码出库模块
│   ├── index.vue                  # 扫码出库主页面
│   ├── components/
│   │   ├── ScanInput.vue          # 扫码输入组件
│   │   ├── ScannedList.vue        # 已扫描列表
│   │   ├── MatchedOrders.vue      # 匹配订单展示
│   │   └── GenerateResult.vue     # 生成结果展示
│   └── composables/
│       └── useScanSession.ts      # 扫码会话逻辑
```

## 数据模型

### 数据库表结构变更

#### 1. 出库单明细表扩展（outbound_order_items）

```sql
-- 添加销售订单明细关联字段
ALTER TABLE outbound_order_items 
ADD COLUMN sales_order_item_id BIGINT UNSIGNED NULL COMMENT '关联的销售订单明细ID',
ADD INDEX idx_sales_order_item_id (sales_order_item_id);
```

#### 2. 出库单与销售订单关联表（新增）

```sql
-- 出库单与销售订单多对多关联表
CREATE TABLE outbound_order_sales_orders (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    outbound_order_id BIGINT UNSIGNED NOT NULL COMMENT '出库单ID',
    sales_order_id BIGINT UNSIGNED NOT NULL COMMENT '销售订单ID',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_outbound_sales (outbound_order_id, sales_order_id),
    INDEX idx_sales_order_id (sales_order_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='出库单与销售订单关联表';
```

#### 3. 扫码会话表（新增，可选，用于持久化）

```sql
-- 扫码会话表（可选，用于会话持久化）
CREATE TABLE scan_sessions (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    session_id VARCHAR(50) NOT NULL UNIQUE COMMENT '会话ID',
    operator_id BIGINT UNSIGNED NOT NULL COMMENT '操作员ID',
    status VARCHAR(20) NOT NULL DEFAULT 'active' COMMENT '状态: active, completed, cancelled',
    started_at DATETIME NOT NULL COMMENT '开始时间',
    completed_at DATETIME NULL COMMENT '完成时间',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_operator_id (operator_id),
    INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='扫码会话表';

-- 扫码会话明细表
CREATE TABLE scan_session_items (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    session_id VARCHAR(50) NOT NULL COMMENT '会话ID',
    box_code VARCHAR(100) NOT NULL COMMENT '箱码',
    product_id BIGINT UNSIGNED NOT NULL COMMENT '产品ID',
    quantity INT NOT NULL COMMENT '数量',
    matched_sales_order_item_id BIGINT UNSIGNED NULL COMMENT '匹配的销售订单明细ID',
    scanned_at DATETIME NOT NULL COMMENT '扫描时间',
    INDEX idx_session_id (session_id),
    UNIQUE KEY uk_session_box (session_id, box_code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='扫码会话明细表';
```

### Go模型定义

```go
// OutboundOrderItem 扩展
type OutboundOrderItem struct {
    ID               uint64    `gorm:"primaryKey" json:"id"`
    OutboundOrderID  uint64    `gorm:"column:outbound_order_id;not null" json:"outboundOrderId"`
    ProductID        uint64    `gorm:"column:product_id;not null" json:"productId"`
    Quantity         int       `gorm:"column:quantity;not null" json:"quantity"`
    PickedQuantity   int       `gorm:"column:picked_quantity;not null;default:0" json:"pickedQuantity"`
    BatchNo          string    `gorm:"column:batch_no;type:varchar(50)" json:"batchNo"`
    Remark           string    `gorm:"column:remark;type:varchar(200)" json:"remark"`
    SalesOrderItemID *uint64   `gorm:"column:sales_order_item_id" json:"salesOrderItemId"` // 新增
    CreatedBy        uint64    `gorm:"column:created_by;not null;default:0" json:"createdBy"`
    CreatedAt        time.Time `gorm:"column:created_at;not null" json:"createdAt"`
}

// OutboundOrderSalesOrder 出库单与销售订单关联
type OutboundOrderSalesOrder struct {
    ID              uint64    `gorm:"primaryKey" json:"id"`
    OutboundOrderID uint64    `gorm:"column:outbound_order_id;not null" json:"outboundOrderId"`
    SalesOrderID    uint64    `gorm:"column:sales_order_id;not null" json:"salesOrderId"`
    CreatedAt       time.Time `gorm:"column:created_at;not null" json:"createdAt"`
}

func (OutboundOrderSalesOrder) TableName() string {
    return "outbound_order_sales_orders"
}
```

### 实体关系图

```mermaid
erDiagram
    SALES_ORDER ||--o{ SALES_ORDER_ITEM : contains
    SALES_ORDER }o--o{ OUTBOUND_ORDER : "关联(通过关联表)"
    OUTBOUND_ORDER ||--o{ OUTBOUND_ORDER_ITEM : contains
    OUTBOUND_ORDER_ITEM }o--|| SALES_ORDER_ITEM : "关联"
    OUTBOUND_ORDER_ITEM }o--|| PRODUCT : references
    SALES_ORDER_ITEM }o--|| PRODUCT : references
    BOX_CODE }o--|| PRODUCT : references
    
    SALES_ORDER {
        uint64 id PK
        string order_no UK
        uint64 customer_id FK
        string status
        string customer_po
        datetime order_date
    }
    
    SALES_ORDER_ITEM {
        uint64 id PK
        uint64 sales_order_id FK
        uint64 product_id FK
        int quantity
        int shipped_quantity
        datetime delivery_date
    }
    
    OUTBOUND_ORDER {
        uint64 id PK
        string order_no UK
        string status
        string type
        datetime order_date
    }
    
    OUTBOUND_ORDER_ITEM {
        uint64 id PK
        uint64 outbound_order_id FK
        uint64 product_id FK
        uint64 sales_order_item_id FK
        int quantity
        int picked_quantity
    }
    
    OUTBOUND_ORDER_SALES_ORDER {
        uint64 id PK
        uint64 outbound_order_id FK
        uint64 sales_order_id FK
    }
    
    PRODUCT {
        uint64 id PK
        string code UK
        string name
    }
    
    BOX_CODE {
        uint64 id PK
        string code UK
        uint64 product_id FK
        int quantity
        string status
    }
```



## 正确性属性

*正确性属性是一种在系统所有有效执行中都应该保持为真的特征或行为——本质上是关于系统应该做什么的形式化陈述。属性作为人类可读规格和机器可验证正确性保证之间的桥梁。*

### Property 1: 待出库池数据有效性

*For any* 销售订单集合，待出库池查询返回的所有明细项应满足：
- 关联的销售订单状态为"待出库"或"部分出库"
- 可出数量（订单数量 - 已出数量）大于零

**Validates: Requirements 1.1, 1.5**

### Property 2: 待出库池字段完整性

*For any* 待出库池返回的明细项，应包含所有必需字段：客户名称、客户PO、产品编码、产品名称、订单数量、已出数量、可出数量、库存数量、交货日期，且所有字段值不为空（交货日期除外）。

**Validates: Requirements 1.2**

### Property 3: 库存状态标记正确性

*For any* 待出库池明细项，当库存数量小于可出数量时，库存状态应标记为"insufficient"；当库存数量大于等于可出数量时，库存状态应标记为"sufficient"。

**Validates: Requirements 1.3**

### Property 4: 待出库池排序正确性

*For any* 待出库池查询结果，返回的明细项应按交货日期升序排列（空日期排在最后）。

**Validates: Requirements 1.4**

### Property 5: 待出库池筛选正确性

*For any* 待出库池筛选条件（客户、日期范围、产品、库存状态），返回的所有明细项应满足所有指定的筛选条件。

**Validates: Requirements 2.1, 2.2, 2.3, 2.4**

### Property 6: 待出库池分组正确性

*For any* 待出库池分组查询，同一分组内的所有明细项应具有相同的分组键值（客户ID、交货日期或产品ID）。

**Validates: Requirements 2.5**

### Property 7: 智能合单客户分组正确性

*For any* 智能合单请求，生成的出库单数量应等于选中产品涉及的不同客户数量；同一客户的所有产品应合并到同一张出库单中。

**Validates: Requirements 4.2, 4.3, 8.2, 8.3**

### Property 8: 出库单明细关联完整性

*For any* 智能合单或扫码生成的出库单，每个出库单明细项应正确关联对应的销售订单明细ID。

**Validates: Requirements 4.4, 5.1, 8.4**

### Property 9: 智能合单结果完整性

*For any* 成功的智能合单操作，返回结果应包含所有生成的出库单信息（订单ID、订单号、客户信息、明细数量、总数量）。

**Validates: Requirements 4.5**

### Property 10: 出库确认数量更新正确性

*For any* 出库单确认出库操作，所有关联的销售订单明细的已出库数量应增加对应的出库数量。

**Validates: Requirements 5.2**

### Property 11: 出库单详情关联信息完整性

*For any* 出库单详情查询，应返回所有关联的销售订单信息（订单号、客户PO等）。

**Validates: Requirements 5.3**

### Property 12: 扫码会话创建正确性

*For any* 扫码会话创建请求，应返回包含有效会话ID、操作员ID、开始时间的会话对象，且已扫描箱码列表为空。

**Validates: Requirements 6.1, 6.2**

### Property 13: 扫码会话箱码管理往返

*For any* 扫码会话，添加箱码后再移除该箱码，会话中应不再包含该箱码；添加箱码后查询会话，应包含该箱码。

**Validates: Requirements 6.3, 6.4**

### Property 14: 订单匹配优先级正确性

*For any* 产品的多个待出库订单明细，订单匹配应按以下优先级返回：
1. 交货日期最早的优先
2. 交货日期相同时，订单创建时间最早的优先（FIFO）

**Validates: Requirements 7.2, 7.3**

### Property 15: 订单匹配结果完整性

*For any* 成功的订单匹配，返回结果应包含匹配到的销售订单信息（订单号、客户名称、交货日期等）。

**Validates: Requirements 7.1, 7.5**

### Property 16: 扫码会话生成出库单后清空

*For any* 扫码会话成功生成出库单后，该会话应被标记为已完成或被清空。

**Validates: Requirements 8.5**

### Property 17: 箱码校验正确性

*For any* 扫描的箱码，当箱码状态不是"在架"、已冻结、质量状态不是"良品"或已过期时，应拒绝添加到会话并返回相应错误信息。

**Validates: Requirements 9.1, 9.2, 9.3, 9.4**

### Property 18: 重复扫码幂等性

*For any* 扫码会话，重复扫描同一箱码应只记录一次，会话中该箱码的数量不变。

**Validates: Requirements 9.5**

### Property 19: 默认出库数量计算正确性

*For any* 待出库池明细项，默认出库数量应等于 min(可出数量, 库存数量)。

**Validates: Requirements 10.1**

### Property 20: 出库数量库存校验

*For any* 出库数量验证，当出库数量大于库存数量时，应返回错误。

**Validates: Requirements 10.4**

### Property 21: 扫码出库数量正确性

*For any* 扫码添加的箱码，记录的出库数量应等于箱码的全部数量。

**Validates: Requirements 10.5**

## 错误处理

### 待出库池错误

| 错误场景 | 错误码 | 错误信息 | 处理方式 |
|---------|--------|---------|---------|
| 无效的筛选参数 | 400 | 无效的筛选参数 | 返回错误，提示正确格式 |
| 数据库查询失败 | 500 | 查询待出库池失败 | 记录日志，返回通用错误 |

### 智能合单错误

| 错误场景 | 错误码 | 错误信息 | 处理方式 |
|---------|--------|---------|---------|
| 未选择产品 | 400 | 请选择要出库的产品 | 返回错误，提示选择产品 |
| 销售订单明细不存在 | 404 | 销售订单明细不存在 | 返回错误，标记无效项 |
| 出库数量超过库存 | 400 | 出库数量超过库存数量 | 返回错误，提示调整数量 |
| 销售订单已取消 | 400 | 销售订单已取消，无法出库 | 返回错误，移除该项 |
| 创建出库单失败 | 500 | 创建出库单失败 | 回滚事务，返回错误 |

### 扫码会话错误

| 错误场景 | 错误码 | 错误信息 | 处理方式 |
|---------|--------|---------|---------|
| 会话不存在 | 404 | 扫码会话不存在或已过期 | 提示重新创建会话 |
| 箱码不存在 | 404 | 箱码不存在 | 返回错误，提示重新扫描 |
| 箱码状态异常 | 400 | 箱码状态不是在架 | 返回错误，说明当前状态 |
| 箱码已冻结 | 400 | 箱码已冻结，无法出库 | 返回错误 |
| 箱码质量异常 | 400 | 箱码质量状态异常 | 返回错误，说明质量状态 |
| 箱码已过期 | 400 | 箱码已过期，无法出库 | 返回错误 |
| 箱码已扫描 | 400 | 箱码已扫描 | 返回提示，忽略重复 |
| 无待出库订单 | 400 | 该产品无待出库订单 | 返回错误，提示无匹配订单 |
| 会话为空 | 400 | 请先扫描箱码 | 返回错误，提示扫描 |

### 出库确认错误

| 错误场景 | 错误码 | 错误信息 | 处理方式 |
|---------|--------|---------|---------|
| 出库单不存在 | 404 | 出库单不存在 | 返回错误 |
| 出库单状态不允许 | 400 | 出库单状态不允许确认 | 返回错误，说明当前状态 |
| 更新销售订单失败 | 500 | 更新销售订单失败 | 回滚事务，返回错误 |

## 测试策略

### 测试框架选择

- **后端单元测试**: Go testing + testify
- **后端属性测试**: gopter (Go Property Testing)
- **前端单元测试**: Vitest + Vue Test Utils
- **E2E测试**: Cypress (PC端) / Playwright (PDA端)

### 属性测试配置

每个属性测试应配置最少100次迭代，使用随机生成的测试数据。

```go
import "github.com/leanovate/gopter"
import "github.com/leanovate/gopter/gen"
import "github.com/leanovate/gopter/prop"

func TestProperties(t *testing.T) {
    parameters := gopter.DefaultTestParameters()
    parameters.MinSuccessfulTests = 100
    properties := gopter.NewProperties(parameters)
    
    // 添加属性测试...
    
    properties.TestingRun(t)
}
```

### 单元测试覆盖

#### 待出库池服务测试

- 测试数据查询的正确性
- 测试筛选条件的组合
- 测试排序逻辑
- 测试库存状态计算

#### 智能合单服务测试

- 测试单客户合单
- 测试多客户分组
- 测试数量验证
- 测试关联关系创建

#### 扫码会话服务测试

- 测试会话生命周期
- 测试箱码校验逻辑
- 测试订单匹配算法
- 测试出库单生成

### 属性测试标签格式

每个属性测试应使用以下标签格式：

```go
// Feature: outbound-order-creation-redesign, Property 7: 智能合单客户分组正确性
func TestSmartMergeCustomerGrouping(t *testing.T) {
    // ...
}
```

### 测试数据生成器

```go
// 生成随机销售订单
func genSalesOrder() gopter.Gen {
    return gen.Struct(reflect.TypeOf(model.SalesOrder{}), map[string]gopter.Gen{
        "CustomerID": gen.UInt64Range(1, 100),
        "Status":     gen.OneConstOf(model.SalesOrderStatusPending, model.SalesOrderStatusPartial),
        // ...
    })
}

// 生成随机箱码
func genBoxCode() gopter.Gen {
    return gen.Struct(reflect.TypeOf(model.BoxCode{}), map[string]gopter.Gen{
        "ProductID": gen.UInt64Range(1, 100),
        "Quantity":  gen.IntRange(1, 1000),
        "Status":    gen.OneConstOf(model.BoxCodeStatusOnShelf),
        // ...
    })
}
```

### 集成测试

- 测试完整的待出库池查询到出库单生成流程
- 测试扫码会话的完整生命周期
- 测试出库确认后销售订单状态更新

### 边界条件测试

- 空选择列表
- 空扫码会话
- 库存为零
- 可出数量为零
- 单个产品多个订单
- 单个订单多个产品
