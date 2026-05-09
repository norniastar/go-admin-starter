// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ExaFileUploadAndDownloads is the golang structure for table exa_file_upload_and_downloads.
type ExaFileUploadAndDownloads struct {
	Id          uint64      `json:"id"          orm:"id"           description:""`
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:""`
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:""`
	DeletedAt   *gtime.Time `json:"deletedAt"   orm:"deleted_at"   description:""`
	Name        string      `json:"name"        orm:"name"         description:"文件名"`
	Url         string      `json:"url"         orm:"url"          description:"文件地址"`
	Tag         string      `json:"tag"         orm:"tag"          description:"文件标签"`
	FileKey     string      `json:"fileKey"     orm:"file_key"     description:"文件唯一标识"`
	FileType    string      `json:"fileType"    orm:"file_type"    description:"文件类型"`
	FileSize    int64       `json:"fileSize"    orm:"file_size"    description:"文件大小"`
	StorageType string      `json:"storageType" orm:"storage_type" description:"存储类型 local/minio/oss/cos"`
}
