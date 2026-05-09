// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysOperationRecordsDao is the data access object for the table sys_operation_records.
type SysOperationRecordsDao struct {
	table    string                     // table is the underlying table name of the DAO.
	group    string                     // group is the database configuration group name of the current DAO.
	columns  SysOperationRecordsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler         // handlers for customized model modification.
}

// SysOperationRecordsColumns defines and stores column names for the table sys_operation_records.
type SysOperationRecordsColumns struct {
	Id           string //
	CreatedAt    string //
	UpdatedAt    string //
	DeletedAt    string //
	Ip           string // 请求ip
	Method       string // 请求方法
	Path         string // 请求路径
	Status       string // 请求状态
	Latency      string // 延迟，单位毫秒
	Agent        string // 代理
	ErrorMessage string // 错误信息
	Body         string // 请求Body
	Resp         string // 响应Body
	UserId       string // 用户id
}

// sysOperationRecordsColumns holds the columns for the table sys_operation_records.
var sysOperationRecordsColumns = SysOperationRecordsColumns{
	Id:           "id",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
	DeletedAt:    "deleted_at",
	Ip:           "ip",
	Method:       "method",
	Path:         "path",
	Status:       "status",
	Latency:      "latency",
	Agent:        "agent",
	ErrorMessage: "error_message",
	Body:         "body",
	Resp:         "resp",
	UserId:       "user_id",
}

// NewSysOperationRecordsDao creates and returns a new DAO object for table data access.
func NewSysOperationRecordsDao(handlers ...gdb.ModelHandler) *SysOperationRecordsDao {
	return &SysOperationRecordsDao{
		group:    "default",
		table:    "sys_operation_records",
		columns:  sysOperationRecordsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysOperationRecordsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysOperationRecordsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysOperationRecordsDao) Columns() SysOperationRecordsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysOperationRecordsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysOperationRecordsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysOperationRecordsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
