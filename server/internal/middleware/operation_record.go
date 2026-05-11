package middleware

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/nornia/go-admin-starter/server/internal/dao"
	authutil "github.com/nornia/go-admin-starter/server/internal/utility/auth"
	"github.com/nornia/go-admin-starter/server/internal/utility/request"
)

func OperationRecord(r *ghttp.Request) {
	if shouldSkipOperationRecord(r) {
		r.Middleware.Next()
		return
	}

	start := time.Now()
	body := r.GetBodyString()
	r.Middleware.Next()

	status := r.Response.Status
	if status == 0 {
		status = 200
	}

	errorMessage := ""
	if err := r.GetError(); err != nil {
		errorMessage = err.Error()
	}

	var userID uint64
	if claims, ok := authutil.FromContext(r.GetCtx()); ok {
		userID = claims.UserID
	}

	_, _ = dao.SysOperationRecords.Ctx(r.GetCtx()).Data(g.Map{
		dao.SysOperationRecords.Columns().Ip:           request.ClientIP(r),
		dao.SysOperationRecords.Columns().Method:       r.Method,
		dao.SysOperationRecords.Columns().Path:         r.URL.Path,
		dao.SysOperationRecords.Columns().Status:       status,
		dao.SysOperationRecords.Columns().Latency:      time.Since(start).Milliseconds(),
		dao.SysOperationRecords.Columns().Agent:        request.UserAgent(r),
		dao.SysOperationRecords.Columns().ErrorMessage: errorMessage,
		dao.SysOperationRecords.Columns().Body:         truncateForLog(body, 8192),
		dao.SysOperationRecords.Columns().Resp:         truncateForLog(r.Response.BufferString(), 8192),
		dao.SysOperationRecords.Columns().UserId:       userID,
	}).Insert()
}

func shouldSkipOperationRecord(r *ghttp.Request) bool {
	path := r.URL.Path
	return path == "/api.json" || path == "/" || isPublicPath(r)
}

func truncateForLog(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	return value[:limit]
}
