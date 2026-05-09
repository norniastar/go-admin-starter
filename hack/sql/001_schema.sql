SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

CREATE TABLE sys_users (
  id bigint unsigned NOT NULL AUTO_INCREMENT,
  created_at datetime(3) DEFAULT NULL,
  updated_at datetime(3) DEFAULT NULL,
  deleted_at datetime(3) DEFAULT NULL,
  uuid varchar(191) NOT NULL COMMENT '用户UUID',
  username varchar(191) NOT NULL COMMENT '用户登录名',
  password varchar(191) NOT NULL COMMENT '用户登录密码',
  nick_name varchar(191) DEFAULT '系统用户' COMMENT '用户昵称',
  header_img varchar(191) DEFAULT NULL COMMENT '用户头像',
  authority_id bigint unsigned DEFAULT NULL COMMENT '用户默认角色ID',
  phone varchar(191) DEFAULT NULL COMMENT '用户手机号',
  email varchar(191) DEFAULT NULL COMMENT '用户邮箱',
  enable bigint DEFAULT 1 COMMENT '用户是否被冻结 1正常 2冻结',
  PRIMARY KEY (id),
  UNIQUE KEY idx_sys_users_uuid (uuid),
  UNIQUE KEY idx_sys_users_username (username),
  KEY idx_sys_users_deleted_at (deleted_at),
  KEY idx_sys_users_authority_id (authority_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';

CREATE TABLE sys_authorities (
  created_at datetime(3) DEFAULT NULL,
  updated_at datetime(3) DEFAULT NULL,
  deleted_at datetime(3) DEFAULT NULL,
  authority_id bigint unsigned NOT NULL COMMENT '角色ID',
  authority_name varchar(191) DEFAULT NULL COMMENT '角色名',
  parent_id bigint unsigned DEFAULT NULL COMMENT '父角色ID',
  default_router varchar(191) DEFAULT 'dashboard' COMMENT '默认菜单',
  PRIMARY KEY (authority_id),
  KEY idx_sys_authorities_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='角色表';

CREATE TABLE sys_user_authority (
  sys_user_id bigint unsigned NOT NULL COMMENT '用户ID',
  sys_authority_authority_id bigint unsigned NOT NULL COMMENT '角色ID',
  PRIMARY KEY (sys_user_id, sys_authority_authority_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户角色关联表';

CREATE TABLE sys_base_menus (
  id bigint unsigned NOT NULL AUTO_INCREMENT,
  created_at datetime(3) DEFAULT NULL,
  updated_at datetime(3) DEFAULT NULL,
  deleted_at datetime(3) DEFAULT NULL,
  parent_id bigint unsigned DEFAULT 0 COMMENT '父菜单ID',
  path varchar(191) DEFAULT NULL COMMENT '路由path',
  name varchar(191) DEFAULT NULL COMMENT '路由name',
  hidden tinyint(1) DEFAULT 0 COMMENT '是否隐藏',
  component varchar(191) DEFAULT NULL COMMENT '前端组件路径',
  sort bigint DEFAULT 0 COMMENT '排序',
  active_name varchar(191) DEFAULT NULL COMMENT '高亮菜单',
  keep_alive tinyint(1) DEFAULT 0 COMMENT '是否缓存',
  title varchar(191) DEFAULT NULL COMMENT '菜单名',
  icon varchar(191) DEFAULT NULL COMMENT '菜单图标',
  PRIMARY KEY (id),
  KEY idx_sys_base_menus_deleted_at (deleted_at),
  KEY idx_sys_base_menus_parent_id (parent_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='菜单表';

CREATE TABLE sys_authority_menus (
  sys_authority_authority_id bigint unsigned NOT NULL COMMENT '角色ID',
  sys_base_menu_id bigint unsigned NOT NULL COMMENT '菜单ID',
  PRIMARY KEY (sys_authority_authority_id, sys_base_menu_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='角色菜单关联表';

CREATE TABLE sys_apis (
  id bigint unsigned NOT NULL AUTO_INCREMENT,
  created_at datetime(3) DEFAULT NULL,
  updated_at datetime(3) DEFAULT NULL,
  deleted_at datetime(3) DEFAULT NULL,
  path varchar(191) DEFAULT NULL COMMENT 'api路径',
  description varchar(191) DEFAULT NULL COMMENT 'api中文描述',
  api_group varchar(191) DEFAULT NULL COMMENT 'api组',
  method varchar(191) DEFAULT 'POST' COMMENT '请求方法',
  PRIMARY KEY (id),
  KEY idx_sys_apis_deleted_at (deleted_at),
  KEY idx_sys_apis_path_method (path, method)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='api表';

CREATE TABLE casbin_rule (
  id bigint unsigned NOT NULL AUTO_INCREMENT,
  ptype varchar(100) DEFAULT NULL,
  v0 varchar(100) DEFAULT NULL,
  v1 varchar(100) DEFAULT NULL,
  v2 varchar(100) DEFAULT NULL,
  v3 varchar(100) DEFAULT NULL,
  v4 varchar(100) DEFAULT NULL,
  v5 varchar(100) DEFAULT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY idx_casbin_rule (ptype, v0, v1, v2)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='casbin规则表';

CREATE TABLE sys_dictionaries (
  id bigint unsigned NOT NULL AUTO_INCREMENT,
  created_at datetime(3) DEFAULT NULL,
  updated_at datetime(3) DEFAULT NULL,
  deleted_at datetime(3) DEFAULT NULL,
  name varchar(191) DEFAULT NULL COMMENT '字典名',
  type varchar(191) DEFAULT NULL COMMENT '字典类型',
  status tinyint(1) DEFAULT 1 COMMENT '状态',
  description varchar(191) DEFAULT NULL COMMENT '描述',
  PRIMARY KEY (id),
  UNIQUE KEY idx_sys_dictionaries_type (type),
  KEY idx_sys_dictionaries_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='字典表';

CREATE TABLE sys_dictionary_details (
  id bigint unsigned NOT NULL AUTO_INCREMENT,
  created_at datetime(3) DEFAULT NULL,
  updated_at datetime(3) DEFAULT NULL,
  deleted_at datetime(3) DEFAULT NULL,
  label varchar(191) DEFAULT NULL COMMENT '展示值',
  value bigint DEFAULT NULL COMMENT '字典值',
  extend varchar(191) DEFAULT NULL COMMENT '扩展值',
  status tinyint(1) DEFAULT 1 COMMENT '启用状态',
  sort bigint DEFAULT 0 COMMENT '排序',
  sys_dictionary_id bigint unsigned DEFAULT NULL COMMENT '关联字典ID',
  PRIMARY KEY (id),
  KEY idx_sys_dictionary_details_deleted_at (deleted_at),
  KEY idx_sys_dictionary_details_dictionary_id (sys_dictionary_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='字典详情表';

CREATE TABLE sys_operation_records (
  id bigint unsigned NOT NULL AUTO_INCREMENT,
  created_at datetime(3) DEFAULT NULL,
  updated_at datetime(3) DEFAULT NULL,
  deleted_at datetime(3) DEFAULT NULL,
  ip varchar(191) DEFAULT NULL COMMENT '请求ip',
  method varchar(191) DEFAULT NULL COMMENT '请求方法',
  path varchar(191) DEFAULT NULL COMMENT '请求路径',
  status bigint DEFAULT NULL COMMENT '请求状态',
  latency bigint DEFAULT NULL COMMENT '延迟，单位毫秒',
  agent text COMMENT '代理',
  error_message varchar(191) DEFAULT NULL COMMENT '错误信息',
  body longtext COMMENT '请求Body',
  resp longtext COMMENT '响应Body',
  user_id bigint unsigned DEFAULT NULL COMMENT '用户id',
  PRIMARY KEY (id),
  KEY idx_sys_operation_records_deleted_at (deleted_at),
  KEY idx_sys_operation_records_user_id (user_id),
  KEY idx_sys_operation_records_path (path),
  KEY idx_sys_operation_records_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='操作记录';

CREATE TABLE sys_login_logs (
  id bigint unsigned NOT NULL AUTO_INCREMENT,
  created_at datetime(3) DEFAULT NULL,
  updated_at datetime(3) DEFAULT NULL,
  deleted_at datetime(3) DEFAULT NULL,
  username varchar(191) DEFAULT NULL COMMENT '用户名',
  ip varchar(191) DEFAULT NULL COMMENT '登录IP',
  address varchar(255) DEFAULT NULL COMMENT '登录地点',
  user_agent text COMMENT 'User-Agent',
  status tinyint DEFAULT 1 COMMENT '登录状态 1成功 2失败',
  message varchar(255) DEFAULT NULL COMMENT '提示信息',
  user_id bigint unsigned DEFAULT NULL COMMENT '用户ID',
  PRIMARY KEY (id),
  KEY idx_sys_login_logs_deleted_at (deleted_at),
  KEY idx_sys_login_logs_username (username),
  KEY idx_sys_login_logs_user_id (user_id),
  KEY idx_sys_login_logs_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='登录日志';

CREATE TABLE sys_config (
  id bigint unsigned NOT NULL AUTO_INCREMENT,
  created_at datetime(3) DEFAULT NULL,
  updated_at datetime(3) DEFAULT NULL,
  deleted_at datetime(3) DEFAULT NULL,
  config_name varchar(191) DEFAULT NULL COMMENT '配置名称',
  config_key varchar(191) NOT NULL COMMENT '配置键名',
  config_value text COMMENT '配置键值',
  config_type tinyint DEFAULT 1 COMMENT '配置类型 1系统内置 2用户配置',
  remark varchar(255) DEFAULT NULL COMMENT '备注',
  PRIMARY KEY (id),
  UNIQUE KEY idx_sys_config_key (config_key),
  KEY idx_sys_config_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='系统配置表';

CREATE TABLE exa_file_upload_and_downloads (
  id bigint unsigned NOT NULL AUTO_INCREMENT,
  created_at datetime(3) DEFAULT NULL,
  updated_at datetime(3) DEFAULT NULL,
  deleted_at datetime(3) DEFAULT NULL,
  name varchar(191) DEFAULT NULL COMMENT '文件名',
  url varchar(500) DEFAULT NULL COMMENT '文件地址',
  tag varchar(191) DEFAULT NULL COMMENT '文件标签',
  file_key varchar(191) DEFAULT NULL COMMENT '文件唯一标识',
  file_type varchar(100) DEFAULT NULL COMMENT '文件类型',
  file_size bigint DEFAULT 0 COMMENT '文件大小',
  storage_type varchar(50) DEFAULT 'local' COMMENT '存储类型 local/minio/oss/cos',
  PRIMARY KEY (id),
  KEY idx_exa_file_upload_and_downloads_deleted_at (deleted_at),
  KEY idx_exa_file_upload_and_downloads_file_key (file_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='文件上传下载';

CREATE TABLE sys_user_preferences (
  id bigint unsigned NOT NULL AUTO_INCREMENT,
  created_at datetime(3) DEFAULT NULL,
  updated_at datetime(3) DEFAULT NULL,
  deleted_at datetime(3) DEFAULT NULL,
  user_id bigint unsigned NOT NULL COMMENT '用户ID',
  theme_mode varchar(32) DEFAULT 'system' COMMENT '主题模式 system/light/dark',
  sidebar_mode varchar(32) DEFAULT 'sidebar' COMMENT '侧边栏模式 inset/floating/sidebar',
  layout_mode varchar(32) DEFAULT 'default' COMMENT '布局模式 default/compact/full',
  PRIMARY KEY (id),
  UNIQUE KEY idx_sys_user_preferences_user_id (user_id),
  KEY idx_sys_user_preferences_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户个性化配置表';

SET FOREIGN_KEY_CHECKS = 1;
