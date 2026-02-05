-- ============================================
-- 添加出库单类型和自动生成标记字段
-- 用于支持预分配直发功能
-- ============================================

-- 出库单表添加 type 字段
ALTER TABLE `outbound_orders` ADD COLUMN `type` VARCHAR(20) NOT NULL DEFAULT 'normal' COMMENT '出库类型：normal/direct_ship' AFTER `sales_order_id`;

-- 出库单表添加 auto_generated 字段
ALTER TABLE `outbound_orders` ADD COLUMN `auto_generated` TINYINT NOT NULL DEFAULT 0 COMMENT '是否自动生成：1是 0否' AFTER `order_date`;

-- 添加类型索引
ALTER TABLE `outbound_orders` ADD INDEX `idx_type` (`type`);
