package authority

import (
	"context"
	"strconv"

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

type sAuthority struct{}

func init() {
	service.RegisterAuthority(New())
}

func New() service.IAuthority {
	return &sAuthority{}
}

func (s *sAuthority) Create(ctx context.Context, in input.AuthorityCreateInput) error {
	exists, err := s.exists(ctx, in.AuthorityId)
	if err != nil {
		return err
	}
	if exists {
		return apperrors.NewCode(consts.CodeParams, "角色ID已存在")
	}
	_, err = dao.SysAuthorities.Ctx(ctx).Data(g.Map{
		dao.SysAuthorities.Columns().AuthorityId:   in.AuthorityId,
		dao.SysAuthorities.Columns().AuthorityName: in.AuthorityName,
		dao.SysAuthorities.Columns().ParentId:      in.ParentId,
		dao.SysAuthorities.Columns().DefaultRouter: defaultRouter(in.DefaultRouter),
	}).Insert()
	return err
}

func (s *sAuthority) GetList(ctx context.Context, in input.AuthorityListInput) (output.AuthorityListOutput, error) {
	page := in.PageInput.Normalize()
	model := dao.SysAuthorities.Ctx(ctx).WhereNull(dao.SysAuthorities.Columns().DeletedAt)
	if in.AuthorityName != "" {
		model = model.WhereLike(dao.SysAuthorities.Columns().AuthorityName, "%"+in.AuthorityName+"%")
	}

	var rows []entity.SysAuthorities
	var total int
	err := model.Page(page.Page, page.PageSize).
		OrderAsc(dao.SysAuthorities.Columns().AuthorityId).
		ScanAndCount(&rows, &total, false)
	if err != nil {
		return output.AuthorityListOutput{}, err
	}
	list := make([]output.Authority, 0, len(rows))
	for _, row := range rows {
		list = append(list, toAuthorityOutput(row))
	}
	return output.AuthorityListOutput{List: list, Total: total, Page: page.Page, PageSize: page.PageSize}, nil
}

func (s *sAuthority) GetDetail(ctx context.Context, in input.AuthorityDetailInput) (output.AuthorityDetailOutput, error) {
	row, err := s.find(ctx, in.AuthorityId)
	if err != nil {
		return output.AuthorityDetailOutput{}, err
	}
	return output.AuthorityDetailOutput{Authority: toAuthorityOutput(row)}, nil
}

func (s *sAuthority) Update(ctx context.Context, in input.AuthorityUpdateInput) error {
	_, err := dao.SysAuthorities.Ctx(ctx).
		Where(dao.SysAuthorities.Columns().AuthorityId, in.AuthorityId).
		WhereNull(dao.SysAuthorities.Columns().DeletedAt).
		Data(g.Map{
			dao.SysAuthorities.Columns().AuthorityName: in.AuthorityName,
			dao.SysAuthorities.Columns().ParentId:      in.ParentId,
			dao.SysAuthorities.Columns().DefaultRouter: defaultRouter(in.DefaultRouter),
		}).Update()
	return err
}

func (s *sAuthority) Delete(ctx context.Context, in input.AuthorityDeleteInput) error {
	if in.AuthorityId == 888 {
		return apperrors.NewCode(consts.CodeForbidden, "超级管理员角色不能删除")
	}
	count, err := dao.SysUserAuthority.Ctx(ctx).
		Where(dao.SysUserAuthority.Columns().SysAuthorityAuthorityId, in.AuthorityId).
		Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return apperrors.NewCode(consts.CodeParams, "角色已分配给用户，不能删除")
	}

	return dao.SysAuthorities.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err := dao.SysAuthorities.Ctx(ctx).TX(tx).
			Where(dao.SysAuthorities.Columns().AuthorityId, in.AuthorityId).
			WhereNull(dao.SysAuthorities.Columns().DeletedAt).
			Data(g.Map{dao.SysAuthorities.Columns().DeletedAt: gtime.Now()}).
			Update()
		if err != nil {
			return err
		}
		_, err = dao.SysAuthorityMenus.Ctx(ctx).TX(tx).
			Where(dao.SysAuthorityMenus.Columns().SysAuthorityAuthorityId, in.AuthorityId).
			Delete()
		if err != nil {
			return err
		}
		_, err = dao.CasbinRule.Ctx(ctx).TX(tx).
			Where(dao.CasbinRule.Columns().Ptype, "p").
			Where(dao.CasbinRule.Columns().V0, strconv.FormatUint(in.AuthorityId, 10)).
			Delete()
		return err
	})
}

func (s *sAuthority) Copy(ctx context.Context, in input.AuthorityCopyInput) error {
	source, err := s.find(ctx, in.SourceAuthorityId)
	if err != nil {
		return err
	}
	exists, err := s.exists(ctx, in.AuthorityId)
	if err != nil {
		return err
	}
	if exists {
		return apperrors.NewCode(consts.CodeParams, "角色ID已存在")
	}

	return dao.SysAuthorities.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err := dao.SysAuthorities.Ctx(ctx).TX(tx).Data(g.Map{
			dao.SysAuthorities.Columns().AuthorityId:   in.AuthorityId,
			dao.SysAuthorities.Columns().AuthorityName: in.AuthorityName,
			dao.SysAuthorities.Columns().ParentId:      source.ParentId,
			dao.SysAuthorities.Columns().DefaultRouter: source.DefaultRouter,
		}).Insert()
		if err != nil {
			return err
		}
		if err := copyAuthorityMenus(ctx, tx, in.SourceAuthorityId, in.AuthorityId); err != nil {
			return err
		}
		return copyCasbinRules(ctx, tx, in.SourceAuthorityId, in.AuthorityId)
	})
}

func (s *sAuthority) exists(ctx context.Context, authorityID uint64) (bool, error) {
	count, err := dao.SysAuthorities.Ctx(ctx).
		Where(dao.SysAuthorities.Columns().AuthorityId, authorityID).
		WhereNull(dao.SysAuthorities.Columns().DeletedAt).
		Count()
	return count > 0, err
}

func (s *sAuthority) find(ctx context.Context, authorityID uint64) (entity.SysAuthorities, error) {
	var row entity.SysAuthorities
	err := dao.SysAuthorities.Ctx(ctx).
		Where(dao.SysAuthorities.Columns().AuthorityId, authorityID).
		WhereNull(dao.SysAuthorities.Columns().DeletedAt).
		Scan(&row)
	if err != nil {
		return entity.SysAuthorities{}, err
	}
	if row.AuthorityId == 0 {
		return entity.SysAuthorities{}, apperrors.NewCode(consts.CodeNotFound, "角色不存在")
	}
	return row, nil
}

func copyAuthorityMenus(ctx context.Context, tx gdb.TX, sourceID uint64, targetID uint64) error {
	var authorityMenus []entity.SysAuthorityMenus
	err := dao.SysAuthorityMenus.Ctx(ctx).TX(tx).
		Where(dao.SysAuthorityMenus.Columns().SysAuthorityAuthorityId, sourceID).
		Scan(&authorityMenus)
	if err != nil || len(authorityMenus) == 0 {
		return err
	}
	rows := make([]g.Map, 0, len(authorityMenus))
	for _, authorityMenu := range authorityMenus {
		if authorityMenu.SysBaseMenuId == 0 {
			continue
		}
		rows = append(rows, g.Map{
			dao.SysAuthorityMenus.Columns().SysAuthorityAuthorityId: targetID,
			dao.SysAuthorityMenus.Columns().SysBaseMenuId:           authorityMenu.SysBaseMenuId,
		})
	}
	if len(rows) == 0 {
		return nil
	}
	_, err = dao.SysAuthorityMenus.Ctx(ctx).TX(tx).Data(rows).Insert()
	return err
}

func copyCasbinRules(ctx context.Context, tx gdb.TX, sourceID uint64, targetID uint64) error {
	var rules []entity.CasbinRule
	err := dao.CasbinRule.Ctx(ctx).TX(tx).
		Where(dao.CasbinRule.Columns().Ptype, "p").
		Where(dao.CasbinRule.Columns().V0, strconv.FormatUint(sourceID, 10)).
		Scan(&rules)
	if err != nil || len(rules) == 0 {
		return err
	}
	rows := make([]g.Map, 0, len(rules))
	for _, rule := range rules {
		rows = append(rows, g.Map{
			dao.CasbinRule.Columns().Ptype: "p",
			dao.CasbinRule.Columns().V0:    strconv.FormatUint(targetID, 10),
			dao.CasbinRule.Columns().V1:    rule.V1,
			dao.CasbinRule.Columns().V2:    rule.V2,
			dao.CasbinRule.Columns().V3:    rule.V3,
			dao.CasbinRule.Columns().V4:    rule.V4,
			dao.CasbinRule.Columns().V5:    rule.V5,
		})
	}
	_, err = dao.CasbinRule.Ctx(ctx).TX(tx).Data(rows).Insert()
	return err
}

func toAuthorityOutput(row entity.SysAuthorities) output.Authority {
	return output.Authority{
		AuthorityId:   row.AuthorityId,
		AuthorityName: row.AuthorityName,
		ParentId:      row.ParentId,
		DefaultRouter: row.DefaultRouter,
	}
}

func defaultRouter(value string) string {
	if value == "" {
		return "dashboard"
	}
	return value
}
