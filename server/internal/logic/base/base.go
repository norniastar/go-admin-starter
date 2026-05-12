package base

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/nornia/go-admin-starter/server/internal/consts"
	"github.com/nornia/go-admin-starter/server/internal/dao"
	"github.com/nornia/go-admin-starter/server/internal/model/entity"
	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/model/output"
	"github.com/nornia/go-admin-starter/server/internal/service"
	authutil "github.com/nornia/go-admin-starter/server/internal/utility/auth"
	apperrors "github.com/nornia/go-admin-starter/server/internal/utility/errors"
	jwtutil "github.com/nornia/go-admin-starter/server/internal/utility/jwt"
	"github.com/nornia/go-admin-starter/server/internal/utility/password"
	redisutil "github.com/nornia/go-admin-starter/server/internal/utility/redis"
	"github.com/nornia/go-admin-starter/server/internal/utility/tree"
)

type sBase struct{}

func init() {
	service.RegisterBase(New())
}

func New() service.IBase {
	return &sBase{}
}

type tokenSession struct {
	UserID      uint64 `json:"userId"`
	UUID        string `json:"uuid"`
	Username    string `json:"username"`
	AuthorityID uint64 `json:"authorityId"`
	LoginAt     int64  `json:"loginAt"`
	UserAgent   string `json:"userAgent"`
	IP          string `json:"ip"`
}

func (s *sBase) Login(ctx context.Context, in input.LoginInput) (output.LoginOutput, error) {
	var user entity.SysUsers
	err := dao.SysUsers.Ctx(ctx).
		Where(dao.SysUsers.Columns().Username, in.Username).
		WhereNull(dao.SysUsers.Columns().DeletedAt).
		Scan(&user)
	if err != nil {
		return output.LoginOutput{}, err
	}
	if user.Id == 0 || !password.Compare(in.Password, user.Password) {
		_ = s.recordLogin(ctx, in.Username, in.IP, in.UserAgent, 2, "用户名或密码错误", 0)
		return output.LoginOutput{}, apperrors.NewCode(consts.CodeUnauthorized, "用户名或密码错误")
	}
	if user.Enable != 1 {
		_ = s.recordLogin(ctx, in.Username, in.IP, in.UserAgent, 2, "账号已被禁用", user.Id)
		return output.LoginOutput{}, apperrors.NewCode(consts.CodeForbidden, "账号已被禁用")
	}

	ttl := authutil.TTL(ctx)
	token, claims, err := jwtutil.Sign(jwtutil.Claims{
		UserID:      user.Id,
		UUID:        user.Uuid,
		AuthorityID: user.AuthorityId,
		Username:    user.Username,
	}, authutil.Secret(ctx), ttl)
	if err != nil {
		return output.LoginOutput{}, err
	}

	session := tokenSession{
		UserID:      user.Id,
		UUID:        user.Uuid,
		Username:    user.Username,
		AuthorityID: user.AuthorityId,
		LoginAt:     time.Now().Unix(),
		UserAgent:   in.UserAgent,
		IP:          in.IP,
	}
	sessionBytes, err := json.Marshal(session)
	if err != nil {
		return output.LoginOutput{}, err
	}

	redisClient := redisutil.Client(ctx)
	if err := redisClient.Set(ctx, redisutil.TokenKey(claims.JTI), string(sessionBytes), ttl).Err(); err != nil {
		return output.LoginOutput{}, err
	}
	if err := redisClient.SAdd(ctx, redisutil.UserTokensKey(user.Id), claims.JTI).Err(); err != nil {
		return output.LoginOutput{}, err
	}
	_ = redisClient.Expire(ctx, redisutil.UserTokensKey(user.Id), ttl).Err()

	_ = s.recordLogin(ctx, in.Username, in.IP, in.UserAgent, 1, "登录成功", user.Id)

	return output.LoginOutput{AccessToken: token}, nil
}

func (s *sBase) Logout(ctx context.Context) error {
	claims, err := currentClaims(ctx)
	if err != nil {
		return err
	}
	redisClient := redisutil.Client(ctx)
	if err := redisClient.Del(ctx, redisutil.TokenKey(claims.JTI)).Err(); err != nil {
		return err
	}
	return redisClient.SRem(ctx, redisutil.UserTokensKey(claims.UserID), claims.JTI).Err()
}

func (s *sBase) UserInfo(ctx context.Context) (output.UserInfoOutput, error) {
	claims, err := currentClaims(ctx)
	if err != nil {
		return output.UserInfoOutput{}, err
	}

	user, err := s.userByID(ctx, claims.UserID)
	if err != nil {
		return output.UserInfoOutput{}, err
	}

	authorities, err := s.authoritiesByUserID(ctx, user.Id, user.AuthorityId)
	if err != nil {
		return output.UserInfoOutput{}, err
	}

	preference, err := s.preferenceByUserID(ctx, user.Id)
	if err != nil {
		return output.UserInfoOutput{}, err
	}

	return output.UserInfoOutput{
		User: output.CurrentUser{
			Id:          user.Id,
			Uuid:        user.Uuid,
			Username:    user.Username,
			NickName:    user.NickName,
			HeaderImg:   user.HeaderImg,
			AuthorityId: user.AuthorityId,
			Phone:       user.Phone,
			Email:       user.Email,
			Enable:      user.Enable,
		},
		Authorities: authorities,
		Preferences: preference,
	}, nil
}

func (s *sBase) Menus(ctx context.Context) (output.MenusOutput, error) {
	claims, err := currentClaims(ctx)
	if err != nil {
		return output.MenusOutput{}, err
	}

	var authorityMenus []entity.SysAuthorityMenus
	err = dao.SysAuthorityMenus.Ctx(ctx).
		Where(dao.SysAuthorityMenus.Columns().SysAuthorityAuthorityId, claims.AuthorityID).
		Scan(&authorityMenus)
	if err != nil {
		return output.MenusOutput{}, err
	}
	menuIDs := make([]uint64, 0, len(authorityMenus))
	for _, row := range authorityMenus {
		if row.SysBaseMenuId > 0 {
			menuIDs = append(menuIDs, row.SysBaseMenuId)
		}
	}
	if len(menuIDs) == 0 {
		return output.MenusOutput{Menus: []output.MenuNode{}}, nil
	}

	var menus []entity.SysBaseMenus
	err = dao.SysBaseMenus.Ctx(ctx).
		WhereIn(dao.SysBaseMenus.Columns().Id, menuIDs).
		WhereNull(dao.SysBaseMenus.Columns().DeletedAt).
		OrderAsc(dao.SysBaseMenus.Columns().Sort).
		OrderAsc(dao.SysBaseMenus.Columns().Id).
		Scan(&menus)
	if err != nil {
		return output.MenusOutput{}, err
	}

	return output.MenusOutput{Menus: tree.BuildMenus(menus)}, nil
}

func (s *sBase) userByID(ctx context.Context, userID uint64) (entity.SysUsers, error) {
	var user entity.SysUsers
	err := dao.SysUsers.Ctx(ctx).
		Where(dao.SysUsers.Columns().Id, userID).
		WhereNull(dao.SysUsers.Columns().DeletedAt).
		Scan(&user)
	if err != nil {
		return entity.SysUsers{}, err
	}
	if user.Id == 0 {
		return entity.SysUsers{}, apperrors.NewCode(consts.CodeUnauthorized, "用户不存在或已被删除")
	}
	if user.Enable != 1 {
		return entity.SysUsers{}, apperrors.NewCode(consts.CodeForbidden, "账号已被禁用")
	}
	return user, nil
}

func (s *sBase) authoritiesByUserID(ctx context.Context, userID uint64, defaultAuthorityID uint64) ([]output.Authority, error) {
	var userAuthorities []entity.SysUserAuthority
	err := dao.SysUserAuthority.Ctx(ctx).
		Where(dao.SysUserAuthority.Columns().SysUserId, userID).
		Scan(&userAuthorities)
	if err != nil {
		return nil, err
	}
	authorityIDs := make([]uint64, 0, len(userAuthorities))
	for _, row := range userAuthorities {
		if row.SysAuthorityAuthorityId > 0 {
			authorityIDs = append(authorityIDs, row.SysAuthorityAuthorityId)
		}
	}
	if len(authorityIDs) == 0 && defaultAuthorityID > 0 {
		authorityIDs = append(authorityIDs, defaultAuthorityID)
	}
	if len(authorityIDs) == 0 {
		return []output.Authority{}, nil
	}

	var rows []entity.SysAuthorities
	err = dao.SysAuthorities.Ctx(ctx).
		WhereIn(dao.SysAuthorities.Columns().AuthorityId, authorityIDs).
		WhereNull(dao.SysAuthorities.Columns().DeletedAt).
		OrderAsc(dao.SysAuthorities.Columns().AuthorityId).
		Scan(&rows)
	if err != nil {
		return nil, err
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
	return authorities, nil
}

func (s *sBase) preferenceByUserID(ctx context.Context, userID uint64) (output.UserPreference, error) {
	preference := output.UserPreference{
		ThemeMode:   "system",
		SidebarMode: "sidebar",
		LayoutMode:  "default",
	}

	var row entity.SysUserPreferences
	err := dao.SysUserPreferences.Ctx(ctx).
		Where(dao.SysUserPreferences.Columns().UserId, userID).
		WhereNull(dao.SysUserPreferences.Columns().DeletedAt).
		Scan(&row)
	if err != nil {
		return output.UserPreference{}, err
	}
	if row.Id == 0 {
		return preference, nil
	}
	preference.ThemeMode = row.ThemeMode
	preference.SidebarMode = row.SidebarMode
	preference.LayoutMode = row.LayoutMode
	return preference, nil
}

func (s *sBase) recordLogin(ctx context.Context, username, ip, userAgent string, status int, message string, userID uint64) error {
	_, err := dao.SysLoginLogs.Ctx(ctx).Data(g.Map{
		dao.SysLoginLogs.Columns().Username:  username,
		dao.SysLoginLogs.Columns().Ip:        ip,
		dao.SysLoginLogs.Columns().Address:   "",
		dao.SysLoginLogs.Columns().UserAgent: userAgent,
		dao.SysLoginLogs.Columns().Status:    status,
		dao.SysLoginLogs.Columns().Message:   message,
		dao.SysLoginLogs.Columns().UserId:    userID,
	}).Insert()
	return err
}

func currentClaims(ctx context.Context) (jwtutil.Claims, error) {
	return authutil.FromRequest(ctx, ghttp.RequestFromCtx(ctx))
}
