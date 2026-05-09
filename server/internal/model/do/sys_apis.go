// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysApis is the golang structure of table sys_apis for DAO operations like Where/Data.
type SysApis struct {
	g.Meta      `orm:"table:sys_apis, do:true"`
	Id          any         //
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
	DeletedAt   *gtime.Time //
	Path        any         // api路径
	Description any         // api中文描述
	ApiGroup    any         // api组
	Method      any         // 请求方法
}
