// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// SysUsers is the golang structure for table sys_users.
type SysUsers struct {
	Id          uint64      `json:"id"          orm:"id"           description:""`
	CreatedAt   *gtime.Time `json:"createdAt"   orm:"created_at"   description:""`
	UpdatedAt   *gtime.Time `json:"updatedAt"   orm:"updated_at"   description:""`
	DeletedAt   *gtime.Time `json:"deletedAt"   orm:"deleted_at"   description:""`
	Uuid        string      `json:"uuid"        orm:"uuid"         description:"用户UUID"`
	Username    string      `json:"username"    orm:"username"     description:"用户登录名"`
	Password    string      `json:"password"    orm:"password"     description:"用户登录密码"`
	NickName    string      `json:"nickName"    orm:"nick_name"    description:"用户昵称"`
	HeaderImg   string      `json:"headerImg"   orm:"header_img"   description:"用户头像"`
	AuthorityId uint64      `json:"authorityId" orm:"authority_id" description:"用户默认角色ID"`
	Phone       string      `json:"phone"       orm:"phone"        description:"用户手机号"`
	Email       string      `json:"email"       orm:"email"        description:"用户邮箱"`
	Enable      int64       `json:"enable"      orm:"enable"       description:"用户是否被冻结 1正常 2冻结"`
}
