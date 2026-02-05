-- 修改销售订单明细表的单价精度为4位小数，金额保持2位小数
ALTER TABLE `sales_order_items` 
MODIFY COLUMN `unit_price` DECIMAL(10,4) NOT NULL DEFAULT 0.0000 COMMENT '单价';
