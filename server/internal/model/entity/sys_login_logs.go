// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysLoginLogs is the golang structure for table sys_login_logs.
type SysLoginLogs struct {
	Id        uint64      `json:"id"        orm:"id"         description:""`
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:""`
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:""`
	DeletedAt *gtime.Time `json:"deletedAt" orm:"deleted_at" description:""`
	Username  string      `json:"username"  orm:"username"   description:"用户名"`
	Ip        string      `json:"ip"        orm:"ip"         description:"登录IP"`
	Address   string      `json:"address"   orm:"address"    description:"登录地点"`
	UserAgent string      `json:"userAgent" orm:"user_agent" description:"User-Agent"`
	Status    int         `json:"status"    orm:"status"     description:"登录状态 1成功 2失败"`
	Message   string      `json:"message"   orm:"message"    description:"提示信息"`
	UserId    uint64      `json:"userId"    orm:"user_id"    description:"用户ID"`
}
