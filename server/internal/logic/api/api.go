package api

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/nornia/go-admin-starter/server/internal/consts"
	"github.com/nornia/go-admin-starter/server/internal/dao"
	"github.com/nornia/go-admin-starter/server/internal/model/entity"
	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/model/output"
	"github.com/nornia/go-admin-starter/server/internal/service"
	apperrors "github.com/nornia/go-admin-starter/server/internal/utility/errors"
)

type sApi struct{}

func init()             { service.RegisterApi(New()) }
func New() service.IApi { return &sApi{} }

func (s *sApi) Create(ctx context.Context, in input.ApiCreateInput) (output.ApiCreateOutput, error) {
	in.Method = strings.ToUpper(in.Method)
	if ok, err := s.pathMethodExists(ctx, in.Path, in.Method, 0); err != nil || ok {
		if err != nil {
			return output.ApiCreateOutput{}, err
		}
		return output.ApiCreateOutput{}, apperrors.NewCode(consts.CodeParams, "API路径和方法已存在")
	}
	result, err := dao.SysApis.Ctx(ctx).Data(apiData(in.ApiPayload)).Insert()
	if err != nil {
		return output.ApiCreateOutput{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return output.ApiCreateOutput{}, err
	}
	return output.ApiCreateOutput{Id: uint64(id)}, nil
}

func (s *sApi) GetList(ctx context.Context, in input.ApiListInput) (output.ApiListOutput, error) {
	page := in.PageInput.Normalize()
	model := dao.SysApis.Ctx(ctx).WhereNull(dao.SysApis.Columns().DeletedAt)
	if in.Path != "" {
		model = model.WhereLike(dao.SysApis.Columns().Path, "%"+in.Path+"%")
	}
	if in.ApiGroup != "" {
		model = model.Where(dao.SysApis.Columns().ApiGroup, in.ApiGroup)
	}
	if in.Method != "" {
		model = model.Where(dao.SysApis.Columns().Method, strings.ToUpper(in.Method))
	}
	var rows []entity.SysApis
	var total int
	err := model.Page(page.Page, page.PageSize).
		OrderAsc(dao.SysApis.Columns().ApiGroup).
		OrderAsc(dao.SysApis.Columns().Path).
		ScanAndCount(&rows, &total, false)
	if err != nil {
		return output.ApiListOutput{}, err
	}
	return output.ApiListOutput{List: toApis(rows), Total: total, Page: page.Page, PageSize: page.PageSize}, nil
}

func (s *sApi) GetDetail(ctx context.Context, in input.ApiDetailInput) (output.ApiDetailOutput, error) {
	row, err := s.find(ctx, in.Id)
	if err != nil {
		return output.ApiDetailOutput{}, err
	}
	return output.ApiDetailOutput{Api: toApi(row)}, nil
}

func (s *sApi) GetAll(ctx context.Context) (output.ApiAllOutput, error) {
	var rows []entity.SysApis
	err := dao.SysApis.Ctx(ctx).
		WhereNull(dao.SysApis.Columns().DeletedAt).
		OrderAsc(dao.SysApis.Columns().ApiGroup).
		OrderAsc(dao.SysApis.Columns().Path).
		Scan(&rows)
	return output.ApiAllOutput{List: toApis(rows)}, err
}

func (s *sApi) Update(ctx context.Context, in input.ApiUpdateInput) error {
	in.Method = strings.ToUpper(in.Method)
	if ok, err := s.pathMethodExists(ctx, in.Path, in.Method, in.Id); err != nil || ok {
		if err != nil {
			return err
		}
		return apperrors.NewCode(consts.CodeParams, "API路径和方法已存在")
	}
	_, err := dao.SysApis.Ctx(ctx).
		Where(dao.SysApis.Columns().Id, in.Id).
		WhereNull(dao.SysApis.Columns().DeletedAt).
		Data(apiData(in.ApiPayload)).
		Update()
	return err
}

func (s *sApi) Delete(ctx context.Context, in input.ApiDetailInput) error {
	return s.DeleteByIds(ctx, input.ApiDeleteByIdsInput{Ids: []uint64{in.Id}})
}

func (s *sApi) DeleteByIds(ctx context.Context, in input.ApiDeleteByIdsInput) error {
	if len(in.Ids) == 0 {
		return nil
	}
	return dao.SysApis.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var rows []entity.SysApis
		err := dao.SysApis.Ctx(ctx).TX(tx).
			WhereIn(dao.SysApis.Columns().Id, in.Ids).
			WhereNull(dao.SysApis.Columns().DeletedAt).
			Scan(&rows)
		if err != nil {
			return err
		}
		_, err = dao.SysApis.Ctx(ctx).TX(tx).
			WhereIn(dao.SysApis.Columns().Id, in.Ids).
			WhereNull(dao.SysApis.Columns().DeletedAt).
			Data(g.Map{dao.SysApis.Columns().DeletedAt: gtime.Now()}).
			Update()
		if err != nil {
			return err
		}
		for _, row := range rows {
			_, err = dao.CasbinRule.Ctx(ctx).TX(tx).
				Where(dao.CasbinRule.Columns().Ptype, "p").
				Where(dao.CasbinRule.Columns().V1, row.Path).
				Where(dao.CasbinRule.Columns().V2, strings.ToUpper(row.Method)).
				Delete()
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *sApi) pathMethodExists(ctx context.Context, path string, method string, excludeID uint64) (bool, error) {
	model := dao.SysApis.Ctx(ctx).
		Where(dao.SysApis.Columns().Path, path).
		Where(dao.SysApis.Columns().Method, method).
		WhereNull(dao.SysApis.Columns().DeletedAt)
	if excludeID > 0 {
		model = model.WhereNot(dao.SysApis.Columns().Id, excludeID)
	}
	count, err := model.Count()
	return count > 0, err
}

func (s *sApi) find(ctx context.Context, id uint64) (entity.SysApis, error) {
	var row entity.SysApis
	err := dao.SysApis.Ctx(ctx).
		Where(dao.SysApis.Columns().Id, id).
		WhereNull(dao.SysApis.Columns().DeletedAt).
		Scan(&row)
	if err != nil {
		return entity.SysApis{}, err
	}
	if row.Id == 0 {
		return entity.SysApis{}, apperrors.NewCode(consts.CodeNotFound, "API不存在")
	}
	return row, nil
}

func apiData(in input.ApiPayload) g.Map {
	return g.Map{
		dao.SysApis.Columns().Path:        in.Path,
		dao.SysApis.Columns().Description: in.Description,
		dao.SysApis.Columns().ApiGroup:    in.ApiGroup,
		dao.SysApis.Columns().Method:      strings.ToUpper(in.Method),
	}
}

func toApis(rows []entity.SysApis) []output.Api {
	list := make([]output.Api, 0, len(rows))
	for _, row := range rows {
		list = append(list, toApi(row))
	}
	return list
}

func toApi(row entity.SysApis) output.Api {
	return output.Api{
		Id:          row.Id,
		Path:        row.Path,
		Description: row.Description,
		ApiGroup:    row.ApiGroup,
		Method:      row.Method,
	}
}
