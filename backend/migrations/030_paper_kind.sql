-- ============================================
-- 纸质表增加纸张类型字段
-- 将纸张类型从物料管理移到纸质管理
-- ============================================

-- 给纸质表增加 paper_kind 字段
ALTER TABLE `paper_types` 
    ADD COLUMN `paper_kind` ENUM('coated', 'whiteboard', 'kraft', 'corrugated', 'offset', 'newsprint', 'other') NOT NULL DEFAULT 'other' COMMENT '纸张类型' AFTER `category_id`;

-- 给 paper_kind 添加索引
CREATE INDEX `idx_paper_kind` ON `paper_types`(`paper_kind`);
