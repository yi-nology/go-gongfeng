// Package cmd 定义了 gongfeng-cli 的所有 Cobra 命令
package cmd

import (
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"
	gongfeng "github.com/yi-nology/go-gongfeng"

	"github.com/yi-nology/go-gongfeng/cli/gongfeng/internal/config"
	"github.com/yi-nology/go-gongfeng/cli/gongfeng/internal/output"
)

var (
	// 全局标志
	flagProjectID  string
	flagPretty     bool
	flagJSON       bool
	flagToken      string
	flagOauthToken string
	flagBaseURL    string

	// 全局共享的客户端
	apiClient *gongfeng.Client
)

// rootCmd 是 CLI 的根命令
var rootCmd = &cobra.Command{
	Use:   "gongfeng",
	Short: "面向 AI Agent 的腾讯工蜂命令行工具",
	Long:  "gongfeng-cli 是一个面向 AI Agent 的腾讯工蜂命令行工具，通过工蜂 API 实现代码托管核心操作。输出针对最小 token 消耗优化。",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// auth login 命令不需要预加载配置和客户端
		if cmd.Name() == "login" {
			return nil
		}
		// auth oauth2-token 自己换 token、auth authorize-url 只构造授权页
		// URL，二者都不需要预置凭据
		if parent := cmd.Parent(); parent != nil && parent.Name() == "auth" {
			switch cmd.Name() {
			case "oauth2-token", "authorize-url":
				return nil
			}
		}
		// 内置 help 命令只打印命令列表，不需要认证
		if cmd.Name() == "help" {
			return nil
		}
		// skill 子命令（如 skill init）不需要认证
		if parent := cmd.Parent(); parent != nil && parent.Name() == "skill" {
			return nil
		}
		// --version 不需要认证
		if v, _ := cmd.Flags().GetBool("version"); v {
			return nil
		}
		return initClientAndConfig(cmd)
	},
	SilenceUsage:  true,
	SilenceErrors: true,
}

// Execute 执行根命令
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	// 子命令的 --help 走 cobra 默认模板；用紧凑模板去掉重复的 Global Flags 块
	// 与 "Use ... for more information" 尾巴，全局标志只在参考卡的 Global: 行写一次。
	rootCmd.SetUsageTemplate(compactUsageTemplate)

	// 根命令自定义 help：输出紧凑参考卡
	defaultHelp := rootCmd.HelpFunc()
	rootCmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		// 保证 --help（含子命令的 Available Commands 列表）中
		// 现有命令在前、后续补充的命令在后
		sortCommandsForHelp(rootCmd)
		if cmd != rootCmd {
			defaultHelp(cmd, args)
			return
		}
		lines := buildSpecLines(rootCmd)
		printSpecOutput(os.Stdout, rootCmd, lines)
	})

	rootCmd.PersistentFlags().StringVar(&flagProjectID, "project-id", "", "项目 ID 或 namespace/project 路径，覆盖本地配置（取值：int|namespace/project）")
	rootCmd.PersistentFlags().BoolVar(&flagPretty, "pretty", false, "输出带缩进的 JSON，仅供人类阅读，AI Agent 不应使用（浪费 token）")
	rootCmd.PersistentFlags().BoolVar(&flagJSON, "json", false, "强制 JSON 输出（列表默认已是 JSON，详情默认 Markdown 更省 token）")
	rootCmd.PersistentFlags().StringVar(&flagToken, "token", "", "工蜂 Private Token")
	rootCmd.PersistentFlags().StringVar(&flagOauthToken, "oauth-token", "", "OAuth2 access token，认证改走 OAUTH-TOKEN 头（环境变量 GONGFENG_OAUTH_TOKEN；与 --token 互斥；短期令牌，不写入配置文件）")
	rootCmd.PersistentFlags().StringVar(&flagBaseURL, "base-url", "", "工蜂实例 URL（覆盖配置；auth login 时用于新增/更新对应站点）")
}

// oauthTokenFromFlagOrEnv 返回显式给出的 OAuth2 access token（flag 优先于
// 环境变量）。OAuth2 token 短期有效，不进配置文件链。
func oauthTokenFromFlagOrEnv() string {
	if flagOauthToken != "" {
		return flagOauthToken
	}
	return os.Getenv("GONGFENG_OAUTH_TOKEN")
}

// oauthCredentialConflicts 显式 OAuth2 token 与显式 Private Token（--token
// flag 或 GONGFENG_TOKEN 环境变量）同时给出时视为冲突；配置文件里的 token
// 属于环境缺省值，被显式 --oauth-token 静默覆盖，不算冲突。
func oauthCredentialConflicts(oauthToken string) bool {
	return oauthToken != "" && (flagToken != "" || os.Getenv("GONGFENG_TOKEN") != "")
}

// initClientAndConfig 初始化配置和 API 客户端
func initClientAndConfig(cmd *cobra.Command) error {
	// auth session 用 login/email/password 换取 token：不需要预置凭据，
	// 也不参与按站点自动选站，直接用 --base-url 构造无凭据客户端。
	if cmd.Name() == "session" {
		return initSessionClient()
	}

	oauthToken := oauthTokenFromFlagOrEnv()
	if oauthCredentialConflicts(oauthToken) {
		exitWithParamError("--oauth-token and --token are mutually exclusive",
			"Provide only one of --oauth-token/GONGFENG_OAUTH_TOKEN or --token/GONGFENG_TOKEN.")
	}

	// OAuth2 token 与 Private Token 同属显式凭据：交给 Resolve 跳过自动
	// 选站（此时 flagToken 已因上面的互斥判定为空）
	explicitToken := flagToken
	if oauthToken != "" {
		explicitToken = oauthToken
	}
	cfg, err := config.Resolve(config.Overrides{
		Token:     explicitToken,
		BaseURL:   flagBaseURL,
		ProjectID: flagProjectID,
	})
	if err != nil {
		output.PrintError(os.Stderr, "config_error", err.Error(),
			"Check ~/.gongfeng.json sites, or force a connection with --token/--base-url.")
		os.Exit(output.ExitParamError)
		return nil
	}

	// 构建客户端选项
	var opts []gongfeng.ClientOptionFunc
	if cfg.BaseURL != "" {
		opts = append(opts, gongfeng.WithBaseURL(cfg.BaseURL))
	}

	var client *gongfeng.Client
	if oauthToken != "" {
		// OAuth2 token 优先于配置文件里的 Private Token：认证改走 OAUTH-TOKEN 头
		client, err = gongfeng.NewClient("", append(opts, gongfeng.WithOAuth2Token(oauthToken))...)
	} else {
		token := cfg.Token
		if token == "" {
			output.PrintError(os.Stderr, "authentication_required",
				"No valid credentials found",
				"Run 'gongfeng auth login --token <token>'. "+
					"You can also set GONGFENG_TOKEN, or pass an OAuth2 token via "+
					"--oauth-token / GONGFENG_OAUTH_TOKEN.")
			os.Exit(output.ExitAuthError)
			return nil
		}
		client, err = gongfeng.NewClient(token, opts...)
	}
	if err != nil {
		output.PrintError(os.Stderr, "client_error",
			"Failed to create API client: "+err.Error(),
			"Check your token and base URL configuration.")
		os.Exit(output.ExitAPIError)
	}
	apiClient = client

	flagProjectID = cfg.ProjectID

	return nil
}

// useJSONOutput 判断是否应使用 JSON 格式输出，--pretty 隐含 --json
func useJSONOutput() bool {
	return flagJSON || flagPretty
}

// printDetail 输出单条详情，默认 Markdown 格式，--json/--pretty 时输出 JSON
func printDetail(data interface{}, bodyField string) error {
	if useJSONOutput() {
		return output.PrintJSON(os.Stdout, data, !flagPretty)
	}
	return output.PrintMarkdown(os.Stdout, data, bodyField)
}

// printSuccessResponse 输出操作成功的精简响应
func printSuccessResponse(id, url, projectID string) error {
	resp := &output.SuccessResponse{
		Success:   true,
		ID:        id,
		URL:       url,
		ProjectID: projectID,
	}
	return output.PrintJSON(os.Stdout, resp, !flagPretty)
}

// requireProjectID 检查 project-id 是否已配置，未配置时输出错误并退出
func requireProjectID() {
	if flagProjectID == "" {
		output.PrintError(os.Stderr, "project_required",
			"No project ID configured",
			"Use --project-id flag or run 'gongfeng auth login' and set project_id in config.")
		os.Exit(output.ExitParamError)
	}
}

// projectID 返回用于 SDK 调用的项目 ID（优先尝试整数，否则作为字符串路径）
func projectID() interface{} {
	if id, err := strconv.Atoi(flagProjectID); err == nil {
		return id
	}
	return flagProjectID
}

// exitWithAPIError 输出 API 错误并退出
func exitWithAPIError(err error) {
	output.PrintError(os.Stderr, "api_error", err.Error(), "")
	os.Exit(output.ExitAPIError)
}

// exitWithParamError 输出参数错误并退出
func exitWithParamError(message, hint string) {
	output.PrintError(os.Stderr, "missing_parameter", message, hint)
	os.Exit(output.ExitParamError)
}

// atoi 将字符串转换为整数，失败时输出错误并退出
func atoi(s string, name string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		exitWithParamError(fmt.Sprintf("invalid %s: %s", name, s), fmt.Sprintf("%s must be an integer", name))
	}
	return v
}
