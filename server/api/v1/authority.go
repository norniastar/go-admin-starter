package v1

import "github.com/gogf/gf/v2/frame/g"

type AuthorityCreateReq struct {
	g.Meta        `path:"/authorities/create" method:"post" tags:"角色管理" summary:"创建角色"`
	AuthorityId   uint64 `json:"authorityId" v:"required#请输入角色ID"`
	AuthorityName string `json:"authorityName" v:"required#请输入角色名"`
	ParentId      uint64 `json:"parentId"`
	DefaultRouter string `json:"defaultRouter"`
}

type AuthorityCreateRes = EmptyRes

type AuthorityGetListReq struct {
	g.Meta        `path:"/authorities/get-list" method:"post" tags:"角色管理" summary:"获取角色列表"`
	Page          int    `json:"page"`
	PageSize      int    `json:"pageSize"`
	AuthorityName string `json:"authorityName"`
}

type AuthorityGetListRes struct {
	List     interface{} `json:"list"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"pageSize"`
}

type AuthorityGetDetailReq struct {
	g.Meta      `path:"/authorities/get-detail" method:"get" tags:"角色管理" summary:"获取角色详情"`
	AuthorityId uint64 `json:"authorityId" v:"required#请选择角色"`
}

type AuthorityGetDetailRes struct {
	Authority interface{} `json:"authority"`
}

type AuthorityUpdateReq struct {
	g.Meta        `path:"/authorities/update" method:"put" tags:"角色管理" summary:"更新角色"`
	AuthorityId   uint64 `json:"authorityId" v:"required#请选择角色"`
	AuthorityName string `json:"authorityName" v:"required#请输入角色名"`
	ParentId      uint64 `json:"parentId"`
	DefaultRouter string `json:"defaultRouter"`
}

type AuthorityUpdateRes = EmptyRes

type AuthorityDeleteReq struct {
	g.Meta      `path:"/authorities/delete" method:"delete" tags:"角色管理" summary:"删除角色"`
	AuthorityId uint64 `json:"authorityId" v:"required#请选择角色"`
}

type AuthorityDeleteRes = EmptyRes

type AuthorityCopyReq struct {
	g.Meta            `path:"/authorities/copy" method:"post" tags:"角色管理" summary:"复制角色"`
	SourceAuthorityId uint64 `json:"sourceAuthorityId" v:"required#请选择源角色"`
	AuthorityId       uint64 `json:"authorityId" v:"required#请输入新角色ID"`
	AuthorityName     string `json:"authorityName" v:"required#请输入新角色名"`
}

type AuthorityCopyRes = EmptyRes
