package server

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/squyrrl/api/internal/config"
)

func TestPWACORS(t *testing.T) {
	srv := New(&config.Config{
		WebAuthnRPID:    "squyrrl.com",
		WebAuthnRPName:  "Squyrrl",
		WebAuthnOrigins: []string{pwaOrigin},
	}, nil, nil)
	request := func(method, path, origin, preflight string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		if preflight != "" {
			req.Header.Set("Access-Control-Request-Method", preflight)
			req.Header.Set("Access-Control-Request-Headers", "authorization,content-type,if-match")
		}
		w := httptest.NewRecorder()
		srv.Handler().ServeHTTP(w, req)
		if w.Header().Get("Access-Control-Allow-Credentials") != "" {
			t.Error("不应启用跨域 Cookie")
		}
		return w
	}
	for _, tc := range []struct{ path, method string }{
		{"/auth/qr/redeem", "POST"}, {"/auth/refresh", "POST"},
		{"/me/wallet", "GET"}, {"/snippets/123", "PATCH"}, {"/pages/123", "DELETE"},
	} {
		w := request("OPTIONS", tc.path, pwaOrigin, tc.method)
		if w.Code != 204 || w.Header().Get("Access-Control-Allow-Origin") != pwaOrigin ||
			w.Header().Get("Access-Control-Allow-Methods") != tc.method ||
			w.Header().Get("Access-Control-Allow-Headers") != "Authorization, Content-Type, If-Match" {
			t.Errorf("%s 预检失败：%d %v", tc.path, w.Code, w.Header())
		}
	}

	// 真请求不带凭据仍被拒绝，错误响应也须让网页读取。
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{"GET", "/auth/me", 401}, {"POST", "/auth/qr/start", 401},
		{"POST", "/auth/qr/redeem", 400}, {"GET", "/pricing", 200},
	} {
		w := request(tc.method, tc.path, pwaOrigin, "")
		if w.Code != tc.status || w.Header().Get("Access-Control-Allow-Origin") != pwaOrigin ||
			!strings.Contains(w.Header().Get("Vary"), "Origin") {
			t.Errorf("%s 返回 %d %v", tc.path, w.Code, w.Header())
		}
	}
	for _, origin := range []string{"", "null", "http://pwa.squyrrl.com", "https://pwa.squyrrl.com.evil.test", "https://squyrrl.com"} {
		if request("OPTIONS", "/auth/qr/redeem", origin, "POST").Header().Get("Access-Control-Allow-Origin") != "" ||
			request("GET", "/auth/me", origin, "").Header().Get("Access-Control-Allow-Origin") != "" {
			t.Errorf("不应允许来源 %q", origin)
		}
	}
	for _, path := range []string{"/internal/admin/users", "/internal/tg/snippet", "/webhooks/stripe", "/authz", "/sync/push", "/me/purchases/app-store"} {
		if request("OPTIONS", path, pwaOrigin, "POST").Header().Get("Access-Control-Allow-Origin") != "" ||
			request("GET", path, pwaOrigin, "").Header().Get("Access-Control-Allow-Origin") != "" {
			t.Errorf("不应开放 %s", path)
		}
	}
}
