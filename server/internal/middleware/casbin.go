package middleware

import (
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/nornia/go-admin-starter/server/internal/consts"
	authutil "github.com/nornia/go-admin-starter/server/internal/utility/auth"
	casbinutil "github.com/nornia/go-admin-starter/server/internal/utility/casbin"
	apperrors "github.com/nornia/go-admin-starter/server/internal/utility/errors"
)

func Casbin(r *ghttp.Request) {
	if isPublicPath(r) {
		r.Middleware.Next()
		return
	}

	claims, ok := authutil.FromContext(r.GetCtx())
	if !ok {
		r.SetError(unauthorizedError())
		return
	}

	allowed, err := casbinutil.Enforce(r.GetCtx(), claims.AuthorityID, r.URL.Path, r.Method)
	if err != nil {
		r.SetError(err)
		return
	}
	if !allowed {
		r.SetError(apperrors.NewCode(consts.CodeForbidden, "无权限"))
		return
	}

	r.Middleware.Next()
}
