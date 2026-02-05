-- 为销售订单表添加客户PO字段（订单默认PO）
ALTER TABLE `sales_orders` 
ADD COLUMN `customer_po` VARCHAR(100) DEFAULT NULL COMMENT '客户PO号' AFTER `remark`;

-- 为销售订单明细表添加客户PO字段（可覆盖订单PO）
ALTER TABLE `sales_order_items` 
ADD COLUMN `customer_po` VARCHAR(100) DEFAULT NULL COMMENT '客户PO号（为空时继承订单PO）' AFTER `delivery_date`;

-- 添加索引便于按PO号查询
ALTER TABLE `sales_orders` ADD INDEX `idx_customer_po` (`customer_po`);
ALTER TABLE `sales_order_items` ADD INDEX `idx_customer_po` (`customer_po`);
