// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// SysUserAuthority is the golang structure of table sys_user_authority for DAO operations like Where/Data.
type SysUserAuthority struct {
	g.Meta                  `orm:"table:sys_user_authority, do:true"`
	SysUserId               any // 用户ID
	SysAuthorityAuthorityId any // 角色ID
}
