package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// 允许的前端开发 Origin（与 Vite 默认端口一致）
var allowedOrigins = []string{
	"http://localhost:5173",
	"http://127.0.0.1:5173",
}

func isAllowedOrigin(origin string) bool {
	for _, o := range allowedOrigins {
		if o == origin {
			return true
		}
	}
	return false
}

// CORS 在带 credentials 时必须返回具体 Origin，不能返回 *。
// 本中间件优先于其他中间件注册，对预检(OPTIONS)和实际请求都写入正确的 CORS 头。
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := strings.TrimSpace(c.GetHeader("Origin"))
		if origin == "" {
			origin = "http://localhost:5173"
		}
		if !isAllowedOrigin(origin) {
			origin = "http://localhost:5173"
		}
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-API-Key, X-Request-ID, Cache-Control")
		c.Header("Access-Control-Expose-Headers", "Content-Length, Access-Control-Allow-Origin, Content-Type, Text-Event-Stream")
		c.Header("Access-Control-Max-Age", "43200") // 12h

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
