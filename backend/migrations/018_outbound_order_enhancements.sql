-- Migration: 018_outbound_order_enhancements.sql
-- Description: Enhance outbound orders for full outbound management workflow
-- Date: 2026-01-21

-- 1. Extend outbound_orders status and add new fields
ALTER TABLE outbound_orders 
MODIFY COLUMN status VARCHAR(20) NOT NULL DEFAULT 'draft' 
COMMENT 'draft-草稿/pending-待拣货/picking-拣货中/picked-待出库/shipped-已出库/cancelled-已取消';

ALTER TABLE outbound_orders ADD COLUMN confirmed_at DATETIME NULL COMMENT '确认时间(草稿→待拣货)';
ALTER TABLE outbound_orders ADD COLUMN shipped_at DATETIME NULL COMMENT '出库时间';
ALTER TABLE outbound_orders ADD COLUMN remark VARCHAR(200) NULL COMMENT '备注';

-- 2. Extend outbound_order_items
ALTER TABLE outbound_order_items ADD COLUMN batch_no VARCHAR(50) NULL COMMENT '批次号要求(可选)';
ALTER TABLE outbound_order_items ADD COLUMN remark VARCHAR(200) NULL COMMENT '备注';

-- 3. Create pick_waves table
CREATE TABLE IF NOT EXISTS pick_waves (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    wave_no VARCHAR(50) NOT NULL COMMENT '波次号',
    status VARCHAR(20) NOT NULL DEFAULT 'pending' COMMENT 'pending-待拣货/picking-拣货中/completed-已完成',
    total_orders INT NOT NULL DEFAULT 0 COMMENT '出库单数量',
    total_items INT NOT NULL DEFAULT 0 COMMENT '明细行数',
    total_quantity INT NOT NULL DEFAULT 0 COMMENT '总需求数量',
    picked_quantity INT NOT NULL DEFAULT 0 COMMENT '已拣数量',
    created_by BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建人ID',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_by BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '修改人ID',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '修改时间',
    started_at DATETIME NULL COMMENT '开始拣货时间',
    completed_at DATETIME NULL COMMENT '完成时间',
    deleted_at DATETIME NULL COMMENT '删除时间',
    UNIQUE KEY uk_wave_no (wave_no),
    INDEX idx_status (status),
    INDEX idx_created_at (created_at),
    INDEX idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='拣货波次表';

-- 4. Create pick_wave_orders table
CREATE TABLE IF NOT EXISTS pick_wave_orders (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    wave_id BIGINT UNSIGNED NOT NULL COMMENT '波次ID',
    outbound_order_id BIGINT UNSIGNED NOT NULL COMMENT '出库单ID',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    INDEX idx_wave_id (wave_id),
    INDEX idx_outbound_order_id (outbound_order_id),
    UNIQUE KEY uk_wave_order (wave_id, outbound_order_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='波次出库单关联表';

-- 5. Add index for pick_records
-- Note: These indexes already exist, commented out to prevent duplicate key errors
-- CREATE INDEX idx_outbound_order_id ON pick_records (outbound_order_id);
-- CREATE INDEX idx_box_code ON pick_records (box_code);
