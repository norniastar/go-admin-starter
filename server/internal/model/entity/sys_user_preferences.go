// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUserPreferences is the golang structure for table sys_user_preferences.
type SysUserPreferences struct {
	Id          uint64      `json:"id"          orm:"id"           description:""`
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:""`
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:""`
	DeletedAt   *gtime.Time `json:"deletedAt"   orm:"deleted_at"   description:""`
	UserId      uint64      `json:"userId"      orm:"user_id"      description:"用户ID"`
	ThemeMode   string      `json:"themeMode"   orm:"theme_mode"   description:"主题模式 system/light/dark"`
	SidebarMode string      `json:"sidebarMode" orm:"sidebar_mode" description:"侧边栏模式 inset/floating/sidebar"`
	LayoutMode  string      `json:"layoutMode"  orm:"layout_mode"  description:"布局模式 default/compact/full"`
}
