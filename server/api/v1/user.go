package v1

import "github.com/gogf/gf/v2/frame/g"

type UserCreateReq struct {
	g.Meta       `path:"/users/create" method:"post" tags:"用户管理" summary:"创建用户"`
	Username     string   `json:"username" v:"required#请输入用户名"`
	Password     string   `json:"password" v:"required#请输入密码"`
	NickName     string   `json:"nickName"`
	HeaderImg    string   `json:"headerImg"`
	AuthorityId  uint64   `json:"authorityId" v:"required#请选择默认角色"`
	AuthorityIds []uint64 `json:"authorityIds"`
	Phone        string   `json:"phone"`
	Email        string   `json:"email"`
	Enable       int64    `json:"enable"`
}

type UserCreateRes struct {
	Id uint64 `json:"id"`
}

type UserGetListReq struct {
	g.Meta   `path:"/users/get-list" method:"post" tags:"用户管理" summary:"获取用户列表"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
	Username string `json:"username"`
	NickName string `json:"nickName"`
	Enable   int64  `json:"enable"`
}

type UserGetListRes struct {
	List     interface{} `json:"list"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"pageSize"`
}

type UserGetDetailReq struct {
	g.Meta `path:"/users/get-detail" method:"get" tags:"用户管理" summary:"获取用户详情"`
	Id     uint64 `json:"id" v:"required#请选择用户"`
}

type UserGetDetailRes struct {
	User interface{} `json:"user"`
}

type UserUpdateReq struct {
	g.Meta      `path:"/users/update" method:"put" tags:"用户管理" summary:"更新用户"`
	Id          uint64 `json:"id" v:"required#请选择用户"`
	Username    string `json:"username" v:"required#请输入用户名"`
	NickName    string `json:"nickName"`
	HeaderImg   string `json:"headerImg"`
	AuthorityId uint64 `json:"authorityId" v:"required#请选择默认角色"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	Enable      int64  `json:"enable"`
}

type UserUpdateRes = EmptyRes

type UserDeleteReq struct {
	g.Meta `path:"/users/delete" method:"delete" tags:"用户管理" summary:"删除用户"`
	Id     uint64 `json:"id" v:"required#请选择用户"`
}

type UserDeleteRes = EmptyRes

type UserSetAuthoritiesReq struct {
	g.Meta       `path:"/users/set-authorities" method:"post" tags:"用户管理" summary:"设置用户角色"`
	Id           uint64   `json:"id" v:"required#请选择用户"`
	AuthorityId  uint64   `json:"authorityId" v:"required#请选择默认角色"`
	AuthorityIds []uint64 `json:"authorityIds" v:"required#请选择角色"`
}

type UserSetAuthoritiesRes = EmptyRes

type UserChangePasswordReq struct {
	g.Meta   `path:"/users/change-password" method:"post" tags:"用户管理" summary:"修改用户密码"`
	Id       uint64 `json:"id" v:"required#请选择用户"`
	Password string `json:"password" v:"required#请输入新密码"`
}

type UserChangePasswordRes = EmptyRes

type UserUpdateStatusReq struct {
	g.Meta `path:"/users/update-status" method:"put" tags:"用户管理" summary:"更新用户状态"`
	Id     uint64 `json:"id" v:"required#请选择用户"`
	Enable int64  `json:"enable" v:"required#请选择状态"`
}

type UserUpdateStatusRes = EmptyRes
