// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// SysUserAuthority is the golang structure for table sys_user_authority.
type SysUserAuthority struct {
	SysUserId               uint64 `json:"sysUserId"               orm:"sys_user_id"                description:"用户ID"`
	SysAuthorityAuthorityId uint64 `json:"sysAuthorityAuthorityId" orm:"sys_authority_authority_id" description:"角色ID"`
}
