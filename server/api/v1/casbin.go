package v1

import "github.com/gogf/gf/v2/frame/g"

type CasbinPolicyPath struct {
	Path   string `json:"path"`
	Method string `json:"method"`
}

type CasbinGetPolicyPathsReq struct {
	g.Meta      `path:"/casbin/get-policy-paths" method:"post" tags:"Casbin权限" summary:"获取角色接口权限"`
	AuthorityId uint64 `json:"authorityId" v:"required#请选择角色"`
}

type CasbinGetPolicyPathsRes struct {
	Paths []CasbinPolicyPath `json:"paths"`
}

type CasbinUpdatePoliciesReq struct {
	g.Meta      `path:"/casbin/update-policies" method:"post" tags:"Casbin权限" summary:"更新角色接口权限"`
	AuthorityId uint64             `json:"authorityId" v:"required#请选择角色"`
	Paths       []CasbinPolicyPath `json:"paths"`
}

type CasbinUpdatePoliciesRes = EmptyRes
