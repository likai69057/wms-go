-- ============================================
-- 修复软删除唯一索引问题
-- 将唯一索引改为包含 deleted_at 字段
-- MySQL 允许唯一索引中有多个 NULL 值，因此：
-- - 未删除记录 (deleted_at = NULL) 之间仍保持唯一性
-- - 已删除记录 (deleted_at != NULL) 不会与新记录冲突
-- ============================================

-- 用户表：修改 username 唯一索引
ALTER TABLE `users` DROP INDEX `uk_username`;
ALTER TABLE `users` ADD UNIQUE KEY `uk_username_deleted` (`username`, `deleted_at`);

-- 角色表：修改 name 唯一索引
ALTER TABLE `roles` DROP INDEX `uk_name`;
ALTER TABLE `roles` ADD UNIQUE KEY `uk_name_deleted` (`name`, `deleted_at`);

-- 成品表：修改 code 唯一索引
ALTER TABLE `products` DROP INDEX `uk_code`;
ALTER TABLE `products` ADD UNIQUE KEY `uk_code_deleted` (`code`, `deleted_at`);

-- 仓库表：修改 code 唯一索引
ALTER TABLE `warehouses` DROP INDEX `uk_code`;
ALTER TABLE `warehouses` ADD UNIQUE KEY `uk_code_deleted` (`code`, `deleted_at`);

-- 库位表：修改 warehouse_id + code 唯一索引
ALTER TABLE `locations` DROP INDEX `uk_warehouse_code`;
ALTER TABLE `locations` ADD UNIQUE KEY `uk_warehouse_code_deleted` (`warehouse_id`, `code`, `deleted_at`);

-- 客户表：修改 code 唯一索引
ALTER TABLE `customers` DROP INDEX `uk_code`;
ALTER TABLE `customers` ADD UNIQUE KEY `uk_code_deleted` (`code`, `deleted_at`);

-- 销售订单表：修改 order_no 唯一索引
ALTER TABLE `sales_orders` DROP INDEX `uk_order_no`;
ALTER TABLE `sales_orders` ADD UNIQUE KEY `uk_order_no_deleted` (`order_no`, `deleted_at`);

-- 入库单表：修改 order_no 唯一索引
ALTER TABLE `inbound_orders` DROP INDEX `uk_order_no`;
ALTER TABLE `inbound_orders` ADD UNIQUE KEY `uk_order_no_deleted` (`order_no`, `deleted_at`);

-- 出库单表：修改 order_no 唯一索引
ALTER TABLE `outbound_orders` DROP INDEX `uk_order_no`;
ALTER TABLE `outbound_orders` ADD UNIQUE KEY `uk_order_no_deleted` (`order_no`, `deleted_at`);

-- 箱码表：修改 code 唯一索引
ALTER TABLE `box_codes` DROP INDEX `uk_code`;
ALTER TABLE `box_codes` ADD UNIQUE KEY `uk_code_deleted` (`code`, `deleted_at`);

-- 盘点单表：修改 check_no 唯一索引
ALTER TABLE `inventory_checks` DROP INDEX `uk_check_no`;
ALTER TABLE `inventory_checks` ADD UNIQUE KEY `uk_check_no_deleted` (`check_no`, `deleted_at`);

-- 调拨单表：修改 order_no 唯一索引
ALTER TABLE `transfer_orders` DROP INDEX `uk_order_no`;
ALTER TABLE `transfer_orders` ADD UNIQUE KEY `uk_order_no_deleted` (`order_no`, `deleted_at`);

-- 报损单表：修改 order_no 唯一索引
ALTER TABLE `scrap_orders` DROP INDEX `uk_order_no`;
ALTER TABLE `scrap_orders` ADD UNIQUE KEY `uk_order_no_deleted` (`order_no`, `deleted_at`);

-- 库存调整单表：修改 adjustment_no 唯一索引
ALTER TABLE `stock_adjustments` DROP INDEX `uk_adjustment_no`;
ALTER TABLE `stock_adjustments` ADD UNIQUE KEY `uk_adjustment_no_deleted` (`adjustment_no`, `deleted_at`);

-- 异常单表：修改 exception_no 唯一索引
ALTER TABLE `exceptions` DROP INDEX `uk_exception_no`;
ALTER TABLE `exceptions` ADD UNIQUE KEY `uk_exception_no_deleted` (`exception_no`, `deleted_at`);
