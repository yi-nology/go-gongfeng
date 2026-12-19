package gongfeng

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	oekiterrors "github.com/oekit/pkg/errors"
)

// OAuth2Service 处理工蜂 OAuth2 认证相关的 API。端点在站点根 /oauth/
// 下（不在 /api/v3/ 前缀内），故 token 请求由本服务手工构造请求行，
// 经 Client.Do 走统一的解码/错误/日志面。
type OAuth2Service struct {
	client *Client
}

// OAuth2Token 是工蜂 OAuth2 token 响应（三种 grant 响应同形；
// refresh_token 换发的新 token 在刷新前无效——官方语义，SDK 原样透传）。
type OAuth2Token struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token,omitempty"`
}

// ExchangeTokenOptions 是 authorization_code grant 的参数。
type ExchangeTokenOptions struct {
	ClientID     *string `json:"client_id"`
	ClientSecret *string `json:"client_secret"`
	Code         *string `json:"code"`
	RedirectURI  *string `json:"redirect_uri"`
}

// RefreshTokenOptions 是 refresh_token grant 的参数。
type RefreshTokenOptions struct {
	ClientID     *string `json:"client_id"`
	ClientSecret *string `json:"client_secret"`
	RefreshToken *string `json:"refresh_token"`
}

// ClientCredentialsOptions 是 client_credentials grant 的参数。
type ClientCredentialsOptions struct {
	ClientID     *string `json:"client_id"`
	ClientSecret *string `json:"client_secret"`
}

// AuthorizeURL 构造 OAuth2 授权页 URL（Web 应用程序流第一步；回调 code
// 回来后经 ExchangeToken 换 token）。端点在站点根 /oauth/authorize。
// baseURL 例：https://git.code.tencent.com/。state 防 CSRF。
// baseURL 解析失败时返回空字符串。
func AuthorizeURL(baseURL, clientID, redirectURI, state string) string {
	u, err := url.Parse(baseURL)
	if err != nil {
		return ""
	}
	u.Path = strings.TrimSuffix(u.Path, "/") + "/oauth/authorize"
	q := u.Query()
	q.Set("client_id", clientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("response_type", "code")
	q.Set("state", state)
	u.RawQuery = q.Encode()
	return u.String()
}

// ExchangeToken 用授权回调携带的 code 换取 access token（authorization_code
// grant；Web 应用程序流第二步，授权页 URL 由 AuthorizeURL 构造）。
// 官方语义：由 refresh_token 换发的新 token 在刷新前无效，SDK 原样透传
// 不缓存。
func (s *OAuth2Service) ExchangeToken(ctx context.Context, opts *ExchangeTokenOptions) (*OAuth2Token, *Response, error) {
	if opts == nil {
		return nil, nil, oekiterrors.New("gongfeng: oauth2 options required")
	}
	if opts.ClientID == nil {
		return nil, nil, fmt.Errorf("gongfeng: ExchangeToken: client_id required")
	}
	if opts.ClientSecret == nil {
		return nil, nil, fmt.Errorf("gongfeng: ExchangeToken: client_secret required")
	}
	if opts.Code == nil {
		return nil, nil, fmt.Errorf("gongfeng: ExchangeToken: code required")
	}
	if opts.RedirectURI == nil {
		return nil, nil, fmt.Errorf("gongfeng: ExchangeToken: redirect_uri required")
	}
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {*opts.ClientID},
		"client_secret": {*opts.ClientSecret},
		"code":          {*opts.Code},
		"redirect_uri":  {*opts.RedirectURI},
	}
	return s.token(ctx, form)
}

// RefreshToken 用 refresh_token 换发新 token（refresh_token grant）。官方
// 语义：换发的新 token 在刷新前无效；SDK 原样透传，不缓存不轮换。
func (s *OAuth2Service) RefreshToken(ctx context.Context, opts *RefreshTokenOptions) (*OAuth2Token, *Response, error) {
	if opts == nil {
		return nil, nil, oekiterrors.New("gongfeng: oauth2 options required")
	}
	if opts.ClientID == nil {
		return nil, nil, fmt.Errorf("gongfeng: RefreshToken: client_id required")
	}
	if opts.ClientSecret == nil {
		return nil, nil, fmt.Errorf("gongfeng: RefreshToken: client_secret required")
	}
	if opts.RefreshToken == nil {
		return nil, nil, fmt.Errorf("gongfeng: RefreshToken: refresh_token required")
	}
	form := url.Values{
		"grant_type":    {"refresh_token"},
		"client_id":     {*opts.ClientID},
		"client_secret": {*opts.ClientSecret},
		"refresh_token": {*opts.RefreshToken},
	}
	return s.token(ctx, form)
}

// ClientCredentialsToken 用应用凭据直接取 token（client_credentials grant，
// 应用级身份、无用户上下文）。
func (s *OAuth2Service) ClientCredentialsToken(ctx context.Context, opts *ClientCredentialsOptions) (*OAuth2Token, *Response, error) {
	if opts == nil {
		return nil, nil, oekiterrors.New("gongfeng: oauth2 options required")
	}
	if opts.ClientID == nil {
		return nil, nil, fmt.Errorf("gongfeng: ClientCredentialsToken: client_id required")
	}
	if opts.ClientSecret == nil {
		return nil, nil, fmt.Errorf("gongfeng: ClientCredentialsToken: client_secret required")
	}
	form := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {*opts.ClientID},
		"client_secret": {*opts.ClientSecret},
	}
	return s.token(ctx, form)
}

// token 是三种 grant 共用的令牌请求内核：向站点根 /oauth/token 发
// application/x-www-form-urlencoded 表单（OAuth2 规范形态）。令牌端点
// 本身无认证（应用凭据走表单字段），故不带 PRIVATE-TOKEN/OAUTH-TOKEN
// 认证头；不经 NewRequest（其会拼 /api/v3/ 前缀并注入认证头），但经
// Client.Do 走统一的解码/错误/日志面。
func (s *OAuth2Service) token(ctx context.Context, form url.Values) (*OAuth2Token, *Response, error) {
	u := s.client.rootURL()
	u.Path += "oauth/token"

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), strings.NewReader(form.Encode()))
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", s.client.userAgent)

	var token OAuth2Token
	resp, err := s.client.Do(req, &token)
	if err != nil {
		return nil, resp, err
	}

	return &token, resp, nil
}
