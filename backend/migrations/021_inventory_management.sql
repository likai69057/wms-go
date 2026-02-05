-- ============================================
-- 库存管理模块
-- 包含报损单、调拨单、冻结记录、质量变更记录
-- 注意：box_code_traces 表已在 001_init_schema.sql 中创建
-- ============================================

-- 创建报损单表
CREATE TABLE IF NOT EXISTS `scrap_orders` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `order_no` VARCHAR(50) NOT NULL COMMENT '报损单号',
    `status` VARCHAR(20) NOT NULL DEFAULT 'draft' COMMENT '状态(draft/confirmed)',
    `total_qty` INT NOT NULL DEFAULT 0 COMMENT '总数量',
    `remark` VARCHAR(500) NULL COMMENT '备注',
    `operator_id` BIGINT UNSIGNED NOT NULL COMMENT '操作人ID',
    `operator_name` VARCHAR(50) NULL COMMENT '操作人姓名',
    `confirmed_at` DATETIME NULL COMMENT '确认时间',
    `created_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at` DATETIME NULL COMMENT '删除时间',
    PRIMARY KEY (`id`),
    UNIQUE INDEX `idx_order_no` (`order_no`),
    INDEX `idx_status` (`status`),
    INDEX `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='报损单表';

-- 创建报损单明细表
CREATE TABLE IF NOT EXISTS `scrap_order_items` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `scrap_order_id` BIGINT UNSIGNED NOT NULL COMMENT '报损单ID',
    `box_code` VARCHAR(100) NOT NULL COMMENT '箱码',
    `product_id` BIGINT UNSIGNED NOT NULL COMMENT '产品ID',
    `product_code` VARCHAR(50) NULL COMMENT '产品编码',
    `product_name` VARCHAR(100) NULL COMMENT '产品名称',
    `batch_no` VARCHAR(50) NULL COMMENT '批次号',
    `quantity` INT NOT NULL COMMENT '数量',
    `reason` VARCHAR(20) NOT NULL COMMENT '报损原因(damaged/expired/quality/other)',
    `reason_detail` VARCHAR(500) NULL COMMENT '报损原因详情',
    `location_id` BIGINT UNSIGNED NULL COMMENT '库位ID',
    `location_name` VARCHAR(100) NULL COMMENT '库位名称',
    `created_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at` DATETIME NULL COMMENT '删除时间',
    PRIMARY KEY (`id`),
    INDEX `idx_scrap_order_id` (`scrap_order_id`),
    INDEX `idx_box_code` (`box_code`),
    INDEX `idx_deleted_at` (`deleted_at`),
    CONSTRAINT `fk_scrap_item_order` FOREIGN KEY (`scrap_order_id`) 
        REFERENCES `scrap_orders`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='报损单明细表';

-- 创建调拨单表
CREATE TABLE IF NOT EXISTS `transfer_orders` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `order_no` VARCHAR(50) NOT NULL COMMENT '调拨单号',
    `status` VARCHAR(20) NOT NULL DEFAULT 'draft' COMMENT '状态(draft/confirmed)',
    `source_loc_id` BIGINT UNSIGNED NOT NULL COMMENT '源库位ID',
    `source_loc_name` VARCHAR(100) NULL COMMENT '源库位名称',
    `target_loc_id` BIGINT UNSIGNED NOT NULL COMMENT '目标库位ID',
    `target_loc_name` VARCHAR(100) NULL COMMENT '目标库位名称',
    `total_qty` INT NOT NULL DEFAULT 0 COMMENT '总数量',
    `remark` VARCHAR(500) NULL COMMENT '备注',
    `operator_id` BIGINT UNSIGNED NOT NULL COMMENT '操作人ID',
    `operator_name` VARCHAR(50) NULL COMMENT '操作人姓名',
    `confirmed_at` DATETIME NULL COMMENT '确认时间',
    `created_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at` DATETIME NULL COMMENT '删除时间',
    PRIMARY KEY (`id`),
    UNIQUE INDEX `idx_order_no` (`order_no`),
    INDEX `idx_status` (`status`),
    INDEX `idx_source_loc_id` (`source_loc_id`),
    INDEX `idx_target_loc_id` (`target_loc_id`),
    INDEX `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='调拨单表';

-- 创建调拨单明细表
CREATE TABLE IF NOT EXISTS `transfer_order_items` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `transfer_order_id` BIGINT UNSIGNED NOT NULL COMMENT '调拨单ID',
    `box_code` VARCHAR(100) NOT NULL COMMENT '箱码',
    `product_id` BIGINT UNSIGNED NOT NULL COMMENT '产品ID',
    `product_code` VARCHAR(50) NULL COMMENT '产品编码',
    `product_name` VARCHAR(100) NULL COMMENT '产品名称',
    `batch_no` VARCHAR(50) NULL COMMENT '批次号',
    `quantity` INT NOT NULL COMMENT '数量',
    `created_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at` DATETIME NULL COMMENT '删除时间',
    PRIMARY KEY (`id`),
    INDEX `idx_transfer_order_id` (`transfer_order_id`),
    INDEX `idx_box_code` (`box_code`),
    INDEX `idx_deleted_at` (`deleted_at`),
    CONSTRAINT `fk_transfer_item_order` FOREIGN KEY (`transfer_order_id`) 
        REFERENCES `transfer_orders`(`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='调拨单明细表';

-- 创建冻结记录表
CREATE TABLE IF NOT EXISTS `freeze_records` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `box_code` VARCHAR(100) NOT NULL COMMENT '箱码',
    `action` VARCHAR(20) NOT NULL COMMENT '操作类型(freeze/unfreeze)',
    `reason` VARCHAR(500) NULL COMMENT '原因',
    `operator_id` BIGINT UNSIGNED NOT NULL COMMENT '操作人ID',
    `operator_name` VARCHAR(50) NULL COMMENT '操作人姓名',
    `created_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at` DATETIME NULL COMMENT '删除时间',
    PRIMARY KEY (`id`),
    INDEX `idx_box_code` (`box_code`),
    INDEX `idx_action` (`action`),
    INDEX `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='冻结记录表';

-- 创建质量状态变更记录表
CREATE TABLE IF NOT EXISTS `quality_change_records` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `box_code` VARCHAR(100) NOT NULL COMMENT '箱码',
    `old_status` VARCHAR(20) NOT NULL COMMENT '旧状态',
    `new_status` VARCHAR(20) NOT NULL COMMENT '新状态',
    `reason` VARCHAR(500) NULL COMMENT '变更原因',
    `operator_id` BIGINT UNSIGNED NOT NULL COMMENT '操作人ID',
    `operator_name` VARCHAR(50) NULL COMMENT '操作人姓名',
    `created_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at` DATETIME NULL COMMENT '删除时间',
    PRIMARY KEY (`id`),
    INDEX `idx_box_code` (`box_code`),
    INDEX `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='质量状态变更记录表';
