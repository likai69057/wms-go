-- ============================================
-- 出库单多订单关联支持
-- 支持一张出库单关联多个销售订单的部分产品
-- ============================================

-- 1. 扩展出库单明细表，添加销售订单明细关联字段
ALTER TABLE outbound_order_items 
ADD COLUMN sales_order_item_id BIGINT UNSIGNED NULL COMMENT '关联的销售订单明细ID' AFTER product_id;

ALTER TABLE outbound_order_items 
ADD INDEX idx_sales_order_item_id (sales_order_item_id);

-- 2. 创建出库单与销售订单关联表（多对多）
CREATE TABLE IF NOT EXISTS outbound_order_sales_orders (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    outbound_order_id BIGINT UNSIGNED NOT NULL COMMENT '出库单ID',
    sales_order_id BIGINT UNSIGNED NOT NULL COMMENT '销售订单ID',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    UNIQUE KEY uk_outbound_sales (outbound_order_id, sales_order_id),
    INDEX idx_outbound_order_id (outbound_order_id),
    INDEX idx_sales_order_id (sales_order_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='出库单与销售订单关联表';

-- 3. 创建扫码会话表（用于PDA扫码出库）
CREATE TABLE IF NOT EXISTS scan_sessions (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    session_id VARCHAR(50) NOT NULL COMMENT '会话ID',
    operator_id BIGINT UNSIGNED NOT NULL COMMENT '操作员ID',
    status VARCHAR(20) NOT NULL DEFAULT 'active' COMMENT '状态: active, completed, cancelled',
    started_at DATETIME NOT NULL COMMENT '开始时间',
    completed_at DATETIME NULL COMMENT '完成时间',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    UNIQUE KEY uk_session_id (session_id),
    INDEX idx_operator_id (operator_id),
    INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='扫码会话表';

-- 4. 创建扫码会话明细表
CREATE TABLE IF NOT EXISTS scan_session_items (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    session_id VARCHAR(50) NOT NULL COMMENT '会话ID',
    box_code VARCHAR(100) NOT NULL COMMENT '箱码',
    product_id BIGINT UNSIGNED NOT NULL COMMENT '产品ID',
    quantity INT NOT NULL COMMENT '数量',
    matched_sales_order_item_id BIGINT UNSIGNED NULL COMMENT '匹配的销售订单明细ID',
    scanned_at DATETIME NOT NULL COMMENT '扫描时间',
    INDEX idx_session_id (session_id),
    UNIQUE KEY uk_session_box (session_id, box_code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='扫码会话明细表';

-- 5. 迁移现有数据：为已有的出库单明细填充 sales_order_item_id
-- 根据出库单关联的销售订单和产品ID匹配
UPDATE outbound_order_items ooi
JOIN outbound_orders oo ON ooi.outbound_order_id = oo.id
JOIN sales_order_items soi ON oo.sales_order_id = soi.sales_order_id AND ooi.product_id = soi.product_id
SET ooi.sales_order_item_id = soi.id
WHERE ooi.sales_order_item_id IS NULL AND oo.sales_order_id IS NOT NULL;

-- 6. 迁移现有数据：为已有的出库单创建关联记录
INSERT IGNORE INTO outbound_order_sales_orders (outbound_order_id, sales_order_id, created_at)
SELECT id, sales_order_id, created_at
FROM outbound_orders
WHERE sales_order_id IS NOT NULL;
