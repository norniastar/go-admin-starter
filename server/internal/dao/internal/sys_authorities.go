// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysAuthoritiesDao is the data access object for the table sys_authorities.
type SysAuthoritiesDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  SysAuthoritiesColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// SysAuthoritiesColumns defines and stores column names for the table sys_authorities.
type SysAuthoritiesColumns struct {
	CreatedAt     string //
	UpdatedAt     string //
	DeletedAt     string //
	AuthorityId   string // 角色ID
	AuthorityName string // 角色名
	ParentId      string // 父角色ID
	DefaultRouter string // 默认菜单
}

// sysAuthoritiesColumns holds the columns for the table sys_authorities.
var sysAuthoritiesColumns = SysAuthoritiesColumns{
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
	DeletedAt:     "deleted_at",
	AuthorityId:   "authority_id",
	AuthorityName: "authority_name",
	ParentId:      "parent_id",
	DefaultRouter: "default_router",
}

// NewSysAuthoritiesDao creates and returns a new DAO object for table data access.
func NewSysAuthoritiesDao(handlers ...gdb.ModelHandler) *SysAuthoritiesDao {
	return &SysAuthoritiesDao{
		group:    "default",
		table:    "sys_authorities",
		columns:  sysAuthoritiesColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysAuthoritiesDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysAuthoritiesDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysAuthoritiesDao) Columns() SysAuthoritiesColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysAuthoritiesDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysAuthoritiesDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysAuthoritiesDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
