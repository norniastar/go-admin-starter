package v1

import "github.com/gogf/gf/v2/frame/g"

type ConfigPayload struct {
	ConfigName  string `json:"configName" v:"required#请输入配置名称"`
	ConfigKey   string `json:"configKey" v:"required#请输入配置键名"`
	ConfigValue string `json:"configValue"`
	ConfigType  int    `json:"configType"`
	Remark      string `json:"remark"`
}

type ConfigCreateReq struct {
	g.Meta `path:"/configs/create" method:"post" tags:"系统配置" summary:"创建配置"`
	ConfigPayload
}
type ConfigCreateRes struct {
	Id uint64 `json:"id"`
}
type ConfigGetListReq struct {
	g.Meta                `path:"/configs/get-list" method:"post" tags:"系统配置" summary:"获取配置列表"`
	Page, PageSize        int
	ConfigName, ConfigKey string
}
type ConfigGetListRes struct {
	List                  interface{} `json:"list"`
	Total, Page, PageSize int
}
type ConfigGetDetailReq struct {
	g.Meta `path:"/configs/get-detail" method:"get" tags:"系统配置" summary:"获取配置详情"`
	Id     uint64 `json:"id" v:"required#请选择配置"`
}
type ConfigGetDetailRes struct {
	Config interface{} `json:"config"`
}
type ConfigGetByKeyReq struct {
	g.Meta    `path:"/configs/get-by-key" method:"get" tags:"系统配置" summary:"按键获取配置"`
	ConfigKey string `json:"configKey" v:"required#请输入配置键名"`
}
type ConfigGetByKeyRes struct {
	Config interface{} `json:"config"`
}
type ConfigUpdateReq struct {
	g.Meta `path:"/configs/update" method:"put" tags:"系统配置" summary:"更新配置"`
	Id     uint64 `json:"id" v:"required#请选择配置"`
	ConfigPayload
}
type ConfigUpdateRes = EmptyRes
type ConfigDeleteReq struct {
	g.Meta `path:"/configs/delete" method:"delete" tags:"系统配置" summary:"删除配置"`
	Id     uint64 `json:"id" v:"required#请选择配置"`
}
type ConfigDeleteRes = EmptyRes
