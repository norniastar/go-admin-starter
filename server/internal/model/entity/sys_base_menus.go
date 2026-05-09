// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysBaseMenus is the golang structure for table sys_base_menus.
type SysBaseMenus struct {
	Id         uint64      `json:"id"         orm:"id"          description:""`
	CreatedAt  *gtime.Time `json:"createdAt"  orm:"created_at"  description:""`
	UpdatedAt  *gtime.Time `json:"updatedAt"  orm:"updated_at"  description:""`
	DeletedAt  *gtime.Time `json:"deletedAt"  orm:"deleted_at"  description:""`
	ParentId   uint64      `json:"parentId"   orm:"parent_id"   description:"父菜单ID"`
	Path       string      `json:"path"       orm:"path"        description:"路由path"`
	Name       string      `json:"name"       orm:"name"        description:"路由name"`
	Hidden     int         `json:"hidden"     orm:"hidden"      description:"是否隐藏"`
	Component  string      `json:"component"  orm:"component"   description:"前端组件路径"`
	Sort       int64       `json:"sort"       orm:"sort"        description:"排序"`
	ActiveName string      `json:"activeName" orm:"active_name" description:"高亮菜单"`
	KeepAlive  int         `json:"keepAlive"  orm:"keep_alive"  description:"是否缓存"`
	Title      string      `json:"title"      orm:"title"       description:"菜单名"`
	Icon       string      `json:"icon"       orm:"icon"        description:"菜单图标"`
}
