package auth

import (
	"context"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/nornia/go-admin-starter/server/internal/consts"
	apperrors "github.com/nornia/go-admin-starter/server/internal/utility/errors"
	jwtutil "github.com/nornia/go-admin-starter/server/internal/utility/jwt"
	redisutil "github.com/nornia/go-admin-starter/server/internal/utility/redis"
)

func Secret(ctx context.Context) string {
	return g.Cfg().MustGet(ctx, "jwt.secret", "change-me-in-production").String()
}

func TTL(ctx context.Context) time.Duration {
	value := g.Cfg().MustGet(ctx, "jwt.expires", "24h").String()
	ttl, err := time.ParseDuration(value)
	if err != nil || ttl <= 0 {
		return 24 * time.Hour
	}
	return ttl
}

func FromContext(ctx context.Context) (jwtutil.Claims, bool) {
	if v := ctx.Value(consts.ContextUser); v != nil {
		switch claims := v.(type) {
		case jwtutil.Claims:
			return claims, true
		case *jwtutil.Claims:
			return *claims, true
		}
	}
	return jwtutil.Claims{}, false
}

func FromRequest(ctx context.Context, r *ghttp.Request) (jwtutil.Claims, error) {
	if claims, ok := FromContext(ctx); ok {
		return claims, nil
	}
	if r == nil {
		return jwtutil.Claims{}, apperrors.NewCode(consts.CodeUnauthorized, "未登录或 Token 无效")
	}

	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") {
		return jwtutil.Claims{}, apperrors.NewCode(consts.CodeUnauthorized, "未登录或 Token 无效")
	}

	claims, err := jwtutil.Parse(strings.TrimSpace(strings.TrimPrefix(auth, "Bearer ")), Secret(ctx))
	if err != nil {
		return jwtutil.Claims{}, apperrors.NewCode(consts.CodeUnauthorized, "未登录或 Token 无效")
	}

	exists, err := redisutil.Client(ctx).Exists(ctx, redisutil.TokenKey(claims.JTI)).Result()
	if err != nil {
		return jwtutil.Claims{}, err
	}
	if exists == 0 {
		return jwtutil.Claims{}, apperrors.NewCode(consts.CodeUnauthorized, "未登录或 Token 无效")
	}
	return claims, nil
}
