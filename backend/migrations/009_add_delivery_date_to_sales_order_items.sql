-- 为销售订单明细表添加交货日期字段
ALTER TABLE `sales_order_items` 
ADD COLUMN `delivery_date` DATE DEFAULT NULL COMMENT '交货日期' AFTER `shipped_quantity`;

-- 添加索引
ALTER TABLE `sales_order_items` 
ADD INDEX `idx_delivery_date` (`delivery_date`);
