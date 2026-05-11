package v1

import "github.com/gogf/gf/v2/frame/g"

type OperationRecordGetListReq struct {
	g.Meta         `path:"/operation-records/get-list" method:"post" tags:"操作日志" summary:"获取操作日志"`
	Page, PageSize int
	Path, Method   string
}
type OperationRecordGetListRes struct {
	List                  interface{} `json:"list"`
	Total, Page, PageSize int
}
type OperationRecordGetDetailReq struct {
	g.Meta `path:"/operation-records/get-detail" method:"get" tags:"操作日志" summary:"获取操作日志详情"`
	Id     uint64 `json:"id" v:"required#请选择日志"`
}
type OperationRecordGetDetailRes struct {
	Record interface{} `json:"record"`
}
type OperationRecordDeleteReq struct {
	g.Meta `path:"/operation-records/delete" method:"delete" tags:"操作日志" summary:"删除操作日志"`
	Id     uint64 `json:"id" v:"required#请选择日志"`
}
type OperationRecordDeleteRes = EmptyRes
type OperationRecordDeleteByIdsReq struct {
	g.Meta `path:"/operation-records/delete-by-ids" method:"delete" tags:"操作日志" summary:"批量删除操作日志"`
	Ids    []uint64 `json:"ids" v:"required#请选择日志"`
}
type OperationRecordDeleteByIdsRes = EmptyRes

type LoginLogGetListReq struct {
	g.Meta         `path:"/login-logs/get-list" method:"post" tags:"登录日志" summary:"获取登录日志"`
	Page, PageSize int
	Username       string
	Status         int
}
type LoginLogGetListRes struct {
	List                  interface{} `json:"list"`
	Total, Page, PageSize int
}
type LoginLogGetDetailReq struct {
	g.Meta `path:"/login-logs/get-detail" method:"get" tags:"登录日志" summary:"获取登录日志详情"`
	Id     uint64 `json:"id" v:"required#请选择日志"`
}
type LoginLogGetDetailRes struct {
	Log interface{} `json:"log"`
}
type LoginLogDeleteReq struct {
	g.Meta `path:"/login-logs/delete" method:"delete" tags:"登录日志" summary:"删除登录日志"`
	Id     uint64 `json:"id" v:"required#请选择日志"`
}
type LoginLogDeleteRes = EmptyRes
type LoginLogDeleteByIdsReq struct {
	g.Meta `path:"/login-logs/delete-by-ids" method:"delete" tags:"登录日志" summary:"批量删除登录日志"`
	Ids    []uint64 `json:"ids" v:"required#请选择日志"`
}
type LoginLogDeleteByIdsRes = EmptyRes
