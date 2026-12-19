// stats.go 补齐 SDK 代码行统计（tloc）域的 CLI 命令：按天/按用户/按语言/
// 按文件查询提交次数与代码行增量，以及指定用户的两个端点。
//
// 全部叶子命令经 addedCommand() 标记；组在参考卡中排在所有既有分组之后
// （groupPriority["stats"]）。begin_date / end_date 必填（官方文档）。
package cmd

import (
	"context"
	"os"

	"github.com/spf13/cobra"
	gongfeng "github.com/yi-nology/go-gongfeng"

	"github.com/yi-nology/go-gongfeng/cli/gongfeng/internal/output"
)

// stats 共享 flag 变量：七个叶子命令各自注册同一组变量。
var (
	stFlagBeginDate   string
	stFlagEndDate     string
	stFlagBranchName  string
	stFlagTimezone    int
	stFlagCommitLimit int
	stFlagLang        string
	stFlagAuthor      string
	stFlagWhitePaths  string
	stFlagBlackPaths  string
	stFlagPage        int
)

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "代码行统计（tloc）",
}

var exStatsDailyCountCmd = addedCommand(&cobra.Command{
	Use:   "daily-count",
	Short: "按天查询提交次数与提交用户数",
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		requireStatsRange()
		stats, _, err := apiClient.Statistics.ListDailyCommitCount(context.Background(), projectID(), statsOptions(cmd))
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, stats, !flagPretty)
	},
})

var exStatsDailyDiffCmd = addedCommand(&cobra.Command{
	Use:   "daily-diff",
	Short: "按天查询代码行增量",
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		requireStatsRange()
		stats, _, err := apiClient.Statistics.ListDailyLineDiff(context.Background(), projectID(), statsOptions(cmd))
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, stats, !flagPretty)
	},
})

var exStatsUserDiffCmd = addedCommand(&cobra.Command{
	Use:   "user-diff",
	Short: "查询各用户代码行增量",
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		requireStatsRange()
		stats, _, err := apiClient.Statistics.ListUserLineDiff(context.Background(), projectID(), statsOptions(cmd))
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, stats, !flagPretty)
	},
})

var exStatsLangDiffCmd = addedCommand(&cobra.Command{
	Use:   "lang-diff",
	Short: "查询各语言代码行增量",
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		requireStatsRange()
		stats, _, err := apiClient.Statistics.ListLangLineDiff(context.Background(), projectID(), statsOptions(cmd))
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, stats, !flagPretty)
	},
})

var exStatsFileDiffCmd = addedCommand(&cobra.Command{
	Use:   "file-diff",
	Short: "查询文件级提交明细（默认 5000 条/页）",
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		requireStatsRange()
		stats, _, err := apiClient.Statistics.ListFileLineDiff(context.Background(), projectID(), statsOptions(cmd))
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, stats, !flagPretty)
	},
})

var exStatsUserDiffForCmd = addedCommand(&cobra.Command{
	Use:   "user-diff-for <user_id>",
	Short: "查询指定用户代码行增量",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		requireStatsRange()
		uid := atoi(args[0], "user_id")
		stats, _, err := apiClient.Statistics.ListUserDailyLineDiff(context.Background(), projectID(), uid, statsOptions(cmd))
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, stats, !flagPretty)
	},
})

var exStatsUserLangForCmd = addedCommand(&cobra.Command{
	Use:   "user-lang-for <user_id>",
	Short: "查询指定用户各语言代码行增量",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		requireProjectID()
		requireStatsRange()
		uid := atoi(args[0], "user_id")
		stats, _, err := apiClient.Statistics.ListUserLangLineDiff(context.Background(), projectID(), uid, statsOptions(cmd))
		if err != nil {
			exitWithAPIError(err)
		}
		return output.PrintJSON(os.Stdout, stats, !flagPretty)
	},
})

// requireStatsRange 校验官方文档必填的 begin_date / end_date。
func requireStatsRange() {
	if stFlagBeginDate == "" {
		exitWithParamError("--begin-date is required",
			"Provide the range start, e.g. --begin-date '2026-01-01T00:00:00+08:00'")
	}
	if stFlagEndDate == "" {
		exitWithParamError("--end-date is required",
			"Provide the range end, e.g. --end-date '2026-01-31T23:59:59+08:00'")
	}
}

// statsOptions 把共享统计 flag 装配为 SDK 查询参数。
// timezone/commit_limit 用 Changed 判定：0 是合法值（时区默认 0、
// commit_limit 0 = 不过滤），不能以零值区分「未给出」。
func statsOptions(cmd *cobra.Command) *gongfeng.StatisticsOptions {
	opts := &gongfeng.StatisticsOptions{
		BeginDate: gongfeng.Ptr(stFlagBeginDate),
		EndDate:   gongfeng.Ptr(stFlagEndDate),
	}
	if stFlagBranchName != "" {
		opts.BranchName = gongfeng.Ptr(stFlagBranchName)
	}
	if cmd.Flags().Changed("timezone") {
		opts.Timezone = gongfeng.Ptr(stFlagTimezone)
	}
	if cmd.Flags().Changed("commit-limit") {
		opts.CommitLimit = gongfeng.Ptr(stFlagCommitLimit)
	}
	if stFlagLang != "" {
		opts.Lang = gongfeng.Ptr(stFlagLang)
	}
	if stFlagAuthor != "" {
		opts.Author = gongfeng.Ptr(stFlagAuthor)
	}
	if stFlagWhitePaths != "" {
		opts.WhitePaths = gongfeng.Ptr(stFlagWhitePaths)
	}
	if stFlagBlackPaths != "" {
		opts.BlackPaths = gongfeng.Ptr(stFlagBlackPaths)
	}
	if stFlagPage != 0 {
		opts.Page = gongfeng.Ptr(stFlagPage)
	}
	return opts
}

func init() {
	// 七个叶子共享同一组统计参数，各自在自己的 FlagSet 上注册同一变量
	for _, c := range []*cobra.Command{
		exStatsDailyCountCmd, exStatsDailyDiffCmd, exStatsUserDiffCmd, exStatsLangDiffCmd,
		exStatsFileDiffCmd, exStatsUserDiffForCmd, exStatsUserLangForCmd,
	} {
		c.Flags().StringVar(&stFlagBeginDate, "begin-date", "", "开始时间，需 URL 转码（取值：yyyy-MM-dd'T'HH:mm:ssZ）（必需）")
		c.Flags().StringVar(&stFlagEndDate, "end-date", "", "结束时间，需 URL 转码（取值：yyyy-MM-dd'T'HH:mm:ssZ）（必需）")
		c.Flags().StringVar(&stFlagBranchName, "branch-name", "", "分支名")
		c.Flags().IntVar(&stFlagTimezone, "timezone", 0, "时区偏移，默认 0（取值：-11~11）")
		c.Flags().IntVar(&stFlagCommitLimit, "commit-limit", 0, "单次统计行数过滤，默认 3000（file/diff 默认 1000），0 = 不过滤")
		c.Flags().StringVar(&stFlagLang, "lang", "", "语言过滤，如 go")
		c.Flags().StringVar(&stFlagAuthor, "author", "", "用户名过滤")
		c.Flags().StringVar(&stFlagWhitePaths, "white-paths", "", "路径白名单，逗号分隔，如 cmd/,internal/")
		c.Flags().StringVar(&stFlagBlackPaths, "black-paths", "", "路径黑名单，逗号分隔，如 *_test.go")
		c.Flags().IntVar(&stFlagPage, "page", 0, "分页页号（file/diff 默认 5000 条/页）")
		statsCmd.AddCommand(c)
	}
	rootCmd.AddCommand(statsCmd)
}
