// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysDictionaries is the golang structure of table sys_dictionaries for DAO operations like Where/Data.
type SysDictionaries struct {
	g.Meta      `orm:"table:sys_dictionaries, do:true"`
	Id          any         //
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
	DeletedAt   *gtime.Time //
	Name        any         // 字典名
	Type        any         // 字典类型
	Status      any         // 状态
	Description any         // 描述
}
