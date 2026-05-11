package middleware_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/test/gtest"
	"github.com/gogf/gf/v2/util/guid"
	"github.com/nornia/go-admin-starter/server/internal/middleware"
)

func TestAuthMissingAuthorization(t *testing.T) {
	s := g.Server(guid.S())
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.ResponseHandler, middleware.Auth)
		group.GET("/api/v1/protected", func(r *ghttp.Request) {
			r.Response.Write("ok")
		})
	})
	s.SetDumpRouterMap(false)
	s.Start()
	defer s.Shutdown()

	time.Sleep(100 * time.Millisecond)

	gtest.C(t, func(t *gtest.T) {
		client := g.Client()
		client.SetPrefix(fmt.Sprintf("http://127.0.0.1:%d", s.GetListenedPort()))

		t.Assert(client.GetContent(context.Background(), "/api/v1/protected"), `{"code":40100,"data":null,"msg":"未登录或 Token 无效"}`)
	})
}

func TestAuthInvalidAuthorization(t *testing.T) {
	s := g.Server(guid.S())
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.ResponseHandler, middleware.Auth)
		group.GET("/api/v1/protected", func(r *ghttp.Request) {
			r.Response.Write("ok")
		})
	})
	s.SetDumpRouterMap(false)
	s.Start()
	defer s.Shutdown()

	time.Sleep(100 * time.Millisecond)

	gtest.C(t, func(t *gtest.T) {
		client := g.Client()
		client.SetHeader("Authorization", "Bearer invalid-token")
		client.SetPrefix(fmt.Sprintf("http://127.0.0.1:%d", s.GetListenedPort()))

		t.Assert(client.GetContent(context.Background(), "/api/v1/protected"), `{"code":40100,"data":null,"msg":"未登录或 Token 无效"}`)
	})
}
