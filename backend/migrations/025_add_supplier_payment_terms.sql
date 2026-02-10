-- 添加供应商付款期字段
ALTER TABLE suppliers ADD COLUMN payment_terms INT DEFAULT 30 COMMENT '付款期(天)' AFTER qualification;
