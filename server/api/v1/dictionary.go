package v1

import "github.com/gogf/gf/v2/frame/g"

type DictionaryPayload struct {
	Name        string `json:"name" v:"required#请输入字典名"`
	Type        string `json:"type" v:"required#请输入字典类型"`
	Status      int    `json:"status"`
	Description string `json:"description"`
}

type DictionaryCreateReq struct {
	g.Meta `path:"/dictionaries/create" method:"post" tags:"字典管理" summary:"创建字典"`
	DictionaryPayload
}
type DictionaryCreateRes struct {
	Id uint64 `json:"id"`
}
type DictionaryGetListReq struct {
	g.Meta         `path:"/dictionaries/get-list" method:"post" tags:"字典管理" summary:"获取字典列表"`
	Page, PageSize int
	Name, Type     string
}
type DictionaryGetListRes struct {
	List                  interface{} `json:"list"`
	Total, Page, PageSize int
}
type DictionaryGetDetailReq struct {
	g.Meta `path:"/dictionaries/get-detail" method:"get" tags:"字典管理" summary:"获取字典详情"`
	Id     uint64 `json:"id" v:"required#请选择字典"`
}
type DictionaryGetDetailRes struct {
	Dictionary interface{} `json:"dictionary"`
}
type DictionaryUpdateReq struct {
	g.Meta `path:"/dictionaries/update" method:"put" tags:"字典管理" summary:"更新字典"`
	Id     uint64 `json:"id" v:"required#请选择字典"`
	DictionaryPayload
}
type DictionaryUpdateRes = EmptyRes
type DictionaryDeleteReq struct {
	g.Meta `path:"/dictionaries/delete" method:"delete" tags:"字典管理" summary:"删除字典"`
	Id     uint64 `json:"id" v:"required#请选择字典"`
}
type DictionaryDeleteRes = EmptyRes

type DictionaryDetailPayload struct {
	Label           string `json:"label" v:"required#请输入展示值"`
	Value           int64  `json:"value"`
	Extend          string `json:"extend"`
	Status          int    `json:"status"`
	Sort            int64  `json:"sort"`
	SysDictionaryId uint64 `json:"sysDictionaryId" v:"required#请选择字典"`
}
type DictionaryDetailCreateReq struct {
	g.Meta `path:"/dictionary-details/create" method:"post" tags:"字典详情" summary:"创建字典详情"`
	DictionaryDetailPayload
}
type DictionaryDetailCreateRes struct {
	Id uint64 `json:"id"`
}
type DictionaryDetailGetListReq struct {
	g.Meta          `path:"/dictionary-details/get-list" method:"post" tags:"字典详情" summary:"获取字典详情列表"`
	Page, PageSize  int
	SysDictionaryId uint64
}
type DictionaryDetailGetListRes struct {
	List                  interface{} `json:"list"`
	Total, Page, PageSize int
}
type DictionaryDetailGetDetailReq struct {
	g.Meta `path:"/dictionary-details/get-detail" method:"get" tags:"字典详情" summary:"获取字典详情"`
	Id     uint64 `json:"id" v:"required#请选择字典详情"`
}
type DictionaryDetailGetDetailRes struct {
	Detail interface{} `json:"detail"`
}
type DictionaryDetailGetByTypeReq struct {
	g.Meta `path:"/dictionary-details/get-by-type" method:"get" tags:"字典详情" summary:"按类型获取字典详情"`
	Type   string `json:"type" v:"required#请输入字典类型"`
}
type DictionaryDetailGetByTypeRes struct {
	List interface{} `json:"list"`
}
type DictionaryDetailUpdateReq struct {
	g.Meta `path:"/dictionary-details/update" method:"put" tags:"字典详情" summary:"更新字典详情"`
	Id     uint64 `json:"id" v:"required#请选择字典详情"`
	DictionaryDetailPayload
}
type DictionaryDetailUpdateRes = EmptyRes
type DictionaryDetailDeleteReq struct {
	g.Meta `path:"/dictionary-details/delete" method:"delete" tags:"字典详情" summary:"删除字典详情"`
	Id     uint64 `json:"id" v:"required#请选择字典详情"`
}
type DictionaryDetailDeleteRes = EmptyRes
