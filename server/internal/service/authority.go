package service

import (
	"context"

	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/model/output"
)

type IAuthority interface {
	Create(ctx context.Context, in input.AuthorityCreateInput) error
	GetList(ctx context.Context, in input.AuthorityListInput) (output.AuthorityListOutput, error)
	GetDetail(ctx context.Context, in input.AuthorityDetailInput) (output.AuthorityDetailOutput, error)
	Update(ctx context.Context, in input.AuthorityUpdateInput) error
	Delete(ctx context.Context, in input.AuthorityDeleteInput) error
	Copy(ctx context.Context, in input.AuthorityCopyInput) error
}

var localAuthority IAuthority

func Authority() IAuthority {
	if localAuthority == nil {
		panic("service Authority is not registered")
	}
	return localAuthority
}

func RegisterAuthority(i IAuthority) {
	localAuthority = i
}
