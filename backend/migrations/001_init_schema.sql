-- ============================================
-- 成品仓储管理系统 (WMS) 数据库初始化脚本
-- ============================================

-- 设置字符集
SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ============================================
-- 1. 系统管理相关表
-- ============================================

-- 用户表
DROP TABLE IF EXISTS `users`;
CREATE TABLE `users` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `username` VARCHAR(50) NOT NULL COMMENT '用户名',
    `password` VARCHAR(255) NOT NULL COMMENT '密码（加密）',
    `name` VARCHAR(50) NOT NULL COMMENT '姓名',
    `phone` VARCHAR(20) DEFAULT NULL COMMENT '手机号',
    `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1启用 0禁用',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_username` (`username`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

-- 角色表
DROP TABLE IF EXISTS `roles`;
CREATE TABLE `roles` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `name` VARCHAR(50) NOT NULL COMMENT '角色名称',
    `description` VARCHAR(200) DEFAULT NULL COMMENT '描述',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_name` (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='角色表';

-- 权限表
DROP TABLE IF EXISTS `permissions`;
CREATE TABLE `permissions` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `code` VARCHAR(100) NOT NULL COMMENT '权限编码',
    `name` VARCHAR(100) NOT NULL COMMENT '权限名称',
    `type` VARCHAR(20) NOT NULL COMMENT '类型：menu/button',
    `parent_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '父权限ID',
    `path` VARCHAR(200) DEFAULT NULL COMMENT '路由路径',
    `icon` VARCHAR(50) DEFAULT NULL COMMENT '图标',
    `sort` INT NOT NULL DEFAULT 0 COMMENT '排序',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_code` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='权限表';

-- 用户角色关联表
DROP TABLE IF EXISTS `user_roles`;
CREATE TABLE `user_roles` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
    `role_id` BIGINT UNSIGNED NOT NULL COMMENT '角色ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_user_role` (`user_id`, `role_id`),
    KEY `idx_user_id` (`user_id`),
    KEY `idx_role_id` (`role_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户角色关联表';

-- 角色权限关联表
DROP TABLE IF EXISTS `role_permissions`;
CREATE TABLE `role_permissions` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `role_id` BIGINT UNSIGNED NOT NULL COMMENT '角色ID',
    `permission_id` BIGINT UNSIGNED NOT NULL COMMENT '权限ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_role_permission` (`role_id`, `permission_id`),
    KEY `idx_role_id` (`role_id`),
    KEY `idx_permission_id` (`permission_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='角色权限关联表';

-- 操作日志表
DROP TABLE IF EXISTS `operation_logs`;
CREATE TABLE `operation_logs` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `user_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '操作人ID',
    `username` VARCHAR(50) DEFAULT NULL COMMENT '操作人用户名',
    `operation_type` VARCHAR(50) NOT NULL COMMENT '操作类型',
    `operation_content` TEXT COMMENT '操作内容',
    `ip_address` VARCHAR(50) DEFAULT NULL COMMENT 'IP地址',
    `user_agent` VARCHAR(500) DEFAULT NULL COMMENT '用户代理',
    `request_url` VARCHAR(500) DEFAULT NULL COMMENT '请求URL',
    `request_method` VARCHAR(10) DEFAULT NULL COMMENT '请求方法',
    `request_params` TEXT COMMENT '请求参数',
    `response_code` INT DEFAULT NULL COMMENT '响应码',
    `duration` INT DEFAULT NULL COMMENT '耗时(ms)',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '操作时间',
    PRIMARY KEY (`id`),
    KEY `idx_user_id` (`user_id`),
    KEY `idx_operation_type` (`operation_type`),
    KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='操作日志表';

-- ============================================
-- 2. 基础数据相关表
-- ============================================

-- 成品表
DROP TABLE IF EXISTS `products`;
CREATE TABLE `products` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `code` VARCHAR(50) NOT NULL COMMENT '成品编码',
    `name` VARCHAR(100) NOT NULL COMMENT '成品名称',
    `spec` VARCHAR(100) DEFAULT NULL COMMENT '规格',
    `unit` VARCHAR(20) NOT NULL COMMENT '单位',
    `barcode` VARCHAR(50) DEFAULT NULL COMMENT '条码',
    `shelf_life_days` INT DEFAULT NULL COMMENT '保质期天数',
    `warning_days` INT DEFAULT NULL COMMENT '临期预警天数',
    `min_stock` INT DEFAULT NULL COMMENT '安全库存下限',
    `max_stock` INT DEFAULT NULL COMMENT '安全库存上限',
    `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1启用 0禁用',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_code` (`code`),
    KEY `idx_name` (`name`),
    KEY `idx_barcode` (`barcode`),
    KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='成品表';

-- 仓库表
DROP TABLE IF EXISTS `warehouses`;
CREATE TABLE `warehouses` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `code` VARCHAR(50) NOT NULL COMMENT '仓库编码',
    `name` VARCHAR(100) NOT NULL COMMENT '仓库名称',
    `address` VARCHAR(200) DEFAULT NULL COMMENT '地址',
    `manager` VARCHAR(50) DEFAULT NULL COMMENT '负责人',
    `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1启用 0禁用',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_code` (`code`),
    KEY `idx_name` (`name`),
    KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='仓库表';

-- 库位表
DROP TABLE IF EXISTS `locations`;
CREATE TABLE `locations` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `warehouse_id` BIGINT UNSIGNED NOT NULL COMMENT '所属仓库ID',
    `code` VARCHAR(50) NOT NULL COMMENT '库位编码（区域-排-货架-层）',
    `zone` VARCHAR(10) NOT NULL COMMENT '区域',
    `row_num` VARCHAR(10) NOT NULL COMMENT '排号',
    `shelf` VARCHAR(10) NOT NULL COMMENT '货架号',
    `level` VARCHAR(10) NOT NULL COMMENT '层号',
    `barcode` VARCHAR(100) DEFAULT NULL COMMENT '层条码',
    `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1启用 0禁用',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_warehouse_code` (`warehouse_id`, `code`),
    KEY `idx_warehouse_id` (`warehouse_id`),
    KEY `idx_zone` (`zone`),
    KEY `idx_barcode` (`barcode`),
    KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='库位表';

-- 客户表
DROP TABLE IF EXISTS `customers`;
CREATE TABLE `customers` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `code` VARCHAR(50) NOT NULL COMMENT '客户编码',
    `name` VARCHAR(100) NOT NULL COMMENT '客户名称',
    `contact` VARCHAR(50) DEFAULT NULL COMMENT '联系人',
    `phone` VARCHAR(20) DEFAULT NULL COMMENT '电话',
    `address` VARCHAR(200) DEFAULT NULL COMMENT '地址',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_code` (`code`),
    KEY `idx_name` (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='客户表';

-- ============================================
-- 3. 销售订单相关表
-- ============================================

-- 销售订单表
DROP TABLE IF EXISTS `sales_orders`;
CREATE TABLE `sales_orders` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `order_no` VARCHAR(50) NOT NULL COMMENT '订单号',
    `customer_id` BIGINT UNSIGNED NOT NULL COMMENT '客户ID',
    `status` VARCHAR(20) NOT NULL DEFAULT 'pending' COMMENT '状态：pending/partial/completed/cancelled',
    `total_amount` DECIMAL(12,2) DEFAULT 0.00 COMMENT '订单金额',
    `remark` VARCHAR(200) DEFAULT NULL COMMENT '备注',
    `order_date` DATE NOT NULL COMMENT '订单日期',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_order_no` (`order_no`),
    KEY `idx_customer_id` (`customer_id`),
    KEY `idx_status` (`status`),
    KEY `idx_order_date` (`order_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='销售订单表';

-- 销售订单明细表
DROP TABLE IF EXISTS `sales_order_items`;
CREATE TABLE `sales_order_items` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `sales_order_id` BIGINT UNSIGNED NOT NULL COMMENT '销售订单ID',
    `product_id` BIGINT UNSIGNED NOT NULL COMMENT '成品ID',
    `quantity` INT NOT NULL COMMENT '数量',
    `unit_price` DECIMAL(10,2) DEFAULT 0.00 COMMENT '单价',
    `amount` DECIMAL(12,2) DEFAULT 0.00 COMMENT '金额',
    `shipped_quantity` INT NOT NULL DEFAULT 0 COMMENT '已出库数量',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`),
    KEY `idx_sales_order_id` (`sales_order_id`),
    KEY `idx_product_id` (`product_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='销售订单明细表';

-- ============================================
-- 4. 入库相关表
-- ============================================

-- 入库单表
DROP TABLE IF EXISTS `inbound_orders`;
CREATE TABLE `inbound_orders` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `order_no` VARCHAR(50) NOT NULL COMMENT '入库单号',
    `type` VARCHAR(20) NOT NULL DEFAULT 'production' COMMENT '入库类型：production/return',
    `related_order_no` VARCHAR(50) DEFAULT NULL COMMENT '关联单号（退货入库时）',
    `return_reason` VARCHAR(200) DEFAULT NULL COMMENT '退货原因',
    `status` VARCHAR(20) NOT NULL DEFAULT 'draft' COMMENT '状态：draft/confirmed',
    `operator_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '操作人ID',
    `order_date` DATE NOT NULL COMMENT '入库日期',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_order_no` (`order_no`),
    KEY `idx_type` (`type`),
    KEY `idx_status` (`status`),
    KEY `idx_order_date` (`order_date`),
    KEY `idx_related_order_no` (`related_order_no`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='入库单表';

-- 入库单明细表
DROP TABLE IF EXISTS `inbound_order_items`;
CREATE TABLE `inbound_order_items` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `inbound_order_id` BIGINT UNSIGNED NOT NULL COMMENT '入库单ID',
    `product_id` BIGINT UNSIGNED NOT NULL COMMENT '成品ID',
    `box_count` INT NOT NULL COMMENT '箱数',
    `quantity_per_box` INT NOT NULL COMMENT '每箱数量',
    `total_quantity` INT NOT NULL COMMENT '总数量',
    `batch_no` VARCHAR(50) NOT NULL COMMENT '批次号',
    `production_date` DATE NOT NULL COMMENT '生产日期',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`),
    KEY `idx_inbound_order_id` (`inbound_order_id`),
    KEY `idx_product_id` (`product_id`),
    KEY `idx_batch_no` (`batch_no`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='入库单明细表';

-- ============================================
-- 5. 出库相关表
-- ============================================

-- 出库单表
DROP TABLE IF EXISTS `outbound_orders`;
CREATE TABLE `outbound_orders` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `order_no` VARCHAR(50) NOT NULL COMMENT '出库单号',
    `sales_order_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '销售订单ID',
    `status` VARCHAR(20) NOT NULL DEFAULT 'pending' COMMENT '状态：pending/picking/completed',
    `operator_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '操作人ID',
    `order_date` DATE NOT NULL COMMENT '出库日期',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_order_no` (`order_no`),
    KEY `idx_sales_order_id` (`sales_order_id`),
    KEY `idx_status` (`status`),
    KEY `idx_order_date` (`order_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='出库单表';

-- 出库单明细表
DROP TABLE IF EXISTS `outbound_order_items`;
CREATE TABLE `outbound_order_items` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `outbound_order_id` BIGINT UNSIGNED NOT NULL COMMENT '出库单ID',
    `product_id` BIGINT UNSIGNED NOT NULL COMMENT '成品ID',
    `quantity` INT NOT NULL COMMENT '需求数量',
    `picked_quantity` INT NOT NULL DEFAULT 0 COMMENT '已拣货数量',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`),
    KEY `idx_outbound_order_id` (`outbound_order_id`),
    KEY `idx_product_id` (`product_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='出库单明细表';

-- 拣货记录表
DROP TABLE IF EXISTS `pick_records`;
CREATE TABLE `pick_records` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `outbound_order_id` BIGINT UNSIGNED NOT NULL COMMENT '出库单ID',
    `outbound_item_id` BIGINT UNSIGNED NOT NULL COMMENT '出库明细ID',
    `box_code` VARCHAR(100) NOT NULL COMMENT '箱码',
    `location_id` BIGINT UNSIGNED NOT NULL COMMENT '库位ID',
    `quantity` INT NOT NULL COMMENT '拣货数量',
    `operator_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '操作人ID',
    `picked_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '拣货时间',
    PRIMARY KEY (`id`),
    KEY `idx_outbound_order_id` (`outbound_order_id`),
    KEY `idx_outbound_item_id` (`outbound_item_id`),
    KEY `idx_box_code` (`box_code`),
    KEY `idx_location_id` (`location_id`),
    KEY `idx_picked_at` (`picked_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='拣货记录表';

-- ============================================
-- 6. 箱码和库存相关表
-- ============================================

-- 箱码表
DROP TABLE IF EXISTS `box_codes`;
CREATE TABLE `box_codes` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `code` VARCHAR(100) NOT NULL COMMENT '箱码',
    `product_id` BIGINT UNSIGNED NOT NULL COMMENT '成品ID',
    `batch_no` VARCHAR(50) NOT NULL COMMENT '批次号',
    `quantity` INT NOT NULL COMMENT '当前数量',
    `initial_quantity` INT NOT NULL COMMENT '初始数量',
    `location_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '当前库位ID',
    `inbound_order_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '入库单ID',
    `inbound_item_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '入库明细ID',
    `production_date` DATE NOT NULL COMMENT '生产日期',
    `expiry_date` DATE DEFAULT NULL COMMENT '过期日期',
    `status` VARCHAR(20) NOT NULL DEFAULT 'pending_putaway' COMMENT '状态：pending_putaway/on_shelf/picked/scrapped/split',
    `quality_status` VARCHAR(20) NOT NULL DEFAULT 'good' COMMENT '质量状态：good/defective/pending_check',
    `is_frozen` TINYINT NOT NULL DEFAULT 0 COMMENT '是否冻结：1是 0否',
    `parent_box_code` VARCHAR(100) DEFAULT NULL COMMENT '父箱码（拆箱来源）',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_code` (`code`),
    KEY `idx_product_id` (`product_id`),
    KEY `idx_batch_no` (`batch_no`),
    KEY `idx_location_id` (`location_id`),
    KEY `idx_inbound_order_id` (`inbound_order_id`),
    KEY `idx_status` (`status`),
    KEY `idx_quality_status` (`quality_status`),
    KEY `idx_is_frozen` (`is_frozen`),
    KEY `idx_expiry_date` (`expiry_date`),
    KEY `idx_parent_box_code` (`parent_box_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='箱码表';

-- 箱码流转记录表
DROP TABLE IF EXISTS `box_code_traces`;
CREATE TABLE `box_code_traces` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `box_code` VARCHAR(100) NOT NULL COMMENT '箱码',
    `action` VARCHAR(50) NOT NULL COMMENT '操作类型：inbound/putaway/pick/transfer/split/scrap/freeze/unfreeze/quality_change',
    `from_location_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '源库位ID',
    `to_location_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '目标库位ID',
    `quantity_change` INT DEFAULT NULL COMMENT '数量变化',
    `quantity_before` INT DEFAULT NULL COMMENT '操作前数量',
    `quantity_after` INT DEFAULT NULL COMMENT '操作后数量',
    `related_order_no` VARCHAR(50) DEFAULT NULL COMMENT '关联单号',
    `operator_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '操作人ID',
    `remark` VARCHAR(200) DEFAULT NULL COMMENT '备注',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '操作时间',
    PRIMARY KEY (`id`),
    KEY `idx_box_code` (`box_code`),
    KEY `idx_action` (`action`),
    KEY `idx_related_order_no` (`related_order_no`),
    KEY `idx_operator_id` (`operator_id`),
    KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='箱码流转记录表';

-- ============================================
-- 7. 盘点和调拨相关表
-- ============================================

-- 盘点单表
DROP TABLE IF EXISTS `inventory_checks`;
CREATE TABLE `inventory_checks` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `check_no` VARCHAR(50) NOT NULL COMMENT '盘点单号',
    `warehouse_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '仓库ID（盘点范围）',
    `location_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '库位ID（盘点范围）',
    `product_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '成品ID（盘点范围）',
    `status` VARCHAR(20) NOT NULL DEFAULT 'draft' COMMENT '状态：draft/checking/completed',
    `operator_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '操作人ID',
    `check_date` DATE NOT NULL COMMENT '盘点日期',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_check_no` (`check_no`),
    KEY `idx_warehouse_id` (`warehouse_id`),
    KEY `idx_status` (`status`),
    KEY `idx_check_date` (`check_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='盘点单表';

-- 盘点明细表
DROP TABLE IF EXISTS `inventory_check_items`;
CREATE TABLE `inventory_check_items` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `check_id` BIGINT UNSIGNED NOT NULL COMMENT '盘点单ID',
    `box_code` VARCHAR(100) NOT NULL COMMENT '箱码',
    `location_id` BIGINT UNSIGNED NOT NULL COMMENT '库位ID',
    `product_id` BIGINT UNSIGNED NOT NULL COMMENT '成品ID',
    `system_quantity` INT NOT NULL COMMENT '系统数量',
    `actual_quantity` INT DEFAULT NULL COMMENT '实盘数量',
    `diff_quantity` INT DEFAULT NULL COMMENT '差异数量',
    `is_checked` TINYINT NOT NULL DEFAULT 0 COMMENT '是否已盘：1是 0否',
    `checked_at` DATETIME DEFAULT NULL COMMENT '盘点时间',
    `operator_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '操作人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`),
    KEY `idx_check_id` (`check_id`),
    KEY `idx_box_code` (`box_code`),
    KEY `idx_location_id` (`location_id`),
    KEY `idx_is_checked` (`is_checked`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='盘点明细表';

-- 调拨单表
DROP TABLE IF EXISTS `transfer_orders`;
CREATE TABLE `transfer_orders` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `order_no` VARCHAR(50) NOT NULL COMMENT '调拨单号',
    `from_warehouse_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '源仓库ID',
    `from_location_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '源库位ID',
    `to_warehouse_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '目标仓库ID',
    `to_location_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '目标库位ID',
    `status` VARCHAR(20) NOT NULL DEFAULT 'draft' COMMENT '状态：draft/confirmed',
    `operator_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '操作人ID',
    `order_date` DATE NOT NULL COMMENT '调拨日期',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_order_no` (`order_no`),
    KEY `idx_from_warehouse_id` (`from_warehouse_id`),
    KEY `idx_to_warehouse_id` (`to_warehouse_id`),
    KEY `idx_status` (`status`),
    KEY `idx_order_date` (`order_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='调拨单表';

-- 调拨明细表
DROP TABLE IF EXISTS `transfer_order_items`;
CREATE TABLE `transfer_order_items` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `transfer_order_id` BIGINT UNSIGNED NOT NULL COMMENT '调拨单ID',
    `box_code` VARCHAR(100) NOT NULL COMMENT '箱码',
    `product_id` BIGINT UNSIGNED NOT NULL COMMENT '成品ID',
    `quantity` INT NOT NULL COMMENT '调拨数量',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`),
    KEY `idx_transfer_order_id` (`transfer_order_id`),
    KEY `idx_box_code` (`box_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='调拨明细表';

-- ============================================
-- 8. 异常和报损相关表
-- ============================================

-- 异常单表
DROP TABLE IF EXISTS `exceptions`;
CREATE TABLE `exceptions` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `exception_no` VARCHAR(50) NOT NULL COMMENT '异常单号',
    `type` VARCHAR(20) NOT NULL COMMENT '异常类型：box_code/location',
    `box_code` VARCHAR(100) DEFAULT NULL COMMENT '相关箱码',
    `location_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '相关库位ID',
    `description` VARCHAR(500) NOT NULL COMMENT '异常描述',
    `images` TEXT COMMENT '图片URL列表（JSON）',
    `status` VARCHAR(20) NOT NULL DEFAULT 'pending' COMMENT '状态：pending/processing/resolved',
    `resolution` VARCHAR(500) DEFAULT NULL COMMENT '处理结果',
    `reporter_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '上报人ID',
    `handler_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '处理人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `resolved_at` DATETIME DEFAULT NULL COMMENT '处理时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_exception_no` (`exception_no`),
    KEY `idx_type` (`type`),
    KEY `idx_box_code` (`box_code`),
    KEY `idx_location_id` (`location_id`),
    KEY `idx_status` (`status`),
    KEY `idx_reporter_id` (`reporter_id`),
    KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='异常单表';

-- 报损单表
DROP TABLE IF EXISTS `scrap_orders`;
CREATE TABLE `scrap_orders` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `order_no` VARCHAR(50) NOT NULL COMMENT '报损单号',
    `status` VARCHAR(20) NOT NULL DEFAULT 'draft' COMMENT '状态：draft/confirmed',
    `operator_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '操作人ID',
    `order_date` DATE NOT NULL COMMENT '报损日期',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_order_no` (`order_no`),
    KEY `idx_status` (`status`),
    KEY `idx_order_date` (`order_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='报损单表';

-- 报损明细表
DROP TABLE IF EXISTS `scrap_order_items`;
CREATE TABLE `scrap_order_items` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `scrap_order_id` BIGINT UNSIGNED NOT NULL COMMENT '报损单ID',
    `box_code` VARCHAR(100) NOT NULL COMMENT '箱码',
    `product_id` BIGINT UNSIGNED NOT NULL COMMENT '成品ID',
    `quantity` INT NOT NULL COMMENT '报损数量',
    `reason` VARCHAR(50) NOT NULL COMMENT '报损原因：damaged/expired/other',
    `remark` VARCHAR(200) DEFAULT NULL COMMENT '备注',
    `images` TEXT COMMENT '图片URL列表（JSON）',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`),
    KEY `idx_scrap_order_id` (`scrap_order_id`),
    KEY `idx_box_code` (`box_code`),
    KEY `idx_reason` (`reason`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='报损明细表';

-- ============================================
-- 9. 库存调整相关表
-- ============================================

-- 库存调整单表
DROP TABLE IF EXISTS `stock_adjustments`;
CREATE TABLE `stock_adjustments` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `adjustment_no` VARCHAR(50) NOT NULL COMMENT '调整单号',
    `type` VARCHAR(20) NOT NULL COMMENT '调整类型：increase/decrease',
    `reason` VARCHAR(200) NOT NULL COMMENT '调整原因',
    `status` VARCHAR(20) NOT NULL DEFAULT 'draft' COMMENT '状态：draft/pending_approval/approved/rejected',
    `approver_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '审批人ID',
    `approved_at` DATETIME DEFAULT NULL COMMENT '审批时间',
    `operator_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '操作人ID',
    `adjustment_date` DATE NOT NULL COMMENT '调整日期',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_adjustment_no` (`adjustment_no`),
    KEY `idx_type` (`type`),
    KEY `idx_status` (`status`),
    KEY `idx_adjustment_date` (`adjustment_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='库存调整单表';

-- 库存调整明细表
DROP TABLE IF EXISTS `stock_adjustment_items`;
CREATE TABLE `stock_adjustment_items` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `adjustment_id` BIGINT UNSIGNED NOT NULL COMMENT '调整单ID',
    `box_code` VARCHAR(100) DEFAULT NULL COMMENT '箱码',
    `location_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '库位ID',
    `product_id` BIGINT UNSIGNED NOT NULL COMMENT '成品ID',
    `quantity_before` INT NOT NULL COMMENT '调整前数量',
    `quantity_after` INT NOT NULL COMMENT '调整后数量',
    `quantity_change` INT NOT NULL COMMENT '调整数量',
    `created_by` BIGINT UNSIGNED DEFAULT NULL COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`),
    KEY `idx_adjustment_id` (`adjustment_id`),
    KEY `idx_box_code` (`box_code`),
    KEY `idx_location_id` (`location_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='库存调整明细表';

-- ============================================
-- 10. 拆箱记录表
-- ============================================

-- 拆箱记录表
DROP TABLE IF EXISTS `split_records`;
CREATE TABLE `split_records` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `parent_box_code` VARCHAR(100) NOT NULL COMMENT '原箱码',
    `child_box_code` VARCHAR(100) NOT NULL COMMENT '新箱码',
    `split_quantity` INT NOT NULL COMMENT '拆出数量',
    `parent_quantity_before` INT NOT NULL COMMENT '原箱操作前数量',
    `parent_quantity_after` INT NOT NULL COMMENT '原箱操作后数量',
    `operator_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '操作人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '操作时间',
    PRIMARY KEY (`id`),
    KEY `idx_parent_box_code` (`parent_box_code`),
    KEY `idx_child_box_code` (`child_box_code`),
    KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='拆箱记录表';

-- ============================================
-- 11. 操作撤销记录表
-- ============================================

-- 操作撤销记录表
DROP TABLE IF EXISTS `undo_records`;
CREATE TABLE `undo_records` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `operation_type` VARCHAR(50) NOT NULL COMMENT '操作类型：putaway/pick',
    `original_operation_id` BIGINT UNSIGNED NOT NULL COMMENT '原操作ID',
    `original_operation_time` DATETIME NOT NULL COMMENT '原操作时间',
    `box_code` VARCHAR(100) NOT NULL COMMENT '箱码',
    `location_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '库位ID',
    `quantity` INT NOT NULL COMMENT '数量',
    `reason` VARCHAR(200) NOT NULL COMMENT '撤销原因',
    `operator_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '操作人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '撤销时间',
    PRIMARY KEY (`id`),
    KEY `idx_operation_type` (`operation_type`),
    KEY `idx_box_code` (`box_code`),
    KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='操作撤销记录表';

-- ============================================
-- 12. 离线同步相关表
-- ============================================

-- 离线操作队列表
DROP TABLE IF EXISTS `offline_operations`;
CREATE TABLE `offline_operations` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `device_id` VARCHAR(100) NOT NULL COMMENT '设备ID',
    `operation_type` VARCHAR(50) NOT NULL COMMENT '操作类型',
    `operation_data` TEXT NOT NULL COMMENT '操作数据（JSON）',
    `client_timestamp` DATETIME NOT NULL COMMENT '客户端操作时间',
    `sync_status` VARCHAR(20) NOT NULL DEFAULT 'pending' COMMENT '同步状态：pending/synced/conflict/failed',
    `sync_result` TEXT COMMENT '同步结果',
    `synced_at` DATETIME DEFAULT NULL COMMENT '同步时间',
    `operator_id` BIGINT UNSIGNED DEFAULT NULL COMMENT '操作人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`),
    KEY `idx_device_id` (`device_id`),
    KEY `idx_operation_type` (`operation_type`),
    KEY `idx_sync_status` (`sync_status`),
    KEY `idx_client_timestamp` (`client_timestamp`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='离线操作队列表';

-- ============================================
-- 13. 序号生成表
-- ============================================

-- 序号生成表（用于生成各类单号）
DROP TABLE IF EXISTS `sequence_numbers`;
CREATE TABLE `sequence_numbers` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `seq_type` VARCHAR(50) NOT NULL COMMENT '序号类型',
    `seq_date` DATE NOT NULL COMMENT '序号日期',
    `current_value` INT NOT NULL DEFAULT 0 COMMENT '当前值',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_type_date` (`seq_type`, `seq_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='序号生成表';

-- ============================================
-- 14. 库存视图
-- ============================================

-- 库位库存汇总视图
DROP VIEW IF EXISTS `v_location_stock`;
CREATE VIEW `v_location_stock` AS
SELECT 
    l.id AS location_id,
    l.code AS location_code,
    l.warehouse_id,
    w.code AS warehouse_code,
    w.name AS warehouse_name,
    bc.product_id,
    p.code AS product_code,
    p.name AS product_name,
    p.spec AS product_spec,
    p.unit AS product_unit,
    SUM(CASE WHEN bc.is_frozen = 0 AND bc.quality_status = 'good' 
             AND bc.status = 'on_shelf' THEN bc.quantity ELSE 0 END) AS available_qty,
    SUM(CASE WHEN bc.is_frozen = 1 AND bc.status = 'on_shelf' 
             THEN bc.quantity ELSE 0 END) AS frozen_qty,
    SUM(CASE WHEN bc.status = 'on_shelf' THEN bc.quantity ELSE 0 END) AS total_qty,
    COUNT(DISTINCT CASE WHEN bc.status = 'on_shelf' THEN bc.id END) AS box_count
FROM locations l
LEFT JOIN warehouses w ON w.id = l.warehouse_id
LEFT JOIN box_codes bc ON bc.location_id = l.id AND bc.status = 'on_shelf'
LEFT JOIN products p ON p.id = bc.product_id
WHERE l.status = 1
GROUP BY l.id, bc.product_id;

-- 成品库存汇总视图
DROP VIEW IF EXISTS `v_product_stock`;
CREATE VIEW `v_product_stock` AS
SELECT 
    p.id AS product_id,
    p.code AS product_code,
    p.name AS product_name,
    p.spec AS product_spec,
    p.unit AS product_unit,
    p.min_stock,
    p.max_stock,
    p.warning_days,
    SUM(CASE WHEN bc.is_frozen = 0 AND bc.quality_status = 'good' 
             AND bc.status = 'on_shelf' THEN bc.quantity ELSE 0 END) AS available_qty,
    SUM(CASE WHEN bc.is_frozen = 1 AND bc.status = 'on_shelf' 
             THEN bc.quantity ELSE 0 END) AS frozen_qty,
    SUM(CASE WHEN bc.status = 'on_shelf' THEN bc.quantity ELSE 0 END) AS total_qty,
    COUNT(DISTINCT CASE WHEN bc.status = 'on_shelf' THEN bc.id END) AS box_count
FROM products p
LEFT JOIN box_codes bc ON bc.product_id = p.id AND bc.status = 'on_shelf'
WHERE p.status = 1
GROUP BY p.id;

-- 库存预警视图
DROP VIEW IF EXISTS `v_stock_warning`;
CREATE VIEW `v_stock_warning` AS
SELECT 
    p.id AS product_id,
    p.code AS product_code,
    p.name AS product_name,
    p.spec AS product_spec,
    p.unit AS product_unit,
    p.min_stock,
    p.max_stock,
    COALESCE(SUM(CASE WHEN bc.is_frozen = 0 AND bc.quality_status = 'good' 
             AND bc.status = 'on_shelf' THEN bc.quantity ELSE 0 END), 0) AS available_qty,
    CASE 
        WHEN p.min_stock IS NOT NULL AND COALESCE(SUM(CASE WHEN bc.is_frozen = 0 AND bc.quality_status = 'good' 
             AND bc.status = 'on_shelf' THEN bc.quantity ELSE 0 END), 0) < p.min_stock THEN 'low'
        WHEN p.max_stock IS NOT NULL AND COALESCE(SUM(CASE WHEN bc.is_frozen = 0 AND bc.quality_status = 'good' 
             AND bc.status = 'on_shelf' THEN bc.quantity ELSE 0 END), 0) > p.max_stock THEN 'high'
        ELSE 'normal'
    END AS warning_type
FROM products p
LEFT JOIN box_codes bc ON bc.product_id = p.id AND bc.status = 'on_shelf'
WHERE p.status = 1
GROUP BY p.id
HAVING warning_type != 'normal';

-- 临期库存视图
DROP VIEW IF EXISTS `v_expiring_stock`;
CREATE VIEW `v_expiring_stock` AS
SELECT 
    bc.id AS box_code_id,
    bc.code AS box_code,
    bc.product_id,
    p.code AS product_code,
    p.name AS product_name,
    p.spec AS product_spec,
    p.warning_days,
    bc.batch_no,
    bc.quantity,
    bc.location_id,
    l.code AS location_code,
    l.warehouse_id,
    w.name AS warehouse_name,
    bc.production_date,
    bc.expiry_date,
    DATEDIFF(bc.expiry_date, CURDATE()) AS days_to_expiry,
    CASE 
        WHEN bc.expiry_date < CURDATE() THEN 'expired'
        WHEN DATEDIFF(bc.expiry_date, CURDATE()) <= COALESCE(p.warning_days, 30) THEN 'expiring'
        ELSE 'normal'
    END AS expiry_status
FROM box_codes bc
JOIN products p ON p.id = bc.product_id
LEFT JOIN locations l ON l.id = bc.location_id
LEFT JOIN warehouses w ON w.id = l.warehouse_id
WHERE bc.status = 'on_shelf'
  AND bc.expiry_date IS NOT NULL
  AND (bc.expiry_date < CURDATE() OR DATEDIFF(bc.expiry_date, CURDATE()) <= COALESCE(p.warning_days, 30));

-- ============================================
-- 15. 初始数据
-- ============================================

-- 插入默认管理员用户（密码: admin123，使用bcrypt加密）
INSERT INTO `users` (`username`, `password`, `name`, `phone`, `status`) VALUES
('admin', '$2a$10$N.zmdr9k7uOCQb376NoUnuTJ8iAt6Z5EHsM8lE9lBOsl7iAt6Z5EH', '系统管理员', '13800000000', 1);

-- 插入默认角色
INSERT INTO `roles` (`name`, `description`) VALUES
('超级管理员', '拥有系统所有权限'),
('仓库管理员', '管理仓库、库位、库存等'),
('仓库操作员', '执行出入库操作'),
('销售人员', '管理销售订单');

-- 关联管理员用户和超级管理员角色
INSERT INTO `user_roles` (`user_id`, `role_id`) VALUES
(1, 1);

-- 插入基础权限
INSERT INTO `permissions` (`code`, `name`, `type`, `parent_id`, `path`, `sort`) VALUES
-- 基础数据
('basic', '基础数据', 'menu', NULL, '/basic', 1),
('basic:product', '成品管理', 'menu', 1, '/basic/product', 1),
('basic:product:view', '查看成品', 'button', 2, NULL, 1),
('basic:product:create', '创建成品', 'button', 2, NULL, 2),
('basic:product:edit', '编辑成品', 'button', 2, NULL, 3),
('basic:product:delete', '删除成品', 'button', 2, NULL, 4),
('basic:warehouse', '仓库管理', 'menu', 1, '/basic/warehouse', 2),
('basic:warehouse:view', '查看仓库', 'button', 7, NULL, 1),
('basic:warehouse:create', '创建仓库', 'button', 7, NULL, 2),
('basic:warehouse:edit', '编辑仓库', 'button', 7, NULL, 3),
('basic:warehouse:delete', '删除仓库', 'button', 7, NULL, 4),
('basic:location', '库位管理', 'menu', 1, '/basic/location', 3),
('basic:location:view', '查看库位', 'button', 12, NULL, 1),
('basic:location:create', '创建库位', 'button', 12, NULL, 2),
('basic:location:edit', '编辑库位', 'button', 12, NULL, 3),
('basic:location:delete', '删除库位', 'button', 12, NULL, 4),
('basic:customer', '客户管理', 'menu', 1, '/basic/customer', 4),
('basic:customer:view', '查看客户', 'button', 17, NULL, 1),
('basic:customer:create', '创建客户', 'button', 17, NULL, 2),
('basic:customer:edit', '编辑客户', 'button', 17, NULL, 3),
('basic:customer:delete', '删除客户', 'button', 17, NULL, 4),
-- 销售订单
('order', '订单管理', 'menu', NULL, '/order', 2),
('order:sales', '销售订单', 'menu', 22, '/order/sales', 1),
('order:sales:view', '查看订单', 'button', 23, NULL, 1),
('order:sales:create', '创建订单', 'button', 23, NULL, 2),
('order:sales:edit', '编辑订单', 'button', 23, NULL, 3),
('order:sales:delete', '删除订单', 'button', 23, NULL, 4),
-- 入库管理
('inbound', '入库管理', 'menu', NULL, '/inbound', 3),
('inbound:list', '入库单', 'menu', 28, '/inbound/list', 1),
('inbound:list:view', '查看入库单', 'button', 29, NULL, 1),
('inbound:list:create', '创建入库单', 'button', 29, NULL, 2),
('inbound:list:confirm', '确认入库单', 'button', 29, NULL, 3),
-- 出库管理
('outbound', '出库管理', 'menu', NULL, '/outbound', 4),
('outbound:list', '出库单', 'menu', 33, '/outbound/list', 1),
('outbound:list:view', '查看出库单', 'button', 34, NULL, 1),
('outbound:list:create', '创建出库单', 'button', 34, NULL, 2),
('outbound:list:complete', '完成出库单', 'button', 34, NULL, 3),
-- 库存管理
('inventory', '库存管理', 'menu', NULL, '/inventory', 5),
('inventory:stock', '库存查询', 'menu', 38, '/inventory/stock', 1),
('inventory:stock:view', '查看库存', 'button', 39, NULL, 1),
('inventory:stock:freeze', '冻结/解冻', 'button', 39, NULL, 2),
('inventory:warning', '库存预警', 'menu', 38, '/inventory/warning', 2),
-- 系统管理
('system', '系统管理', 'menu', NULL, '/system', 6),
('system:user', '用户管理', 'menu', 43, '/system/user', 1),
('system:user:view', '查看用户', 'button', 44, NULL, 1),
('system:user:create', '创建用户', 'button', 44, NULL, 2),
('system:user:edit', '编辑用户', 'button', 44, NULL, 3),
('system:user:delete', '删除用户', 'button', 44, NULL, 4),
('system:role', '角色管理', 'menu', 43, '/system/role', 2),
('system:role:view', '查看角色', 'button', 49, NULL, 1),
('system:role:create', '创建角色', 'button', 49, NULL, 2),
('system:role:edit', '编辑角色', 'button', 49, NULL, 3),
('system:role:delete', '删除角色', 'button', 49, NULL, 4),
('system:log', '操作日志', 'menu', 43, '/system/log', 3),
('system:log:view', '查看日志', 'button', 54, NULL, 1);

-- 为超级管理员角色分配所有权限
INSERT INTO `role_permissions` (`role_id`, `permission_id`)
SELECT 1, id FROM `permissions`;

SET FOREIGN_KEY_CHECKS = 1;

-- ============================================
-- 完成
-- ============================================
