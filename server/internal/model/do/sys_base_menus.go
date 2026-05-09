// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysBaseMenus is the golang structure of table sys_base_menus for DAO operations like Where/Data.
type SysBaseMenus struct {
	g.Meta     `orm:"table:sys_base_menus, do:true"`
	Id         any         //
	CreatedAt  *gtime.Time //
	UpdatedAt  *gtime.Time //
	DeletedAt  *gtime.Time //
	ParentId   any         // 父菜单ID
	Path       any         // 路由path
	Name       any         // 路由name
	Hidden     any         // 是否隐藏
	Component  any         // 前端组件路径
	Sort       any         // 排序
	ActiveName any         // 高亮菜单
	KeepAlive  any         // 是否缓存
	Title      any         // 菜单名
	Icon       any         // 菜单图标
}
