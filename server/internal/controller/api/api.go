package api

import (
	"context"

	v1 "github.com/nornia/go-admin-starter/server/api/v1"
	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/service"
)

type Controller struct{}

func New() *Controller { return &Controller{} }

func (c *Controller) Create(ctx context.Context, req *v1.ApiCreateReq) (res *v1.ApiCreateRes, err error) {
	out, err := service.Api().Create(ctx, input.ApiCreateInput{ApiPayload: toInputPayload(req.ApiPayload)})
	if err != nil {
		return nil, err
	}
	return &v1.ApiCreateRes{Id: out.Id}, nil
}

func (c *Controller) GetList(ctx context.Context, req *v1.ApiGetListReq) (res *v1.ApiGetListRes, err error) {
	out, err := service.Api().GetList(ctx, input.ApiListInput{
		PageInput: input.PageInput{Page: req.Page, PageSize: req.PageSize},
		Path:      req.Path,
		ApiGroup:  req.ApiGroup,
		Method:    req.Method,
	})
	if err != nil {
		return nil, err
	}
	return &v1.ApiGetListRes{List: out.List, Total: out.Total, Page: out.Page, PageSize: out.PageSize}, nil
}

func (c *Controller) GetDetail(ctx context.Context, req *v1.ApiGetDetailReq) (res *v1.ApiGetDetailRes, err error) {
	out, err := service.Api().GetDetail(ctx, input.ApiDetailInput{Id: req.Id})
	if err != nil {
		return nil, err
	}
	return &v1.ApiGetDetailRes{Api: out.Api}, nil
}

func (c *Controller) GetAll(ctx context.Context, req *v1.ApiGetAllReq) (res *v1.ApiGetAllRes, err error) {
	out, err := service.Api().GetAll(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.ApiGetAllRes{List: out.List}, nil
}

func (c *Controller) Update(ctx context.Context, req *v1.ApiUpdateReq) (res *v1.ApiUpdateRes, err error) {
	return nil, service.Api().Update(ctx, input.ApiUpdateInput{Id: req.Id, ApiPayload: toInputPayload(req.ApiPayload)})
}

func (c *Controller) Delete(ctx context.Context, req *v1.ApiDeleteReq) (res *v1.ApiDeleteRes, err error) {
	return nil, service.Api().Delete(ctx, input.ApiDetailInput{Id: req.Id})
}

func (c *Controller) DeleteByIds(ctx context.Context, req *v1.ApiDeleteByIdsReq) (res *v1.ApiDeleteByIdsRes, err error) {
	return nil, service.Api().DeleteByIds(ctx, input.ApiDeleteByIdsInput{Ids: req.Ids})
}

func toInputPayload(in v1.ApiPayload) input.ApiPayload {
	return input.ApiPayload{
		Path:        in.Path,
		Description: in.Description,
		ApiGroup:    in.ApiGroup,
		Method:      in.Method,
	}
}
