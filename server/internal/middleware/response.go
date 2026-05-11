package middleware

import (
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/nornia/go-admin-starter/server/api/v1"
	"github.com/nornia/go-admin-starter/server/internal/consts"
)

func ResponseHandler(r *ghttp.Request) {
	r.Middleware.Next()

	if r.Response.BufferLength() > 0 {
		return
	}

	code := consts.CodeOK
	msg := "成功"
	data := r.GetHandlerResponse()

	if err := r.GetError(); err != nil {
		code = consts.CodeParams
		msg = err.Error()
		data = nil
		if errCode := gerror.Code(err); errCode != gcode.CodeNil && errCode.Code() > 1000 {
			code = errCode.Code()
			if errCode.Message() != "" {
				msg = errCode.Message()
			}
		}
	} else if r.Response.Status > 0 && r.Response.Status != http.StatusOK {
		data = nil
		switch r.Response.Status {
		case http.StatusUnauthorized:
			code = consts.CodeUnauthorized
			msg = "未登录或 Token 无效"
		case http.StatusForbidden:
			code = consts.CodeForbidden
			msg = "无权限"
		case http.StatusNotFound:
			code = consts.CodeNotFound
			msg = "资源不存在"
		default:
			code = consts.CodeServer
			msg = "系统错误"
		}
	}

	r.Response.WriteJson(v1.Response{
		Code: code,
		Data: data,
		Msg:  msg,
	})
}
