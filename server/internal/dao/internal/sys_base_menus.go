// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysBaseMenusDao is the data access object for the table sys_base_menus.
type SysBaseMenusDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  SysBaseMenusColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// SysBaseMenusColumns defines and stores column names for the table sys_base_menus.
type SysBaseMenusColumns struct {
	Id         string //
	CreatedAt  string //
	UpdatedAt  string //
	DeletedAt  string //
	ParentId   string // 父菜单ID
	Path       string // 路由path
	Name       string // 路由name
	Hidden     string // 是否隐藏
	Component  string // 前端组件路径
	Sort       string // 排序
	ActiveName string // 高亮菜单
	KeepAlive  string // 是否缓存
	Title      string // 菜单名
	Icon       string // 菜单图标
}

// sysBaseMenusColumns holds the columns for the table sys_base_menus.
var sysBaseMenusColumns = SysBaseMenusColumns{
	Id:         "id",
	CreatedAt:  "created_at",
	UpdatedAt:  "updated_at",
	DeletedAt:  "deleted_at",
	ParentId:   "parent_id",
	Path:       "path",
	Name:       "name",
	Hidden:     "hidden",
	Component:  "component",
	Sort:       "sort",
	ActiveName: "active_name",
	KeepAlive:  "keep_alive",
	Title:      "title",
	Icon:       "icon",
}

// NewSysBaseMenusDao creates and returns a new DAO object for table data access.
func NewSysBaseMenusDao(handlers ...gdb.ModelHandler) *SysBaseMenusDao {
	return &SysBaseMenusDao{
		group:    "default",
		table:    "sys_base_menus",
		columns:  sysBaseMenusColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysBaseMenusDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysBaseMenusDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysBaseMenusDao) Columns() SysBaseMenusColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysBaseMenusDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysBaseMenusDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *SysBaseMenusDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
