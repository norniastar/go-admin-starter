package middleware

import (
	"context"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/nornia/go-admin-starter/server/internal/consts"
	authutil "github.com/nornia/go-admin-starter/server/internal/utility/auth"
	apperrors "github.com/nornia/go-admin-starter/server/internal/utility/errors"
)

func Auth(r *ghttp.Request) {
	if isPublicPath(r) {
		r.Middleware.Next()
		return
	}

	claims, err := authutil.FromRequest(r.GetCtx(), r)
	if err != nil {
		r.SetError(err)
		return
	}

	ctx := context.WithValue(r.GetCtx(), consts.ContextUser, claims)
	r.SetCtx(ctx)
	r.Middleware.Next()
}

func isPublicPath(r *ghttp.Request) bool {
	path := r.URL.Path
	if path == "/api/v1/base/login" || path == "/api.json" || path == "/" {
		return true
	}
	return strings.HasPrefix(path, "/swagger/") || strings.HasPrefix(path, "/static/")
}

func unauthorizedError() error {
	return apperrors.NewCode(consts.CodeUnauthorized, "未登录或 Token 无效")
}
