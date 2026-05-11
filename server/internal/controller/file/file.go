package file

import (
	"context"
	"github.com/gogf/gf/v2/net/ghttp"
	v1 "github.com/nornia/go-admin-starter/server/api/v1"
	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/service"
)

type Controller struct{}

func New() *Controller { return &Controller{} }
func (c *Controller) Upload(ctx context.Context, req *v1.FileUploadReq) (*v1.FileUploadRes, error) {
	row, err := service.File().Upload(ctx, ghttp.RequestFromCtx(ctx), input.FileUploadInput{Tag: req.Tag})
	return &v1.FileUploadRes{File: row}, err
}
func (c *Controller) GetList(ctx context.Context, req *v1.FileGetListReq) (*v1.FileGetListRes, error) {
	out, err := service.File().GetList(ctx, input.FileListInput{PageInput: input.PageInput{Page: req.Page, PageSize: req.PageSize}, Name: req.Name, Tag: req.Tag})
	return &v1.FileGetListRes{List: out.List, Total: out.Total, Page: out.Page, PageSize: out.PageSize}, err
}
func (c *Controller) GetDetail(ctx context.Context, req *v1.FileGetDetailReq) (*v1.FileGetDetailRes, error) {
	row, err := service.File().GetDetail(ctx, input.IDInput{Id: req.Id})
	return &v1.FileGetDetailRes{File: row}, err
}
func (c *Controller) Delete(ctx context.Context, req *v1.FileDeleteReq) (*v1.FileDeleteRes, error) {
	return nil, service.File().Delete(ctx, input.IDsInput{Ids: []uint64{req.Id}})
}
func (c *Controller) DeleteByIds(ctx context.Context, req *v1.FileDeleteByIdsReq) (*v1.FileDeleteByIdsRes, error) {
	return nil, service.File().Delete(ctx, input.IDsInput{Ids: req.Ids})
}
