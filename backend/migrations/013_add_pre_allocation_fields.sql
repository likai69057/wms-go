-- ============================================
-- 013: 添加预分配直发字段到箱码表
-- 用于支持预分配直发功能 (Requirements: 6.3.3)
-- ============================================

-- 添加预分配相关字段到 box_codes 表
ALTER TABLE `box_codes`
    ADD COLUMN `is_pre_allocated` TINYINT NOT NULL DEFAULT 0 COMMENT '是否预分配：1是 0否' AFTER `inbound_mode`,
    ADD COLUMN `sales_order_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '预分配销售订单ID' AFTER `is_pre_allocated`,
    ADD COLUMN `sales_order_item_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '预分配销售订单明细ID' AFTER `sales_order_id`;

-- 添加索引以支持预分配箱码查询
ALTER TABLE `box_codes`
    ADD INDEX `idx_is_pre_allocated` (`is_pre_allocated`),
    ADD INDEX `idx_sales_order_id` (`sales_order_id`),
    ADD INDEX `idx_sales_order_item_id` (`sales_order_item_id`);

-- 添加复合索引用于查询特定销售订单的预分配箱码
ALTER TABLE `box_codes`
    ADD INDEX `idx_pre_allocation` (`is_pre_allocated`, `sales_order_id`, `status`);
