-- 修复报损单表字段
-- 添加缺失的字段以匹配模型定义

-- ============================================
-- 修复 scrap_orders 表
-- ============================================

-- 添加 total_qty 字段（如果不存在）
SET @exist := (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'scrap_orders' AND COLUMN_NAME = 'total_qty');
SET @sql := IF(@exist = 0, 'ALTER TABLE `scrap_orders` ADD COLUMN `total_qty` INT NOT NULL DEFAULT 0 COMMENT ''总数量'' AFTER `status`', 'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加 remark 字段（如果不存在）
SET @exist := (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'scrap_orders' AND COLUMN_NAME = 'remark');
SET @sql := IF(@exist = 0, 'ALTER TABLE `scrap_orders` ADD COLUMN `remark` VARCHAR(500) DEFAULT NULL COMMENT ''备注'' AFTER `total_qty`', 'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加 operator_name 字段（如果不存在）
SET @exist := (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'scrap_orders' AND COLUMN_NAME = 'operator_name');
SET @sql := IF(@exist = 0, 'ALTER TABLE `scrap_orders` ADD COLUMN `operator_name` VARCHAR(50) DEFAULT NULL COMMENT ''操作人姓名'' AFTER `operator_id`', 'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加 confirmed_at 字段（如果不存在）
SET @exist := (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'scrap_orders' AND COLUMN_NAME = 'confirmed_at');
SET @sql := IF(@exist = 0, 'ALTER TABLE `scrap_orders` ADD COLUMN `confirmed_at` DATETIME DEFAULT NULL COMMENT ''确认时间'' AFTER `operator_name`', 'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加 created_by 字段（如果不存在）
SET @exist := (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'scrap_orders' AND COLUMN_NAME = 'created_by');
SET @sql := IF(@exist = 0, 'ALTER TABLE `scrap_orders` ADD COLUMN `created_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT ''创建人ID'' AFTER `confirmed_at`', 'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加 updated_by 字段（如果不存在）
SET @exist := (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'scrap_orders' AND COLUMN_NAME = 'updated_by');
SET @sql := IF(@exist = 0, 'ALTER TABLE `scrap_orders` ADD COLUMN `updated_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT ''更新人ID'' AFTER `created_at`', 'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- ============================================
-- 修复 scrap_order_items 表
-- ============================================

-- 添加 product_code 字段（如果不存在）
SET @exist := (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'scrap_order_items' AND COLUMN_NAME = 'product_code');
SET @sql := IF(@exist = 0, 'ALTER TABLE `scrap_order_items` ADD COLUMN `product_code` VARCHAR(50) DEFAULT NULL COMMENT ''成品编码'' AFTER `product_id`', 'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加 product_name 字段（如果不存在）
SET @exist := (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'scrap_order_items' AND COLUMN_NAME = 'product_name');
SET @sql := IF(@exist = 0, 'ALTER TABLE `scrap_order_items` ADD COLUMN `product_name` VARCHAR(100) DEFAULT NULL COMMENT ''成品名称'' AFTER `product_code`', 'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加 batch_no 字段（如果不存在）
SET @exist := (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'scrap_order_items' AND COLUMN_NAME = 'batch_no');
SET @sql := IF(@exist = 0, 'ALTER TABLE `scrap_order_items` ADD COLUMN `batch_no` VARCHAR(50) DEFAULT NULL COMMENT ''批次号'' AFTER `product_name`', 'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加 reason_detail 字段（如果不存在）
SET @exist := (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'scrap_order_items' AND COLUMN_NAME = 'reason_detail');
SET @sql := IF(@exist = 0, 'ALTER TABLE `scrap_order_items` ADD COLUMN `reason_detail` VARCHAR(500) DEFAULT NULL COMMENT ''报损原因详情'' AFTER `reason`', 'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加 location_id 字段（如果不存在）
SET @exist := (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'scrap_order_items' AND COLUMN_NAME = 'location_id');
SET @sql := IF(@exist = 0, 'ALTER TABLE `scrap_order_items` ADD COLUMN `location_id` BIGINT UNSIGNED DEFAULT NULL COMMENT ''库位ID'' AFTER `reason_detail`', 'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加 location_name 字段（如果不存在）
SET @exist := (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'scrap_order_items' AND COLUMN_NAME = 'location_name');
SET @sql := IF(@exist = 0, 'ALTER TABLE `scrap_order_items` ADD COLUMN `location_name` VARCHAR(100) DEFAULT NULL COMMENT ''库位名称'' AFTER `location_id`', 'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加 created_by 字段（如果不存在）
SET @exist := (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'scrap_order_items' AND COLUMN_NAME = 'created_by');
SET @sql := IF(@exist = 0, 'ALTER TABLE `scrap_order_items` ADD COLUMN `created_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT ''创建人ID'' AFTER `location_name`', 'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加 updated_by 字段（如果不存在）
SET @exist := (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'scrap_order_items' AND COLUMN_NAME = 'updated_by');
SET @sql := IF(@exist = 0, 'ALTER TABLE `scrap_order_items` ADD COLUMN `updated_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT ''更新人ID'' AFTER `created_by`', 'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加 updated_at 字段（如果不存在）
SET @exist := (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'scrap_order_items' AND COLUMN_NAME = 'updated_at');
SET @sql := IF(@exist = 0, 'ALTER TABLE `scrap_order_items` ADD COLUMN `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT ''更新时间'' AFTER `updated_by`', 'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加 deleted_at 字段（如果不存在）
SET @exist := (SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'scrap_order_items' AND COLUMN_NAME = 'deleted_at');
SET @sql := IF(@exist = 0, 'ALTER TABLE `scrap_order_items` ADD COLUMN `deleted_at` DATETIME DEFAULT NULL COMMENT ''删除时间'' AFTER `updated_at`', 'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- 添加 deleted_at 索引（如果不存在）
SET @exist := (SELECT COUNT(*) FROM INFORMATION_SCHEMA.STATISTICS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'scrap_order_items' AND INDEX_NAME = 'idx_deleted_at');
SET @sql := IF(@exist = 0, 'ALTER TABLE `scrap_order_items` ADD INDEX `idx_deleted_at` (`deleted_at`)', 'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
