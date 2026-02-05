# Implementation Plan: 库存占用管理

## Overview

本实现计划将库存占用管理功能分解为可执行的编码任务。采用增量开发方式，先实现核心数据模型和服务，再集成到现有系统，最后添加前端展示。

## Tasks

- [x] 1. 创建数据库迁移和数据模型
  - [x] 1.1 创建数据库迁移文件
    - 创建 `backend/migrations/020_inventory_reservation.sql`
    - 定义 inventory_reservations 表结构
    - 添加索引和外键约束
    - _Requirements: 1.1, 1.2_
  
  - [x] 1.2 创建 InventoryReservation 模型
    - 创建 `backend/internal/model/inventory_reservation.go`
    - 定义 InventoryReservation 结构体
    - 定义 ReservationInfo DTO
    - _Requirements: 1.1, 1.2, 1.3_

- [x] 2. 实现库存占用 Repository 层
  - [x] 2.1 创建 InventoryReservationRepository
    - 创建 `backend/internal/repository/inventory_reservation_repository.go`
    - 实现 Create, Update, Delete, FindByItemID, FindByOrderID 方法
    - 实现 GetTotalReservedByProduct 方法
    - 实现 GetPendingItemsByProduct 方法（按交期排序）
    - _Requirements: 1.1, 2.1, 2.2, 2.3_
  
  - [x] 2.2 扩展 BoxCodeRepository
    - 添加 GetGeneralPoolQuantity 方法
    - 添加 GetGeneralPoolQuantityWithLock 方法（带行锁）
    - _Requirements: 1.5, 2.4_

- [x] 3. 实现库存占用 Service 层核心逻辑
  - [x] 3.1 创建 InventoryReservationService 基础结构
    - 创建 `backend/internal/service/inventory_reservation_service.go`
    - 实现 GetReservationInfo 和 GetReservationInfoBatch 方法
    - 实现待生产数量计算逻辑
    - _Requirements: 1.1, 1.2, 1.3, 1.4_
  
  - [x] 3.2 编写属性测试：库存信息计算正确性
    - **Property 1: 库存信息计算正确性**
    - **Validates: Requirements 1.1, 1.2, 1.3, 1.4, 1.5**
  
  - [x] 3.3 实现交期优先级排序逻辑
    - 实现 sortItemsByDeliveryPriority 内部方法
    - 处理空交期排在最后的逻辑
    - _Requirements: 2.1, 2.2, 2.3_
  
  - [x] 3.4 编写属性测试：交期优先级排序
    - **Property 2: 交期优先级排序**
    - **Validates: Requirements 2.1, 2.2, 2.3**

- [x] 4. Checkpoint - 确保核心逻辑测试通过
  - 运行所有测试，确保通过
  - 如有问题请询问用户

- [x] 5. 实现库存分配核心算法
  - [x] 5.1 实现 allocateInventory 内部方法
    - 按交期优先级分配库存
    - 确保分配数量不超过可用库存
    - _Requirements: 2.4, 3.2, 3.3_
  
  - [x] 5.2 编写属性测试：占用不超过可用库存
    - **Property 3: 占用不超过可用库存（不变量）**
    - **Validates: Requirements 2.4, 7.3**
  
  - [x] 5.3 编写属性测试：库存分配数量正确性
    - **Property 4: 库存分配数量正确性**
    - **Validates: Requirements 3.1, 3.2, 3.3**

- [x] 6. 实现订单创建时的库存占用
  - [x] 6.1 实现 ReserveOnOrderCreate 方法
    - 检查可用库存
    - 按交期优先级分配
    - 处理优先级抢占（新订单交期更早时重新分配）
    - _Requirements: 3.1, 3.2, 3.3, 3.4_
  
  - [x] 6.2 编写属性测试：优先级抢占正确性
    - **Property 5: 优先级抢占正确性**
    - **Validates: Requirements 3.4**

- [x] 7. 实现入库时的库存分配
  - [x] 7.1 实现 ReserveOnInbound 方法
    - 检查等待库存的订单
    - 按交期优先级分配新入库库存
    - 排除预分配箱码
    - _Requirements: 4.1, 4.2, 4.3, 4.4_
  
  - [x] 7.2 编写属性测试：入库触发分配
    - **Property 6: 入库触发分配**
    - **Validates: Requirements 4.1, 4.2, 4.3, 4.4**

- [x] 8. 实现库存释放和重新分配
  - [x] 8.1 实现 ReleaseOnOrderCancel 方法
    - 释放订单所有明细的占用
    - 重新分配给其他等待的订单
    - _Requirements: 5.1, 5.2, 5.3_
  
  - [x] 8.2 实现 RecalculateOnQuantityChange 方法
    - 处理数量增加（尝试占用更多）
    - 处理数量减少（释放多余占用）
    - 校验修改后数量不小于已出库数量
    - _Requirements: 6.1, 6.2, 6.3, 6.4_
  
  - [x] 8.3 编写属性测试：释放后重新分配
    - **Property 7: 释放后重新分配**
    - **Validates: Requirements 5.1, 5.2, 5.3, 6.2, 6.3**
  
  - [x] 8.4 编写属性测试：数量修改正确性
    - **Property 8: 数量修改正确性**
    - **Validates: Requirements 6.1, 6.2, 6.4**

- [x] 9. Checkpoint - 确保服务层测试通过
  - 运行所有测试，确保通过
  - 如有问题请询问用户

- [x] 10. 集成到现有系统
  - [x] 10.1 修改 SalesOrderService
    - 在 Create 方法中调用 ReserveOnOrderCreate
    - 在 Update 方法中调用 RecalculateOnQuantityChange
    - 在 CancelOrder 方法中调用 ReleaseOnOrderCancel
    - 修改 GetByID 返回库存占用信息
    - _Requirements: 3.1, 5.1, 6.1, 8.1, 8.2, 8.3, 8.4, 8.5_
  
  - [x] 10.2 修改 InboundOrderService
    - 在箱码上架时调用 ReserveOnInbound
    - 排除预分配箱码
    - _Requirements: 4.1, 4.2, 4.3, 4.4_

- [x] 11. 实现前端展示
  - [x] 11.1 修改销售订单详情 API 响应
    - 在 SalesOrderItemResponse 中添加库存占用字段
    - 返回 reservedQuantity, availableStock, pendingProduction
    - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5_
  
  - [x] 11.2 修改前端销售订单详情页
    - 在 `frontend-pc/src/views/sales-order/detail.vue` 中添加列
    - 显示占用库存、实际库存、待生产数量
    - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5_

- [x] 12. Final Checkpoint - 确保所有测试通过
  - 运行所有测试，确保通过
  - 如有问题请询问用户

## Notes

- 所有任务均为必需任务，包括属性测试
- 每个任务都引用了具体的需求条款以确保可追溯性
- 属性测试使用 gopter 库，每个测试运行至少100次迭代
- 并发控制使用数据库事务和 SELECT FOR UPDATE
