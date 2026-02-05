# 实现计划：出库单创建流程重新设计

## 概述

本实现计划将出库单创建流程重新设计分解为可执行的编码任务，支持PC端待出库池+智能合单模式和PDA端扫码驱动出库模式。

## 任务列表

- [x] 1. 数据库表结构变更
  - [x] 1.1 扩展出库单明细表，添加销售订单明细关联字段
    - 在 `outbound_order_items` 表添加 `sales_order_item_id` 字段
    - 添加索引 `idx_sales_order_item_id`
    - _Requirements: 5.1_
  
  - [x] 1.2 创建出库单与销售订单关联表
    - 创建 `outbound_order_sales_orders` 表
    - 包含 `outbound_order_id`, `sales_order_id` 字段
    - 添加唯一索引和外键索引
    - _Requirements: 5.4_
  
  - [x] 1.3 创建扫码会话相关表（可选，用于持久化）
    - 创建 `scan_sessions` 表
    - 创建 `scan_session_items` 表
    - _Requirements: 6.1, 6.2_

- [x] 2. 后端模型层实现
  - [x] 2.1 更新 OutboundOrderItem 模型
    - 添加 `SalesOrderItemID` 字段
    - 更新 GORM 标签
    - _Requirements: 5.1_
  
  - [x] 2.2 创建 OutboundOrderSalesOrder 模型
    - 定义关联表模型
    - 实现 TableName 方法
    - _Requirements: 5.4_
  
  - [x] 2.3 创建扫码会话相关模型
    - 定义 ScanSession 结构体
    - 定义 ScanSessionItem 结构体
    - 定义 ScannedBox 结构体
    - _Requirements: 6.1, 6.2_

- [x] 3. 待出库池服务实现
  - [x] 3.1 创建 PendingOutboundPoolService
    - 实现 GetPoolItems 方法，查询待出库产品明细
    - 实现库存数量计算逻辑
    - 实现库存状态标记逻辑
    - _Requirements: 1.1, 1.2, 1.3_
  
  - [x] 3.2 编写待出库池数据有效性属性测试
    - **Property 1: 待出库池数据有效性**
    - **Validates: Requirements 1.1, 1.5**
  
  - [x] 3.3 实现待出库池排序逻辑
    - 按交货日期升序排序
    - 空日期排在最后
    - _Requirements: 1.4_
  
  - [x] 3.4 编写待出库池排序正确性属性测试
    - **Property 4: 待出库池排序正确性**
    - **Validates: Requirements 1.4**
  
  - [x] 3.5 实现待出库池筛选功能
    - 按客户筛选
    - 按交货日期范围筛选
    - 按产品筛选
    - 按库存状态筛选
    - _Requirements: 2.1, 2.2, 2.3, 2.4_
  
  - [x] 3.6 编写待出库池筛选正确性属性测试
    - **Property 5: 待出库池筛选正确性**
    - **Validates: Requirements 2.1, 2.2, 2.3, 2.4**
  
  - [x] 3.7 实现待出库池分组功能
    - 按客户分组
    - 按交货日期分组
    - 按产品分组
    - _Requirements: 2.5_
  
  - [x] 3.8 实现 GetPoolSummary 方法
    - 统计总产品数、总数量、库存充足/不足数量
    - _Requirements: 1.2_

- [x] 4. 检查点 - 待出库池服务测试
  - 确保所有测试通过，如有问题请询问用户

- [x] 5. 智能合单服务实现
  - [x] 5.1 创建 SmartMergeService
    - 实现 ValidateMergeItems 方法，验证合单数据
    - 实现数量校验逻辑
    - _Requirements: 4.6, 10.4_
  
  - [x] 5.2 实现 GenerateOrders 方法
    - 按客户分组选中的产品
    - 为每个客户创建出库单
    - 创建出库单明细并关联销售订单明细
    - 创建出库单与销售订单关联记录
    - _Requirements: 4.1, 4.2, 4.3, 4.4_
  
  - [x] 5.3 编写智能合单客户分组属性测试
    - **Property 7: 智能合单客户分组正确性**
    - **Validates: Requirements 4.2, 4.3, 8.2, 8.3**
  
  - [x] 5.4 编写出库单明细关联完整性属性测试
    - **Property 8: 出库单明细关联完整性**
    - **Validates: Requirements 4.4, 5.1, 8.4**

- [x] 6. 订单匹配服务实现
  - [x] 6.1 创建 OrderMatchingService
    - 实现 MatchOrdersForProduct 方法
    - 按交货日期优先匹配
    - 交货日期相同时按创建时间FIFO匹配
    - _Requirements: 7.1, 7.2, 7.3_
  
  - [x] 6.2 编写订单匹配优先级属性测试
    - **Property 14: 订单匹配优先级正确性**
    - **Validates: Requirements 7.2, 7.3**

- [x] 7. 扫码会话服务实现
  - [x] 7.1 创建 ScanSessionService
    - 实现 CreateSession 方法
    - 实现会话存储（内存或Redis）
    - _Requirements: 6.1, 6.2_
  
  - [x] 7.2 实现 ScanBox 方法
    - 验证箱码状态（在架、未冻结、良品、未过期）
    - 检查重复扫描
    - 调用订单匹配服务
    - 添加箱码到会话
    - _Requirements: 6.3, 9.1, 9.2, 9.3, 9.4, 9.5_
  
  - [x] 7.3 编写箱码校验正确性属性测试
    - **Property 17: 箱码校验正确性**
    - **Validates: Requirements 9.1, 9.2, 9.3, 9.4**
  
  - [x] 7.4 编写重复扫码幂等性属性测试
    - **Property 18: 重复扫码幂等性**
    - **Validates: Requirements 9.5**
  
  - [x] 7.5 实现 RemoveBox 方法
    - 从会话中移除指定箱码
    - _Requirements: 6.4_
  
  - [x] 7.6 编写扫码会话箱码管理往返属性测试
    - **Property 13: 扫码会话箱码管理往返**
    - **Validates: Requirements 6.3, 6.4**
  
  - [x] 7.7 实现 GenerateOrders 方法
    - 根据已扫描箱码按客户分组
    - 调用智能合单逻辑生成出库单
    - 清空或标记会话完成
    - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5, 8.6_
  
  - [x] 7.8 实现 GetSession 和 CloseSession 方法
    - 获取会话信息
    - 关闭会话
    - _Requirements: 6.5_

- [x] 8. 检查点 - 后端服务测试
  - 确保所有测试通过，如有问题请询问用户

- [x] 9. 出库单服务扩展
  - [x] 9.1 更新 GetByID 方法
    - 返回关联的所有销售订单信息
    - _Requirements: 5.3_
  
  - [x] 9.2 编写出库单详情关联信息完整性属性测试
    - **Property 11: 出库单详情关联信息完整性**
    - **Validates: Requirements 5.3**
  
  - [x] 9.3 更新 Ship 方法
    - 更新所有关联销售订单明细的已出库数量
    - _Requirements: 5.2_
  
  - [x] 9.4 编写出库确认数量更新正确性属性测试
    - **Property 10: 出库确认数量更新正确性**
    - **Validates: Requirements 5.2**

- [x] 10. 后端API接口实现
  - [x] 10.1 创建待出库池API
    - GET /api/v1/pending-outbound-pool
    - GET /api/v1/pending-outbound-pool/summary
    - _Requirements: 1.1, 1.2_
  
  - [x] 10.2 创建智能合单API
    - POST /api/v1/outbound-orders/smart-merge
    - POST /api/v1/outbound-orders/smart-merge/validate
    - _Requirements: 4.1, 4.6_
  
  - [x] 10.3 创建扫码会话API
    - POST /api/v1/pda/scan-sessions
    - GET /api/v1/pda/scan-sessions/:id
    - DELETE /api/v1/pda/scan-sessions/:id
    - _Requirements: 6.1_
  
  - [x] 10.4 创建扫码操作API
    - POST /api/v1/pda/scan-sessions/:id/scan
    - DELETE /api/v1/pda/scan-sessions/:id/boxes/:code
    - _Requirements: 6.3, 6.4_
  
  - [x] 10.5 创建扫码生成出库单API
    - POST /api/v1/pda/scan-sessions/:id/generate
    - _Requirements: 8.1_

- [x] 11. 检查点 - 后端API测试
  - 确保所有API接口正常工作，如有问题请询问用户

- [x] 12. PC端待出库池页面实现
  - [x] 12.1 创建待出库池API服务
    - 在 frontend-pc/src/api/ 创建 pool.ts
    - 定义接口类型和API调用方法
    - _Requirements: 1.1_
  
  - [x] 12.2 创建待出库池主页面
    - 创建 frontend-pc/src/views/outbound/pool/index.vue
    - 实现页面布局和路由配置
    - _Requirements: 1.1_
  
  - [x] 12.3 创建待出库池表格组件
    - 创建 PoolTable.vue
    - 实现数据展示、复选框选择、库存状态标记
    - _Requirements: 1.2, 1.3, 3.1, 3.5_
  
  - [x] 12.4 创建筛选条件组件
    - 创建 PoolFilter.vue
    - 实现客户、日期、产品、库存状态筛选
    - _Requirements: 2.1, 2.2, 2.3, 2.4_
  
  - [x] 12.5 创建汇总统计组件
    - 创建 PoolSummary.vue
    - 显示已选择数量和总出库数量
    - _Requirements: 3.5_
  
  - [x] 12.6 创建合单确认对话框
    - 创建 MergeDialog.vue
    - 显示合单预览和确认
    - _Requirements: 4.5_
  
  - [x] 12.7 实现智能合单功能
    - 调用智能合单API
    - 处理生成结果
    - _Requirements: 4.1, 4.2, 4.3_

- [ ] 13. 检查点 - PC端待出库池测试
  - 确保PC端待出库池功能正常，如有问题请询问用户

- [x] 14. PDA端扫码出库页面实现
  - [x] 14.1 创建扫码会话API服务
    - 在 frontend-pda/src/api/ 创建 scanSession.ts
    - 定义接口类型和API调用方法
    - _Requirements: 6.1_
  
  - [x] 14.2 创建扫码出库主页面
    - 创建 frontend-pda/src/views/scan-outbound/index.vue
    - 实现页面布局和路由配置
    - _Requirements: 6.1_
  
  - [x] 14.3 创建扫码输入组件
    - 创建 ScanInput.vue
    - 实现扫码输入和自动提交
    - _Requirements: 6.3_
  
  - [x] 14.4 创建已扫描列表组件
    - 创建 ScannedList.vue
    - 显示已扫描箱码列表
    - 支持移除箱码
    - _Requirements: 6.3, 6.4_
  
  - [x] 14.5 创建匹配订单展示组件
    - 创建 MatchedOrders.vue
    - 显示匹配到的销售订单信息
    - _Requirements: 7.5_
  
  - [x] 14.6 创建生成结果展示组件
    - 创建 GenerateResult.vue
    - 显示生成的出库单列表
    - _Requirements: 8.5_
  
  - [x] 14.7 实现扫码会话逻辑
    - 创建 useScanSession.ts composable
    - 管理会话状态和扫码流程
    - _Requirements: 6.1, 6.3, 6.4, 8.1_

- [ ] 15. 检查点 - PDA端扫码出库测试
  - 确保PDA端扫码出库功能正常，如有问题请询问用户

- [ ] 16. 集成测试和优化
  - [ ] 16.1 编写端到端集成测试
    - 测试完整的待出库池到出库单生成流程
    - 测试扫码会话完整生命周期
    - _Requirements: 4.1, 8.1_
  
  - [x] 16.2 编写默认出库数量计算属性测试
    - **Property 19: 默认出库数量计算正确性**
    - **Validates: Requirements 10.1**
  
  - [x] 16.3 编写扫码出库数量正确性属性测试
    - **Property 21: 扫码出库数量正确性**
    - **Validates: Requirements 10.5**

- [ ] 17. 最终检查点
  - 确保所有测试通过，如有问题请询问用户

## 备注

- 每个任务都引用了对应的需求编号，确保需求可追溯
- 属性测试使用 gopter 库实现，每个测试至少运行100次迭代
- 检查点任务用于阶段性验证，确保增量开发的正确性
- 所有测试任务均为必需，确保全面的测试覆盖
