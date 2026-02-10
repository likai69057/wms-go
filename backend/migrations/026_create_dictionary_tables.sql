-- ============================================
-- 数据字典管理模块
-- 创建字典类型表和字典项表，用于管理系统下拉选项配置
-- Requirements: 5.1, 5.2
-- ============================================

-- 字典类型表
CREATE TABLE IF NOT EXISTS `dictionary_types` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `code` VARCHAR(50) NOT NULL COMMENT '类型编码',
    `name` VARCHAR(100) NOT NULL COMMENT '类型名称',
    `description` VARCHAR(500) NULL COMMENT '描述',
    `created_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at` DATETIME NULL COMMENT '删除时间',
    PRIMARY KEY (`id`),
    UNIQUE INDEX `uk_code_deleted` (`code`, `deleted_at`),
    INDEX `idx_code` (`code`),
    INDEX `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='数据字典类型表';

-- 字典项表
CREATE TABLE IF NOT EXISTS `dictionary_items` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `type_id` BIGINT UNSIGNED NOT NULL COMMENT '字典类型ID',
    `type_code` VARCHAR(50) NOT NULL COMMENT '字典类型编码(冗余)',
    `code` VARCHAR(50) NOT NULL COMMENT '字典项编码',
    `name` VARCHAR(100) NOT NULL COMMENT '字典项名称',
    `sort_order` INT NOT NULL DEFAULT 0 COMMENT '排序序号',
    `status` ENUM('enabled', 'disabled') NOT NULL DEFAULT 'enabled' COMMENT '状态',
    `remark` VARCHAR(500) NULL COMMENT '备注',
    `created_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at` DATETIME NULL COMMENT '删除时间',
    PRIMARY KEY (`id`),
    INDEX `idx_type_id` (`type_id`),
    INDEX `idx_type_code` (`type_code`),
    INDEX `idx_status` (`status`),
    INDEX `idx_sort_order` (`sort_order`),
    INDEX `idx_deleted_at` (`deleted_at`),
    UNIQUE INDEX `uk_type_code` (`type_id`, `code`, `deleted_at`),
    CONSTRAINT `fk_dict_item_type` FOREIGN KEY (`type_id`) 
        REFERENCES `dictionary_types`(`id`) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='数据字典项表';

-- ============================================
-- 预设字典类型数据 (Requirement 5.1)
-- ============================================
INSERT INTO `dictionary_types` (`code`, `name`, `description`, `created_by`, `updated_by`) VALUES
('paper_type', '纸张类型', '印刷用纸张的类型分类', 0, 0),
('ink_type', '油墨类型', '印刷用油墨的类型分类', 0, 0),
('auxiliary_type', '辅料类型', '印刷辅料的类型分类', 0, 0),
('supplier_grade', '供应商等级', '供应商评级分类', 0, 0),
('equipment_type', '设备类型', '印刷设备的类型分类', 0, 0),
('process_type', '工序类型', '印刷工序的类型分类', 0, 0);

-- ============================================
-- 预设字典项数据 (Requirement 5.2)
-- ============================================

-- 纸张类型字典项
INSERT INTO `dictionary_items` (`type_id`, `type_code`, `code`, `name`, `sort_order`, `status`, `remark`, `created_by`, `updated_by`)
SELECT id, 'paper_type', 'coated', '铜版纸', 1, 'enabled', '常用印刷纸张，表面光滑', 0, 0 FROM `dictionary_types` WHERE `code` = 'paper_type'
UNION ALL
SELECT id, 'paper_type', 'offset', '胶版纸', 2, 'enabled', '适用于书刊印刷', 0, 0 FROM `dictionary_types` WHERE `code` = 'paper_type'
UNION ALL
SELECT id, 'paper_type', 'cardboard', '白卡纸', 3, 'enabled', '用于包装盒制作', 0, 0 FROM `dictionary_types` WHERE `code` = 'paper_type'
UNION ALL
SELECT id, 'paper_type', 'kraft', '牛皮纸', 4, 'enabled', '高强度包装用纸', 0, 0 FROM `dictionary_types` WHERE `code` = 'paper_type'
UNION ALL
SELECT id, 'paper_type', 'specialty', '特种纸', 5, 'enabled', '特殊用途纸张', 0, 0 FROM `dictionary_types` WHERE `code` = 'paper_type';

-- 油墨类型字典项
INSERT INTO `dictionary_items` (`type_id`, `type_code`, `code`, `name`, `sort_order`, `status`, `remark`, `created_by`, `updated_by`)
SELECT id, 'ink_type', 'offset_ink', '胶印油墨', 1, 'enabled', '适用于胶印机', 0, 0 FROM `dictionary_types` WHERE `code` = 'ink_type'
UNION ALL
SELECT id, 'ink_type', 'uv_ink', 'UV油墨', 2, 'enabled', '紫外线固化油墨', 0, 0 FROM `dictionary_types` WHERE `code` = 'ink_type'
UNION ALL
SELECT id, 'ink_type', 'water_based', '水性油墨', 3, 'enabled', '环保型油墨', 0, 0 FROM `dictionary_types` WHERE `code` = 'ink_type'
UNION ALL
SELECT id, 'ink_type', 'spot_color', '专色油墨', 4, 'enabled', '潘通专色油墨', 0, 0 FROM `dictionary_types` WHERE `code` = 'ink_type';

-- 辅料类型字典项
INSERT INTO `dictionary_items` (`type_id`, `type_code`, `code`, `name`, `sort_order`, `status`, `remark`, `created_by`, `updated_by`)
SELECT id, 'auxiliary_type', 'lamination', '覆膜材料', 1, 'enabled', '亮膜、哑膜、触感膜等', 0, 0 FROM `dictionary_types` WHERE `code` = 'auxiliary_type'
UNION ALL
SELECT id, 'auxiliary_type', 'adhesive', '胶水', 2, 'enabled', '糊盒用胶水', 0, 0 FROM `dictionary_types` WHERE `code` = 'auxiliary_type'
UNION ALL
SELECT id, 'auxiliary_type', 'foil', '烫金箔', 3, 'enabled', '金箔、银箔等', 0, 0 FROM `dictionary_types` WHERE `code` = 'auxiliary_type'
UNION ALL
SELECT id, 'auxiliary_type', 'varnish', '光油', 4, 'enabled', '表面处理光油', 0, 0 FROM `dictionary_types` WHERE `code` = 'auxiliary_type';

-- 供应商等级字典项
INSERT INTO `dictionary_items` (`type_id`, `type_code`, `code`, `name`, `sort_order`, `status`, `remark`, `created_by`, `updated_by`)
SELECT id, 'supplier_grade', 'grade_a', 'A级', 1, 'enabled', '优质供应商', 0, 0 FROM `dictionary_types` WHERE `code` = 'supplier_grade'
UNION ALL
SELECT id, 'supplier_grade', 'grade_b', 'B级', 2, 'enabled', '良好供应商', 0, 0 FROM `dictionary_types` WHERE `code` = 'supplier_grade'
UNION ALL
SELECT id, 'supplier_grade', 'grade_c', 'C级', 3, 'enabled', '合格供应商', 0, 0 FROM `dictionary_types` WHERE `code` = 'supplier_grade'
UNION ALL
SELECT id, 'supplier_grade', 'grade_d', 'D级', 4, 'enabled', '待改进供应商', 0, 0 FROM `dictionary_types` WHERE `code` = 'supplier_grade';

-- 设备类型字典项
INSERT INTO `dictionary_items` (`type_id`, `type_code`, `code`, `name`, `sort_order`, `status`, `remark`, `created_by`, `updated_by`)
SELECT id, 'equipment_type', 'printing_press', '印刷机', 1, 'enabled', '胶印机、数码印刷机等', 0, 0 FROM `dictionary_types` WHERE `code` = 'equipment_type'
UNION ALL
SELECT id, 'equipment_type', 'laminator', '覆膜机', 2, 'enabled', '覆膜设备', 0, 0 FROM `dictionary_types` WHERE `code` = 'equipment_type'
UNION ALL
SELECT id, 'equipment_type', 'die_cutter', '模切机', 3, 'enabled', '模切设备', 0, 0 FROM `dictionary_types` WHERE `code` = 'equipment_type'
UNION ALL
SELECT id, 'equipment_type', 'folder_gluer', '糊盒机', 4, 'enabled', '糊盒设备', 0, 0 FROM `dictionary_types` WHERE `code` = 'equipment_type'
UNION ALL
SELECT id, 'equipment_type', 'foil_stamper', '烫金机', 5, 'enabled', '烫金设备', 0, 0 FROM `dictionary_types` WHERE `code` = 'equipment_type';

-- 工序类型字典项
INSERT INTO `dictionary_items` (`type_id`, `type_code`, `code`, `name`, `sort_order`, `status`, `remark`, `created_by`, `updated_by`)
SELECT id, 'process_type', 'prepress', '印前', 1, 'enabled', '制版、拼版等', 0, 0 FROM `dictionary_types` WHERE `code` = 'process_type'
UNION ALL
SELECT id, 'process_type', 'printing', '印刷', 2, 'enabled', '胶印、数码印刷等', 0, 0 FROM `dictionary_types` WHERE `code` = 'process_type'
UNION ALL
SELECT id, 'process_type', 'finishing', '印后加工', 3, 'enabled', '覆膜、模切、烫金等', 0, 0 FROM `dictionary_types` WHERE `code` = 'process_type'
UNION ALL
SELECT id, 'process_type', 'binding', '装订', 4, 'enabled', '骑马钉、胶装等', 0, 0 FROM `dictionary_types` WHERE `code` = 'process_type'
UNION ALL
SELECT id, 'process_type', 'packing', '包装', 5, 'enabled', '打包、装箱等', 0, 0 FROM `dictionary_types` WHERE `code` = 'process_type';
