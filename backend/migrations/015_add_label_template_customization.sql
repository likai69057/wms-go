-- 015_add_label_template_customization.sql
-- 支持标签字段自定义和二维码功能

-- 1. 修改标签模板表，增加字段配置
ALTER TABLE label_templates 
ADD COLUMN fields_config JSON NULL COMMENT '字段配置: [{field: "productCode", label: "成品编码", enabled: true, order: 1}]',
ADD COLUMN barcode_type VARCHAR(20) DEFAULT 'code128' COMMENT '条码类型: code128=一维码, qrcode=二维码, both=两者都有',
ADD COLUMN qrcode_content VARCHAR(500) NULL COMMENT '二维码内容模板: 支持变量如 {code}, {productCode}, {batchNo}',
ADD COLUMN customer_id BIGINT UNSIGNED NULL COMMENT '关联客户ID，NULL表示通用模板',
ADD INDEX idx_customer_id (customer_id);

-- 2. 更新默认模板的字段配置
UPDATE label_templates 
SET fields_config = '[
  {"field": "code", "label": "箱码", "enabled": true, "order": 1},
  {"field": "productCode", "label": "成品编码", "enabled": true, "order": 2},
  {"field": "productName", "label": "成品名称", "enabled": true, "order": 3},
  {"field": "productSpec", "label": "规格", "enabled": true, "order": 4},
  {"field": "quantity", "label": "数量", "enabled": true, "order": 5},
  {"field": "batchNo", "label": "批次号", "enabled": true, "order": 6},
  {"field": "productionDate", "label": "生产日期", "enabled": true, "order": 7},
  {"field": "expiryDate", "label": "过期日期", "enabled": true, "order": 8},
  {"field": "customerName", "label": "客户", "enabled": false, "order": 9},
  {"field": "salesOrderNo", "label": "订单号", "enabled": false, "order": 10},
  {"field": "customerPo", "label": "客户PO", "enabled": false, "order": 11}
]',
barcode_type = 'code128',
qrcode_content = '{code}'
WHERE code = 'standard_box_label';
