-- ============================================
-- 添加 deleted_at 软删除字段
-- ============================================

-- 用户表添加 deleted_at
ALTER TABLE `users` ADD COLUMN `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间' AFTER `updated_at`;
ALTER TABLE `users` ADD INDEX `idx_deleted_at` (`deleted_at`);

-- 角色表添加 deleted_at
ALTER TABLE `roles` ADD COLUMN `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间' AFTER `updated_at`;
ALTER TABLE `roles` ADD INDEX `idx_deleted_at` (`deleted_at`);

-- 成品表添加 deleted_at
ALTER TABLE `products` ADD COLUMN `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间' AFTER `updated_at`;
ALTER TABLE `products` ADD INDEX `idx_deleted_at` (`deleted_at`);

-- 仓库表添加 deleted_at
ALTER TABLE `warehouses` ADD COLUMN `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间' AFTER `updated_at`;
ALTER TABLE `warehouses` ADD INDEX `idx_deleted_at` (`deleted_at`);

-- 库位表添加 deleted_at
ALTER TABLE `locations` ADD COLUMN `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间' AFTER `updated_at`;
ALTER TABLE `locations` ADD INDEX `idx_deleted_at` (`deleted_at`);

-- 客户表添加 deleted_at
ALTER TABLE `customers` ADD COLUMN `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间' AFTER `updated_at`;
ALTER TABLE `customers` ADD INDEX `idx_deleted_at` (`deleted_at`);

-- 销售订单表添加 deleted_at
ALTER TABLE `sales_orders` ADD COLUMN `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间' AFTER `updated_at`;
ALTER TABLE `sales_orders` ADD INDEX `idx_deleted_at` (`deleted_at`);

-- 入库单表添加 deleted_at
ALTER TABLE `inbound_orders` ADD COLUMN `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间' AFTER `updated_at`;
ALTER TABLE `inbound_orders` ADD INDEX `idx_deleted_at` (`deleted_at`);

-- 出库单表添加 deleted_at
ALTER TABLE `outbound_orders` ADD COLUMN `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间' AFTER `updated_at`;
ALTER TABLE `outbound_orders` ADD INDEX `idx_deleted_at` (`deleted_at`);

-- 箱码表添加 deleted_at
ALTER TABLE `box_codes` ADD COLUMN `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间' AFTER `updated_at`;
ALTER TABLE `box_codes` ADD INDEX `idx_deleted_at` (`deleted_at`);

-- 盘点单表添加 deleted_at
ALTER TABLE `inventory_checks` ADD COLUMN `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间' AFTER `updated_at`;
ALTER TABLE `inventory_checks` ADD INDEX `idx_deleted_at` (`deleted_at`);

-- 调拨单表添加 deleted_at
ALTER TABLE `transfer_orders` ADD COLUMN `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间' AFTER `updated_at`;
ALTER TABLE `transfer_orders` ADD INDEX `idx_deleted_at` (`deleted_at`);

-- 报损单表添加 deleted_at
ALTER TABLE `scrap_orders` ADD COLUMN `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间' AFTER `updated_at`;
ALTER TABLE `scrap_orders` ADD INDEX `idx_deleted_at` (`deleted_at`);

-- 库存调整单表添加 deleted_at
ALTER TABLE `stock_adjustments` ADD COLUMN `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间' AFTER `updated_at`;
ALTER TABLE `stock_adjustments` ADD INDEX `idx_deleted_at` (`deleted_at`);
