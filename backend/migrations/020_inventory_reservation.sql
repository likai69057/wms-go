-- ============================================
-- 库存占用管理
-- 实现按交期优先级自动占用库存的机制
-- ============================================

-- 创建库存占用表
CREATE TABLE IF NOT EXISTS `inventory_reservations` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
    `sales_order_id` BIGINT UNSIGNED NOT NULL COMMENT '销售订单ID',
    `sales_order_item_id` BIGINT UNSIGNED NOT NULL COMMENT '销售订单明细ID',
    `product_id` BIGINT UNSIGNED NOT NULL COMMENT '产品ID',
    `reserved_quantity` INT NOT NULL DEFAULT 0 COMMENT '占用数量',
    `created_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人ID',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_by` BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '最后修改人ID',
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at` DATETIME NULL COMMENT '删除时间',
    PRIMARY KEY (`id`),
    UNIQUE INDEX `idx_sales_order_item_id` (`sales_order_item_id`),
    INDEX `idx_sales_order_id` (`sales_order_id`),
    INDEX `idx_product_id` (`product_id`),
    INDEX `idx_deleted_at` (`deleted_at`),
    CONSTRAINT `fk_reservation_sales_order` FOREIGN KEY (`sales_order_id`) 
        REFERENCES `sales_orders`(`id`) ON DELETE CASCADE,
    CONSTRAINT `fk_reservation_sales_order_item` FOREIGN KEY (`sales_order_item_id`) 
        REFERENCES `sales_order_items`(`id`) ON DELETE CASCADE,
    CONSTRAINT `fk_reservation_product` FOREIGN KEY (`product_id`) 
        REFERENCES `products`(`id`) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='库存占用记录表';
