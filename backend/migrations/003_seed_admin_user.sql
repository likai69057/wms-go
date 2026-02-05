-- ============================================
-- 插入管理员用户
-- 密码: 123456 (bcrypt 加密)
-- ============================================

-- 先删除已存在的admin用户（如果有）
DELETE FROM `users` WHERE `username` = 'admin';

-- 插入新的admin用户
INSERT INTO `users` (`username`, `password`, `name`, `phone`, `status`, `created_at`, `updated_at`) 
VALUES ('admin', '$2a$10$HoGPoeEMlF0sllaYykyoJO7aTvwMJCHuPHO7x2rtQPlBIyOBRV2hO', '管理员', '13800138000', 1, NOW(), NOW());
