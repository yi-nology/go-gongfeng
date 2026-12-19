package gongfeng

import (
	"context"
	"net/http"
	"testing"
)

// TestNewClientAnonymous 钉匿名模式契约：NewClient("") 默认 fail-fast；
// 显式 WithAnonymous 后可构造且 NewRequest 不注入 PRIVATE-TOKEN（工蜂
// session 引导是唯一合法的无凭据调用；CLI 的 stripTokenTransport hack
// 由本选项取代）。
func TestNewClientAnonymous(t *testing.T) {
	t.Run("empty token without option fails fast", func(t *testing.T) {
		if _, err := NewClient(""); err == nil {
			t.Fatal(`NewClient("") without WithAnonymous must fail fast`)
		}
	})

	t.Run("anonymous constructs and omits token header", func(t *testing.T) {
		c, err := NewClient("", WithAnonymous(), WithBaseURL("https://gf.example.com/"))
		if err != nil {
			t.Fatalf("NewClient anonymous = %v", err)
		}
		req, err := c.NewRequest(context.Background(), http.MethodPost, "session", struct{}{})
		if err != nil {
			t.Fatalf("NewRequest = %v", err)
		}
		if got := req.Header.Get("PRIVATE-TOKEN"); got != "" {
			t.Fatalf("anonymous client injected PRIVATE-TOKEN: %q", got)
		}
		if got := req.Header.Get("User-Agent"); got == "" {
			t.Fatal("User-Agent missing")
		}
	})

	t.Run("tokened client still injects header", func(t *testing.T) {
		c, err := NewClient("tok")
		if err != nil {
			t.Fatalf("NewClient = %v", err)
		}
		req, err := c.NewRequest(context.Background(), http.MethodGet, "user", nil)
		if err != nil {
			t.Fatalf("NewRequest = %v", err)
		}
		if got := req.Header.Get("PRIVATE-TOKEN"); got != "tok" {
			t.Fatalf("PRIVATE-TOKEN = %q, want tok", got)
		}
	})
}
