package v1

import "github.com/gogf/gf/v2/frame/g"

type EmptyRes struct{}

type Response struct {
	Code int         `json:"code"`
	Data interface{} `json:"data"`
	Msg  string      `json:"msg"`
}

type BaseLoginReq struct {
	g.Meta   `path:"/base/login" method:"post" tags:"登录认证" summary:"用户登录"`
	Username string `json:"username" v:"required#请输入用户名"`
	Password string `json:"password" v:"required#请输入密码"`
}

type BaseLoginRes struct {
	AccessToken string `json:"accessToken"`
}

type BaseLogoutReq struct {
	g.Meta `path:"/base/logout" method:"post" tags:"登录认证" summary:"用户登出"`
}

type BaseLogoutRes = EmptyRes

type BaseUserInfoReq struct {
	g.Meta `path:"/base/user-info" method:"get" tags:"登录认证" summary:"获取当前用户信息"`
}

type BaseUserInfoRes struct {
	User        interface{} `json:"user"`
	Authorities interface{} `json:"authorities"`
	Preferences interface{} `json:"preferences"`
}

type BaseMenusReq struct {
	g.Meta `path:"/base/menus" method:"get" tags:"登录认证" summary:"获取当前用户菜单"`
}

type BaseMenusRes struct {
	Menus interface{} `json:"menus"`
}
