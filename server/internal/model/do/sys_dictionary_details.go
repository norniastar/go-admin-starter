// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// SysDictionaryDetails is the golang structure of table sys_dictionary_details for DAO operations like Where/Data.
type SysDictionaryDetails struct {
	g.Meta          `orm:"table:sys_dictionary_details, do:true"`
	Id              any         //
	CreatedAt       *gtime.Time //
	UpdatedAt       *gtime.Time //
	DeletedAt       *gtime.Time //
	Label           any         // 展示值
	Value           any         // 字典值
	Extend          any         // 扩展值
	Status          any         // 启用状态
	Sort            any         // 排序
	SysDictionaryId any         // 关联字典ID
}
