package request

import "github.com/gogf/gf/v2/net/ghttp"

func ClientIP(r *ghttp.Request) string {
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		return ip
	}
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	return r.GetClientIp()
}

func UserAgent(r *ghttp.Request) string {
	return r.Header.Get("User-Agent")
}
