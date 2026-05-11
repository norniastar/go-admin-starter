package base

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/nornia/go-admin-starter/server/internal/consts"
	"github.com/nornia/go-admin-starter/server/internal/dao"
	"github.com/nornia/go-admin-starter/server/internal/model/entity"
	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/model/output"
	"github.com/nornia/go-admin-starter/server/internal/service"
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
		return output.LoginOutput{}, codeError(consts.CodeUnauthorized, "用户名或密码错误")
	}
	if user.Enable != 1 {
		_ = s.recordLogin(ctx, in.Username, in.IP, in.UserAgent, 2, "账号已被禁用", user.Id)
		return output.LoginOutput{}, codeError(consts.CodeForbidden, "账号已被禁用")
	}

	ttl := jwtTTL(ctx)
	token, claims, err := jwtutil.Sign(jwtutil.Claims{
		UserID:      user.Id,
		UUID:        user.Uuid,
		AuthorityID: user.AuthorityId,
		Username:    user.Username,
	}, jwtSecret(ctx), ttl)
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

	var menuIDs []uint64
	err = dao.SysAuthorityMenus.Ctx(ctx).
		Fields(dao.SysAuthorityMenus.Columns().SysBaseMenuId).
		Where(dao.SysAuthorityMenus.Columns().SysAuthorityAuthorityId, claims.AuthorityID).
		Scan(&menuIDs)
	if err != nil {
		return output.MenusOutput{}, err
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
		return entity.SysUsers{}, codeError(consts.CodeUnauthorized, "用户不存在或已被删除")
	}
	if user.Enable != 1 {
		return entity.SysUsers{}, codeError(consts.CodeForbidden, "账号已被禁用")
	}
	return user, nil
}

func (s *sBase) authoritiesByUserID(ctx context.Context, userID uint64, defaultAuthorityID uint64) ([]output.Authority, error) {
	var authorityIDs []uint64
	err := dao.SysUserAuthority.Ctx(ctx).
		Fields(dao.SysUserAuthority.Columns().SysAuthorityAuthorityId).
		Where(dao.SysUserAuthority.Columns().SysUserId, userID).
		Scan(&authorityIDs)
	if err != nil {
		return nil, err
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
	if v := ctx.Value(consts.ContextUser); v != nil {
		switch claims := v.(type) {
		case jwtutil.Claims:
			return claims, nil
		case *jwtutil.Claims:
			return *claims, nil
		}
	}

	r := ghttp.RequestFromCtx(ctx)
	if r == nil {
		return jwtutil.Claims{}, codeError(consts.CodeUnauthorized, "未登录或 Token 无效")
	}
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") {
		return jwtutil.Claims{}, codeError(consts.CodeUnauthorized, "未登录或 Token 无效")
	}

	claims, err := jwtutil.Parse(strings.TrimSpace(strings.TrimPrefix(auth, "Bearer ")), jwtSecret(ctx))
	if err != nil {
		return jwtutil.Claims{}, codeError(consts.CodeUnauthorized, "未登录或 Token 无效")
	}

	exists, err := redisutil.Client(ctx).Exists(ctx, redisutil.TokenKey(claims.JTI)).Result()
	if err != nil {
		return jwtutil.Claims{}, err
	}
	if exists == 0 {
		return jwtutil.Claims{}, codeError(consts.CodeUnauthorized, "未登录或 Token 无效")
	}
	return claims, nil
}

func jwtSecret(ctx context.Context) string {
	return g.Cfg().MustGet(ctx, "jwt.secret", "change-me-in-production").String()
}

func jwtTTL(ctx context.Context) time.Duration {
	value := g.Cfg().MustGet(ctx, "jwt.expires", "24h").String()
	ttl, err := time.ParseDuration(value)
	if err != nil || ttl <= 0 {
		return 24 * time.Hour
	}
	return ttl
}

func codeError(code int, message string) error {
	return gerror.NewCode(gcode.New(code, message, nil), message)
}
