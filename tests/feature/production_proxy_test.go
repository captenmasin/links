package feature_test

import (
	"app/tests"
	"go.laravel.com/laraveltest"
	"testing"
)

func TestProductionTrustsOnlyTheLocalReverseProxy(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV":   "production",
		"APP_DEBUG": "false",
		"APP_URL":   "https://example.com",
	}))
	proxied := c.WithIP("127.0.0.1").WithHeader("X-Forwarded-Proto", "https").WithHeader("X-Forwarded-For", "203.0.113.7").Get("http://example.com/login").AssertOK()
	if !proxied.Request.IsSecure() || proxied.Request.IP() != "203.0.113.7" {
		t.Fatal("production must recognize HTTPS and the visitor through local Nginx")
	}
	direct := c.WithIP("203.0.113.15").WithHeader("X-Forwarded-Proto", "https").WithHeader("X-Forwarded-For", "203.0.113.7").Get("http://example.com/login").AssertOK()
	if direct.Request.IsSecure() || direct.Request.IP() != "203.0.113.15" {
		t.Fatal("untrusted clients must not control forwarded scheme or IP")
	}
}
