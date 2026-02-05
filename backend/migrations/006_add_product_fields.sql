-- ============================================
-- 成品表添加版本描述和产品说明字段
-- ============================================

ALTER TABLE `products` ADD COLUMN `version` VARCHAR(100) DEFAULT NULL COMMENT '版本描述' AFTER `barcode`;
ALTER TABLE `products` ADD COLUMN `description` TEXT DEFAULT NULL COMMENT '产品说明' AFTER `version`;
