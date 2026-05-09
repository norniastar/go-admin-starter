// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysLoginLogs is the golang structure of table sys_login_logs for DAO operations like Where/Data.
type SysLoginLogs struct {
	g.Meta    `orm:"table:sys_login_logs, do:true"`
	Id        any         //
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
	DeletedAt *gtime.Time //
	Username  any         // 用户名
	Ip        any         // 登录IP
	Address   any         // 登录地点
	UserAgent any         // User-Agent
	Status    any         // 登录状态 1成功 2失败
	Message   any         // 提示信息
	UserId    any         // 用户ID
}
