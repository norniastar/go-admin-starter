package v1

import "github.com/gogf/gf/v2/frame/g"

type FileUploadReq struct {
	g.Meta `path:"/files/upload" method:"post" mime:"multipart/form-data" tags:"文件管理" summary:"上传文件"`
	Tag    string `json:"tag"`
}
type FileUploadRes struct {
	File interface{} `json:"file"`
}
type FileGetListReq struct {
	g.Meta         `path:"/files/get-list" method:"post" tags:"文件管理" summary:"获取文件列表"`
	Page, PageSize int
	Name, Tag      string
}
type FileGetListRes struct {
	List                  interface{} `json:"list"`
	Total, Page, PageSize int
}
type FileGetDetailReq struct {
	g.Meta `path:"/files/get-detail" method:"get" tags:"文件管理" summary:"获取文件详情"`
	Id     uint64 `json:"id" v:"required#请选择文件"`
}
type FileGetDetailRes struct {
	File interface{} `json:"file"`
}
type FileDeleteReq struct {
	g.Meta `path:"/files/delete" method:"delete" tags:"文件管理" summary:"删除文件"`
	Id     uint64 `json:"id" v:"required#请选择文件"`
}
type FileDeleteRes = EmptyRes
type FileDeleteByIdsReq struct {
	g.Meta `path:"/files/delete-by-ids" method:"delete" tags:"文件管理" summary:"批量删除文件"`
	Ids    []uint64 `json:"ids" v:"required#请选择文件"`
}
type FileDeleteByIdsRes = EmptyRes
