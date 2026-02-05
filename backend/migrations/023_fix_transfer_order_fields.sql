-- Migration: 023_fix_transfer_order_fields.sql
-- Description: Fix transfer_orders table to match model definition
-- Date: 2026-02-05

-- 1. Add missing columns to transfer_orders table
ALTER TABLE `transfer_orders` 
    ADD COLUMN `source_loc_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '源库位ID' AFTER `status`,
    ADD COLUMN `source_loc_name` VARCHAR(100) DEFAULT '' COMMENT '源库位名称' AFTER `source_loc_id`,
    ADD COLUMN `target_loc_id` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '目标库位ID' AFTER `source_loc_name`,
    ADD COLUMN `target_loc_name` VARCHAR(100) DEFAULT '' COMMENT '目标库位名称' AFTER `target_loc_id`,
    ADD COLUMN `total_qty` INT NOT NULL DEFAULT 0 COMMENT '总数量' AFTER `target_loc_name`,
    ADD COLUMN `remark` VARCHAR(500) DEFAULT '' COMMENT '备注' AFTER `total_qty`,
    ADD COLUMN `operator_name` VARCHAR(50) DEFAULT '' COMMENT '操作人名称' AFTER `operator_id`,
    ADD COLUMN `confirmed_at` DATETIME DEFAULT NULL COMMENT '确认时间' AFTER `operator_name`;

-- 2. Fix order_date to have default value
ALTER TABLE `transfer_orders` 
    MODIFY COLUMN `order_date` DATE DEFAULT NULL COMMENT '调拨日期';

-- 3. Migrate data from old columns to new columns
UPDATE `transfer_orders` SET 
    `source_loc_id` = COALESCE(`from_location_id`, 0),
    `target_loc_id` = COALESCE(`to_location_id`, 0)
WHERE `source_loc_id` = 0 OR `target_loc_id` = 0;

-- 4. Add missing columns to transfer_order_items table
ALTER TABLE `transfer_order_items`
    ADD COLUMN `product_code` VARCHAR(50) DEFAULT '' COMMENT '产品编码' AFTER `product_id`,
    ADD COLUMN `product_name` VARCHAR(100) DEFAULT '' COMMENT '产品名称' AFTER `product_code`,
    ADD COLUMN `batch_no` VARCHAR(50) DEFAULT '' COMMENT '批次号' AFTER `product_name`,
    ADD COLUMN `updated_by` BIGINT UNSIGNED DEFAULT 0 COMMENT '更新人ID' AFTER `created_by`,
    ADD COLUMN `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间' AFTER `updated_by`,
    ADD COLUMN `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间' AFTER `updated_at`;

-- 5. Add index for deleted_at on transfer_order_items
ALTER TABLE `transfer_order_items` ADD INDEX `idx_deleted_at` (`deleted_at`);

-- 6. Add indexes for new columns
ALTER TABLE `transfer_orders` 
    ADD INDEX `idx_source_loc_id` (`source_loc_id`),
    ADD INDEX `idx_target_loc_id` (`target_loc_id`);
