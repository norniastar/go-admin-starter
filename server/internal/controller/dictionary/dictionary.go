package dictionary

import (
	"context"
	v1 "github.com/nornia/go-admin-starter/server/api/v1"
	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/service"
)

type Controller struct{}

func New() *Controller { return &Controller{} }
func (c *Controller) Create(ctx context.Context, req *v1.DictionaryCreateReq) (*v1.DictionaryCreateRes, error) {
	id, err := service.Dictionary().Create(ctx, input.DictionaryInput{Name: req.Name, Type: req.Type, Status: req.Status, Description: req.Description})
	return &v1.DictionaryCreateRes{Id: id}, err
}
func (c *Controller) GetList(ctx context.Context, req *v1.DictionaryGetListReq) (*v1.DictionaryGetListRes, error) {
	out, err := service.Dictionary().GetList(ctx, input.DictionaryInput{PageInput: input.PageInput{Page: req.Page, PageSize: req.PageSize}, Name: req.Name, Type: req.Type})
	return &v1.DictionaryGetListRes{List: out.List, Total: out.Total, Page: out.Page, PageSize: out.PageSize}, err
}
func (c *Controller) GetDetail(ctx context.Context, req *v1.DictionaryGetDetailReq) (*v1.DictionaryGetDetailRes, error) {
	row, err := service.Dictionary().GetDetail(ctx, input.IDInput{Id: req.Id})
	return &v1.DictionaryGetDetailRes{Dictionary: row}, err
}
func (c *Controller) Update(ctx context.Context, req *v1.DictionaryUpdateReq) (*v1.DictionaryUpdateRes, error) {
	return nil, service.Dictionary().Update(ctx, input.DictionaryInput{Id: req.Id, Name: req.Name, Type: req.Type, Status: req.Status, Description: req.Description})
}
func (c *Controller) Delete(ctx context.Context, req *v1.DictionaryDeleteReq) (*v1.DictionaryDeleteRes, error) {
	return nil, service.Dictionary().Delete(ctx, input.IDInput{Id: req.Id})
}
func (c *Controller) DetailCreate(ctx context.Context, req *v1.DictionaryDetailCreateReq) (*v1.DictionaryDetailCreateRes, error) {
	id, err := service.Dictionary().DetailCreate(ctx, input.DictionaryDetailInput{Label: req.Label, Value: req.Value, Extend: req.Extend, Status: req.Status, Sort: req.Sort, SysDictionaryId: req.SysDictionaryId})
	return &v1.DictionaryDetailCreateRes{Id: id}, err
}
func (c *Controller) DetailGetList(ctx context.Context, req *v1.DictionaryDetailGetListReq) (*v1.DictionaryDetailGetListRes, error) {
	out, err := service.Dictionary().DetailGetList(ctx, input.DictionaryDetailInput{PageInput: input.PageInput{Page: req.Page, PageSize: req.PageSize}, SysDictionaryId: req.SysDictionaryId})
	return &v1.DictionaryDetailGetListRes{List: out.List, Total: out.Total, Page: out.Page, PageSize: out.PageSize}, err
}
func (c *Controller) DetailGetDetail(ctx context.Context, req *v1.DictionaryDetailGetDetailReq) (*v1.DictionaryDetailGetDetailRes, error) {
	row, err := service.Dictionary().DetailGetDetail(ctx, input.IDInput{Id: req.Id})
	return &v1.DictionaryDetailGetDetailRes{Detail: row}, err
}
func (c *Controller) DetailGetByType(ctx context.Context, req *v1.DictionaryDetailGetByTypeReq) (*v1.DictionaryDetailGetByTypeRes, error) {
	rows, err := service.Dictionary().DetailGetByType(ctx, req.Type)
	return &v1.DictionaryDetailGetByTypeRes{List: rows}, err
}
func (c *Controller) DetailUpdate(ctx context.Context, req *v1.DictionaryDetailUpdateReq) (*v1.DictionaryDetailUpdateRes, error) {
	return nil, service.Dictionary().DetailUpdate(ctx, input.DictionaryDetailInput{Id: req.Id, Label: req.Label, Value: req.Value, Extend: req.Extend, Status: req.Status, Sort: req.Sort, SysDictionaryId: req.SysDictionaryId})
}
func (c *Controller) DetailDelete(ctx context.Context, req *v1.DictionaryDetailDeleteReq) (*v1.DictionaryDetailDeleteRes, error) {
	return nil, service.Dictionary().DetailDelete(ctx, input.IDInput{Id: req.Id})
}
