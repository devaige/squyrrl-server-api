package server

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const pwaOrigin = "https://pwa.squyrrl.com"

// 网页端只使用用户侧 REST 接口。内部服务、支付回调和原生同步都不向网页开放。
func pwaPath(path string) bool {
	root, _, _ := strings.Cut(strings.TrimPrefix(path, "/"), "/")
	switch root {
	case "auth", "pages", "tags", "snippets", "files", "uris":
		return true
	}
	return path == "/pricing" || path == "/me/wallet" || path == "/me/checkout" ||
		strings.HasPrefix(path, "/me/tg/")
}

// 在鉴权之前加头，网页才能读到 401 并按正常流程刷新令牌。只有浏览器的 OPTIONS
// 预检在这里结束，实际请求仍走原来的 Bearer 鉴权，不启用跨域 Cookie。
func pwaCORS(c *gin.Context) {
	if !pwaPath(c.Request.URL.Path) {
		return
	}
	c.Writer.Header().Add("Vary", "Origin")
	if c.GetHeader("Origin") != pwaOrigin {
		return
	}
	if c.Request.Method == http.MethodOptions {
		method := c.GetHeader("Access-Control-Request-Method")
		switch method {
		case http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodDelete:
		default:
			return
		}
		c.Writer.Header().Add("Vary", "Access-Control-Request-Method")
		c.Header("Access-Control-Allow-Methods", method)
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, If-Match")
		c.Header("Access-Control-Max-Age", "600")
		c.Header("Access-Control-Allow-Origin", pwaOrigin)
		c.AbortWithStatus(http.StatusNoContent)
		return
	}
	c.Header("Access-Control-Allow-Origin", pwaOrigin)
}
