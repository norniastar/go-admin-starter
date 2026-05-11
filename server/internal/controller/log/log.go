package log

import (
	"context"
	v1 "github.com/nornia/go-admin-starter/server/api/v1"
	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/service"
)

type Controller struct{}

func New() *Controller { return &Controller{} }
func (c *Controller) OperationList(ctx context.Context, req *v1.OperationRecordGetListReq) (*v1.OperationRecordGetListRes, error) {
	out, err := service.Log().OperationList(ctx, input.LogListInput{PageInput: input.PageInput{Page: req.Page, PageSize: req.PageSize}, Path: req.Path, Method: req.Method})
	return &v1.OperationRecordGetListRes{List: out.List, Total: out.Total, Page: out.Page, PageSize: out.PageSize}, err
}
func (c *Controller) OperationDetail(ctx context.Context, req *v1.OperationRecordGetDetailReq) (*v1.OperationRecordGetDetailRes, error) {
	row, err := service.Log().OperationDetail(ctx, input.IDInput{Id: req.Id})
	return &v1.OperationRecordGetDetailRes{Record: row}, err
}
func (c *Controller) OperationDelete(ctx context.Context, req *v1.OperationRecordDeleteReq) (*v1.OperationRecordDeleteRes, error) {
	return nil, service.Log().OperationDelete(ctx, input.IDsInput{Ids: []uint64{req.Id}})
}
func (c *Controller) OperationDeleteByIds(ctx context.Context, req *v1.OperationRecordDeleteByIdsReq) (*v1.OperationRecordDeleteByIdsRes, error) {
	return nil, service.Log().OperationDelete(ctx, input.IDsInput{Ids: req.Ids})
}
func (c *Controller) LoginList(ctx context.Context, req *v1.LoginLogGetListReq) (*v1.LoginLogGetListRes, error) {
	out, err := service.Log().LoginList(ctx, input.LogListInput{PageInput: input.PageInput{Page: req.Page, PageSize: req.PageSize}, Username: req.Username, Status: req.Status})
	return &v1.LoginLogGetListRes{List: out.List, Total: out.Total, Page: out.Page, PageSize: out.PageSize}, err
}
func (c *Controller) LoginDetail(ctx context.Context, req *v1.LoginLogGetDetailReq) (*v1.LoginLogGetDetailRes, error) {
	row, err := service.Log().LoginDetail(ctx, input.IDInput{Id: req.Id})
	return &v1.LoginLogGetDetailRes{Log: row}, err
}
func (c *Controller) LoginDelete(ctx context.Context, req *v1.LoginLogDeleteReq) (*v1.LoginLogDeleteRes, error) {
	return nil, service.Log().LoginDelete(ctx, input.IDsInput{Ids: []uint64{req.Id}})
}
func (c *Controller) LoginDeleteByIds(ctx context.Context, req *v1.LoginLogDeleteByIdsReq) (*v1.LoginLogDeleteByIdsRes, error) {
	return nil, service.Log().LoginDelete(ctx, input.IDsInput{Ids: req.Ids})
}
