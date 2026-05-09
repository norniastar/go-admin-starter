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

func TestCORS(t *testing.T) {
	s := g.Server(guid.S())
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.CORS)
		group.GET("/ping", func(r *ghttp.Request) {
			r.Response.Write("pong")
		})
	})
	s.SetDumpRouterMap(false)
	s.Start()
	defer s.Shutdown()

	time.Sleep(100 * time.Millisecond)

	gtest.C(t, func(t *gtest.T) {
		client := g.Client()
		client.SetPrefix(fmt.Sprintf("http://127.0.0.1:%d", s.GetListenedPort()))
		client.SetHeader("Origin", "http://127.0.0.1:5173")

		response, err := client.Get(context.Background(), "/ping")
		t.AssertNil(err)
		defer response.Close()

		t.Assert(response.Header.Get("Access-Control-Allow-Origin"), "http://127.0.0.1:5173")
		t.Assert(response.ReadAllString(), "pong")
	})
}
