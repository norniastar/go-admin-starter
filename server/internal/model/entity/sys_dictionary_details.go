// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysDictionaryDetails is the golang structure for table sys_dictionary_details.
type SysDictionaryDetails struct {
	Id              uint64      `json:"id"              orm:"id"                description:""`
	CreatedAt       *gtime.Time `json:"createdAt"       orm:"created_at"        description:""`
	UpdatedAt       *gtime.Time `json:"updatedAt"       orm:"updated_at"        description:""`
	DeletedAt       *gtime.Time `json:"deletedAt"       orm:"deleted_at"        description:""`
	Label           string      `json:"label"           orm:"label"             description:"展示值"`
	Value           int64       `json:"value"           orm:"value"             description:"字典值"`
	Extend          string      `json:"extend"          orm:"extend"            description:"扩展值"`
	Status          int         `json:"status"          orm:"status"            description:"启用状态"`
	Sort            int64       `json:"sort"            orm:"sort"              description:"排序"`
	SysDictionaryId uint64      `json:"sysDictionaryId" orm:"sys_dictionary_id" description:"关联字典ID"`
}
