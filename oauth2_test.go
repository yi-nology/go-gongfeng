package gongfeng

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

const oauth2TokenJSON = `{"access_token":"at_123","token_type":"bearer","expires_in":7200,"refresh_token":"rt_456"}`

// mustParseForm 在 handler 里解析表单体，失败即中止测试。
func mustParseForm(t *testing.T, r *http.Request) url.Values {
	t.Helper()
	if err := r.ParseForm(); err != nil {
		t.Fatalf("ParseForm: %v", err)
	}
	return r.Form
}

func TestOAuth2ExchangeToken(t *testing.T) {
	client, mux := setup(t)

	mux.HandleFunc("/oauth/token", func(w http.ResponseWriter, r *http.Request) {
		// 端点在站点根 /oauth/ 下，不在 /api/v3/ 前缀内。
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/oauth/token" {
			t.Fatalf("unexpected path: %s (want /oauth/token, not /api/v3/oauth/token)", r.URL.Path)
		}
		if got := r.Header.Get("Content-Type"); got != "application/x-www-form-urlencoded" {
			t.Fatalf("unexpected Content-Type: %q", got)
		}
		if got := r.Header.Get("PRIVATE-TOKEN"); got != "" {
			t.Fatalf("token endpoint must not carry PRIVATE-TOKEN, got %q", got)
		}
		if got := r.Header.Get("User-Agent"); got != userAgent {
			t.Fatalf("unexpected User-Agent: %q", got)
		}
		form := mustParseForm(t, r)
		for field, want := range map[string]string{
			"grant_type":    "authorization_code",
			"client_id":     "cid",
			"client_secret": "csec",
			"code":          "auth-code",
			"redirect_uri":  "https://example.com/callback",
		} {
			if got := form.Get(field); got != want {
				t.Fatalf("form %s = %q, want %q", field, got, want)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(oauth2TokenJSON))
	})

	svc := &OAuth2Service{client: client}
	opts := &ExchangeTokenOptions{
		ClientID:     Ptr("cid"),
		ClientSecret: Ptr("csec"),
		Code:         Ptr("auth-code"),
		RedirectURI:  Ptr("https://example.com/callback"),
	}
	tok, resp, err := svc.ExchangeToken(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if tok == nil || resp == nil {
		t.Fatal("expected non-nil token and response")
	}
	if tok.AccessToken != "at_123" {
		t.Fatalf("expected access_token 'at_123', got %q", tok.AccessToken)
	}
	if tok.TokenType != "bearer" {
		t.Fatalf("expected token_type 'bearer', got %q", tok.TokenType)
	}
	if tok.ExpiresIn != 7200 {
		t.Fatalf("expected expires_in 7200, got %d", tok.ExpiresIn)
	}
	if tok.RefreshToken != "rt_456" {
		t.Fatalf("expected refresh_token 'rt_456', got %q", tok.RefreshToken)
	}
}

func TestOAuth2RefreshToken(t *testing.T) {
	client, mux := setup(t)

	mux.HandleFunc("/oauth/token", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/oauth/token" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		form := mustParseForm(t, r)
		for field, want := range map[string]string{
			"grant_type":    "refresh_token",
			"client_id":     "cid",
			"client_secret": "csec",
			"refresh_token": "rt_456",
		} {
			if got := form.Get(field); got != want {
				t.Fatalf("form %s = %q, want %q", field, got, want)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(oauth2TokenJSON))
	})

	svc := &OAuth2Service{client: client}
	opts := &RefreshTokenOptions{
		ClientID:     Ptr("cid"),
		ClientSecret: Ptr("csec"),
		RefreshToken: Ptr("rt_456"),
	}
	tok, _, err := svc.RefreshToken(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if tok.AccessToken != "at_123" {
		t.Fatalf("expected access_token 'at_123', got %q", tok.AccessToken)
	}
	if tok.RefreshToken != "rt_456" {
		t.Fatalf("expected refresh_token 'rt_456', got %q", tok.RefreshToken)
	}
}

func TestOAuth2ClientCredentialsToken(t *testing.T) {
	client, mux := setup(t)

	mux.HandleFunc("/oauth/token", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/oauth/token" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		form := mustParseForm(t, r)
		for field, want := range map[string]string{
			"grant_type":    "client_credentials",
			"client_id":     "cid",
			"client_secret": "csec",
		} {
			if got := form.Get(field); got != want {
				t.Fatalf("form %s = %q, want %q", field, got, want)
			}
		}
		// client_credentials 响应无 refresh_token（响应同形、字段 omitempty）。
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"at_cc","token_type":"bearer","expires_in":3600}`))
	})

	svc := &OAuth2Service{client: client}
	opts := &ClientCredentialsOptions{
		ClientID:     Ptr("cid"),
		ClientSecret: Ptr("csec"),
	}
	tok, _, err := svc.ClientCredentialsToken(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if tok.AccessToken != "at_cc" {
		t.Fatalf("expected access_token 'at_cc', got %q", tok.AccessToken)
	}
	if tok.RefreshToken != "" {
		t.Fatalf("expected empty refresh_token, got %q", tok.RefreshToken)
	}
}

func TestAuthorizeURL(t *testing.T) {
	got := AuthorizeURL("https://git.code.tencent.com/", "cid", "https://example.com/callback", "s3cret")
	if got == "" {
		t.Fatal("expected non-empty authorize URL")
	}
	u, err := url.Parse(got)
	if err != nil {
		t.Fatalf("parse AuthorizeURL result %q: %v", got, err)
	}
	if !strings.HasPrefix(got, "https://git.code.tencent.com/oauth/authorize?") {
		t.Fatalf("unexpected authorize URL prefix: %q", got)
	}
	if u.Path != "/oauth/authorize" {
		t.Fatalf("unexpected path: %s", u.Path)
	}
	q := u.Query()
	for field, want := range map[string]string{
		"response_type": "code",
		"client_id":     "cid",
		"redirect_uri":  "https://example.com/callback",
		"state":         "s3cret",
	} {
		if got := q.Get(field); got != want {
			t.Fatalf("query %s = %q, want %q", field, got, want)
		}
	}
}

func TestAuthorizeURLInvalidBaseURL(t *testing.T) {
	if got := AuthorizeURL("://bad", "cid", "https://example.com/callback", "s"); got != "" {
		t.Fatalf("expected empty string on invalid baseURL, got %q", got)
	}
}

func TestWithOAuth2TokenUsesOAUTHTokenHeader(t *testing.T) {
	c, err := NewClient("dummy", WithOAuth2Token("oa_tok"))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	req, err := c.NewRequest(context.Background(), http.MethodGet, "user", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := req.Header.Get("OAUTH-TOKEN"); got != "oa_tok" {
		t.Fatalf("expected OAUTH-TOKEN=oa_tok, got %q", got)
	}
	if got := req.Header.Get("PRIVATE-TOKEN"); got != "" {
		t.Fatalf("expected no PRIVATE-TOKEN header, got %q", got)
	}
}

func TestWithOAuth2TokenSatisfiesEmptyTokenValidation(t *testing.T) {
	// NewClient 的空 token 校验在选项应用之后：WithOAuth2Token 提供的凭据
	// 同样满足校验。
	c, err := NewClient("", WithOAuth2Token("oa_tok"))
	if err != nil {
		t.Fatalf("NewClient with empty token + WithOAuth2Token: %v", err)
	}
	if c.token == nil || c.token.Get() != "oa_tok" || c.tokenHeader != "OAUTH-TOKEN" {
		t.Fatalf("tokenHeader=%q, want OAUTH-TOKEN with matching token", c.tokenHeader)
	}
}

func TestOAuth2GrantWithoutTokenHeader(t *testing.T) {
	// OAuth2 token 客户端（OAUTH-TOKEN 头）调 grant 时，token 端点请求同样
	// 不携带任何认证头。
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("OAUTH-TOKEN"); got != "" {
			t.Fatalf("token endpoint must not carry OAUTH-TOKEN, got %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(oauth2TokenJSON))
	}))
	t.Cleanup(server.Close)

	client, err := NewClient("dummy", WithBaseURL(server.URL), WithOAuth2Token("oa_tok"))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	svc := &OAuth2Service{client: client}
	if _, _, err := svc.ClientCredentialsToken(context.Background(), &ClientCredentialsOptions{
		ClientID:     Ptr("cid"),
		ClientSecret: Ptr("csec"),
	}); err != nil {
		t.Fatal(err)
	}
}

func TestOAuth2OptionsRequired(t *testing.T) {
	svc := &OAuth2Service{}

	if _, _, err := svc.ExchangeToken(context.Background(), nil); err == nil {
		t.Fatal("expected error for nil ExchangeTokenOptions")
	} else if !strings.Contains(err.Error(), "oauth2 options required") {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, _, err := svc.RefreshToken(context.Background(), nil); err == nil {
		t.Fatal("expected error for nil RefreshTokenOptions")
	} else if !strings.Contains(err.Error(), "oauth2 options required") {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, _, err := svc.ClientCredentialsToken(context.Background(), nil); err == nil {
		t.Fatal("expected error for nil ClientCredentialsOptions")
	} else if !strings.Contains(err.Error(), "oauth2 options required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestOAuth2RequiredFields(t *testing.T) {
	svc := &OAuth2Service{}
	ctx := context.Background()

	// ExchangeToken：缺任一字段即错。
	for _, tc := range []struct {
		name string
		opts *ExchangeTokenOptions
		want string
	}{
		{"missing client_id", &ExchangeTokenOptions{ClientSecret: Ptr("c"), Code: Ptr("c"), RedirectURI: Ptr("r")}, "client_id required"},
		{"missing client_secret", &ExchangeTokenOptions{ClientID: Ptr("i"), Code: Ptr("c"), RedirectURI: Ptr("r")}, "client_secret required"},
		{"missing code", &ExchangeTokenOptions{ClientID: Ptr("i"), ClientSecret: Ptr("s"), RedirectURI: Ptr("r")}, "code required"},
		{"missing redirect_uri", &ExchangeTokenOptions{ClientID: Ptr("i"), ClientSecret: Ptr("s"), Code: Ptr("c")}, "redirect_uri required"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := svc.ExchangeToken(ctx, tc.opts)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want containing %q", err, tc.want)
			}
		})
	}

	if _, _, err := svc.RefreshToken(ctx, &RefreshTokenOptions{ClientID: Ptr("i"), ClientSecret: Ptr("s")}); err == nil || !strings.Contains(err.Error(), "refresh_token required") {
		t.Fatalf("err = %v, want containing 'refresh_token required'", err)
	}
	if _, _, err := svc.ClientCredentialsToken(ctx, &ClientCredentialsOptions{ClientID: Ptr("i")}); err == nil || !strings.Contains(err.Error(), "client_secret required") {
		t.Fatalf("err = %v, want containing 'client_secret required'", err)
	}
}
