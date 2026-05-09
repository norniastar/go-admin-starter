// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysUserAuthorityDao is the data access object for the table sys_user_authority.
type SysUserAuthorityDao struct {
	table    string                  // table is the underlying table name of the DAO.
	group    string                  // group is the database configuration group name of the current DAO.
	columns  SysUserAuthorityColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler      // handlers for customized model modification.
}

// SysUserAuthorityColumns defines and stores column names for the table sys_user_authority.
type SysUserAuthorityColumns struct {
	SysUserId               string // 用户ID
	SysAuthorityAuthorityId string // 角色ID
}

// sysUserAuthorityColumns holds the columns for the table sys_user_authority.
var sysUserAuthorityColumns = SysUserAuthorityColumns{
	SysUserId:               "sys_user_id",
	SysAuthorityAuthorityId: "sys_authority_authority_id",
}

// NewSysUserAuthorityDao creates and returns a new DAO object for table data access.
func NewSysUserAuthorityDao(handlers ...gdb.ModelHandler) *SysUserAuthorityDao {
	return &SysUserAuthorityDao{
		group:    "default",
		table:    "sys_user_authority",
		columns:  sysUserAuthorityColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysUserAuthorityDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysUserAuthorityDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysUserAuthorityDao) Columns() SysUserAuthorityColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysUserAuthorityDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysUserAuthorityDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysUserAuthorityDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
