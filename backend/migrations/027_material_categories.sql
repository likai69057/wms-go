-- ============================================
-- 物料类别管理模块
-- 创建物料类别表，用于管理物料的多级树形分类体系
-- Requirements: 1.1, 1.4
-- ============================================

-- 物料类别表
CREATE TABLE IF NOT EXISTS `material_categories` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `code` VARCHAR(50) NOT NULL COMMENT '类别编码',
    `name` VARCHAR(100) NOT NULL COMMENT '类别名称',
    `parent_id` BIGINT UNSIGNED NULL COMMENT '父级类别ID',
    `level` INT NOT NULL DEFAULT 1 COMMENT '层级深度',
    `path` VARCHAR(500) NOT NULL COMMENT '路径（如 /1/3/7/）',
    `sort_order` INT NOT NULL DEFAULT 0 COMMENT '排序序号',
    `status` ENUM('enabled', 'disabled') NOT NULL DEFAULT 'enabled' COMMENT '状态',
    `remark` VARCHAR(500) NULL COMMENT '备注',
    `config` JSON NULL COMMENT '类别专属配置',
    `created_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at` DATETIME NULL COMMENT '删除时间',
    PRIMARY KEY (`id`),
    UNIQUE INDEX `uk_code_deleted` (`code`, `deleted_at`),
    INDEX `idx_parent_id` (`parent_id`),
    INDEX `idx_path` (`path`),
    INDEX `idx_status` (`status`),
    INDEX `idx_sort_order` (`sort_order`),
    INDEX `idx_deleted_at` (`deleted_at`),
    CONSTRAINT `fk_material_category_parent` FOREIGN KEY (`parent_id`) 
        REFERENCES `material_categories`(`id`) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='物料类别表';
