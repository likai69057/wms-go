# 出库管理模块设计文档

## 概述

本设计文档描述出库管理模块的技术实现方案，包括数据模型、API接口、业务流程和核心算法。

## 数据模型

### ER图

```mermaid
erDiagram
    SalesOrder ||--o{ OutboundOrder : generates
    OutboundOrder ||--o{ OutboundOrderItem : contains
    OutboundOrderItem ||--o{ PickRecord : has
    PickWave ||--o{ PickWaveOrder : contains
    PickWaveOrder }o--|| OutboundOrder : references
    BoxCode ||--o{ PickRecord : picked
    Location ||--o{ PickRecord : from
```

### 数据表设计

#### 出库单表 (outbound_orders) - 扩展

```sql
-- 状态扩展
ALTER TABLE outbound_orders 
MODIFY COLUMN status VARCHAR(20) NOT NULL DEFAULT 'draft' 
COMMENT 'draft-草稿/pending-待拣货/picking-拣货中/picked-待出库/shipped-已出库/cancelled-已取消';

-- 新增字段
ALTER TABLE outbound_orders ADD COLUMN confirmed_at DATETIME COMMENT '确认时间';
ALTER TABLE outbound_orders ADD COLUMN shipped_at DATETIME COMMENT '出库时间';
ALTER TABLE outbound_orders ADD COLUMN remark VARCHAR(200) COMMENT '备注';
```

| 字段 | 类型 | 说明 |
|------|------|------|
| id | bigint | 主键 |
| order_no | varchar(50) | 出库单号（唯一） |
| sales_order_id | bigint | 销售订单ID |
| type | varchar(20) | 类型：normal/direct_ship |
| status | varchar(20) | 状态：draft/pending/picking/picked/shipped/cancelled |
| operator_id | bigint | 操作人ID |
| order_date | date | 出库日期 |
| confirmed_at | datetime | 确认时间 |
| shipped_at | datetime | 出库时间 |
| remark | varchar(200) | 备注 |
| auto_generated | tinyint | 是否自动生成 |
| created_by | bigint | 创建人ID |
| created_at | datetime | 创建时间 |
| updated_by | bigint | 修改人ID |
| updated_at | datetime | 修改时间 |

#### 出库单明细表 (outbound_order_items) - 扩展

```sql
-- 新增字段
ALTER TABLE outbound_order_items ADD COLUMN batch_no VARCHAR(50) COMMENT '批次号要求';
ALTER TABLE outbound_order_items ADD COLUMN remark VARCHAR(200) COMMENT '备注';
```

| 字段 | 类型 | 说明 |
|------|------|------|
| id | bigint | 主键 |
| outbound_order_id | bigint | 出库单ID |
| product_id | bigint | 成品ID |
| quantity | int | 需求数量 |
| picked_quantity | int | 已拣数量 |
| batch_no | varchar(50) | 批次号要求（可选） |
| remark | varchar(200) | 备注 |
| created_by | bigint | 创建人ID |
| created_at | datetime | 创建时间 |

#### 拣货波次表 (pick_waves) - 新增

```sql
CREATE TABLE pick_waves (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    wave_no VARCHAR(50) NOT NULL UNIQUE COMMENT '波次号',
    status VARCHAR(20) NOT NULL DEFAULT 'pending' COMMENT 'pending/picking/completed',
    total_orders INT NOT NULL DEFAULT 0 COMMENT '出库单数量',
    total_items INT NOT NULL DEFAULT 0 COMMENT '明细行数',
    total_quantity INT NOT NULL DEFAULT 0 COMMENT '总需求数量',
    picked_quantity INT NOT NULL DEFAULT 0 COMMENT '已拣数量',
    created_by BIGINT NOT NULL,
    created_at DATETIME NOT NULL,
    started_at DATETIME COMMENT '开始拣货时间',
    completed_at DATETIME COMMENT '完成时间',
    deleted_at DATETIME,
    INDEX idx_status (status),
    INDEX idx_created_at (created_at)
) COMMENT '拣货波次表';
```

#### 波次出库单关联表 (pick_wave_orders) - 新增

```sql
CREATE TABLE pick_wave_orders (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    wave_id BIGINT NOT NULL COMMENT '波次ID',
    outbound_order_id BIGINT NOT NULL COMMENT '出库单ID',
    created_at DATETIME NOT NULL,
    INDEX idx_wave_id (wave_id),
    INDEX idx_outbound_order_id (outbound_order_id),
    UNIQUE KEY uk_wave_order (wave_id, outbound_order_id)
) COMMENT '波次出库单关联表';
```

#### 箱码状态扩展

```sql
-- 箱码状态说明
-- pending_inbound: 待入库（预分配标签）
-- pending_putaway: 待上架
-- on_shelf: 已上架（在库位）
-- picked: 已拣货（在出货区）
-- shipped: 已出库
-- scrapped: 已报损
-- split: 已拆完
```

## API接口设计

### 出库单接口

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | /api/outbound-orders | 出库单列表 |
| POST | /api/outbound-orders | 创建出库单 |
| GET | /api/outbound-orders/:id | 出库单详情 |
| PUT | /api/outbound-orders/:id | 更新出库单 |
| DELETE | /api/outbound-orders/:id | 删除出库单 |
| POST | /api/outbound-orders/:id/confirm | 确认出库单（草稿→待拣货） |
| POST | /api/outbound-orders/:id/ship | 确认出库（待出库→已出库） |
| POST | /api/outbound-orders/:id/cancel | 取消出库单 |
| GET | /api/outbound-orders/:id/pick-records | 获取拣货记录 |
| GET | /api/outbound-orders/:id/recommend | 获取拣货推荐 |

### 波次拣货接口

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | /api/pick-waves | 波次列表 |
| POST | /api/pick-waves | 创建波次 |
| GET | /api/pick-waves/:id | 波次详情 |
| DELETE | /api/pick-waves/:id | 删除波次 |
| GET | /api/pick-waves/:id/tasks | 获取波次拣货任务 |

### PDA拣货接口

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | /api/pda/outbound/pending | 待拣货出库单列表 |
| GET | /api/pda/outbound/:id/tasks | 获取拣货任务 |
| POST | /api/pda/outbound/pick | 扫码拣货 |
| POST | /api/pda/outbound/pick/cancel | 撤销拣货 |
| GET | /api/pda/pick-waves/pending | 待拣货波次列表 |
| GET | /api/pda/pick-waves/:id/tasks | 获取波次拣货任务 |

## 核心业务流程

### 出库单状态流转

```mermaid
stateDiagram-v2
    [*] --> draft: 创建
    draft --> pending: 确认
    draft --> cancelled: 取消
    pending --> picking: 开始拣货
    pending --> cancelled: 取消
    picking --> picked: 拣货完成
    picking --> cancelled: 取消(需撤销拣货)
    picked --> shipped: 确认出库
    shipped --> [*]
    cancelled --> [*]
```

### 拣货流程

```mermaid
sequenceDiagram
    participant PC as PC端
    participant API as 后端API
    participant DB as 数据库
    participant PDA as PDA端
    
    PC->>API: 创建出库单（关联销售订单）
    API->>DB: 保存出库单（草稿）
    PC->>API: 确认出库单
    API->>DB: 更新状态为待拣货
    
    Note over PDA: 仓库操作员拣货
    PDA->>API: 获取待拣货出库单
    API-->>PDA: 返回出库单列表
    PDA->>API: 选择出库单，获取拣货任务
    API->>API: 按FIFO推荐箱码
    API->>API: 按库位优化路径
    API-->>PDA: 返回拣货任务列表
    
    loop 按任务拣货
        PDA->>API: 扫描箱码拣货
        API->>DB: 验证箱码可拣
        alt 整箱拣货
            API->>DB: 更新箱码状态为picked
            API->>DB: 清空箱码库位
        else 部分拣货
            API->>DB: 扣减箱码数量
        end
        API->>DB: 创建拣货记录
        API->>DB: 更新出库单已拣数量
        API->>DB: 记录箱码流转日志
        API-->>PDA: 返回拣货成功
    end
    
    API->>DB: 检查是否全部拣完
    alt 全部拣完
        API->>DB: 更新出库单状态为picked
    end
    
    Note over PC: 确认出库
    PC->>API: 确认出库
    API->>DB: 更新出库单状态为shipped
    API->>DB: 更新箱码状态为shipped
    API->>DB: 更新销售订单出库数量和状态
```

### 波次拣货流程

```mermaid
sequenceDiagram
    participant PC as PC端
    participant API as 后端API
    participant DB as 数据库
    participant PDA as PDA端
    
    PC->>API: 创建拣货波次（选择多个出库单）
    API->>DB: 保存波次和关联
    API->>DB: 更新出库单状态为picking
    
    PDA->>API: 获取波次拣货任务
    API->>API: 合并多个出库单的任务
    API->>API: 按库位优化路径
    API-->>PDA: 返回合并后的任务列表
    
    loop 按任务拣货
        PDA->>API: 扫码拣货（带波次ID）
        API->>DB: 记录拣货（关联具体出库单）
        API-->>PDA: 返回拣货成功
    end
    
    API->>DB: 检查波次是否完成
    alt 波次完成
        API->>DB: 更新波次状态为completed
        API->>DB: 更新所有出库单状态为picked
    end
```

## FIFO拣货推荐算法

```go
// GetRecommendedBoxCodes 获取推荐拣货箱码
func GetRecommendedBoxCodes(productID uint64, quantity int) []RecommendedBoxCode {
    // 1. 查询可用箱码
    // 条件：
    // - product_id = productID
    // - status = 'on_shelf'
    // - is_frozen = 0
    // - quality_status = 'good'
    // - expiry_date IS NULL OR expiry_date > NOW()
    
    // 2. 排序规则（FIFO + 临期优先）
    // ORDER BY 
    //   CASE WHEN expiry_date IS NOT NULL 
    //        AND DATEDIFF(expiry_date, NOW()) < warning_days 
    //        THEN 0 ELSE 1 END,  -- 临期优先
    //   batch_no ASC,             -- 批次号升序
    //   created_at ASC            -- 创建时间升序
    
    // 3. 累计数量直到满足需求
    var result []RecommendedBoxCode
    var accumulated int
    for _, boxCode := range availableBoxCodes {
        if accumulated >= quantity {
            break
        }
        result = append(result, boxCode)
        accumulated += boxCode.Quantity
    }
    
    return result
}

// OptimizePickPath 优化拣货路径
func OptimizePickPath(tasks []PickTask) []PickTask {
    // 按库位编码排序：区域 -> 排 -> 货架 -> 层
    sort.Slice(tasks, func(i, j int) bool {
        return tasks[i].LocationCode < tasks[j].LocationCode
    })
    return tasks
}
```

## 请求/响应数据结构

### 创建出库单请求

```json
{
  "salesOrderId": 1,
  "orderDate": "2026-01-21",
  "remark": "备注",
  "items": [
    {
      "productId": 1,
      "quantity": 100,
      "batchNo": "",
      "remark": ""
    }
  ]
}
```

### 出库单详情响应

```json
{
  "id": 1,
  "orderNo": "CK20260121001",
  "salesOrderId": 1,
  "salesOrderNo": "SO20260120001",
  "customerName": "客户A",
  "status": "picking",
  "statusText": "拣货中",
  "orderDate": "2026-01-21",
  "items": [
    {
      "id": 1,
      "productId": 1,
      "productCode": "PRD001",
      "productName": "成品A",
      "quantity": 100,
      "pickedQuantity": 50,
      "progress": "50%"
    }
  ],
  "pickRecords": [
    {
      "id": 1,
      "boxCode": "PRD001-20260120-0001",
      "locationCode": "A-01-01-01",
      "quantity": 50,
      "operatorName": "张三",
      "pickedAt": "2026-01-21 10:30:00"
    }
  ],
  "createdBy": "李四",
  "createdAt": "2026-01-21 09:00:00"
}
```

### 拣货任务响应

```json
{
  "outboundOrderId": 1,
  "outboundOrderNo": "CK20260121001",
  "tasks": [
    {
      "itemId": 1,
      "productId": 1,
      "productCode": "PRD001",
      "productName": "成品A",
      "requiredQuantity": 100,
      "pickedQuantity": 0,
      "recommendedBoxCodes": [
        {
          "boxCode": "PRD001-20260120-0001",
          "locationId": 1,
          "locationCode": "A-01-01-01",
          "quantity": 50,
          "batchNo": "20260120",
          "expiryDate": "2026-07-20",
          "isExpiringSoon": false
        },
        {
          "boxCode": "PRD001-20260120-0002",
          "locationId": 2,
          "locationCode": "A-01-01-02",
          "quantity": 50,
          "batchNo": "20260120",
          "expiryDate": "2026-07-20",
          "isExpiringSoon": false
        }
      ]
    }
  ]
}
```

### PDA拣货请求

```json
{
  "outboundOrderId": 1,
  "outboundItemId": 1,
  "boxCode": "PRD001-20260120-0001",
  "quantity": 50,
  "isFullBox": true
}
```

## 正确性属性

### Property 1: 拣货数量不超过需求

*对于任意* 出库单明细，已拣数量不应超过需求数量。

**Validates: Requirements 3.5, 3.6, 3.7**

### Property 2: 箱码状态一致性

*对于任意* 拣货操作，箱码状态变更应与库存变化一致：
- 整箱拣货：箱码状态变为picked，库位清空
- 部分拣货：箱码数量减少，状态保持on_shelf直到数量为0

**Validates: Requirements 3.6, 3.8, 3.9**

### Property 3: FIFO顺序正确性

*对于任意* 拣货推荐，推荐的箱码应按以下优先级排序：
1. 临期箱码优先
2. 批次号升序
3. 创建时间升序

**Validates: Requirements 2.1**

### Property 4: 出库单状态流转正确性

*对于任意* 出库单，状态只能按规定路径流转：
- draft → pending → picking → picked → shipped
- 任意状态 → cancelled（需满足条件）

**Validates: Requirements 1.4-1.8**

### Property 5: 销售订单状态同步

*对于任意* 出库确认操作，销售订单状态应正确更新：
- 部分出库 → 销售订单状态为partial
- 全部出库 → 销售订单状态为completed

**Validates: Requirements 5.4, 5.5, 5.6**

### Property 6: 波次拣货数据一致性

*对于任意* 波次拣货，波次完成时所有关联出库单的状态应同步更新。

**Validates: Requirements 4.7**
