// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUsers is the golang structure of table sys_users for DAO operations like Where/Data.
type SysUsers struct {
	g.Meta      `orm:"table:sys_users, do:true"`
	Id          any         //
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
	DeletedAt   *gtime.Time //
	Uuid        any         // 用户UUID
	Username    any         // 用户登录名
	Password    any         // 用户登录密码
	NickName    any         // 用户昵称
	HeaderImg   any         // 用户头像
	AuthorityId any         // 用户默认角色ID
	Phone       any         // 用户手机号
	Email       any         // 用户邮箱
	Enable      any         // 用户是否被冻结 1正常 2冻结
}
