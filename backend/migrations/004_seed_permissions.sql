-- ============================================
-- 权限数据初始化脚本
-- ============================================

-- 清空现有权限数据
DELETE FROM role_permissions;
DELETE FROM permissions;

-- 插入系统权限
INSERT INTO `permissions` (`id`, `code`, `name`, `type`, `parent_id`, `path`, `icon`, `sort`) VALUES
-- 系统管理
(1, 'system', '系统管理', 'menu', NULL, '/system', 'Setting', 100),
(2, 'system:user', '用户管理', 'menu', 1, '/system/user', 'User', 101),
(3, 'system:user:list', '用户列表', 'button', 2, NULL, NULL, 102),
(4, 'system:user:create', '创建用户', 'button', 2, NULL, NULL, 103),
(5, 'system:user:update', '编辑用户', 'button', 2, NULL, NULL, 104),
(6, 'system:user:delete', '删除用户', 'button', 2, NULL, NULL, 105),
(7, 'system:user:status', '启用/禁用用户', 'button', 2, NULL, NULL, 106),
(8, 'system:user:password', '重置密码', 'button', 2, NULL, NULL, 107),
(9, 'system:role', '角色管理', 'menu', 1, '/system/role', 'UserFilled', 110),
(10, 'system:role:list', '角色列表', 'button', 9, NULL, NULL, 111),
(11, 'system:role:create', '创建角色', 'button', 9, NULL, NULL, 112),
(12, 'system:role:update', '编辑角色', 'button', 9, NULL, NULL, 113),
(13, 'system:role:delete', '删除角色', 'button', 9, NULL, NULL, 114),
(14, 'system:role:permission', '分配权限', 'button', 9, NULL, NULL, 115),
(15, 'system:log', '操作日志', 'menu', 1, '/system/log', 'Document', 120),
(16, 'system:log:list', '日志列表', 'button', 15, NULL, NULL, 121),

-- 基础数据
(20, 'basic', '基础数据', 'menu', NULL, '/basic', 'Grid', 200),
(21, 'basic:product', '成品管理', 'menu', 20, '/basic/product', 'Goods', 201),
(22, 'basic:product:list', '成品列表', 'button', 21, NULL, NULL, 202),
(23, 'basic:product:create', '创建成品', 'button', 21, NULL, NULL, 203),
(24, 'basic:product:update', '编辑成品', 'button', 21, NULL, NULL, 204),
(25, 'basic:product:delete', '删除成品', 'button', 21, NULL, NULL, 205),
(26, 'basic:warehouse', '仓库管理', 'menu', 20, '/basic/warehouse', 'House', 210),
(27, 'basic:warehouse:list', '仓库列表', 'button', 26, NULL, NULL, 211),
(28, 'basic:warehouse:create', '创建仓库', 'button', 26, NULL, NULL, 212),
(29, 'basic:warehouse:update', '编辑仓库', 'button', 26, NULL, NULL, 213),
(30, 'basic:warehouse:delete', '删除仓库', 'button', 26, NULL, NULL, 214),
(31, 'basic:location', '库位管理', 'menu', 20, '/basic/location', 'Location', 220),
(32, 'basic:location:list', '库位列表', 'button', 31, NULL, NULL, 221),
(33, 'basic:location:create', '创建库位', 'button', 31, NULL, NULL, 222),
(34, 'basic:location:update', '编辑库位', 'button', 31, NULL, NULL, 223),
(35, 'basic:location:delete', '删除库位', 'button', 31, NULL, NULL, 224),
(36, 'basic:customer', '客户管理', 'menu', 20, '/basic/customer', 'Avatar', 230),
(37, 'basic:customer:list', '客户列表', 'button', 36, NULL, NULL, 231),
(38, 'basic:customer:create', '创建客户', 'button', 36, NULL, NULL, 232),
(39, 'basic:customer:update', '编辑客户', 'button', 36, NULL, NULL, 233),
(40, 'basic:customer:delete', '删除客户', 'button', 36, NULL, NULL, 234),

-- 销售订单
(50, 'order', '订单管理', 'menu', NULL, '/order', 'List', 300),
(51, 'order:sales', '销售订单', 'menu', 50, '/order/sales', 'Tickets', 301),
(52, 'order:sales:list', '订单列表', 'button', 51, NULL, NULL, 302),
(53, 'order:sales:create', '创建订单', 'button', 51, NULL, NULL, 303),
(54, 'order:sales:update', '编辑订单', 'button', 51, NULL, NULL, 304),
(55, 'order:sales:delete', '删除订单', 'button', 51, NULL, NULL, 305),

-- 入库管理
(60, 'inbound', '入库管理', 'menu', NULL, '/inbound', 'Download', 400),
(61, 'inbound:list', '入库单列表', 'menu', 60, '/inbound/list', 'Document', 401),
(62, 'inbound:list:view', '查看入库单', 'button', 61, NULL, NULL, 402),
(63, 'inbound:list:create', '创建入库单', 'button', 61, NULL, NULL, 403),
(64, 'inbound:list:confirm', '确认入库单', 'button', 61, NULL, NULL, 404),
(65, 'inbound:list:print', '打印箱码', 'button', 61, NULL, NULL, 405),

-- 出库管理
(70, 'outbound', '出库管理', 'menu', NULL, '/outbound', 'Upload', 500),
(71, 'outbound:list', '出库单列表', 'menu', 70, '/outbound/list', 'Document', 501),
(72, 'outbound:list:view', '查看出库单', 'button', 71, NULL, NULL, 502),
(73, 'outbound:list:create', '创建出库单', 'button', 71, NULL, NULL, 503),
(74, 'outbound:list:complete', '完成出库单', 'button', 71, NULL, NULL, 504),

-- 库存管理
(80, 'inventory', '库存管理', 'menu', NULL, '/inventory', 'Box', 600),
(81, 'inventory:stock', '库存查询', 'menu', 80, '/inventory/stock', 'Search', 601),
(82, 'inventory:stock:list', '库存列表', 'button', 81, NULL, NULL, 602),
(83, 'inventory:stock:freeze', '冻结/解冻', 'button', 81, NULL, NULL, 603),
(84, 'inventory:warning', '库存预警', 'menu', 80, '/inventory/warning', 'Warning', 610),
(85, 'inventory:warning:list', '预警列表', 'button', 84, NULL, NULL, 611),

-- 仪表盘
(90, 'dashboard', '仪表盘', 'menu', NULL, '/dashboard', 'DataAnalysis', 0);

-- 创建管理员角色并分配所有权限
INSERT INTO `roles` (`id`, `name`, `description`, `created_by`, `created_at`, `updated_by`, `updated_at`) VALUES
(1, '系统管理员', '拥有系统所有权限', 1, NOW(), 1, NOW());

-- 为管理员角色分配所有权限
INSERT INTO `role_permissions` (`role_id`, `permission_id`, `created_at`)
SELECT 1, id, NOW() FROM permissions;

-- 为admin用户分配管理员角色
INSERT INTO `user_roles` (`user_id`, `role_id`, `created_at`)
SELECT u.id, 1, NOW() FROM users u WHERE u.username = 'admin'
ON DUPLICATE KEY UPDATE role_id = 1;
