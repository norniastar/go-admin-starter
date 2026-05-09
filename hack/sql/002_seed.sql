SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

INSERT INTO sys_authorities (created_at, updated_at, authority_id, authority_name, parent_id, default_router) VALUES
(NOW(), NOW(), 888, '超级管理员', 0, 'dashboard'),
(NOW(), NOW(), 9528, '普通管理员', 0, 'dashboard');

INSERT INTO sys_users (created_at, updated_at, uuid, username, password, nick_name, authority_id, enable) VALUES
(NOW(), NOW(), '00000000-0000-0000-0000-000000000001', 'admin', '$2a$10$/2FNxcIF4Qz.crSwBbsq1uiaWRBBaTG9GReusbs4uzDOU.RrrSBDq', '超级管理员', 888, 1);

INSERT INTO sys_user_authority (sys_user_id, sys_authority_authority_id) VALUES
(1, 888);

INSERT INTO sys_base_menus (id, created_at, updated_at, parent_id, path, name, hidden, component, sort, active_name, keep_alive, title, icon) VALUES
(1, NOW(), NOW(), 0, '/dashboard', 'Dashboard', 0, 'dashboard/index', 1, '', 0, 'Dashboard', 'layout-dashboard'),
(2, NOW(), NOW(), 0, '/system', 'System', 0, 'Layout', 2, '', 0, '系统管理', 'settings'),
(3, NOW(), NOW(), 2, '/system/user', 'SystemUser', 0, 'system/user/index', 1, '', 0, '用户管理', 'users'),
(4, NOW(), NOW(), 2, '/system/authority', 'SystemAuthority', 0, 'system/authority/index', 2, '', 0, '角色管理', 'shield-check'),
(5, NOW(), NOW(), 2, '/system/menu', 'SystemMenu', 0, 'system/menu/index', 3, '', 0, '菜单管理', 'menu'),
(6, NOW(), NOW(), 2, '/system/api', 'SystemApi', 0, 'system/api/index', 4, '', 0, 'API 管理', 'route'),
(7, NOW(), NOW(), 2, '/system/dictionary', 'SystemDictionary', 0, 'system/dictionary/index', 5, '', 0, '字典管理', 'book-open'),
(8, NOW(), NOW(), 2, '/system/config', 'SystemConfig', 0, 'system/config/index', 6, '', 0, '系统配置', 'sliders-horizontal'),
(9, NOW(), NOW(), 2, '/system/operation-record', 'SystemOperationRecord', 0, 'system/operation-record/index', 7, '', 0, '操作日志', 'file-clock'),
(10, NOW(), NOW(), 2, '/system/login-log', 'SystemLoginLog', 0, 'system/login-log/index', 8, '', 0, '登录日志', 'log-in'),
(11, NOW(), NOW(), 2, '/system/file', 'SystemFile', 0, 'system/file/index', 9, '', 0, '文件管理', 'folder-up');

INSERT INTO sys_apis (created_at, updated_at, path, description, api_group, method) VALUES
(NOW(), NOW(), '/api/v1/base/login', '用户登录', '登录认证', 'POST'),
(NOW(), NOW(), '/api/v1/base/logout', '用户登出', '登录认证', 'POST'),
(NOW(), NOW(), '/api/v1/base/user-info', '当前用户信息', '登录认证', 'GET'),
(NOW(), NOW(), '/api/v1/base/menus', '当前用户菜单', '登录认证', 'GET'),
(NOW(), NOW(), '/api/v1/users/create', '创建用户', '用户管理', 'POST'),
(NOW(), NOW(), '/api/v1/users/get-list', '获取用户列表', '用户管理', 'POST'),
(NOW(), NOW(), '/api/v1/users/get-detail', '获取用户详情', '用户管理', 'GET'),
(NOW(), NOW(), '/api/v1/users/update', '更新用户', '用户管理', 'PUT'),
(NOW(), NOW(), '/api/v1/users/delete', '删除用户', '用户管理', 'DELETE'),
(NOW(), NOW(), '/api/v1/users/set-authorities', '设置用户角色', '用户管理', 'POST'),
(NOW(), NOW(), '/api/v1/users/change-password', '修改用户密码', '用户管理', 'POST'),
(NOW(), NOW(), '/api/v1/users/update-status', '更新用户状态', '用户管理', 'PUT'),
(NOW(), NOW(), '/api/v1/authorities/create', '创建角色', '角色管理', 'POST'),
(NOW(), NOW(), '/api/v1/authorities/get-list', '获取角色列表', '角色管理', 'POST'),
(NOW(), NOW(), '/api/v1/authorities/get-detail', '获取角色详情', '角色管理', 'GET'),
(NOW(), NOW(), '/api/v1/authorities/update', '更新角色', '角色管理', 'PUT'),
(NOW(), NOW(), '/api/v1/authorities/delete', '删除角色', '角色管理', 'DELETE'),
(NOW(), NOW(), '/api/v1/authorities/copy', '复制角色', '角色管理', 'POST'),
(NOW(), NOW(), '/api/v1/menus/create', '创建菜单', '菜单管理', 'POST'),
(NOW(), NOW(), '/api/v1/menus/get-list', '获取菜单列表', '菜单管理', 'POST'),
(NOW(), NOW(), '/api/v1/menus/get-detail', '获取菜单详情', '菜单管理', 'GET'),
(NOW(), NOW(), '/api/v1/menus/get-tree', '获取菜单树', '菜单管理', 'POST'),
(NOW(), NOW(), '/api/v1/menus/update', '更新菜单', '菜单管理', 'PUT'),
(NOW(), NOW(), '/api/v1/menus/delete', '删除菜单', '菜单管理', 'DELETE'),
(NOW(), NOW(), '/api/v1/menus/get-authority-menus', '获取角色菜单', '菜单管理', 'POST'),
(NOW(), NOW(), '/api/v1/menus/set-authority-menus', '设置角色菜单', '菜单管理', 'POST'),
(NOW(), NOW(), '/api/v1/apis/create', '创建接口', 'API 管理', 'POST'),
(NOW(), NOW(), '/api/v1/apis/get-list', '获取接口列表', 'API 管理', 'POST'),
(NOW(), NOW(), '/api/v1/apis/get-detail', '获取接口详情', 'API 管理', 'GET'),
(NOW(), NOW(), '/api/v1/apis/get-all', '获取全部接口', 'API 管理', 'GET'),
(NOW(), NOW(), '/api/v1/apis/update', '更新接口', 'API 管理', 'PUT'),
(NOW(), NOW(), '/api/v1/apis/delete', '删除接口', 'API 管理', 'DELETE'),
(NOW(), NOW(), '/api/v1/apis/delete-by-ids', '批量删除接口', 'API 管理', 'DELETE'),
(NOW(), NOW(), '/api/v1/casbin/get-policy-paths', '获取角色接口权限', 'Casbin 权限', 'POST'),
(NOW(), NOW(), '/api/v1/casbin/update-policies', '更新角色接口权限', 'Casbin 权限', 'POST'),
(NOW(), NOW(), '/api/v1/dictionaries/create', '创建字典', '字典管理', 'POST'),
(NOW(), NOW(), '/api/v1/dictionaries/get-list', '获取字典列表', '字典管理', 'POST'),
(NOW(), NOW(), '/api/v1/dictionaries/get-detail', '获取字典详情', '字典管理', 'GET'),
(NOW(), NOW(), '/api/v1/dictionaries/update', '更新字典', '字典管理', 'PUT'),
(NOW(), NOW(), '/api/v1/dictionaries/delete', '删除字典', '字典管理', 'DELETE'),
(NOW(), NOW(), '/api/v1/dictionary-details/create', '创建字典项', '字典管理', 'POST'),
(NOW(), NOW(), '/api/v1/dictionary-details/get-list', '获取字典项列表', '字典管理', 'POST'),
(NOW(), NOW(), '/api/v1/dictionary-details/get-detail', '获取字典项详情', '字典管理', 'GET'),
(NOW(), NOW(), '/api/v1/dictionary-details/get-by-type', '按类型获取字典项', '字典管理', 'GET'),
(NOW(), NOW(), '/api/v1/dictionary-details/update', '更新字典项', '字典管理', 'PUT'),
(NOW(), NOW(), '/api/v1/dictionary-details/delete', '删除字典项', '字典管理', 'DELETE'),
(NOW(), NOW(), '/api/v1/operation-records/get-list', '获取操作日志列表', '操作日志', 'POST'),
(NOW(), NOW(), '/api/v1/operation-records/get-detail', '获取操作日志详情', '操作日志', 'GET'),
(NOW(), NOW(), '/api/v1/operation-records/delete', '删除操作日志', '操作日志', 'DELETE'),
(NOW(), NOW(), '/api/v1/operation-records/delete-by-ids', '批量删除操作日志', '操作日志', 'DELETE'),
(NOW(), NOW(), '/api/v1/login-logs/get-list', '获取登录日志列表', '登录日志', 'POST'),
(NOW(), NOW(), '/api/v1/login-logs/get-detail', '获取登录日志详情', '登录日志', 'GET'),
(NOW(), NOW(), '/api/v1/login-logs/delete', '删除登录日志', '登录日志', 'DELETE'),
(NOW(), NOW(), '/api/v1/login-logs/delete-by-ids', '批量删除登录日志', '登录日志', 'DELETE'),
(NOW(), NOW(), '/api/v1/configs/create', '创建系统配置', '系统配置', 'POST'),
(NOW(), NOW(), '/api/v1/configs/get-list', '获取系统配置列表', '系统配置', 'POST'),
(NOW(), NOW(), '/api/v1/configs/get-detail', '获取系统配置详情', '系统配置', 'GET'),
(NOW(), NOW(), '/api/v1/configs/get-by-key', '按键获取系统配置', '系统配置', 'GET'),
(NOW(), NOW(), '/api/v1/configs/update', '更新系统配置', '系统配置', 'PUT'),
(NOW(), NOW(), '/api/v1/configs/delete', '删除系统配置', '系统配置', 'DELETE'),
(NOW(), NOW(), '/api/v1/files/upload', '上传文件', '文件管理', 'POST'),
(NOW(), NOW(), '/api/v1/files/get-list', '获取文件列表', '文件管理', 'POST'),
(NOW(), NOW(), '/api/v1/files/get-detail', '获取文件详情', '文件管理', 'GET'),
(NOW(), NOW(), '/api/v1/files/delete', '删除文件', '文件管理', 'DELETE'),
(NOW(), NOW(), '/api/v1/files/delete-by-ids', '批量删除文件', '文件管理', 'DELETE'),
(NOW(), NOW(), '/api/v1/user-preferences/get-current', '获取当前用户个性化配置', '用户个性化配置', 'GET'),
(NOW(), NOW(), '/api/v1/user-preferences/update-current', '更新当前用户个性化配置', '用户个性化配置', 'PUT');

INSERT INTO sys_authority_menus (sys_authority_authority_id, sys_base_menu_id)
SELECT 888, id FROM sys_base_menus;

INSERT INTO sys_authority_menus (sys_authority_authority_id, sys_base_menu_id) VALUES
(9528, 1);

INSERT INTO casbin_rule (ptype, v0, v1, v2)
SELECT 'p', '888', path, method FROM sys_apis;

INSERT INTO casbin_rule (ptype, v0, v1, v2) VALUES
('p', '9528', '/api/v1/base/user-info', 'GET'),
('p', '9528', '/api/v1/base/menus', 'GET'),
('p', '9528', '/api/v1/base/logout', 'POST');

INSERT INTO sys_config (created_at, updated_at, config_name, config_key, config_value, config_type, remark) VALUES
(NOW(), NOW(), '系统名称', 'system.name', 'Go Admin Starter', 1, '后台系统名称'),
(NOW(), NOW(), '系统Logo', 'system.logo', '', 1, '后台系统Logo'),
(NOW(), NOW(), '上传方式', 'upload.mode', 'local', 1, 'local/minio/oss/cos'),
(NOW(), NOW(), '本地上传路径', 'upload.local.path', './resource/upload', 1, '本地文件上传目录'),
(NOW(), NOW(), '上传文件大小限制', 'upload.max_size', '10485760', 1, '单位字节，默认10MB'),
(NOW(), NOW(), '是否开启验证码', 'security.captcha', 'false', 1, '登录是否开启验证码');

INSERT INTO sys_user_preferences (created_at, updated_at, user_id, theme_mode, sidebar_mode, layout_mode) VALUES
(NOW(), NOW(), 1, 'system', 'sidebar', 'default');

SET FOREIGN_KEY_CHECKS = 1;
