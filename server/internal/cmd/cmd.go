package cmd

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/nornia/go-admin-starter/server/internal/controller/authority"
	"github.com/nornia/go-admin-starter/server/internal/controller/base"
	"github.com/nornia/go-admin-starter/server/internal/controller/casbin"
	"github.com/nornia/go-admin-starter/server/internal/controller/user"
	"github.com/nornia/go-admin-starter/server/internal/middleware"
)

var Main = gcmd.Command{
	Name:  "main",
	Usage: "main",
	Brief: "start go-admin-starter api server",
	Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
		s := g.Server()
		s.Group("/", func(group *ghttp.RouterGroup) {
			group.Middleware(middleware.CORS, middleware.ResponseHandler)
			group.GET("/", func(r *ghttp.Request) {
				r.Response.Write("go-admin-starter")
			})
			group.Group("/api/v1", func(group *ghttp.RouterGroup) {
				group.Middleware(middleware.Auth, middleware.Casbin, middleware.OperationRecord)
				group.Bind(base.New())
				group.Bind(casbin.New())
				group.Bind(user.New())
				group.Bind(authority.New())
			})
		})
		s.Run()
		return nil
	},
}
