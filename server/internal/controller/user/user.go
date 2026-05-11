package user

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

func (c *Controller) Create(ctx context.Context, req *v1.UserCreateReq) (res *v1.UserCreateRes, err error) {
	out, err := service.User().Create(ctx, input.UserCreateInput{
		Username:     req.Username,
		Password:     req.Password,
		NickName:     req.NickName,
		HeaderImg:    req.HeaderImg,
		AuthorityId:  req.AuthorityId,
		AuthorityIds: req.AuthorityIds,
		Phone:        req.Phone,
		Email:        req.Email,
		Enable:       req.Enable,
	})
	if err != nil {
		return nil, err
	}
	return &v1.UserCreateRes{Id: out.Id}, nil
}

func (c *Controller) GetList(ctx context.Context, req *v1.UserGetListReq) (res *v1.UserGetListRes, err error) {
	out, err := service.User().GetList(ctx, input.UserListInput{
		PageInput: input.PageInput{Page: req.Page, PageSize: req.PageSize},
		Username:  req.Username,
		NickName:  req.NickName,
		Enable:    req.Enable,
	})
	if err != nil {
		return nil, err
	}
	return &v1.UserGetListRes{List: out.List, Total: out.Total, Page: out.Page, PageSize: out.PageSize}, nil
}

func (c *Controller) GetDetail(ctx context.Context, req *v1.UserGetDetailReq) (res *v1.UserGetDetailRes, err error) {
	out, err := service.User().GetDetail(ctx, input.UserDetailInput{Id: req.Id})
	if err != nil {
		return nil, err
	}
	return &v1.UserGetDetailRes{User: out.User}, nil
}

func (c *Controller) Update(ctx context.Context, req *v1.UserUpdateReq) (res *v1.UserUpdateRes, err error) {
	return nil, service.User().Update(ctx, input.UserUpdateInput{
		Id:          req.Id,
		Username:    req.Username,
		NickName:    req.NickName,
		HeaderImg:   req.HeaderImg,
		AuthorityId: req.AuthorityId,
		Phone:       req.Phone,
		Email:       req.Email,
		Enable:      req.Enable,
	})
}

func (c *Controller) Delete(ctx context.Context, req *v1.UserDeleteReq) (res *v1.UserDeleteRes, err error) {
	return nil, service.User().Delete(ctx, input.UserDetailInput{Id: req.Id})
}

func (c *Controller) SetAuthorities(ctx context.Context, req *v1.UserSetAuthoritiesReq) (res *v1.UserSetAuthoritiesRes, err error) {
	return nil, service.User().SetAuthorities(ctx, input.UserSetAuthoritiesInput{
		Id:           req.Id,
		AuthorityId:  req.AuthorityId,
		AuthorityIds: req.AuthorityIds,
	})
}

func (c *Controller) ChangePassword(ctx context.Context, req *v1.UserChangePasswordReq) (res *v1.UserChangePasswordRes, err error) {
	return nil, service.User().ChangePassword(ctx, input.UserChangePasswordInput{Id: req.Id, Password: req.Password})
}

func (c *Controller) UpdateStatus(ctx context.Context, req *v1.UserUpdateStatusReq) (res *v1.UserUpdateStatusRes, err error) {
	return nil, service.User().UpdateStatus(ctx, input.UserUpdateStatusInput{Id: req.Id, Enable: req.Enable})
}
