package v1

import "github.com/gogf/gf/v2/frame/g"

type MenuPayload struct {
	ParentId   uint64 `json:"parentId"`
	Path       string `json:"path"`
	Name       string `json:"name"`
	Hidden     bool   `json:"hidden"`
	Component  string `json:"component"`
	Sort       int64  `json:"sort"`
	ActiveName string `json:"activeName"`
	KeepAlive  bool   `json:"keepAlive"`
	Title      string `json:"title"`
	Icon       string `json:"icon"`
}

type MenuCreateReq struct {
	g.Meta `path:"/menus/create" method:"post" tags:"菜单管理" summary:"创建菜单"`
	MenuPayload
}
type MenuCreateRes struct {
	Id uint64 `json:"id"`
}

type MenuGetListReq struct {
	g.Meta `path:"/menus/get-list" method:"post" tags:"菜单管理" summary:"获取菜单列表"`
}
type MenuGetListRes struct {
	List interface{} `json:"list"`
}

type MenuGetTreeReq struct {
	g.Meta `path:"/menus/get-tree" method:"post" tags:"菜单管理" summary:"获取菜单树"`
}
type MenuGetTreeRes struct {
	Tree interface{} `json:"tree"`
}

type MenuGetDetailReq struct {
	g.Meta `path:"/menus/get-detail" method:"get" tags:"菜单管理" summary:"获取菜单详情"`
	Id     uint64 `json:"id" v:"required#请选择菜单"`
}
type MenuGetDetailRes struct {
	Menu interface{} `json:"menu"`
}

type MenuUpdateReq struct {
	g.Meta `path:"/menus/update" method:"put" tags:"菜单管理" summary:"更新菜单"`
	Id     uint64 `json:"id" v:"required#请选择菜单"`
	MenuPayload
}
type MenuUpdateRes = EmptyRes

type MenuDeleteReq struct {
	g.Meta `path:"/menus/delete" method:"delete" tags:"菜单管理" summary:"删除菜单"`
	Id     uint64 `json:"id" v:"required#请选择菜单"`
}
type MenuDeleteRes = EmptyRes

type MenuGetAuthorityMenusReq struct {
	g.Meta      `path:"/menus/get-authority-menus" method:"post" tags:"菜单管理" summary:"获取角色菜单"`
	AuthorityId uint64 `json:"authorityId" v:"required#请选择角色"`
}
type MenuGetAuthorityMenusRes struct {
	MenuIds []uint64 `json:"menuIds"`
}

type MenuSetAuthorityMenusReq struct {
	g.Meta      `path:"/menus/set-authority-menus" method:"post" tags:"菜单管理" summary:"设置角色菜单"`
	AuthorityId uint64   `json:"authorityId" v:"required#请选择角色"`
	MenuIds     []uint64 `json:"menuIds"`
}
type MenuSetAuthorityMenusRes = EmptyRes
