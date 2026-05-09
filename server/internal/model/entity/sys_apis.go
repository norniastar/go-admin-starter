// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysApis is the golang structure for table sys_apis.
type SysApis struct {
	Id          uint64      `json:"id"          orm:"id"          description:""`
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"  description:""`
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"  description:""`
	DeletedAt   *gtime.Time `json:"deletedAt"   orm:"deleted_at"  description:""`
	Path        string      `json:"path"        orm:"path"        description:"api路径"`
	Description string      `json:"description" orm:"description" description:"api中文描述"`
	ApiGroup    string      `json:"apiGroup"    orm:"api_group"   description:"api组"`
	Method      string      `json:"method"      orm:"method"      description:"请求方法"`
}
