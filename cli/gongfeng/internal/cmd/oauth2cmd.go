// oauth2cmd.go 补齐 SDK OAuth2 域的 CLI 命令：authorize-url（构造授权页
// URL，Web 应用程序流第一步）与 oauth2-token（三种 grant 换 token）。
//
// 两个命令都不需要预置凭据，已在 root.go PersistentPreRunE 豁免：
// authorize-url 纯本地构造 URL；oauth2-token 的 token 端点本身无认证
// （应用凭据走表单字段），经 WithAnonymous 构造空 token 客户端。
package cmd

import (
	"context"
	"os"

	"github.com/spf13/cobra"
	gongfeng "github.com/yi-nology/go-gongfeng"

	"github.com/yi-nology/go-gongfeng/cli/gongfeng/internal/output"
)

// OAuth2 子命令独有的 flag 变量
var (
	exOauthGrant        string
	exOauthClientID     string
	exOauthClientSecret string
	exOauthCode         string
	exOauthRedirectURI  string
	exOauthRefreshToken string

	exAuthzClientID    string
	exAuthzRedirectURI string
	exAuthzState       string
)

// oauthGrantValues 官方文档列出的三种 grant；其余值一律拒绝。
var oauthGrantValues = map[string]bool{
	"authorization_code": true,
	"refresh_token":      true,
	"client_credentials": true,
}

// newOAuth2Client 为 OAuth2 换 token 构造无凭据客户端：token 端点在站点根
// /oauth/ 下且本身无认证（应用凭据走表单字段），WithAnonymous 允许空 token
// 构造，避免注入占位的 PRIVATE-TOKEN 头。
func newOAuth2Client() (*gongfeng.Client, error) {
	baseURL := flagBaseURL
	if baseURL == "" {
		baseURL = os.Getenv("GONGFENG_BASE_URL")
	}
	var opts []gongfeng.ClientOptionFunc
	if baseURL != "" {
		opts = append(opts, gongfeng.WithBaseURL(baseURL))
	}
	opts = append(opts, gongfeng.WithAnonymous())
	return gongfeng.NewClient("", opts...)
}

var exAuthOAuth2TokenCmd = addedCommand(&cobra.Command{
	Use:   "oauth2-token",
	Short: "用 OAuth2 grant 换取 access token（无需预置凭据）",
	Long: "向站点根 POST /oauth/token 发 application/x-www-form-urlencoded 表单（不在 /api/v3/ 前缀内）。\n" +
		"--grant 决定条件必填项：authorization_code 需 --code 与 --redirect-uri；refresh_token 需 --refresh-token；client_credentials 仅需应用凭据。\n" +
		"官方语义：refresh_token 换发的新 token 在旧 token 刷新前保持无效；输出为 token JSON，注意不要落盘。",
	RunE: func(cmd *cobra.Command, args []string) error {
		if exOauthGrant == "" {
			exitWithParamError("--grant is required",
				"Specify one of authorization_code/refresh_token/client_credentials")
		}
		if !oauthGrantValues[exOauthGrant] {
			exitWithParamError("invalid --grant value: "+exOauthGrant,
				"Valid grants: authorization_code/refresh_token/client_credentials")
		}
		if exOauthClientID == "" {
			exitWithParamError("--client-id is required", "Specify the OAuth2 application client ID")
		}
		if exOauthClientSecret == "" {
			exitWithParamError("--client-secret is required", "Specify the OAuth2 application client secret")
		}

		client := apiClient
		if client == nil {
			var err error
			client, err = newOAuth2Client()
			if err != nil {
				output.PrintError(os.Stderr, "client_error",
					"Failed to create API client: "+err.Error(),
					"Check your base URL configuration.")
				os.Exit(output.ExitAPIError)
			}
		}

		ctx := context.Background()
		var (
			token *gongfeng.OAuth2Token
			err   error
		)
		switch exOauthGrant {
		case "authorization_code":
			if exOauthCode == "" {
				exitWithParamError("--code is required for authorization_code grant",
					"Provide the code carried by the authorize callback")
			}
			if exOauthRedirectURI == "" {
				exitWithParamError("--redirect-uri is required for authorization_code grant",
					"Must match the redirect_uri used when authorizing")
			}
			token, _, err = client.OAuth2.ExchangeToken(ctx, &gongfeng.ExchangeTokenOptions{
				ClientID:     gongfeng.Ptr(exOauthClientID),
				ClientSecret: gongfeng.Ptr(exOauthClientSecret),
				Code:         gongfeng.Ptr(exOauthCode),
				RedirectURI:  gongfeng.Ptr(exOauthRedirectURI),
			})
		case "refresh_token":
			if exOauthRefreshToken == "" {
				exitWithParamError("--refresh-token is required for refresh_token grant",
					"Provide the refresh token issued earlier")
			}
			token, _, err = client.OAuth2.RefreshToken(ctx, &gongfeng.RefreshTokenOptions{
				ClientID:     gongfeng.Ptr(exOauthClientID),
				ClientSecret: gongfeng.Ptr(exOauthClientSecret),
				RefreshToken: gongfeng.Ptr(exOauthRefreshToken),
			})
		case "client_credentials":
			token, _, err = client.OAuth2.ClientCredentialsToken(ctx, &gongfeng.ClientCredentialsOptions{
				ClientID:     gongfeng.Ptr(exOauthClientID),
				ClientSecret: gongfeng.Ptr(exOauthClientSecret),
			})
		}
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, token, !flagPretty)
	},
})

var exAuthAuthorizeURLCmd = addedCommand(&cobra.Command{
	Use:   "authorize-url",
	Short: "构造 OAuth2 授权页 URL（Web 应用程序流第一步）",
	Long: "输出授权页 URL（JSON 形态，取 url 字段），引导用户跳转授权；回调 code 经 'auth oauth2-token --grant authorization_code' 换 token。\n" +
		"端点在站点根 /oauth/authorize；state 用于防 CSRF，回调时须校验与发出时一致。",
	RunE: func(cmd *cobra.Command, args []string) error {
		if exAuthzClientID == "" {
			exitWithParamError("--client-id is required", "Specify the OAuth2 application client ID")
		}
		if exAuthzRedirectURI == "" {
			exitWithParamError("--redirect-uri is required",
				"Must match the redirect URI configured on the OAuth2 application")
		}
		if exAuthzState == "" {
			exitWithParamError("--state is required",
				"Random string to guard against CSRF; verify it on callback")
		}
		baseURL := flagBaseURL
		if baseURL == "" {
			baseURL = os.Getenv("GONGFENG_BASE_URL")
		}
		if baseURL == "" {
			baseURL = gongfeng.DefaultBaseURL
		}
		u := gongfeng.AuthorizeURL(baseURL, exAuthzClientID, exAuthzRedirectURI, exAuthzState)
		if u == "" {
			output.PrintError(os.Stderr, "invalid_parameter",
				"Failed to build authorize URL from base URL: "+baseURL,
				"Check --base-url is a valid URL.")
			os.Exit(output.ExitParamError)
		}
		return output.PrintJSON(os.Stdout, map[string]string{"url": u}, !flagPretty)
	},
})

func init() {
	exAuthOAuth2TokenCmd.Flags().StringVar(&exOauthGrant, "grant", "",
		"OAuth2 grant 类型（枚举：authorization_code/refresh_token/client_credentials）（必需）")
	exAuthOAuth2TokenCmd.Flags().StringVar(&exOauthClientID, "client-id", "", "应用 Client ID（必需）")
	exAuthOAuth2TokenCmd.Flags().StringVar(&exOauthClientSecret, "client-secret", "", "应用 Client Secret（必需）")
	exAuthOAuth2TokenCmd.Flags().StringVar(&exOauthCode, "code", "", "授权回调携带的 code，authorization_code grant 必填")
	exAuthOAuth2TokenCmd.Flags().StringVar(&exOauthRedirectURI, "redirect-uri", "", "授权回调地址，须与授权时一致，authorization_code grant 必填")
	exAuthOAuth2TokenCmd.Flags().StringVar(&exOauthRefreshToken, "refresh-token", "", "之前发放的刷新令牌，refresh_token grant 必填")

	exAuthAuthorizeURLCmd.Flags().StringVar(&exAuthzClientID, "client-id", "", "应用 Client ID（必需）")
	exAuthAuthorizeURLCmd.Flags().StringVar(&exAuthzRedirectURI, "redirect-uri", "", "授权回调地址（必需）")
	exAuthAuthorizeURLCmd.Flags().StringVar(&exAuthzState, "state", "", "防 CSRF 随机串（必需）")

	authCmd.AddCommand(exAuthOAuth2TokenCmd, exAuthAuthorizeURLCmd)
}
