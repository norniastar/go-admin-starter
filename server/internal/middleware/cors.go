package middleware

import (
	"net/http"

	"github.com/gogf/gf/v2/container/gset"
	"github.com/gogf/gf/v2/net/ghttp"
)

var allowedOrigins = gset.NewStrSetFrom([]string{
	"http://127.0.0.1:5173",
	"http://localhost:5173",
	"http://127.0.0.1:8080",
	"http://localhost:8080",
})

func CORS(r *ghttp.Request) {
	origin := r.Header.Get("Origin")
	if allowedOrigins.Contains(origin) {
		header := r.Response.Header()
		header.Set("Access-Control-Allow-Origin", origin)
		header.Set("Access-Control-Allow-Credentials", "true")
		header.Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		header.Set("Access-Control-Allow-Headers", "Origin,Content-Type,Accept,Authorization,X-Requested-With")
	}

	if r.Method == http.MethodOptions {
		r.Response.Status = http.StatusOK
		r.ExitAll()
		return
	}

	r.Middleware.Next()
}
