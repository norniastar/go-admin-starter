// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ExaFileUploadAndDownloads is the golang structure of table exa_file_upload_and_downloads for DAO operations like Where/Data.
type ExaFileUploadAndDownloads struct {
	g.Meta      `orm:"table:exa_file_upload_and_downloads, do:true"`
	Id          any         //
	CreatedAt   *gtime.Time //
	UpdatedAt   *gtime.Time //
	DeletedAt   *gtime.Time //
	Name        any         // 文件名
	Url         any         // 文件地址
	Tag         any         // 文件标签
	FileKey     any         // 文件唯一标识
	FileType    any         // 文件类型
	FileSize    any         // 文件大小
	StorageType any         // 存储类型 local/minio/oss/cos
}
