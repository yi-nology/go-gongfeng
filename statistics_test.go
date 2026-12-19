package gongfeng

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// 本文件钉 tloc 代码行统计域（StatisticsService）的 wire 形态：
// METHOD + 精确路径 + go-querystring 编码的 GET 查询参数 + 响应解码。

// TestStatisticsQueryEncoding 钉公共查询参数的编码契约：begin_date/end_date
// 必填且时区部分（+08:00）须 URL 编码为 %2B；可选参数 timezone /
// commit_limit 设置时透传、未设置时不出现。
func TestStatisticsQueryEncoding(t *testing.T) {
	client, mux := setup(t)

	mux.HandleFunc("/api/v3/projects/1/tloc/daily/count", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		// 原始查询串断言：+08:00 的 + 与 : 均按 query 编码。
		if want := "begin_date=2026-01-01T00%3A00%3A00%2B08%3A00"; !strings.Contains(r.URL.RawQuery, want) {
			t.Fatalf("raw query must contain %s, got %q", want, r.URL.RawQuery)
		}
		q := r.URL.Query()
		if got := q.Get("begin_date"); got != "2026-01-01T00:00:00+08:00" {
			t.Errorf("begin_date = %q", got)
		}
		if got := q.Get("end_date"); got != "2026-01-31T23:59:59+08:00" {
			t.Errorf("end_date = %q", got)
		}
		if got := q.Get("timezone"); got != "8" {
			t.Errorf("timezone = %q, want 8", got)
		}
		if got := q.Get("commit_limit"); got != "1000" {
			t.Errorf("commit_limit = %q, want 1000", got)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[{"day":"2026-01-01","commit_user_count":2,"commit_count":5}]`)
	})

	stats, _, err := client.Statistics.ListDailyCommitCount(context.Background(), 1, &StatisticsOptions{
		BeginDate:   Ptr("2026-01-01T00:00:00+08:00"),
		EndDate:     Ptr("2026-01-31T23:59:59+08:00"),
		Timezone:    Ptr(8),
		CommitLimit: Ptr(1000),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 1 {
		t.Fatalf("expected 1 stat, got %d", len(stats))
	}
	if stats[0].Day != "2026-01-01" || stats[0].CommitUserCount != 2 || stats[0].CommitCount != 5 {
		t.Fatalf("unexpected stat: %+v", stats[0])
	}
}

// TestStatisticsOptionalParamsAbsent 未设置的可选参数不得出现在 query。
func TestStatisticsOptionalParamsAbsent(t *testing.T) {
	client, mux := setup(t)

	mux.HandleFunc("/api/v3/projects/1/tloc/daily/count", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		for _, key := range []string{"timezone", "commit_limit", "branch_name", "lang", "author", "white_paths", "black_paths", "page"} {
			if got := q.Get(key); got != "" {
				t.Errorf("optional param %s must be absent, got %q", key, got)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[]`)
	})

	if _, _, err := client.Statistics.ListDailyCommitCount(context.Background(), 1, &StatisticsOptions{
		BeginDate: Ptr("2026-01-01T00:00:00Z"),
		EndDate:   Ptr("2026-01-31T00:00:00Z"),
	}); err != nil {
		t.Fatal(err)
	}
}

func TestStatisticsListDailyLineDiff(t *testing.T) {
	client, mux := setup(t)

	mux.HandleFunc("/api/v3/projects/1/tloc/daily/diff", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if got := r.URL.Query().Get("branch_name"); got != "main" {
			t.Fatalf("expected branch_name=main, got %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[{"day":"2026-01-01","source_add":100,"source_mod":10,"source_del":5,"comment_add":2,"blank_add":3,"commit_count":4,"commit_file_count":2}]`)
	})

	stats, _, err := client.Statistics.ListDailyLineDiff(context.Background(), 1, &StatisticsOptions{
		BeginDate:  Ptr("2026-01-01T00:00:00Z"),
		EndDate:    Ptr("2026-01-31T00:00:00Z"),
		BranchName: Ptr("main"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 1 {
		t.Fatalf("expected 1 stat, got %d", len(stats))
	}
	s := stats[0]
	if s.Day != "2026-01-01" || s.SourceAdd != 100 || s.SourceMod != 10 || s.SourceDel != 5 {
		t.Fatalf("unexpected source line diff: %+v", s)
	}
	if s.CommentAdd != 2 || s.BlankAdd != 3 || s.CommitCount != 4 || s.CommitFileCount != 2 {
		t.Fatalf("unexpected derived counts: %+v", s)
	}
}

func TestStatisticsListUserLineDiff(t *testing.T) {
	client, mux := setup(t)

	mux.HandleFunc("/api/v3/projects/1/tloc/user/diff", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		q := r.URL.Query()
		if got := q.Get("author"); got != "git_user1" {
			t.Fatalf("expected author=git_user1, got %q", got)
		}
		if got := q.Get("white_paths"); got != "cmd/,internal/" {
			t.Fatalf("expected white_paths=cmd/,internal/, got %q", got)
		}
		if got := q.Get("black_paths"); got != "*_test.go" {
			t.Fatalf("expected black_paths=*_test.go, got %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[{"username":"git_user1","source_add":10,"commit_count":1}]`)
	})

	stats, _, err := client.Statistics.ListUserLineDiff(context.Background(), 1, &StatisticsOptions{
		BeginDate:  Ptr("2026-01-01T00:00:00Z"),
		EndDate:    Ptr("2026-01-31T00:00:00Z"),
		Author:     Ptr("git_user1"),
		WhitePaths: Ptr("cmd/,internal/"),
		BlackPaths: Ptr("*_test.go"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 1 || stats[0].Username != "git_user1" || stats[0].SourceAdd != 10 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}

func TestStatisticsListLangLineDiff(t *testing.T) {
	client, mux := setup(t)

	mux.HandleFunc("/api/v3/projects/1/tloc/lang/diff", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if got := r.URL.Query().Get("lang"); got != "go" {
			t.Fatalf("expected lang=go, got %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[{"lang":"go","source_add":200,"source_del":20}]`)
	})

	stats, _, err := client.Statistics.ListLangLineDiff(context.Background(), 1, &StatisticsOptions{
		BeginDate: Ptr("2026-01-01T00:00:00Z"),
		EndDate:   Ptr("2026-01-31T00:00:00Z"),
		Lang:      Ptr("go"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 1 || stats[0].Lang != "go" || stats[0].SourceAdd != 200 || stats[0].SourceDel != 20 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}

func TestStatisticsListFileLineDiff(t *testing.T) {
	client, mux := setup(t)

	mux.HandleFunc("/api/v3/projects/1/tloc/file/diff", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		q := r.URL.Query()
		// file/diff 分页（默认 5000/页）；page 显式透传。
		if got := q.Get("page"); got != "2" {
			t.Fatalf("expected page=2, got %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[{"path":"cmd/root.go","commit":"abc123","time":"2026-01-01T06:18:54+0000","source_add":30,"comment_mod":1}]`)
	})

	stats, _, err := client.Statistics.ListFileLineDiff(context.Background(), 1, &StatisticsOptions{
		BeginDate: Ptr("2026-01-01T00:00:00Z"),
		EndDate:   Ptr("2026-01-31T00:00:00Z"),
		Page:      Ptr(2),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 1 {
		t.Fatalf("expected 1 stat, got %d", len(stats))
	}
	if stats[0].Path != "cmd/root.go" || stats[0].Commit != "abc123" || stats[0].SourceAdd != 30 || stats[0].CommentMod != 1 {
		t.Fatalf("unexpected stat: %+v", stats[0])
	}
}

// TestListUserDailyLineDiff 钉 users/:uid 路径插值（文档 users/:user_id
// 为同一端点的占位符双拼写）。
func TestStatisticsListUserDailyLineDiff(t *testing.T) {
	client, mux := setup(t)

	mux.HandleFunc("/api/v3/projects/1/tloc/users/42/diff", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[{"username":"uid42","source_add":42}]`)
	})

	stats, _, err := client.Statistics.ListUserDailyLineDiff(context.Background(), 1, 42, &StatisticsOptions{
		BeginDate: Ptr("2026-01-01T00:00:00Z"),
		EndDate:   Ptr("2026-01-31T00:00:00Z"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 1 || stats[0].Username != "uid42" || stats[0].SourceAdd != 42 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}

func TestStatisticsListUserLangLineDiff(t *testing.T) {
	client, mux := setup(t)

	mux.HandleFunc("/api/v3/projects/1/tloc/users/42/lang", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[{"username":"uid42","lang":"go","blank_mod":7}]`)
	})

	stats, _, err := client.Statistics.ListUserLangLineDiff(context.Background(), 1, 42, &StatisticsOptions{
		BeginDate: Ptr("2026-01-01T00:00:00Z"),
		EndDate:   Ptr("2026-01-31T00:00:00Z"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 1 || stats[0].Lang != "go" || stats[0].BlankMod != 7 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}
