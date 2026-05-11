package base

import (
	"context"

	"github.com/gogf/gf/v2/net/ghttp"
	v1 "github.com/nornia/go-admin-starter/server/api/v1"
	"github.com/nornia/go-admin-starter/server/internal/model/input"
	"github.com/nornia/go-admin-starter/server/internal/service"
	"github.com/nornia/go-admin-starter/server/internal/utility/request"
)

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

func (c *Controller) Login(ctx context.Context, req *v1.BaseLoginReq) (res *v1.BaseLoginRes, err error) {
	r := ghttp.RequestFromCtx(ctx)
	ip, userAgent := "", ""
	if r != nil {
		ip = request.ClientIP(r)
		userAgent = request.UserAgent(r)
	}

	out, err := service.Base().Login(ctx, input.LoginInput{
		Username:  req.Username,
		Password:  req.Password,
		IP:        ip,
		UserAgent: userAgent,
	})
	if err != nil {
		return nil, err
	}
	return &v1.BaseLoginRes{AccessToken: out.AccessToken}, nil
}

func (c *Controller) Logout(ctx context.Context, req *v1.BaseLogoutReq) (res *v1.BaseLogoutRes, err error) {
	return nil, service.Base().Logout(ctx)
}

func (c *Controller) UserInfo(ctx context.Context, req *v1.BaseUserInfoReq) (res *v1.BaseUserInfoRes, err error) {
	out, err := service.Base().UserInfo(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.BaseUserInfoRes{
		User:        out.User,
		Authorities: out.Authorities,
		Preferences: out.Preferences,
	}, nil
}

func (c *Controller) Menus(ctx context.Context, req *v1.BaseMenusReq) (res *v1.BaseMenusRes, err error) {
	out, err := service.Base().Menus(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.BaseMenusRes{Menus: out.Menus}, nil
}
