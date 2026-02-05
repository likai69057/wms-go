# 需求文档

## 简介

重新设计出库单创建流程，支持两种模式：PC端的"待出库池 + 智能合单"模式和PDA端的"扫码驱动出库"模式。解决当前系统一张出库单只能关联一个销售订单、操作效率低、无法跨订单合并出库的问题。

## 术语表

- **Pending_Outbound_Pool**: 待出库池，展示所有销售订单中待出库的产品明细汇总视图
- **Pool_Item**: 待出库池明细项，包含销售订单明细、产品信息、库存状态等
- **Outbound_Order**: 出库单，记录出库操作的单据
- **Outbound_Order_Item**: 出库单明细，记录出库单中的产品及数量
- **Sales_Order**: 销售订单，客户下达的订单
- **Sales_Order_Item**: 销售订单明细，销售订单中的产品明细
- **Box_Code**: 箱码，仓库中产品的最小管理单元
- **Stock_Availability**: 库存可用性，表示产品当前可出库的库存数量
- **Smart_Merge**: 智能合单，系统自动将多个销售订单的产品合并生成出库单
- **Scan_Session**: 扫码会话，PDA端扫码出库的临时会话，记录已扫描的箱码
- **Order_Matching**: 订单匹配，根据产品自动匹配待出库的销售订单

## 需求

### 需求 1：待出库池数据展示

**用户故事：** 作为仓库操作员，我希望能够查看所有待出库的产品明细汇总，以便快速了解哪些产品需要出库以及库存状态。

#### 验收标准

1. WHEN 用户访问待出库池页面 THEN Pending_Outbound_Pool SHALL 展示所有状态为待出库或部分出库的销售订单中的产品明细
2. THE Pending_Outbound_Pool SHALL 显示以下字段：客户名称、客户PO、产品编码、产品名称、订单数量、已出数量、可出数量、库存数量、交货日期
3. WHEN 产品的库存数量小于可出数量 THEN Pending_Outbound_Pool SHALL 标记该产品为库存不足状态
4. THE Pending_Outbound_Pool SHALL 默认按交货日期升序排序，优先显示紧急的产品
5. WHEN 产品的可出数量为零 THEN Pending_Outbound_Pool SHALL 不显示该产品明细

### 需求 2：待出库池筛选与分组

**用户故事：** 作为仓库操作员，我希望能够按不同维度筛选和分组待出库产品，以便快速定位需要处理的产品。

#### 验收标准

1. WHEN 用户选择按客户筛选 THEN Pending_Outbound_Pool SHALL 只显示该客户的待出库产品
2. WHEN 用户选择按交货日期范围筛选 THEN Pending_Outbound_Pool SHALL 只显示交货日期在该范围内的产品
3. WHEN 用户选择按产品筛选 THEN Pending_Outbound_Pool SHALL 只显示该产品的待出库明细
4. WHEN 用户选择按库存状态筛选 THEN Pending_Outbound_Pool SHALL 根据选择显示有库存或库存不足的产品
5. THE Pending_Outbound_Pool SHALL 支持按客户、交货日期、产品进行分组展示

### 需求 3：待出库池批量选择

**用户故事：** 作为仓库操作员，我希望能够批量勾选待出库的产品，以便一次性生成出库单。

#### 验收标准

1. THE Pending_Outbound_Pool SHALL 在每行产品明细前提供复选框供用户勾选
2. WHEN 用户勾选产品明细 THEN Pending_Outbound_Pool SHALL 记录用户选择的产品及其出库数量
3. THE Pending_Outbound_Pool SHALL 提供全选当前页和取消全选功能
4. WHEN 用户勾选库存不足的产品 THEN Pending_Outbound_Pool SHALL 显示警告提示但允许继续选择
5. THE Pending_Outbound_Pool SHALL 实时显示已选择的产品数量和总出库数量

### 需求 4：智能合单生成出库单（PC端）

**用户故事：** 作为仓库操作员，我希望系统能够根据我选择的产品智能生成出库单，以便提高出库效率。

#### 验收标准

1. WHEN 用户点击生成出库单按钮 THEN Smart_Merge SHALL 根据选中的产品生成出库单
2. WHEN 选中的产品来自同一客户的多个销售订单 THEN Smart_Merge SHALL 合并生成一张出库单
3. WHEN 选中的产品来自不同客户 THEN Smart_Merge SHALL 按客户分组生成多张出库单
4. THE Outbound_Order SHALL 记录关联的所有销售订单明细ID
5. WHEN 出库单生成成功 THEN Smart_Merge SHALL 返回生成的出库单列表供用户确认
6. IF 选中的产品数量为零 THEN Smart_Merge SHALL 拒绝生成并提示用户选择产品

### 需求 5：出库单与多销售订单关联

**用户故事：** 作为系统管理员，我希望出库单能够关联多个销售订单，以便支持跨订单合并出库。

#### 验收标准

1. THE Outbound_Order_Item SHALL 记录关联的销售订单明细ID
2. WHEN 出库单确认出库 THEN Outbound_Order SHALL 更新所有关联销售订单明细的已出库数量
3. WHEN 查看出库单详情 THEN Outbound_Order SHALL 显示关联的所有销售订单信息
4. THE Outbound_Order SHALL 支持关联来自同一客户的多个销售订单

### 需求 6：PDA扫码会话管理

**用户故事：** 作为PDA操作员，我希望能够开始一个扫码出库会话，以便连续扫描多个箱码后一次性生成出库单。

#### 验收标准

1. WHEN 用户在PDA端选择扫码出库模式 THEN Scan_Session SHALL 创建一个新的扫码会话
2. THE Scan_Session SHALL 记录会话开始时间、操作员ID、已扫描的箱码列表
3. WHEN 用户扫描箱码 THEN Scan_Session SHALL 将箱码添加到当前会话
4. THE Scan_Session SHALL 支持移除已扫描的箱码
5. WHEN 用户退出扫码页面 THEN Scan_Session SHALL 提示用户是否保存当前会话

### 需求 7：PDA扫码自动匹配订单

**用户故事：** 作为PDA操作员，我希望扫描箱码后系统能自动匹配待出库的销售订单，以便无需手动选择订单。

#### 验收标准

1. WHEN 用户扫描箱码 THEN Order_Matching SHALL 根据箱码的产品ID查找待出库的销售订单明细
2. WHEN 存在多个待出库的销售订单明细 THEN Order_Matching SHALL 按交货日期优先匹配最紧急的订单
3. WHEN 交货日期相同 THEN Order_Matching SHALL 按销售订单创建时间先进先出匹配
4. WHEN 箱码产品没有待出库的销售订单 THEN Order_Matching SHALL 提示用户该产品无待出库订单
5. THE Order_Matching SHALL 显示匹配到的销售订单信息供用户确认

### 需求 8：PDA扫码出库单生成

**用户故事：** 作为PDA操作员，我希望扫完所有箱码后能一键生成出库单，以便快速完成出库操作。

#### 验收标准

1. WHEN 用户点击生成出库单按钮 THEN Scan_Session SHALL 根据已扫描的箱码生成出库单
2. WHEN 已扫描的箱码来自同一客户的多个订单 THEN Scan_Session SHALL 合并生成一张出库单
3. WHEN 已扫描的箱码来自不同客户 THEN Scan_Session SHALL 按客户分组生成多张出库单
4. THE Outbound_Order SHALL 自动关联匹配到的销售订单明细
5. WHEN 出库单生成成功 THEN Scan_Session SHALL 清空当前会话并显示生成结果
6. IF 扫码会话中没有箱码 THEN Scan_Session SHALL 拒绝生成并提示用户扫描箱码

### 需求 9：扫码出库库存校验

**用户故事：** 作为系统管理员，我希望扫码出库时系统能校验库存状态，以便防止无效出库。

#### 验收标准

1. WHEN 扫描的箱码状态不是在架 THEN Scan_Session SHALL 拒绝添加并提示箱码状态异常
2. WHEN 扫描的箱码已冻结 THEN Scan_Session SHALL 拒绝添加并提示箱码已冻结
3. WHEN 扫描的箱码质量状态不是良品 THEN Scan_Session SHALL 拒绝添加并提示质量异常
4. WHEN 扫描的箱码已过期 THEN Scan_Session SHALL 拒绝添加并提示箱码已过期
5. WHEN 同一箱码重复扫描 THEN Scan_Session SHALL 提示箱码已扫描并忽略重复

### 需求 10：出库数量自动计算

**用户故事：** 作为仓库操作员，我希望系统能自动计算出库数量，以便减少手动输入错误。

#### 验收标准

1. WHEN 在待出库池选择产品 THEN Pending_Outbound_Pool SHALL 默认出库数量为可出数量与库存数量的较小值
2. THE Pending_Outbound_Pool SHALL 允许用户手动修改出库数量
3. WHEN 用户输入的出库数量大于可出数量 THEN Pending_Outbound_Pool SHALL 显示警告但允许继续
4. WHEN 用户输入的出库数量大于库存数量 THEN Pending_Outbound_Pool SHALL 显示错误并阻止选择
5. WHEN PDA扫码出库 THEN Scan_Session SHALL 自动使用箱码的全部数量作为出库数量
