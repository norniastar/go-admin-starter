// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// SysAuthorityMenus is the golang structure of table sys_authority_menus for DAO operations like Where/Data.
type SysAuthorityMenus struct {
	g.Meta                  `orm:"table:sys_authority_menus, do:true"`
	SysAuthorityAuthorityId any // 角色ID
	SysBaseMenuId           any // 菜单ID
}
