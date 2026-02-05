# 数据库迁移

## 文件说明

- `001_init_schema.sql` - 初始化数据库表结构、视图和索引

## 执行方式

### 方式一：使用 MySQL 命令行

```bash
# 创建数据库
mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS wms DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

# 执行迁移脚本
mysql -u root -p wms < backend/migrations/001_init_schema.sql
```

### 方式二：使用 MySQL Workbench 或其他客户端

1. 连接到 MySQL 服务器
2. 创建数据库 `wms`
3. 选择 `wms` 数据库
4. 打开并执行 `001_init_schema.sql` 文件

## 表结构说明

### 系统管理
- `users` - 用户表
- `roles` - 角色表
- `permissions` - 权限表
- `user_roles` - 用户角色关联表
- `role_permissions` - 角色权限关联表
- `operation_logs` - 操作日志表

### 基础数据
- `products` - 成品表
- `warehouses` - 仓库表
- `locations` - 库位表
- `customers` - 客户表

### 销售订单
- `sales_orders` - 销售订单表
- `sales_order_items` - 销售订单明细表

### 入库管理
- `inbound_orders` - 入库单表
- `inbound_order_items` - 入库单明细表

### 出库管理
- `outbound_orders` - 出库单表
- `outbound_order_items` - 出库单明细表
- `pick_records` - 拣货记录表

### 库存管理
- `box_codes` - 箱码表
- `box_code_traces` - 箱码流转记录表

### 盘点调拨
- `inventory_checks` - 盘点单表
- `inventory_check_items` - 盘点明细表
- `transfer_orders` - 调拨单表
- `transfer_order_items` - 调拨明细表

### 异常报损
- `exceptions` - 异常单表
- `scrap_orders` - 报损单表
- `scrap_order_items` - 报损明细表

### 库存调整
- `stock_adjustments` - 库存调整单表
- `stock_adjustment_items` - 库存调整明细表

### 其他
- `split_records` - 拆箱记录表
- `undo_records` - 操作撤销记录表
- `offline_operations` - 离线操作队列表
- `sequence_numbers` - 序号生成表

## 视图说明

- `v_location_stock` - 库位库存汇总视图
- `v_product_stock` - 成品库存汇总视图
- `v_stock_warning` - 库存预警视图
- `v_expiring_stock` - 临期库存视图

## 默认数据

- 默认管理员账号：`admin`
- 默认密码：`admin123`（需要在应用中使用 bcrypt 重新生成）
- 默认角色：超级管理员、仓库管理员、仓库操作员、销售人员
