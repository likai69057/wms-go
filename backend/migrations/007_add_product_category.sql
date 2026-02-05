-- ============================================
-- 添加成品类别表和成品表类别字段
-- ============================================

-- 成品类别表
CREATE TABLE `product_categories` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `name` VARCHAR(50) NOT NULL COMMENT '类别名称',
    `sort` INT NOT NULL DEFAULT 0 COMMENT '排序',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at` DATETIME DEFAULT NULL COMMENT '删除时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_name_deleted` (`name`, `deleted_at`),
    KEY `idx_sort` (`sort`),
    KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='成品类别表';

-- 成品表添加类别字段
ALTER TABLE `products` ADD COLUMN `category_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '类别ID' AFTER `code`;
ALTER TABLE `products` ADD KEY `idx_category_id` (`category_id`);
