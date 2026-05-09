// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysAuthorities is the golang structure for table sys_authorities.
type SysAuthorities struct {
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"     description:""`
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"     description:""`
	DeletedAt     *gtime.Time `json:"deletedAt"     orm:"deleted_at"     description:""`
	AuthorityId   uint64      `json:"authorityId"   orm:"authority_id"   description:"角色ID"`
	AuthorityName string      `json:"authorityName" orm:"authority_name" description:"角色名"`
	ParentId      uint64      `json:"parentId"      orm:"parent_id"      description:"父角色ID"`
	DefaultRouter string      `json:"defaultRouter" orm:"default_router" description:"默认菜单"`
}
