// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUserPreferences is the golang structure of table sys_user_preferences for DAO operations like Where/Data.
type SysUserPreferences struct {
	g.Meta      `orm:"table:sys_user_preferences, do:true"`
	Id          any         //
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
	DeletedAt   *gtime.Time //
	UserId      any         // 用户ID
	ThemeMode   any         // 主题模式 system/light/dark
	SidebarMode any         // 侧边栏模式 inset/floating/sidebar
	LayoutMode  any         // 布局模式 default/compact/full
}
