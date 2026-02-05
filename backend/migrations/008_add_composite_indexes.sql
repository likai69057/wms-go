-- ============================================
-- 添加复合索引优化查询性能
-- ============================================
-- 问题：列表查询同时使用 deleted_at IS NULL 和 status 条件，
-- 单独的索引效率不高，需要复合索引

-- 用户表：优化按状态查询
ALTER TABLE `users` ADD INDEX `idx_deleted_status` (`deleted_at`, `status`);

-- 仓库表：优化按状态查询
ALTER TABLE `warehouses` ADD INDEX `idx_deleted_status` (`deleted_at`, `status`);

-- 库位表：优化按仓库和状态查询
ALTER TABLE `locations` ADD INDEX `idx_deleted_status` (`deleted_at`, `status`);
ALTER TABLE `locations` ADD INDEX `idx_deleted_warehouse_status` (`deleted_at`, `warehouse_id`, `status`);

-- 成品表：优化按状态查询
ALTER TABLE `products` ADD INDEX `idx_deleted_status` (`deleted_at`, `status`);

-- 客户表：优化查询
ALTER TABLE `customers` ADD INDEX `idx_deleted_at_id` (`deleted_at`, `id`);

-- 销售订单表：优化按状态和日期查询
ALTER TABLE `sales_orders` ADD INDEX `idx_deleted_status_date` (`deleted_at`, `status`, `order_date`);

-- 入库单表：优化按状态和日期查询
ALTER TABLE `inbound_orders` ADD INDEX `idx_deleted_status_date` (`deleted_at`, `status`, `order_date`);

-- 出库单表：优化按状态和日期查询
ALTER TABLE `outbound_orders` ADD INDEX `idx_deleted_status_date` (`deleted_at`, `status`, `order_date`);

-- 箱码表：优化按状态和库位查询
ALTER TABLE `box_codes` ADD INDEX `idx_deleted_status_location` (`deleted_at`, `status`, `location_id`);
