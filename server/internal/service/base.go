package service

import (
	"context"

	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/model/output"
)

type IBase interface {
	Login(ctx context.Context, in input.LoginInput) (output.LoginOutput, error)
	Logout(ctx context.Context) error
	UserInfo(ctx context.Context) (output.UserInfoOutput, error)
	Menus(ctx context.Context) (output.MenusOutput, error)
}

var localBase IBase

func Base() IBase {
	if localBase == nil {
		panic("service Base is not registered")
	}
	return localBase
}

func RegisterBase(i IBase) {
	localBase = i
}
