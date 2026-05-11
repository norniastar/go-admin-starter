package v1

import "github.com/gogf/gf/v2/frame/g"

type UserPreferenceGetCurrentReq struct {
	g.Meta `path:"/user-preferences/get-current" method:"get" tags:"用户偏好" summary:"获取当前用户偏好"`
}
type UserPreferenceGetCurrentRes struct {
	Preferences interface{} `json:"preferences"`
}
type UserPreferenceUpdateCurrentReq struct {
	g.Meta      `path:"/user-preferences/update-current" method:"put" tags:"用户偏好" summary:"更新当前用户偏好"`
	ThemeMode   string `json:"themeMode" v:"required#请选择主题"`
	SidebarMode string `json:"sidebarMode" v:"required#请选择侧边栏模式"`
	LayoutMode  string `json:"layoutMode" v:"required#请选择布局模式"`
}
type UserPreferenceUpdateCurrentRes = EmptyRes
