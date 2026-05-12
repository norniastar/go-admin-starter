package menu

import (
	"context"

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
	"github.com/nornia/go-admin-starter/server/internal/utility/tree"
)

type sMenu struct{}

func init()              { service.RegisterMenu(New()) }
func New() service.IMenu { return &sMenu{} }

func (s *sMenu) Create(ctx context.Context, in input.MenuCreateInput) (output.MenuCreateOutput, error) {
	result, err := dao.SysBaseMenus.Ctx(ctx).Data(menuData(in.MenuPayload)).Insert()
	if err != nil {
		return output.MenuCreateOutput{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return output.MenuCreateOutput{}, err
	}
	return output.MenuCreateOutput{Id: uint64(id)}, nil
}

func (s *sMenu) GetList(ctx context.Context) (output.MenuListOutput, error) {
	menus, err := allMenus(ctx)
	if err != nil {
		return output.MenuListOutput{}, err
	}
	return output.MenuListOutput{List: tree.BuildMenus(menus)}, nil
}

func (s *sMenu) GetTree(ctx context.Context) (output.MenuTreeOutput, error) {
	menus, err := allMenus(ctx)
	if err != nil {
		return output.MenuTreeOutput{}, err
	}
	return output.MenuTreeOutput{Tree: tree.BuildMenus(menus)}, nil
}

func (s *sMenu) GetDetail(ctx context.Context, in input.MenuDetailInput) (output.MenuDetailOutput, error) {
	row, err := findMenu(ctx, in.Id)
	if err != nil {
		return output.MenuDetailOutput{}, err
	}
	nodes := tree.BuildMenus([]entity.SysBaseMenus{row})
	if len(nodes) == 0 {
		return output.MenuDetailOutput{}, apperrors.NewCode(consts.CodeNotFound, "菜单不存在")
	}
	return output.MenuDetailOutput{Menu: nodes[0]}, nil
}

func (s *sMenu) Update(ctx context.Context, in input.MenuUpdateInput) error {
	_, err := dao.SysBaseMenus.Ctx(ctx).
		Where(dao.SysBaseMenus.Columns().Id, in.Id).
		WhereNull(dao.SysBaseMenus.Columns().DeletedAt).
		Data(menuData(in.MenuPayload)).
		Update()
	return err
}

func (s *sMenu) Delete(ctx context.Context, in input.MenuDetailInput) error {
	count, err := dao.SysBaseMenus.Ctx(ctx).
		Where(dao.SysBaseMenus.Columns().ParentId, in.Id).
		WhereNull(dao.SysBaseMenus.Columns().DeletedAt).
		Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return apperrors.NewCode(consts.CodeParams, "菜单存在子菜单，不能删除")
	}
	return dao.SysBaseMenus.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err := dao.SysBaseMenus.Ctx(ctx).TX(tx).
			Where(dao.SysBaseMenus.Columns().Id, in.Id).
			WhereNull(dao.SysBaseMenus.Columns().DeletedAt).
			Data(g.Map{dao.SysBaseMenus.Columns().DeletedAt: gtime.Now()}).
			Update()
		if err != nil {
			return err
		}
		_, err = dao.SysAuthorityMenus.Ctx(ctx).TX(tx).
			Where(dao.SysAuthorityMenus.Columns().SysBaseMenuId, in.Id).
			Delete()
		return err
	})
}

func (s *sMenu) GetAuthorityMenus(ctx context.Context, in input.MenuAuthorityInput) (output.MenuAuthorityOutput, error) {
	var rows []entity.SysAuthorityMenus
	err := dao.SysAuthorityMenus.Ctx(ctx).
		Where(dao.SysAuthorityMenus.Columns().SysAuthorityAuthorityId, in.AuthorityId).
		Scan(&rows)
	ids := make([]uint64, 0, len(rows))
	for _, row := range rows {
		if row.SysBaseMenuId > 0 {
			ids = append(ids, row.SysBaseMenuId)
		}
	}
	return output.MenuAuthorityOutput{MenuIds: ids}, err
}

func (s *sMenu) SetAuthorityMenus(ctx context.Context, in input.MenuSetAuthorityInput) error {
	return dao.SysAuthorityMenus.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err := dao.SysAuthorityMenus.Ctx(ctx).TX(tx).
			Where(dao.SysAuthorityMenus.Columns().SysAuthorityAuthorityId, in.AuthorityId).
			Delete()
		if err != nil || len(in.MenuIds) == 0 {
			return err
		}
		rows := make([]g.Map, 0, len(in.MenuIds))
		seen := make(map[uint64]struct{}, len(in.MenuIds))
		for _, menuID := range in.MenuIds {
			if menuID == 0 {
				continue
			}
			if _, ok := seen[menuID]; ok {
				continue
			}
			seen[menuID] = struct{}{}
			rows = append(rows, g.Map{
				dao.SysAuthorityMenus.Columns().SysAuthorityAuthorityId: in.AuthorityId,
				dao.SysAuthorityMenus.Columns().SysBaseMenuId:           menuID,
			})
		}
		if len(rows) == 0 {
			return nil
		}
		_, err = dao.SysAuthorityMenus.Ctx(ctx).TX(tx).Data(rows).Insert()
		return err
	})
}

func allMenus(ctx context.Context) ([]entity.SysBaseMenus, error) {
	var rows []entity.SysBaseMenus
	err := dao.SysBaseMenus.Ctx(ctx).
		WhereNull(dao.SysBaseMenus.Columns().DeletedAt).
		OrderAsc(dao.SysBaseMenus.Columns().Sort).
		OrderAsc(dao.SysBaseMenus.Columns().Id).
		Scan(&rows)
	return rows, err
}

func findMenu(ctx context.Context, id uint64) (entity.SysBaseMenus, error) {
	var row entity.SysBaseMenus
	err := dao.SysBaseMenus.Ctx(ctx).
		Where(dao.SysBaseMenus.Columns().Id, id).
		WhereNull(dao.SysBaseMenus.Columns().DeletedAt).
		Scan(&row)
	if err != nil {
		return entity.SysBaseMenus{}, err
	}
	if row.Id == 0 {
		return entity.SysBaseMenus{}, apperrors.NewCode(consts.CodeNotFound, "菜单不存在")
	}
	return row, nil
}

func menuData(in input.MenuPayload) g.Map {
	return g.Map{
		dao.SysBaseMenus.Columns().ParentId:   in.ParentId,
		dao.SysBaseMenus.Columns().Path:       in.Path,
		dao.SysBaseMenus.Columns().Name:       in.Name,
		dao.SysBaseMenus.Columns().Hidden:     boolInt(in.Hidden),
		dao.SysBaseMenus.Columns().Component:  in.Component,
		dao.SysBaseMenus.Columns().Sort:       in.Sort,
		dao.SysBaseMenus.Columns().ActiveName: in.ActiveName,
		dao.SysBaseMenus.Columns().KeepAlive:  boolInt(in.KeepAlive),
		dao.SysBaseMenus.Columns().Title:      in.Title,
		dao.SysBaseMenus.Columns().Icon:       in.Icon,
	}
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
