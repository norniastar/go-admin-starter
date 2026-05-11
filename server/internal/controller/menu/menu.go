package menu

import (
	"context"

	v1 "github.com/nornia/go-admin-starter/server/api/v1"
	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/service"
)

type Controller struct{}

func New() *Controller { return &Controller{} }

func (c *Controller) Create(ctx context.Context, req *v1.MenuCreateReq) (res *v1.MenuCreateRes, err error) {
	out, err := service.Menu().Create(ctx, input.MenuCreateInput{MenuPayload: toInputPayload(req.MenuPayload)})
	if err != nil {
		return nil, err
	}
	return &v1.MenuCreateRes{Id: out.Id}, nil
}

func (c *Controller) GetList(ctx context.Context, req *v1.MenuGetListReq) (res *v1.MenuGetListRes, err error) {
	out, err := service.Menu().GetList(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.MenuGetListRes{List: out.List}, nil
}

func (c *Controller) GetTree(ctx context.Context, req *v1.MenuGetTreeReq) (res *v1.MenuGetTreeRes, err error) {
	out, err := service.Menu().GetTree(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.MenuGetTreeRes{Tree: out.Tree}, nil
}

func (c *Controller) GetDetail(ctx context.Context, req *v1.MenuGetDetailReq) (res *v1.MenuGetDetailRes, err error) {
	out, err := service.Menu().GetDetail(ctx, input.MenuDetailInput{Id: req.Id})
	if err != nil {
		return nil, err
	}
	return &v1.MenuGetDetailRes{Menu: out.Menu}, nil
}

func (c *Controller) Update(ctx context.Context, req *v1.MenuUpdateReq) (res *v1.MenuUpdateRes, err error) {
	return nil, service.Menu().Update(ctx, input.MenuUpdateInput{Id: req.Id, MenuPayload: toInputPayload(req.MenuPayload)})
}

func (c *Controller) Delete(ctx context.Context, req *v1.MenuDeleteReq) (res *v1.MenuDeleteRes, err error) {
	return nil, service.Menu().Delete(ctx, input.MenuDetailInput{Id: req.Id})
}

func (c *Controller) GetAuthorityMenus(ctx context.Context, req *v1.MenuGetAuthorityMenusReq) (res *v1.MenuGetAuthorityMenusRes, err error) {
	out, err := service.Menu().GetAuthorityMenus(ctx, input.MenuAuthorityInput{AuthorityId: req.AuthorityId})
	if err != nil {
		return nil, err
	}
	return &v1.MenuGetAuthorityMenusRes{MenuIds: out.MenuIds}, nil
}

func (c *Controller) SetAuthorityMenus(ctx context.Context, req *v1.MenuSetAuthorityMenusReq) (res *v1.MenuSetAuthorityMenusRes, err error) {
	return nil, service.Menu().SetAuthorityMenus(ctx, input.MenuSetAuthorityInput{AuthorityId: req.AuthorityId, MenuIds: req.MenuIds})
}

func toInputPayload(in v1.MenuPayload) input.MenuPayload {
	return input.MenuPayload{
		ParentId:   in.ParentId,
		Path:       in.Path,
		Name:       in.Name,
		Hidden:     in.Hidden,
		Component:  in.Component,
		Sort:       in.Sort,
		ActiveName: in.ActiveName,
		KeepAlive:  in.KeepAlive,
		Title:      in.Title,
		Icon:       in.Icon,
	}
}
