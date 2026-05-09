// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SysDictionaryDetailsDao is the data access object for the table sys_dictionary_details.
type SysDictionaryDetailsDao struct {
	table    string                      // table is the underlying table name of the DAO.
	group    string                      // group is the database configuration group name of the current DAO.
	columns  SysDictionaryDetailsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler          // handlers for customized model modification.
}

// SysDictionaryDetailsColumns defines and stores column names for the table sys_dictionary_details.
type SysDictionaryDetailsColumns struct {
	Id              string //
	CreatedAt       string //
	UpdatedAt       string //
	DeletedAt       string //
	Label           string // 展示值
	Value           string // 字典值
	Extend          string // 扩展值
	Status          string // 启用状态
	Sort            string // 排序
	SysDictionaryId string // 关联字典ID
}

// sysDictionaryDetailsColumns holds the columns for the table sys_dictionary_details.
var sysDictionaryDetailsColumns = SysDictionaryDetailsColumns{
	Id:              "id",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
	DeletedAt:       "deleted_at",
	Label:           "label",
	Value:           "value",
	Extend:          "extend",
	Status:          "status",
	Sort:            "sort",
	SysDictionaryId: "sys_dictionary_id",
}

// NewSysDictionaryDetailsDao creates and returns a new DAO object for table data access.
func NewSysDictionaryDetailsDao(handlers ...gdb.ModelHandler) *SysDictionaryDetailsDao {
	return &SysDictionaryDetailsDao{
		group:    "default",
		table:    "sys_dictionary_details",
		columns:  sysDictionaryDetailsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *SysDictionaryDetailsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *SysDictionaryDetailsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *SysDictionaryDetailsDao) Columns() SysDictionaryDetailsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *SysDictionaryDetailsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *SysDictionaryDetailsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *SysDictionaryDetailsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
