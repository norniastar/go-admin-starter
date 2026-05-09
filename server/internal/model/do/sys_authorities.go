// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysAuthorities is the golang structure of table sys_authorities for DAO operations like Where/Data.
type SysAuthorities struct {
	g.Meta        `orm:"table:sys_authorities, do:true"`
	CreatedAt     *gtime.Time //
	UpdatedAt     *gtime.Time //
	DeletedAt     *gtime.Time //
	AuthorityId   any         // 角色ID
	AuthorityName any         // 角色名
	ParentId      any         // 父角色ID
	DefaultRouter any         // 默认菜单
}
