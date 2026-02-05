-- 012_add_quick_inbound_support.sql
-- 支持快速打印标签和扫码生成入库单功能

-- 1. 修改箱码表，增加入库模式字段
ALTER TABLE box_codes 
ADD COLUMN inbound_mode VARCHAR(20) DEFAULT 'pre_created' COMMENT '入库模式: pre_created=预生成, quick_print=快速打印';

-- 2. 修改入库单表，增加自动生成标识
ALTER TABLE inbound_orders 
ADD COLUMN auto_generated TINYINT DEFAULT 0 COMMENT '是否自动生成: 0=手动创建, 1=扫码自动生成';

-- 3. 创建标签模板表
CREATE TABLE IF NOT EXISTS label_templates (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(100) NOT NULL COMMENT '模板名称',
    code VARCHAR(50) NOT NULL UNIQUE COMMENT '模板编码',
    width INT NOT NULL COMMENT '标签宽度(mm)',
    height INT NOT NULL COMMENT '标签高度(mm)',
    template_data JSON NOT NULL COMMENT '模板数据(字段位置、样式等)',
    is_default TINYINT DEFAULT 0 COMMENT '是否默认模板',
    status TINYINT DEFAULT 1 COMMENT '状态: 1=启用, 0=禁用',
    created_by BIGINT UNSIGNED NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_by BIGINT UNSIGNED NOT NULL DEFAULT 0,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at DATETIME NULL,
    INDEX idx_code (code),
    INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='标签模板表';

-- 4. 插入默认标签模板
INSERT INTO label_templates (name, code, width, height, template_data, is_default, created_by, updated_by) VALUES
('标准箱唛标签', 'standard_box_label', 100, 80, 
'{"fields":[
  {"name":"boxCode","label":"箱码","x":10,"y":10,"fontSize":14,"fontWeight":"bold","type":"barcode"},
  {"name":"productCode","label":"成品编码","x":10,"y":35,"fontSize":12},
  {"name":"productName","label":"成品名称","x":10,"y":50,"fontSize":12},
  {"name":"quantity","label":"数量","x":10,"y":65,"fontSize":12},
  {"name":"productionDate","label":"生产日期","x":10,"y":80,"fontSize":10},
  {"name":"expiryDate","label":"过期日期","x":10,"y":95,"fontSize":10}
]}', 1, 1, 1);

-- 5. 更新箱码状态注释，增加 pending_inbound 状态说明
-- pending_inbound: 待入库(快速打印后，未上架)
-- pending_putaway: 待上架(入库单已确认，未上架)
-- on_shelf: 已上架
-- picked: 已出库
-- scrapped: 已报损
-- split: 已拆完
