package v1

import "github.com/gogf/gf/v2/frame/g"

type ApiPayload struct {
	Path        string `json:"path" v:"required#请输入接口路径"`
	Description string `json:"description"`
	ApiGroup    string `json:"apiGroup"`
	Method      string `json:"method" v:"required#请选择请求方法"`
}

type ApiCreateReq struct {
	g.Meta `path:"/apis/create" method:"post" tags:"API管理" summary:"创建API"`
	ApiPayload
}
type ApiCreateRes struct {
	Id uint64 `json:"id"`
}

type ApiGetListReq struct {
	g.Meta   `path:"/apis/get-list" method:"post" tags:"API管理" summary:"获取API列表"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
	Path     string `json:"path"`
	ApiGroup string `json:"apiGroup"`
	Method   string `json:"method"`
}
type ApiGetListRes struct {
	List     interface{} `json:"list"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"pageSize"`
}

type ApiGetDetailReq struct {
	g.Meta `path:"/apis/get-detail" method:"get" tags:"API管理" summary:"获取API详情"`
	Id     uint64 `json:"id" v:"required#请选择API"`
}
type ApiGetDetailRes struct {
	Api interface{} `json:"api"`
}

type ApiGetAllReq struct {
	g.Meta `path:"/apis/get-all" method:"get" tags:"API管理" summary:"获取全部API"`
}
type ApiGetAllRes struct {
	List interface{} `json:"list"`
}

type ApiUpdateReq struct {
	g.Meta `path:"/apis/update" method:"put" tags:"API管理" summary:"更新API"`
	Id     uint64 `json:"id" v:"required#请选择API"`
	ApiPayload
}
type ApiUpdateRes = EmptyRes

type ApiDeleteReq struct {
	g.Meta `path:"/apis/delete" method:"delete" tags:"API管理" summary:"删除API"`
	Id     uint64 `json:"id" v:"required#请选择API"`
}
type ApiDeleteRes = EmptyRes

type ApiDeleteByIdsReq struct {
	g.Meta `path:"/apis/delete-by-ids" method:"delete" tags:"API管理" summary:"批量删除API"`
	Ids    []uint64 `json:"ids" v:"required#请选择API"`
}
type ApiDeleteByIdsRes = EmptyRes
