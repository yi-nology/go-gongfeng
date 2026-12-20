package gongfeng

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// benchSetup 起一个本地 httptest 后端并建客户端（重试默认关闭，测纯
// 单次请求路径）。
func benchSetup(b *testing.B) (*Client, *httptest.Server) {
	b.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v3/projects/7", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":7,"name":"bench","path_with_namespace":"g/b"}`))
	})
	mux.HandleFunc("/api/v3/projects/7/repository/branches", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			_, _ = w.Write([]byte(`{"name":"feature/bench"}`))
			return
		}
		_, _ = w.Write([]byte(`[{"name":"main","protected":false},{"name":"dev","protected":true}]`))
	})
	srv := httptest.NewServer(mux)
	b.Cleanup(srv.Close)
	c, err := NewClient("bench-token", WithBaseURL(srv.URL))
	if err != nil {
		b.Fatalf("NewClient = %v", err)
	}
	return c, srv
}

// BenchmarkNewRequest 度量请求构造面：path 解析、query 编码（go-querystring）、
// 头组装。作为 SDK 热路径分配基线（首次建立，无历史对照）。
func BenchmarkNewRequest(b *testing.B) {
	c, _ := benchSetup(b)
	ctx := context.Background()
	opts := &ListBranchesOptions{ListOptions: ListOptions{Page: 1, PerPage: 20}}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := c.NewRequest(ctx, http.MethodGet, "projects/7/repository/branches", opts); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkDoMeasuredRoundTrip 度量完整往返（本地 httptest）：连接复用、
// 响应头解析（分页面）、JSON 解码进返回类型。
func BenchmarkDoMeasuredRoundTrip(b *testing.B) {
	c, _ := benchSetup(b)
	ctx := context.Background()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, err := c.Branches.ListBranches(ctx, 7, nil); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkDoWithBody 度量写路径（JSON 编码请求体 + POST 往返）。
func BenchmarkDoWithBody(b *testing.B) {
	c, _ := benchSetup(b)
	ctx := context.Background()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, err := c.Branches.CreateBranch(ctx, 7, &CreateBranchOptions{
			BranchName: Ptr("feature/bench"), Ref: Ptr("main"),
		}); err != nil {
			b.Fatal(err)
		}
	}
}
