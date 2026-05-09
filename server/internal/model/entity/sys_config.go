// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysConfig is the golang structure for table sys_config.
type SysConfig struct {
	Id          uint64      `json:"id"          orm:"id"           description:""`
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:""`
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:""`
	DeletedAt   *gtime.Time `json:"deletedAt"   orm:"deleted_at"   description:""`
	ConfigName  string      `json:"configName"  orm:"config_name"  description:"配置名称"`
	ConfigKey   string      `json:"configKey"   orm:"config_key"   description:"配置键名"`
	ConfigValue string      `json:"configValue" orm:"config_value" description:"配置键值"`
	ConfigType  int         `json:"configType"  orm:"config_type"  description:"配置类型 1系统内置 2用户配置"`
	Remark      string      `json:"remark"      orm:"remark"       description:"备注"`
}
