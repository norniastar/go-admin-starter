package service

import (
	"context"

	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/model/output"
)

type IUser interface {
	Create(ctx context.Context, in input.UserCreateInput) (output.UserCreateOutput, error)
	GetList(ctx context.Context, in input.UserListInput) (output.UserListOutput, error)
	GetDetail(ctx context.Context, in input.UserDetailInput) (output.UserDetailOutput, error)
	Update(ctx context.Context, in input.UserUpdateInput) error
	Delete(ctx context.Context, in input.UserDetailInput) error
	SetAuthorities(ctx context.Context, in input.UserSetAuthoritiesInput) error
	ChangePassword(ctx context.Context, in input.UserChangePasswordInput) error
	UpdateStatus(ctx context.Context, in input.UserUpdateStatusInput) error
}

var localUser IUser

func User() IUser {
	if localUser == nil {
		panic("service User is not registered")
	}
	return localUser
}

func RegisterUser(i IUser) {
	localUser = i
}
