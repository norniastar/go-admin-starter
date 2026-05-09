// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysDictionaries is the golang structure for table sys_dictionaries.
type SysDictionaries struct {
	Id          uint64      `json:"id"          orm:"id"          description:""`
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"  description:""`
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"  description:""`
	DeletedAt   *gtime.Time `json:"deletedAt"   orm:"deleted_at"  description:""`
	Name        string      `json:"name"        orm:"name"        description:"字典名"`
	Type        string      `json:"type"        orm:"type"        description:"字典类型"`
	Status      int         `json:"status"      orm:"status"      description:"状态"`
	Description string      `json:"description" orm:"description" description:"描述"`
}
