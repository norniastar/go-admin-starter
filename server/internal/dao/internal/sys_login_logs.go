// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysLoginLogsDao is the data access object for the table sys_login_logs.
type SysLoginLogsDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  SysLoginLogsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// SysLoginLogsColumns defines and stores column names for the table sys_login_logs.
type SysLoginLogsColumns struct {
	Id        string //
	CreatedAt string //
	UpdatedAt string //
	DeletedAt string //
	Username  string // 用户名
	Ip        string // 登录IP
	Address   string // 登录地点
	UserAgent string // User-Agent
	Status    string // 登录状态 1成功 2失败
	Message   string // 提示信息
	UserId    string // 用户ID
}

// sysLoginLogsColumns holds the columns for the table sys_login_logs.
var sysLoginLogsColumns = SysLoginLogsColumns{
	Id:        "id",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
	DeletedAt: "deleted_at",
	Username:  "username",
	Ip:        "ip",
	Address:   "address",
	UserAgent: "user_agent",
	Status:    "status",
	Message:   "message",
	UserId:    "user_id",
}

// NewSysLoginLogsDao creates and returns a new DAO object for table data access.
func NewSysLoginLogsDao(handlers ...gdb.ModelHandler) *SysLoginLogsDao {
	return &SysLoginLogsDao{
		group:    "default",
		table:    "sys_login_logs",
		columns:  sysLoginLogsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysLoginLogsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysLoginLogsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysLoginLogsDao) Columns() SysLoginLogsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysLoginLogsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysLoginLogsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysLoginLogsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
