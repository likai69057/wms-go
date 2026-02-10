-- ============================================
-- 物料类别增加类型字段
-- 用于区分不同类型的物料（纸张、油墨、辅料等）
-- 选择物料类别后，根据类型显示对应的属性字段
-- ============================================

-- 给物料类别表增加 category_type 字段
ALTER TABLE `material_categories` 
    ADD COLUMN `category_type` ENUM('paper', 'ink', 'auxiliary', 'packaging', 'other') NULL COMMENT '类别类型' AFTER `name`;

-- 给 category_type 添加索引
CREATE INDEX `idx_category_type` ON `material_categories`(`category_type`);

-- 物料表去掉 material_type 字段（数据迁移后执行）
-- 注意：执行前请确保已将 material_type 的值迁移到对应类别的 category_type
-- ALTER TABLE `materials` DROP COLUMN `material_type`;
