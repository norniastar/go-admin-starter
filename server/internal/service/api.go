package service

import (
	"context"

	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/model/output"
)

type IApi interface {
	Create(ctx context.Context, in input.ApiCreateInput) (output.ApiCreateOutput, error)
	GetList(ctx context.Context, in input.ApiListInput) (output.ApiListOutput, error)
	GetDetail(ctx context.Context, in input.ApiDetailInput) (output.ApiDetailOutput, error)
	GetAll(ctx context.Context) (output.ApiAllOutput, error)
	Update(ctx context.Context, in input.ApiUpdateInput) error
	Delete(ctx context.Context, in input.ApiDetailInput) error
	DeleteByIds(ctx context.Context, in input.ApiDeleteByIdsInput) error
}

var localApi IApi

func Api() IApi {
	if localApi == nil {
		panic("service Api is not registered")
	}
	return localApi
}

func RegisterApi(i IApi) { localApi = i }
