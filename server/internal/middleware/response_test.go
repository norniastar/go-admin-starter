package middleware_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/test/gtest"
	"github.com/gogf/gf/v2/util/guid"
	"github.com/nornia/go-admin-starter/server/internal/middleware"
)

type okReq struct {
	g.Meta `path:"/ok" method:"get"`
}

type okRes struct {
	Name string `json:"name"`
}

type errReq struct {
	g.Meta `path:"/err" method:"get"`
}

type errRes struct{}

type responseController struct{}

func (c responseController) Ok(ctx context.Context, req *okReq) (res *okRes, err error) {
	return &okRes{Name: "admin"}, nil
}

func (c responseController) Err(ctx context.Context, req *errReq) (res *errRes, err error) {
	return nil, errors.New("参数错误")
}

func TestResponseHandler(t *testing.T) {
	s := g.Server(guid.S())
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.ResponseHandler)
		group.Bind(responseController{})
	})
	s.SetDumpRouterMap(false)
	s.Start()
	defer s.Shutdown()

	time.Sleep(100 * time.Millisecond)

	gtest.C(t, func(t *gtest.T) {
		client := g.Client()
		client.SetPrefix(fmt.Sprintf("http://127.0.0.1:%d", s.GetListenedPort()))

		t.Assert(client.GetContent(context.Background(), "/ok"), `{"code":0,"data":{"name":"admin"},"msg":"成功"}`)
		t.Assert(client.GetContent(context.Background(), "/err"), `{"code":40000,"data":null,"msg":"参数错误"}`)
	})
}
