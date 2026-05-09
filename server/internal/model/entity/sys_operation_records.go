// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysOperationRecords is the golang structure for table sys_operation_records.
type SysOperationRecords struct {
	Id           uint64      `json:"id"           orm:"id"            description:""`
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    description:""`
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"    description:""`
	DeletedAt    *gtime.Time `json:"deletedAt"    orm:"deleted_at"    description:""`
	Ip           string      `json:"ip"           orm:"ip"            description:"请求ip"`
	Method       string      `json:"method"       orm:"method"        description:"请求方法"`
	Path         string      `json:"path"         orm:"path"          description:"请求路径"`
	Status       int64       `json:"status"       orm:"status"        description:"请求状态"`
	Latency      int64       `json:"latency"      orm:"latency"       description:"延迟，单位毫秒"`
	Agent        string      `json:"agent"        orm:"agent"         description:"代理"`
	ErrorMessage string      `json:"errorMessage" orm:"error_message" description:"错误信息"`
	Body         string      `json:"body"         orm:"body"          description:"请求Body"`
	Resp         string      `json:"resp"         orm:"resp"          description:"响应Body"`
	UserId       uint64      `json:"userId"       orm:"user_id"       description:"用户id"`
}
