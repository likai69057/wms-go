# Design Document: 库存占用管理

## Overview

本设计文档描述库存占用管理功能的技术实现方案。该功能实现按交期优先级自动占用库存的机制，在销售订单明细中显示库存占用信息，避免多个订单"争抢"同一批库存。

核心设计原则：
1. **逻辑占用**：占用是逻辑层面的记录，不物理绑定具体箱码
2. **交期优先**：交期早的订单优先获得库存
3. **实时计算**：库存占用信息实时计算，确保数据准确性
4. **并发安全**：使用数据库事务和行锁确保并发安全

## Architecture

```mermaid
graph TB
    subgraph "API Layer"
        SalesOrderHandler[销售订单Handler]
        InboundHandler[入库Handler]
    end
    
    subgraph "Service Layer"
        SalesOrderService[销售订单Service]
        InboundService[入库Service]
        ReservationService[库存占用Service]
    end
    
    subgraph "Repository Layer"
        ReservationRepo[库存占用Repository]
        BoxCodeRepo[箱码Repository]
        SalesOrderItemRepo[订单明细Repository]
    end
    
    subgraph "Database"
        ReservationTable[(inventory_reservations)]
        BoxCodeTable[(box_codes)]
        SalesOrderItemTable[(sales_order_items)]
    end
    
    SalesOrderHandler --> SalesOrderService
    InboundHandler --> InboundService
    SalesOrderService --> ReservationService
    InboundService --> ReservationService
    
    ReservationService --> ReservationRepo
    ReservationService --> BoxCodeRepo
    ReservationService --> SalesOrderItemRepo
    
    ReservationRepo --> ReservationTable
    BoxCodeRepo --> BoxCodeTable
    SalesOrderItemRepo --> SalesOrderItemTable
```

## Components and Interfaces

### 1. InventoryReservationService

库存占用服务，负责管理库存的逻辑占用和释放。

```go
// InventoryReservationService 库存占用服务
type InventoryReservationService struct {
    reservationRepo    *InventoryReservationRepository
    boxCodeRepo        *BoxCodeRepository
    salesOrderItemRepo *SalesOrderItemRepository
}

// ReserveOnOrderCreate 创建订单时占用库存
// 检查可用库存，按交期优先级分配
func (s *InventoryReservationService) ReserveOnOrderCreate(ctx context.Context, orderID uint64) error

// ReserveOnInbound 入库上架时分配库存
// 检查等待库存的订单，按交期优先级分配新入库的库存
func (s *InventoryReservationService) ReserveOnInbound(ctx context.Context, productID uint64, quantity int) error

// ReleaseOnOrderCancel 取消订单时释放库存
// 释放占用并重新分配给其他等待的订单
func (s *InventoryReservationService) ReleaseOnOrderCancel(ctx context.Context, orderID uint64) error

// RecalculateOnQuantityChange 修改订单数量时重新计算
// 增加或减少占用，释放的库存重新分配
func (s *InventoryReservationService) RecalculateOnQuantityChange(ctx context.Context, itemID uint64, newQuantity int) error

// GetReservationInfo 获取订单明细的库存占用信息
func (s *InventoryReservationService) GetReservationInfo(ctx context.Context, itemID uint64) (*ReservationInfo, error)

// GetReservationInfoBatch 批量获取订单明细的库存占用信息
func (s *InventoryReservationService) GetReservationInfoBatch(ctx context.Context, itemIDs []uint64) (map[uint64]*ReservationInfo, error)
```

### 2. InventoryReservationRepository

库存占用数据访问层。

```go
// InventoryReservationRepository 库存占用数据访问
type InventoryReservationRepository struct {
    db *gorm.DB
}

// Create 创建占用记录
func (r *InventoryReservationRepository) Create(ctx context.Context, reservation *InventoryReservation) error

// Update 更新占用记录
func (r *InventoryReservationRepository) Update(ctx context.Context, reservation *InventoryReservation) error

// Delete 删除占用记录
func (r *InventoryReservationRepository) Delete(ctx context.Context, id uint64) error

// FindByItemID 根据订单明细ID查找占用记录
func (r *InventoryReservationRepository) FindByItemID(ctx context.Context, itemID uint64) (*InventoryReservation, error)

// FindByOrderID 根据订单ID查找所有占用记录
func (r *InventoryReservationRepository) FindByOrderID(ctx context.Context, orderID uint64) ([]InventoryReservation, error)

// GetTotalReservedByProduct 获取某产品的总占用数量
func (r *InventoryReservationRepository) GetTotalReservedByProduct(ctx context.Context, productID uint64) (int, error)

// GetPendingItemsByProduct 获取某产品等待库存的订单明细（按交期排序）
func (r *InventoryReservationRepository) GetPendingItemsByProduct(ctx context.Context, productID uint64) ([]SalesOrderItemWithReservation, error)
```

### 3. BoxCodeRepository 扩展

扩展现有的箱码仓库，添加通用库存池查询方法。

```go
// GetGeneralPoolQuantity 获取通用库存池数量
// 只统计非预分配的on_shelf状态箱码
func (r *BoxCodeRepository) GetGeneralPoolQuantity(ctx context.Context, productID uint64) (int, error)

// GetGeneralPoolQuantityWithLock 获取通用库存池数量（带行锁）
// 用于并发控制
func (r *BoxCodeRepository) GetGeneralPoolQuantityWithLock(ctx context.Context, tx *gorm.DB, productID uint64) (int, error)
```

## Data Models

### 1. InventoryReservation 库存占用记录

```go
// InventoryReservation 库存占用记录
type InventoryReservation struct {
    BaseModel
    SalesOrderID     uint64 `gorm:"column:sales_order_id;not null;index" json:"salesOrderId"`
    SalesOrderItemID uint64 `gorm:"column:sales_order_item_id;not null;uniqueIndex" json:"salesOrderItemId"`
    ProductID        uint64 `gorm:"column:product_id;not null;index" json:"productId"`
    ReservedQuantity int    `gorm:"column:reserved_quantity;not null;default:0" json:"reservedQuantity"`
}

func (InventoryReservation) TableName() string {
    return "inventory_reservations"
}
```

### 2. ReservationInfo 库存占用信息（响应DTO）

```go
// ReservationInfo 库存占用信息
type ReservationInfo struct {
    ItemID            uint64 `json:"itemId"`            // 订单明细ID
    OrderQuantity     int    `json:"orderQuantity"`     // 订单数量
    ReservedQuantity  int    `json:"reservedQuantity"`  // 占用库存数量
    AvailableStock    int    `json:"availableStock"`    // 实际库存数量（通用库存池）
    PendingProduction int    `json:"pendingProduction"` // 待生产数量
    ShippedQuantity   int    `json:"shippedQuantity"`   // 已出库数量
}
```

### 3. SalesOrderItemWithReservation 带占用信息的订单明细

```go
// SalesOrderItemWithReservation 带占用信息的订单明细
type SalesOrderItemWithReservation struct {
    SalesOrderItem
    ReservedQuantity int `json:"reservedQuantity"`
}
```

### 4. 数据库迁移

```sql
-- 创建库存占用表
CREATE TABLE inventory_reservations (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    sales_order_id BIGINT UNSIGNED NOT NULL COMMENT '销售订单ID',
    sales_order_item_id BIGINT UNSIGNED NOT NULL COMMENT '销售订单明细ID',
    product_id BIGINT UNSIGNED NOT NULL COMMENT '产品ID',
    reserved_quantity INT NOT NULL DEFAULT 0 COMMENT '占用数量',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    created_by BIGINT UNSIGNED NOT NULL DEFAULT 0,
    updated_by BIGINT UNSIGNED NOT NULL DEFAULT 0,
    deleted_at DATETIME NULL,
    
    UNIQUE INDEX idx_sales_order_item_id (sales_order_item_id),
    INDEX idx_sales_order_id (sales_order_id),
    INDEX idx_product_id (product_id),
    
    CONSTRAINT fk_reservation_sales_order FOREIGN KEY (sales_order_id) 
        REFERENCES sales_orders(id) ON DELETE CASCADE,
    CONSTRAINT fk_reservation_sales_order_item FOREIGN KEY (sales_order_item_id) 
        REFERENCES sales_order_items(id) ON DELETE CASCADE,
    CONSTRAINT fk_reservation_product FOREIGN KEY (product_id) 
        REFERENCES products(id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='库存占用记录表';
```

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: 库存信息计算正确性

*For any* 销售订单明细，查询返回的库存占用信息应满足：
- 占用库存数量等于该明细在inventory_reservations表中的reserved_quantity
- 实际库存数量等于该产品所有非预分配的on_shelf状态箱码的quantity之和
- 待生产数量等于max(0, 订单数量 - 占用库存 - 已出库数量)

**Validates: Requirements 1.1, 1.2, 1.3, 1.4, 1.5**

### Property 2: 交期优先级排序

*For any* 一组需要占用同一产品库存的订单明细，库存分配顺序应满足：
- 交期早的订单明细优先于交期晚的
- 交期相同时，创建时间早的优先
- 无交期的订单明细排在所有有交期的订单之后

**Validates: Requirements 2.1, 2.2, 2.3**

### Property 3: 占用不超过可用库存（不变量）

*For any* 产品，所有订单明细对该产品的占用数量之和不应超过该产品的通用库存池数量。

**Validates: Requirements 2.4, 7.3**

### Property 4: 库存分配数量正确性

*For any* 新创建的订单明细：
- 如果可用库存 >= 需求数量，则占用数量 = 需求数量
- 如果可用库存 < 需求数量，则占用数量 = 可用库存

**Validates: Requirements 3.1, 3.2, 3.3**

### Property 5: 优先级抢占正确性

*For any* 新创建的订单明细，如果其交期早于已有订单，系统重新分配后：
- 新订单应优先获得库存
- 所有订单的占用总量不变（等于可用库存）
- 分配顺序符合交期优先级规则

**Validates: Requirements 3.4**

### Property 6: 入库触发分配

*For any* 普通入库（非预分配）的箱码上架操作：
- 如果存在等待库存的订单明细，新入库的库存应按交期优先级分配
- 预分配箱码上架不触发通用库存分配
- 只有状态变为on_shelf时才触发分配

**Validates: Requirements 4.1, 4.2, 4.3, 4.4**

### Property 7: 释放后重新分配

*For any* 库存释放操作（取消订单或减少数量）：
- 释放的库存应重新分配给其他等待的订单
- 重新分配按交期优先级进行
- 释放后占用总量不超过可用库存

**Validates: Requirements 5.1, 5.2, 5.3, 6.2, 6.3**

### Property 8: 数量修改正确性

*For any* 订单明细数量修改操作：
- 增加数量时，尝试占用更多库存（受可用库存限制）
- 减少数量时，释放多余占用
- 修改后数量不能小于已出库数量

**Validates: Requirements 6.1, 6.2, 6.4**

## Error Handling

### 错误类型

```go
var (
    // ErrInsufficientStock 库存不足
    ErrInsufficientStock = errors.New("库存不足")
    
    // ErrReservationNotFound 占用记录不存在
    ErrReservationNotFound = errors.New("占用记录不存在")
    
    // ErrQuantityBelowShipped 修改数量小于已出库数量
    ErrQuantityBelowShipped = errors.New("修改数量不能小于已出库数量")
    
    // ErrConcurrentConflict 并发冲突
    ErrConcurrentConflict = errors.New("并发操作冲突，请重试")
    
    // ErrOrderNotPending 订单状态不允许操作
    ErrOrderNotPending = errors.New("只有待出库状态的订单可以操作")
)
```

### 错误处理策略

1. **库存不足**：记录部分占用，返回占用信息供前端展示
2. **并发冲突**：使用数据库事务和SELECT FOR UPDATE，冲突时重试最多3次
3. **数量校验失败**：拒绝操作，返回明确错误信息
4. **订单状态不允许**：拒绝操作，返回状态错误

## Testing Strategy

### 单元测试

1. **库存计算测试**
   - 测试通用库存池数量计算（排除预分配箱码）
   - 测试待生产数量计算（包括负数边界）
   - 测试占用信息查询

2. **优先级排序测试**
   - 测试不同交期的排序
   - 测试相同交期按创建时间排序
   - 测试空交期排在最后

3. **边界条件测试**
   - 测试库存为0的情况
   - 测试订单数量为0的情况
   - 测试已出库数量等于订单数量的情况

### 属性测试

使用 `github.com/leanovate/gopter` 进行属性测试，每个属性测试运行至少100次迭代。

1. **Property 1 测试**：生成随机订单明细和箱码数据，验证库存信息计算
2. **Property 2 测试**：生成随机交期的订单明细，验证排序正确性
3. **Property 3 测试**：生成随机分配操作，验证占用不超过可用库存
4. **Property 4 测试**：生成随机库存和需求，验证分配数量正确性
5. **Property 5 测试**：生成随机优先级抢占场景，验证重新分配正确性
6. **Property 6 测试**：生成随机入库操作，验证触发分配正确性
7. **Property 7 测试**：生成随机释放操作，验证重新分配正确性
8. **Property 8 测试**：生成随机数量修改，验证修改正确性

### 集成测试

1. **场景1测试**：先有库存后有订单
2. **场景2测试**：先有订单后有库存
3. **并发测试**：多个请求同时占用同一产品库存

