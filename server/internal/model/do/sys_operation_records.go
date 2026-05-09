// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysOperationRecords is the golang structure of table sys_operation_records for DAO operations like Where/Data.
type SysOperationRecords struct {
	g.Meta       `orm:"table:sys_operation_records, do:true"`
	Id           any         //
	CreatedAt    *gtime.Time //
	UpdatedAt    *gtime.Time //
	DeletedAt    *gtime.Time //
	Ip           any         // 请求ip
	Method       any         // 请求方法
	Path         any         // 请求路径
	Status       any         // 请求状态
	Latency      any         // 延迟，单位毫秒
	Agent        any         // 代理
	ErrorMessage any         // 错误信息
	Body         any         // 请求Body
	Resp         any         // 响应Body
	UserId       any         // 用户id
}
