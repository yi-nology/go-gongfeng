package gongfeng

import (
	"context"
	"fmt"
	"net/http"
)

// StatisticsService 处理工蜂项目内代码行统计（tloc）相关的 API。
// 官方文档为侧边栏未列出的孤儿页 statisticsCodeLine（2026-12-19 live
// 对齐）；users/:uid 与 users/:user_id 在文档中双拼写，同一端点。
type StatisticsService struct {
	client *Client
}

// StatisticsOptions 是 tloc 统计端点的公共查询参数。begin_date /
// end_date 必填（格式 yyyy-MM-dd'T'HH:mm:ssZ，时区部分需 URL 编码，
// SDK 走 go-querystring 自动编码）。timezone 取值 -11~11（默认 0）。
// commit_limit 单次统计行数过滤（默认 3000，file/diff 默认 1000；
// 0 = 不过滤）。
type StatisticsOptions struct {
	BeginDate   *string `url:"begin_date"`
	EndDate     *string `url:"end_date"`
	BranchName  *string `url:"branch_name,omitempty"`
	Timezone    *int    `url:"timezone,omitempty"`
	CommitLimit *int    `url:"commit_limit,omitempty"`
	Lang        *string `url:"lang,omitempty"`
	Author      *string `url:"author,omitempty"`
	WhitePaths  *string `url:"white_paths,omitempty"`
	BlackPaths  *string `url:"black_paths,omitempty"`
	Page        *int    `url:"page,omitempty"`
}

// DailyCommitStat 表示按天统计的提交次数与提交用户数。
type DailyCommitStat struct {
	Day             string `json:"day,omitempty"`
	CommitUserCount int    `json:"commit_user_count,omitempty"`
	CommitCount     int    `json:"commit_count,omitempty"`
}

// LineDiffStat 表示代码行增量统计（各 tloc diff 端点的响应形态）。
type LineDiffStat struct {
	Day             string `json:"day,omitempty"`
	Username        string `json:"username,omitempty"`
	Lang            string `json:"lang,omitempty"`
	Path            string `json:"path,omitempty"`
	Commit          string `json:"commit,omitempty"`
	Time            string `json:"time,omitempty"`
	SourceAdd       int    `json:"source_add,omitempty"`
	SourceMod       int    `json:"source_mod,omitempty"`
	SourceDel       int    `json:"source_del,omitempty"`
	CommentAdd      int    `json:"comment_add,omitempty"`
	CommentMod      int    `json:"comment_mod,omitempty"`
	CommentDel      int    `json:"comment_del,omitempty"`
	BlankAdd        int    `json:"blank_add,omitempty"`
	BlankMod        int    `json:"blank_mod,omitempty"`
	BlankDel        int    `json:"blank_del,omitempty"`
	CommitCount     int    `json:"commit_count,omitempty"`
	CommitFileCount int    `json:"commit_file_count,omitempty"`
}

// ListDailyCommitCount 按天查询提交次数与提交用户数。
func (s *StatisticsService) ListDailyCommitCount(ctx context.Context, pid interface{}, opts *StatisticsOptions) ([]*DailyCommitStat, *Response, error) {
	project, err := parseID(pid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("projects/%s/tloc/daily/count", project)

	req, err := s.client.NewRequest(ctx, http.MethodGet, u, opts)
	if err != nil {
		return nil, nil, err
	}

	var stats []*DailyCommitStat
	resp, err := s.client.Do(req, &stats)
	if err != nil {
		return nil, resp, err
	}

	return stats, resp, nil
}

// ListDailyLineDiff 按天查询代码行增量。
func (s *StatisticsService) ListDailyLineDiff(ctx context.Context, pid interface{}, opts *StatisticsOptions) ([]*LineDiffStat, *Response, error) {
	project, err := parseID(pid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("projects/%s/tloc/daily/diff", project)

	req, err := s.client.NewRequest(ctx, http.MethodGet, u, opts)
	if err != nil {
		return nil, nil, err
	}

	var stats []*LineDiffStat
	resp, err := s.client.Do(req, &stats)
	if err != nil {
		return nil, resp, err
	}

	return stats, resp, nil
}

// ListUserLineDiff 查询各用户提交增量。
func (s *StatisticsService) ListUserLineDiff(ctx context.Context, pid interface{}, opts *StatisticsOptions) ([]*LineDiffStat, *Response, error) {
	project, err := parseID(pid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("projects/%s/tloc/user/diff", project)

	req, err := s.client.NewRequest(ctx, http.MethodGet, u, opts)
	if err != nil {
		return nil, nil, err
	}

	var stats []*LineDiffStat
	resp, err := s.client.Do(req, &stats)
	if err != nil {
		return nil, resp, err
	}

	return stats, resp, nil
}

// ListLangLineDiff 查询各语言提交增量。
func (s *StatisticsService) ListLangLineDiff(ctx context.Context, pid interface{}, opts *StatisticsOptions) ([]*LineDiffStat, *Response, error) {
	project, err := parseID(pid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("projects/%s/tloc/lang/diff", project)

	req, err := s.client.NewRequest(ctx, http.MethodGet, u, opts)
	if err != nil {
		return nil, nil, err
	}

	var stats []*LineDiffStat
	resp, err := s.client.Do(req, &stats)
	if err != nil {
		return nil, resp, err
	}

	return stats, resp, nil
}

// ListFileLineDiff 查询文件级提交明细（page 默认 5000/页）。
func (s *StatisticsService) ListFileLineDiff(ctx context.Context, pid interface{}, opts *StatisticsOptions) ([]*LineDiffStat, *Response, error) {
	project, err := parseID(pid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("projects/%s/tloc/file/diff", project)

	req, err := s.client.NewRequest(ctx, http.MethodGet, u, opts)
	if err != nil {
		return nil, nil, err
	}

	var stats []*LineDiffStat
	resp, err := s.client.Do(req, &stats)
	if err != nil {
		return nil, resp, err
	}

	return stats, resp, nil
}

// ListUserDailyLineDiff 查询指定用户的提交增量（users/:uid，文档
// users/:user_id 为同一端点的占位符双拼写）。
func (s *StatisticsService) ListUserDailyLineDiff(ctx context.Context, pid interface{}, uid int, opts *StatisticsOptions) ([]*LineDiffStat, *Response, error) {
	project, err := parseID(pid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("projects/%s/tloc/users/%d/diff", project, uid)

	req, err := s.client.NewRequest(ctx, http.MethodGet, u, opts)
	if err != nil {
		return nil, nil, err
	}

	var stats []*LineDiffStat
	resp, err := s.client.Do(req, &stats)
	if err != nil {
		return nil, resp, err
	}

	return stats, resp, nil
}

// ListUserLangLineDiff 查询指定用户的各语言提交增量。
func (s *StatisticsService) ListUserLangLineDiff(ctx context.Context, pid interface{}, uid int, opts *StatisticsOptions) ([]*LineDiffStat, *Response, error) {
	project, err := parseID(pid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("projects/%s/tloc/users/%d/lang", project, uid)

	req, err := s.client.NewRequest(ctx, http.MethodGet, u, opts)
	if err != nil {
		return nil, nil, err
	}

	var stats []*LineDiffStat
	resp, err := s.client.Do(req, &stats)
	if err != nil {
		return nil, resp, err
	}

	return stats, resp, nil
}
