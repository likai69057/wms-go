-- ============================================
-- 纸质管理模块
-- 创建纸质表，作为物料类别和物料之间的中间层
-- 用于统一管理同一纸质的基本属性
-- Requirements: 4.1
-- ============================================

-- 纸质表
CREATE TABLE IF NOT EXISTS `paper_types` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `code` VARCHAR(50) NOT NULL COMMENT '纸质编码',
    `name` VARCHAR(200) NOT NULL COMMENT '纸质名称',
    `category_id` BIGINT UNSIGNED NOT NULL COMMENT '所属类别ID',
    `grammage` DECIMAL(10,2) NOT NULL COMMENT '克重(g/m²)',
    `brand` VARCHAR(100) NULL COMMENT '品牌',
    `origin` VARCHAR(100) NULL COMMENT '产地',
    `status` ENUM('enabled', 'disabled') NOT NULL DEFAULT 'enabled' COMMENT '状态',
    `remark` VARCHAR(500) NULL COMMENT '备注',
    `created_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新人',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at` DATETIME NULL COMMENT '删除时间',
    PRIMARY KEY (`id`),
    UNIQUE INDEX `uk_code` (`code`),
    UNIQUE INDEX `uk_name` (`name`),
    INDEX `idx_category_id` (`category_id`),
    INDEX `idx_status` (`status`),
    INDEX `idx_deleted_at` (`deleted_at`),
    CONSTRAINT `fk_paper_types_category` FOREIGN KEY (`category_id`) 
        REFERENCES `material_categories`(`id`) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='纸质表';

-- ============================================
-- 修改物料表，添加纸质关联字段
-- Requirements: 4.1
-- ============================================

-- 添加 paper_type_id 外键字段到 materials 表
ALTER TABLE `materials` 
    ADD COLUMN `paper_type_id` BIGINT UNSIGNED NULL COMMENT '关联纸质ID' AFTER `category_id`,
    ADD INDEX `idx_paper_type_id` (`paper_type_id`),
    ADD CONSTRAINT `fk_materials_paper_type` FOREIGN KEY (`paper_type_id`) 
        REFERENCES `paper_types`(`id`) ON DELETE RESTRICT;
