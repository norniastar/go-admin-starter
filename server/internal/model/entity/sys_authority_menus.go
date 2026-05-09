// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// SysAuthorityMenus is the golang structure for table sys_authority_menus.
type SysAuthorityMenus struct {
	SysAuthorityAuthorityId uint64 `json:"sysAuthorityAuthorityId" orm:"sys_authority_authority_id" description:"角色ID"`
	SysBaseMenuId           uint64 `json:"sysBaseMenuId"           orm:"sys_base_menu_id"           description:"菜单ID"`
}
