package config

import (
	"context"
	v1 "github.com/nornia/go-admin-starter/server/api/v1"
	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/service"
)

type Controller struct{}

func New() *Controller { return &Controller{} }
func (c *Controller) Create(ctx context.Context, req *v1.ConfigCreateReq) (*v1.ConfigCreateRes, error) {
	id, err := service.Config().Create(ctx, input.ConfigInput{ConfigName: req.ConfigName, ConfigKey: req.ConfigKey, ConfigValue: req.ConfigValue, ConfigType: req.ConfigType, Remark: req.Remark})
	return &v1.ConfigCreateRes{Id: id}, err
}
func (c *Controller) GetList(ctx context.Context, req *v1.ConfigGetListReq) (*v1.ConfigGetListRes, error) {
	out, err := service.Config().GetList(ctx, input.ConfigInput{PageInput: input.PageInput{Page: req.Page, PageSize: req.PageSize}, ConfigName: req.ConfigName, ConfigKey: req.ConfigKey})
	return &v1.ConfigGetListRes{List: out.List, Total: out.Total, Page: out.Page, PageSize: out.PageSize}, err
}
func (c *Controller) GetDetail(ctx context.Context, req *v1.ConfigGetDetailReq) (*v1.ConfigGetDetailRes, error) {
	row, err := service.Config().GetDetail(ctx, input.IDInput{Id: req.Id})
	return &v1.ConfigGetDetailRes{Config: row}, err
}
func (c *Controller) GetByKey(ctx context.Context, req *v1.ConfigGetByKeyReq) (*v1.ConfigGetByKeyRes, error) {
	row, err := service.Config().GetByKey(ctx, req.ConfigKey)
	return &v1.ConfigGetByKeyRes{Config: row}, err
}
func (c *Controller) Update(ctx context.Context, req *v1.ConfigUpdateReq) (*v1.ConfigUpdateRes, error) {
	return nil, service.Config().Update(ctx, input.ConfigInput{Id: req.Id, ConfigName: req.ConfigName, ConfigKey: req.ConfigKey, ConfigValue: req.ConfigValue, ConfigType: req.ConfigType, Remark: req.Remark})
}
func (c *Controller) Delete(ctx context.Context, req *v1.ConfigDeleteReq) (*v1.ConfigDeleteRes, error) {
	return nil, service.Config().Delete(ctx, input.IDInput{Id: req.Id})
}
