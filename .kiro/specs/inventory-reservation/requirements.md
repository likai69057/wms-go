# Requirements Document

## Introduction

本文档定义了库存占用管理功能的需求。该功能旨在销售订单明细中显示库存占用信息，实现按交期优先级自动占用库存的机制，避免多个订单"争抢"同一批库存。

库存占用是逻辑占用而非物理绑定，实际出库时才真正扣减库存。系统需要处理并发情况下的库存占用冲突。

## Glossary

- **Inventory_Reservation_Service**: 库存占用服务，负责管理库存的逻辑占用和释放
- **Sales_Order_Item**: 销售订单明细，包含产品、数量、交期等信息
- **Box_Code**: 箱码，代表仓库中的一箱产品，有状态和数量属性
- **General_Inventory_Pool**: 通用库存池，包含非预分配的on_shelf状态箱码，可被多个订单按交期优先级占用
- **Pre_Allocated_Inventory**: 预分配库存，已绑定具体销售订单明细的箱码，不参与通用库存占用
- **Reserved_Quantity**: 占用库存数量，某订单明细已逻辑占用的库存数量
- **Available_Inventory**: 实际库存，某产品的总可用库存（on_shelf状态的非预分配箱码总数量）
- **Pending_Production**: 待生产数量，订单数量 - 占用库存 - 已出库数量
- **Delivery_Date**: 交期，销售订单明细的预期交货日期，用于确定占用优先级

## Requirements

### Requirement 1: 库存占用计算

**User Story:** As a 销售人员, I want to 查看每个订单明细的库存占用情况, so that I can 了解订单的库存满足状态和生产需求。

#### Acceptance Criteria

1. WHEN 查询销售订单明细时, THE Inventory_Reservation_Service SHALL 计算并返回该明细的占用库存数量
2. WHEN 查询销售订单明细时, THE Inventory_Reservation_Service SHALL 计算并返回该产品的实际可用库存数量
3. WHEN 查询销售订单明细时, THE Inventory_Reservation_Service SHALL 计算待生产数量为：订单数量 - 占用库存 - 已出库数量
4. IF 待生产数量计算结果为负数, THEN THE Inventory_Reservation_Service SHALL 返回0作为待生产数量
5. THE Inventory_Reservation_Service SHALL 仅将非预分配的on_shelf状态箱码计入通用库存池

### Requirement 2: 按交期优先级占用

**User Story:** As a 仓库管理员, I want to 系统按交期优先级自动占用库存, so that 交期早的订单能优先获得库存保障。

#### Acceptance Criteria

1. WHEN 多个订单明细需要占用同一产品的库存时, THE Inventory_Reservation_Service SHALL 按交期从早到晚的顺序分配库存
2. WHEN 两个订单明细的交期相同时, THE Inventory_Reservation_Service SHALL 按订单明细创建时间从早到晚的顺序分配库存
3. WHEN 订单明细没有设置交期时, THE Inventory_Reservation_Service SHALL 将其视为最低优先级进行库存分配
4. FOR ALL 库存分配操作, THE Inventory_Reservation_Service SHALL 确保分配数量不超过可用库存总量

### Requirement 3: 创建销售订单时占用库存

**User Story:** As a 销售人员, I want to 创建销售订单时系统自动占用可用库存, so that 我能立即知道订单的库存满足情况。

#### Acceptance Criteria

1. WHEN 创建销售订单时, THE Inventory_Reservation_Service SHALL 检查每个明细产品的可用库存
2. WHEN 可用库存充足时, THE Inventory_Reservation_Service SHALL 为新订单明细占用所需数量的库存
3. WHEN 可用库存不足时, THE Inventory_Reservation_Service SHALL 占用全部可用库存并记录不足数量
4. WHEN 新订单的交期早于已有订单时, THE Inventory_Reservation_Service SHALL 重新分配库存以优先满足新订单

### Requirement 4: 入库时分配库存

**User Story:** As a 仓库管理员, I want to 普通入库上架时系统自动分配库存给等待的订单, so that 订单能及时获得新入库的库存。

#### Acceptance Criteria

1. WHEN 普通入库箱码上架时, THE Inventory_Reservation_Service SHALL 检查是否有等待库存的订单明细
2. WHEN 存在等待库存的订单明细时, THE Inventory_Reservation_Service SHALL 按交期优先级分配新入库的库存
3. WHEN 入库箱码为预分配箱码时, THE Inventory_Reservation_Service SHALL 不将其加入通用库存池
4. THE Inventory_Reservation_Service SHALL 仅在箱码状态变为on_shelf时触发库存分配

### Requirement 5: 取消订单时释放库存

**User Story:** As a 销售人员, I want to 取消订单时系统自动释放占用的库存, so that 库存能被其他订单使用。

#### Acceptance Criteria

1. WHEN 取消销售订单时, THE Inventory_Reservation_Service SHALL 释放该订单所有明细占用的库存
2. WHEN 库存释放后, THE Inventory_Reservation_Service SHALL 将释放的库存重新分配给其他等待的订单
3. WHEN 重新分配库存时, THE Inventory_Reservation_Service SHALL 按交期优先级进行分配

### Requirement 6: 修改订单数量时重新计算

**User Story:** As a 销售人员, I want to 修改订单数量时系统自动重新计算库存占用, so that 库存占用始终与订单需求一致。

#### Acceptance Criteria

1. WHEN 增加订单明细数量时, THE Inventory_Reservation_Service SHALL 尝试占用更多库存
2. WHEN 减少订单明细数量时, THE Inventory_Reservation_Service SHALL 释放多余的占用库存
3. WHEN 释放库存后, THE Inventory_Reservation_Service SHALL 将释放的库存重新分配给其他等待的订单
4. IF 修改后的数量小于已出库数量, THEN THE Inventory_Reservation_Service SHALL 拒绝修改并返回错误

### Requirement 7: 并发控制

**User Story:** As a 系统管理员, I want to 系统能正确处理并发的库存占用请求, so that 不会出现库存超占或数据不一致。

#### Acceptance Criteria

1. WHEN 多个请求同时尝试占用同一产品的库存时, THE Inventory_Reservation_Service SHALL 使用数据库事务确保数据一致性
2. WHEN 发生并发冲突时, THE Inventory_Reservation_Service SHALL 重试操作或返回明确的错误信息
3. FOR ALL 库存占用操作, THE Inventory_Reservation_Service SHALL 确保占用总量不超过实际可用库存

### Requirement 8: 前端展示

**User Story:** As a 销售人员, I want to 在销售订单详情页查看每个产品的库存占用信息, so that 我能全面了解订单的库存状态。

#### Acceptance Criteria

1. WHEN 查看销售订单详情时, THE System SHALL 在每个产品行显示订单数量
2. WHEN 查看销售订单详情时, THE System SHALL 在每个产品行显示占用库存数量
3. WHEN 查看销售订单详情时, THE System SHALL 在每个产品行显示实际库存数量
4. WHEN 查看销售订单详情时, THE System SHALL 在每个产品行显示待生产数量
5. WHEN 查看销售订单详情时, THE System SHALL 在每个产品行显示已出库数量
