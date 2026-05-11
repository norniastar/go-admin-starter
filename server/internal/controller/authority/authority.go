package authority

import (
	"context"

	v1 "github.com/nornia/go-admin-starter/server/api/v1"
	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/service"
)

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

func (c *Controller) Create(ctx context.Context, req *v1.AuthorityCreateReq) (res *v1.AuthorityCreateRes, err error) {
	return nil, service.Authority().Create(ctx, input.AuthorityCreateInput{
		AuthorityId:   req.AuthorityId,
		AuthorityName: req.AuthorityName,
		ParentId:      req.ParentId,
		DefaultRouter: req.DefaultRouter,
	})
}

func (c *Controller) GetList(ctx context.Context, req *v1.AuthorityGetListReq) (res *v1.AuthorityGetListRes, err error) {
	out, err := service.Authority().GetList(ctx, input.AuthorityListInput{
		PageInput:     input.PageInput{Page: req.Page, PageSize: req.PageSize},
		AuthorityName: req.AuthorityName,
	})
	if err != nil {
		return nil, err
	}
	return &v1.AuthorityGetListRes{List: out.List, Total: out.Total, Page: out.Page, PageSize: out.PageSize}, nil
}

func (c *Controller) GetDetail(ctx context.Context, req *v1.AuthorityGetDetailReq) (res *v1.AuthorityGetDetailRes, err error) {
	out, err := service.Authority().GetDetail(ctx, input.AuthorityDetailInput{AuthorityId: req.AuthorityId})
	if err != nil {
		return nil, err
	}
	return &v1.AuthorityGetDetailRes{Authority: out.Authority}, nil
}

func (c *Controller) Update(ctx context.Context, req *v1.AuthorityUpdateReq) (res *v1.AuthorityUpdateRes, err error) {
	return nil, service.Authority().Update(ctx, input.AuthorityUpdateInput{
		AuthorityId:   req.AuthorityId,
		AuthorityName: req.AuthorityName,
		ParentId:      req.ParentId,
		DefaultRouter: req.DefaultRouter,
	})
}

func (c *Controller) Delete(ctx context.Context, req *v1.AuthorityDeleteReq) (res *v1.AuthorityDeleteRes, err error) {
	return nil, service.Authority().Delete(ctx, input.AuthorityDeleteInput{AuthorityId: req.AuthorityId})
}

func (c *Controller) Copy(ctx context.Context, req *v1.AuthorityCopyReq) (res *v1.AuthorityCopyRes, err error) {
	return nil, service.Authority().Copy(ctx, input.AuthorityCopyInput{
		SourceAuthorityId: req.SourceAuthorityId,
		AuthorityId:       req.AuthorityId,
		AuthorityName:     req.AuthorityName,
	})
}
