package user

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/google/uuid"
	"github.com/nornia/go-admin-starter/server/internal/consts"
	"github.com/nornia/go-admin-starter/server/internal/dao"
	"github.com/nornia/go-admin-starter/server/internal/model/entity"
	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/model/output"
	"github.com/nornia/go-admin-starter/server/internal/service"
	apperrors "github.com/nornia/go-admin-starter/server/internal/utility/errors"
	"github.com/nornia/go-admin-starter/server/internal/utility/password"
	redisutil "github.com/nornia/go-admin-starter/server/internal/utility/redis"
)

type sUser struct{}

func init() {
	service.RegisterUser(New())
}

func New() service.IUser {
	return &sUser{}
}

func (s *sUser) Create(ctx context.Context, in input.UserCreateInput) (output.UserCreateOutput, error) {
	exists, err := s.usernameExists(ctx, in.Username, 0)
	if err != nil {
		return output.UserCreateOutput{}, err
	}
	if exists {
		return output.UserCreateOutput{}, apperrors.NewCode(consts.CodeParams, "用户名已存在")
	}
	hashed, err := password.Hash(in.Password)
	if err != nil {
		return output.UserCreateOutput{}, err
	}
	if in.Enable == 0 {
		in.Enable = 1
	}
	if len(in.AuthorityIds) == 0 && in.AuthorityId > 0 {
		in.AuthorityIds = []uint64{in.AuthorityId}
	}

	var id uint64
	err = dao.SysUsers.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		result, err := dao.SysUsers.Ctx(ctx).TX(tx).Data(g.Map{
			dao.SysUsers.Columns().Uuid:        uuid.NewString(),
			dao.SysUsers.Columns().Username:    in.Username,
			dao.SysUsers.Columns().Password:    hashed,
			dao.SysUsers.Columns().NickName:    defaultString(in.NickName, "系统用户"),
			dao.SysUsers.Columns().HeaderImg:   in.HeaderImg,
			dao.SysUsers.Columns().AuthorityId: in.AuthorityId,
			dao.SysUsers.Columns().Phone:       in.Phone,
			dao.SysUsers.Columns().Email:       in.Email,
			dao.SysUsers.Columns().Enable:      in.Enable,
		}).Insert()
		if err != nil {
			return err
		}
		lastID, err := result.LastInsertId()
		if err != nil {
			return err
		}
		id = uint64(lastID)
		return replaceUserAuthorities(ctx, tx, id, in.AuthorityIds)
	})
	if err != nil {
		return output.UserCreateOutput{}, err
	}
	return output.UserCreateOutput{Id: id}, nil
}

func (s *sUser) GetList(ctx context.Context, in input.UserListInput) (output.UserListOutput, error) {
	page := in.PageInput.Normalize()
	model := dao.SysUsers.Ctx(ctx).WhereNull(dao.SysUsers.Columns().DeletedAt)
	if in.Username != "" {
		model = model.WhereLike(dao.SysUsers.Columns().Username, "%"+in.Username+"%")
	}
	if in.NickName != "" {
		model = model.WhereLike(dao.SysUsers.Columns().NickName, "%"+in.NickName+"%")
	}
	if in.Enable > 0 {
		model = model.Where(dao.SysUsers.Columns().Enable, in.Enable)
	}

	var rows []entity.SysUsers
	var total int
	err := model.Page(page.Page, page.PageSize).
		OrderDesc(dao.SysUsers.Columns().Id).
		ScanAndCount(&rows, &total, false)
	if err != nil {
		return output.UserListOutput{}, err
	}
	users := make([]output.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, toUserOutput(row, nil, nil))
	}
	return output.UserListOutput{List: users, Total: total, Page: page.Page, PageSize: page.PageSize}, nil
}

func (s *sUser) GetDetail(ctx context.Context, in input.UserDetailInput) (output.UserDetailOutput, error) {
	user, err := s.findUser(ctx, in.Id)
	if err != nil {
		return output.UserDetailOutput{}, err
	}
	authorityIDs, authorities, err := s.userAuthorities(ctx, in.Id)
	if err != nil {
		return output.UserDetailOutput{}, err
	}
	return output.UserDetailOutput{User: toUserOutput(user, authorityIDs, authorities)}, nil
}

func (s *sUser) Update(ctx context.Context, in input.UserUpdateInput) error {
	exists, err := s.usernameExists(ctx, in.Username, in.Id)
	if err != nil {
		return err
	}
	if exists {
		return apperrors.NewCode(consts.CodeParams, "用户名已存在")
	}
	_, err = dao.SysUsers.Ctx(ctx).
		Where(dao.SysUsers.Columns().Id, in.Id).
		WhereNull(dao.SysUsers.Columns().DeletedAt).
		Data(g.Map{
			dao.SysUsers.Columns().Username:    in.Username,
			dao.SysUsers.Columns().NickName:    in.NickName,
			dao.SysUsers.Columns().HeaderImg:   in.HeaderImg,
			dao.SysUsers.Columns().AuthorityId: in.AuthorityId,
			dao.SysUsers.Columns().Phone:       in.Phone,
			dao.SysUsers.Columns().Email:       in.Email,
			dao.SysUsers.Columns().Enable:      in.Enable,
		}).Update()
	if err == nil && in.Enable == 2 {
		err = redisutil.ClearUserTokens(ctx, in.Id)
	}
	return err
}

func (s *sUser) Delete(ctx context.Context, in input.UserDetailInput) error {
	err := dao.SysUsers.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err := dao.SysUsers.Ctx(ctx).TX(tx).
			Where(dao.SysUsers.Columns().Id, in.Id).
			WhereNull(dao.SysUsers.Columns().DeletedAt).
			Data(g.Map{dao.SysUsers.Columns().DeletedAt: gtime.Now()}).
			Update()
		if err != nil {
			return err
		}
		_, err = dao.SysUserAuthority.Ctx(ctx).TX(tx).
			Where(dao.SysUserAuthority.Columns().SysUserId, in.Id).
			Delete()
		return err
	})
	if err == nil {
		err = redisutil.ClearUserTokens(ctx, in.Id)
	}
	return err
}

func (s *sUser) SetAuthorities(ctx context.Context, in input.UserSetAuthoritiesInput) error {
	err := dao.SysUserAuthority.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err := dao.SysUsers.Ctx(ctx).TX(tx).
			Where(dao.SysUsers.Columns().Id, in.Id).
			WhereNull(dao.SysUsers.Columns().DeletedAt).
			Data(g.Map{dao.SysUsers.Columns().AuthorityId: in.AuthorityId}).
			Update()
		if err != nil {
			return err
		}
		return replaceUserAuthorities(ctx, tx, in.Id, in.AuthorityIds)
	})
	if err == nil {
		err = redisutil.ClearUserTokens(ctx, in.Id)
	}
	return err
}

func (s *sUser) ChangePassword(ctx context.Context, in input.UserChangePasswordInput) error {
	hashed, err := password.Hash(in.Password)
	if err != nil {
		return err
	}
	_, err = dao.SysUsers.Ctx(ctx).
		Where(dao.SysUsers.Columns().Id, in.Id).
		WhereNull(dao.SysUsers.Columns().DeletedAt).
		Data(g.Map{dao.SysUsers.Columns().Password: hashed}).
		Update()
	if err == nil {
		err = redisutil.ClearUserTokens(ctx, in.Id)
	}
	return err
}

func (s *sUser) UpdateStatus(ctx context.Context, in input.UserUpdateStatusInput) error {
	_, err := dao.SysUsers.Ctx(ctx).
		Where(dao.SysUsers.Columns().Id, in.Id).
		WhereNull(dao.SysUsers.Columns().DeletedAt).
		Data(g.Map{dao.SysUsers.Columns().Enable: in.Enable}).
		Update()
	if err == nil && in.Enable == 2 {
		err = redisutil.ClearUserTokens(ctx, in.Id)
	}
	return err
}

func (s *sUser) usernameExists(ctx context.Context, username string, excludeID uint64) (bool, error) {
	model := dao.SysUsers.Ctx(ctx).
		Where(dao.SysUsers.Columns().Username, username).
		WhereNull(dao.SysUsers.Columns().DeletedAt)
	if excludeID > 0 {
		model = model.WhereNot(dao.SysUsers.Columns().Id, excludeID)
	}
	count, err := model.Count()
	return count > 0, err
}

func (s *sUser) findUser(ctx context.Context, id uint64) (entity.SysUsers, error) {
	var row entity.SysUsers
	err := dao.SysUsers.Ctx(ctx).
		Where(dao.SysUsers.Columns().Id, id).
		WhereNull(dao.SysUsers.Columns().DeletedAt).
		Scan(&row)
	if err != nil {
		return entity.SysUsers{}, err
	}
	if row.Id == 0 {
		return entity.SysUsers{}, apperrors.NewCode(consts.CodeNotFound, "用户不存在")
	}
	return row, nil
}

func (s *sUser) userAuthorities(ctx context.Context, userID uint64) ([]uint64, []output.Authority, error) {
	var userAuthorities []entity.SysUserAuthority
	err := dao.SysUserAuthority.Ctx(ctx).
		Where(dao.SysUserAuthority.Columns().SysUserId, userID).
		Scan(&userAuthorities)
	authorityIDs := make([]uint64, 0, len(userAuthorities))
	for _, row := range userAuthorities {
		if row.SysAuthorityAuthorityId > 0 {
			authorityIDs = append(authorityIDs, row.SysAuthorityAuthorityId)
		}
	}
	if err != nil || len(authorityIDs) == 0 {
		return authorityIDs, []output.Authority{}, err
	}
	var rows []entity.SysAuthorities
	err = dao.SysAuthorities.Ctx(ctx).
		WhereIn(dao.SysAuthorities.Columns().AuthorityId, authorityIDs).
		WhereNull(dao.SysAuthorities.Columns().DeletedAt).
		Scan(&rows)
	if err != nil {
		return nil, nil, err
	}
	authorities := make([]output.Authority, 0, len(rows))
	for _, row := range rows {
		authorities = append(authorities, output.Authority{
			AuthorityId:   row.AuthorityId,
			AuthorityName: row.AuthorityName,
			ParentId:      row.ParentId,
			DefaultRouter: row.DefaultRouter,
		})
	}
	return authorityIDs, authorities, nil
}

func replaceUserAuthorities(ctx context.Context, tx gdb.TX, userID uint64, authorityIDs []uint64) error {
	_, err := dao.SysUserAuthority.Ctx(ctx).TX(tx).
		Where(dao.SysUserAuthority.Columns().SysUserId, userID).
		Delete()
	if err != nil {
		return err
	}
	if len(authorityIDs) == 0 {
		return nil
	}
	rows := make([]g.Map, 0, len(authorityIDs))
	seen := make(map[uint64]struct{}, len(authorityIDs))
	for _, authorityID := range authorityIDs {
		if authorityID == 0 {
			continue
		}
		if _, ok := seen[authorityID]; ok {
			continue
		}
		seen[authorityID] = struct{}{}
		rows = append(rows, g.Map{
			dao.SysUserAuthority.Columns().SysUserId:               userID,
			dao.SysUserAuthority.Columns().SysAuthorityAuthorityId: authorityID,
		})
	}
	if len(rows) == 0 {
		return nil
	}
	_, err = dao.SysUserAuthority.Ctx(ctx).TX(tx).Data(rows).Insert()
	return err
}

func toUserOutput(row entity.SysUsers, authorityIDs []uint64, authorities []output.Authority) output.User {
	return output.User{
		Id:           row.Id,
		Uuid:         row.Uuid,
		Username:     row.Username,
		NickName:     row.NickName,
		HeaderImg:    row.HeaderImg,
		AuthorityId:  row.AuthorityId,
		AuthorityIds: authorityIDs,
		Authorities:  authorities,
		Phone:        row.Phone,
		Email:        row.Email,
		Enable:       row.Enable,
	}
}

func defaultString(value string, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
