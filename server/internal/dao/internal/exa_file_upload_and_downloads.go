// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ExaFileUploadAndDownloadsDao is the data access object for the table exa_file_upload_and_downloads.
type ExaFileUploadAndDownloadsDao struct {
	table    string                           // table is the underlying table name of the DAO.
	group    string                           // group is the database configuration group name of the current DAO.
	columns  ExaFileUploadAndDownloadsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler               // handlers for customized model modification.
}

// ExaFileUploadAndDownloadsColumns defines and stores column names for the table exa_file_upload_and_downloads.
type ExaFileUploadAndDownloadsColumns struct {
	Id          string //
	CreatedAt   string //
	UpdatedAt   string //
	DeletedAt   string //
	Name        string // 文件名
	Url         string // 文件地址
	Tag         string // 文件标签
	FileKey     string // 文件唯一标识
	FileType    string // 文件类型
	FileSize    string // 文件大小
	StorageType string // 存储类型 local/minio/oss/cos
}

// exaFileUploadAndDownloadsColumns holds the columns for the table exa_file_upload_and_downloads.
var exaFileUploadAndDownloadsColumns = ExaFileUploadAndDownloadsColumns{
	Id:          "id",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	DeletedAt:   "deleted_at",
	Name:        "name",
	Url:         "url",
	Tag:         "tag",
	FileKey:     "file_key",
	FileType:    "file_type",
	FileSize:    "file_size",
	StorageType: "storage_type",
}

// NewExaFileUploadAndDownloadsDao creates and returns a new DAO object for table data access.
func NewExaFileUploadAndDownloadsDao(handlers ...gdb.ModelHandler) *ExaFileUploadAndDownloadsDao {
	return &ExaFileUploadAndDownloadsDao{
		group:    "default",
		table:    "exa_file_upload_and_downloads",
		columns:  exaFileUploadAndDownloadsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ExaFileUploadAndDownloadsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ExaFileUploadAndDownloadsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ExaFileUploadAndDownloadsDao) Columns() ExaFileUploadAndDownloadsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ExaFileUploadAndDownloadsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ExaFileUploadAndDownloadsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *ExaFileUploadAndDownloadsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
