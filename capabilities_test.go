package gongfeng

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// --- Paginate ---

// TestPaginateWalksAllPages verifies the walker follows X-Next-Page to the
// end and assembles items in page order.
func TestPaginateWalksAllPages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		w.Header().Set("Content-Type", "application/json")
		switch page {
		case "", "1":
			w.Header().Set("X-Next-Page", "2")
			_, _ = w.Write([]byte(`[{"id":1},{"id":2}]`))
		case "2":
			w.Header().Set("X-Next-Page", "3")
			_, _ = w.Write([]byte(`[{"id":3}]`))
		default:
			_, _ = w.Write([]byte(`[]`))
		}
	}))
	defer srv.Close()

	client, err := NewClient("t", WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	var pages []int
	items, err := Paginate(func(page int) ([]*struct {
		ID int `json:"id"`
	}, *Response, error) {
		pages = append(pages, page)
		req, _ := client.NewRequest(context.Background(), http.MethodGet, "projects",
			&ListOptions{Page: page, PerPage: 100})
		var out []*struct {
			ID int `json:"id"`
		}
		resp, err := client.Do(req, &out)
		return out, resp, err
	})
	if err != nil {
		t.Fatalf("Paginate: %v", err)
	}
	if len(items) != 3 || items[0].ID != 1 || items[2].ID != 3 {
		t.Fatalf("unexpected items: %+v", items)
	}
	if len(pages) != 3 {
		t.Errorf("walked %d pages, want 3", len(pages))
	}
}

// TestPaginateFollowsNonSequentialNextPage pins the documented contract
// (issue #10): the walker must request the page named by X-Next-Page, not
// counter+1 — a server that advances pages by jumping (1 → 5) must not
// silently skip page 5's data while err stays nil.
func TestPaginateFollowsNonSequentialNextPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		w.Header().Set("Content-Type", "application/json")
		switch page {
		case "", "1":
			// Server says the next page is 5, not 2.
			w.Header().Set("X-Next-Page", "5")
			_, _ = w.Write([]byte(`[{"id":1}]`))
		case "5":
			_, _ = w.Write([]byte(`[{"id":5}]`))
		default:
			t.Errorf("unexpected page requested: %s (want 1 then 5)", page)
			_, _ = w.Write([]byte(`[]`))
		}
	}))
	defer srv.Close()

	client, err := NewClient("t", WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	var pages []int
	items, err := Paginate(func(page int) ([]*struct {
		ID int `json:"id"`
	}, *Response, error) {
		pages = append(pages, page)
		req, _ := client.NewRequest(context.Background(), http.MethodGet, "projects",
			&ListOptions{Page: page, PerPage: 100})
		var out []*struct {
			ID int `json:"id"`
		}
		resp, err := client.Do(req, &out)
		return out, resp, err
	})
	if err != nil {
		t.Fatalf("Paginate: %v", err)
	}
	if len(pages) != 2 || pages[0] != 1 || pages[1] != 5 {
		t.Errorf("requested pages = %v, want [1 5] (next page must come from X-Next-Page)", pages)
	}
	if len(items) != 2 || items[0].ID != 1 || items[1].ID != 5 {
		t.Errorf("items = %+v, want ids [1 5] — page 5 must not be skipped", items)
	}
}

// TestPaginateStopsWithoutNextPage verifies a nil/zero NextPage terminates
// the walk even when items remain empty.
func TestPaginateStopsWithoutNextPage(t *testing.T) {
	calls := 0
	_, err := Paginate(func(page int) ([]int, *Response, error) {
		calls++
		return []int{page}, &Response{NextPage: 0}, nil
	})
	if err != nil {
		t.Fatalf("Paginate: %v", err)
	}
	if calls != 1 {
		t.Errorf("walked %d pages without NextPage, want 1", calls)
	}
}

// TestPaginateWrapsPageErrors verifies a per-page failure surfaces wrapped
// with the page number.
func TestPaginateWrapsPageErrors(t *testing.T) {
	_, err := Paginate(func(page int) ([]int, *Response, error) {
		return nil, nil, errors.New("boom")
	})
	if err == nil || !strings.Contains(err.Error(), "page") {
		t.Fatalf("expected wrapped error mentioning page, got %v", err)
	}
}

// TestPaginateBudgetCap verifies the walk stops at maxPaginatePages when a
// misbehaving server never clears NextPage.
func TestPaginateBudgetCap(t *testing.T) {
	_, err := Paginate(func(page int) ([]int, *Response, error) {
		return []int{page}, &Response{NextPage: page + 1}, nil
	})
	if err == nil || !strings.Contains(err.Error(), "exceeded") {
		t.Fatalf("expected budget-cap error, got %v", err)
	}
}

// --- retry ---

// TestRetryRecoversFrom503 verifies a GET retried after 503s eventually
// succeeds, and the server saw every attempt.
func TestRetryRecoversFrom503(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Header().Set("Content-Type", "application/json")
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"message":"503"}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":1}`))
	}))
	defer srv.Close()

	client, err := NewClient("t", WithBaseURL(srv.URL), WithRetry(3))
	if err != nil {
		t.Fatal(err)
	}
	req, _ := client.NewRequest(context.Background(), http.MethodGet, "projects/1", nil)
	var out map[string]any
	if _, err := client.Do(req, &out); err != nil {
		t.Fatalf("Do: %v", err)
	}
	if hits != 3 {
		t.Errorf("server hit %d times, want 3", hits)
	}
}

// TestRetryNeverReplaysWrites verifies a failing POST is not replayed even
// with retry enabled.
func TestRetryNeverReplaysWrites(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	client, _ := NewClient("t", WithBaseURL(srv.URL), WithRetry(3))
	req, _ := client.NewRequest(context.Background(), http.MethodPost, "projects", map[string]any{"a": "b"})
	if _, err := client.Do(req, nil); err == nil {
		t.Fatal("expected the 503 to surface")
	}
	if hits != 1 {
		t.Errorf("POST replayed %d times, want exactly 1", hits)
	}
}

// TestRetrySkipsNotFound verifies 4xx (non-429) responses are not retried.
func TestRetrySkipsNotFound(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	client, _ := NewClient("t", WithBaseURL(srv.URL), WithRetry(3))
	req, _ := client.NewRequest(context.Background(), http.MethodGet, "projects/1", nil)
	if _, err := client.Do(req, nil); err == nil {
		t.Fatal("expected the 404 to surface")
	}
	if hits != 1 {
		t.Errorf("404 retried, server hit %d times, want 1", hits)
	}
}

// TestRetryExhaustionSurfacesLastError verifies the final error carries the
// last response's status when the budget runs out.
func TestRetryExhaustionSurfacesLastError(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Header().Set("Retry-After", "0")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	client, _ := NewClient("t", WithBaseURL(srv.URL), WithRetry(3))
	req, _ := client.NewRequest(context.Background(), http.MethodGet, "projects/1", nil)
	_, err := client.Do(req, nil)
	if err == nil {
		t.Fatal("expected an error after exhaustion")
	}
	if hits != 3 {
		t.Errorf("server hit %d times, want 3 (attempts cap)", hits)
	}
	if !IsRateLimited(err) {
		t.Errorf("exhausted error should classify as rate-limited, got %v", err)
	}
}

// TestRetryDisabledByDefault verifies the default client performs exactly
// one attempt.
func TestRetryDisabledByDefault(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	client, _ := NewClient("t", WithBaseURL(srv.URL))
	req, _ := client.NewRequest(context.Background(), http.MethodGet, "projects/1", nil)
	if _, err := client.Do(req, nil); err == nil {
		t.Fatal("expected error")
	}
	if hits != 1 {
		t.Errorf("default client retried; hits = %d, want 1", hits)
	}
}

// --- error helpers & options ---

// TestErrorHelpers verifies the typed-error classification helpers.
func TestErrorHelpers(t *testing.T) {
	mk := func(code int) *ErrorResponse {
		rec := httptest.NewRecorder()
		rec.WriteHeader(code)
		return &ErrorResponse{Response: rec.Result(), Message: "m"}
	}
	cases := []struct {
		code int
		want func(error) bool
	}{
		{401, IsUnauthorized},
		{403, IsForbidden},
		{404, IsNotFound},
		{429, IsRateLimited},
	}
	for _, tc := range cases {
		if !tc.want(mk(tc.code)) {
			t.Errorf("code %d not classified by its helper", tc.code)
		}
		if tc.want(mk(200)) {
			t.Errorf("code %d misclassified by helper at 200", tc.code)
		}
	}
	code, ok := StatusCode(mk(404))
	if !ok || code != 404 {
		t.Errorf("StatusCode = %d,%v want 404,true", code, ok)
	}
	if _, ok := StatusCode(errors.New("plain")); ok {
		t.Error("plain error must not carry a status code")
	}
}

// TestRetryAfterParsing verifies the Retry-After parser.
func TestRetryAfterParsing(t *testing.T) {
	rec := httptest.NewRecorder()
	rec.Header().Set("Retry-After", "7")
	resp := rec.Result()
	d, ok := retryAfter(resp)
	if !ok || d != 7*time.Second {
		t.Errorf("retryAfter = %v,%v want 7s,true", d, ok)
	}
	rec2 := httptest.NewRecorder()
	if _, ok := retryAfter(rec2.Result()); ok {
		t.Error("missing header must report false")
	}
}

// TestRetryStopsOnContextCancel 钉 IsTransportRetryable 收编后的新契约：
// 调用方主动取消（ctx canceled/deadline）不再重试——旧实现会把取消也当
// 可重试网络错误，空转到预算耗尽。
func TestRetryStopsOnContextCancel(t *testing.T) {
	var hits int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	c, err := NewClient("tok", WithBaseURL(server.URL), WithRetry(3))
	if err != nil {
		t.Fatalf("NewClient = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 预先取消：首请求即得 context.Canceled
	req, err := c.NewRequest(ctx, http.MethodGet, "projects", nil)
	if err != nil {
		t.Fatalf("NewRequest = %v", err)
	}

	_, err = c.Do(req, nil)
	if err == nil {
		t.Fatal("Do = nil error, want context cancellation failure")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	// 预取消的请求在出网前即失败（hits=0）；若中途取消，取消错误不再进入
	// 重试循环——两者共同钉住「取消不重试」。
	if got := atomic.LoadInt32(&hits); got != 0 {
		t.Fatalf("attempts = %d, want 0 (canceled request must not even send)", got)
	}
}

// TestRetryAfterHelper 钉 RetryAfter 助手：从错误链读响应头双形态；
// 非限流错误与头缺失返回 (0,false)。
func TestRetryAfterHelper(t *testing.T) {
	hdr := func(v string) *http.Response {
		resp := &http.Response{Header: http.Header{}, StatusCode: http.StatusTooManyRequests}
		resp.Header.Set("Retry-After", v)
		return resp
	}
	wrap := func(r *http.Response) error {
		return &ErrorResponse{Response: r, Message: "rate limited"}
	}
	if d, ok := RetryAfter(wrap(hdr("7"))); !ok || d != 7*time.Second {
		t.Fatalf("delay-seconds: %v %v, want 7s true", d, ok)
	}
	if d, ok := RetryAfter(wrap(hdr("0"))); !ok || d != 0 {
		t.Fatalf("zero: %v %v, want 0 true", d, ok)
	}
	if _, ok := RetryAfter(wrap(hdr(""))); ok {
		t.Fatal("missing header: ok=true, want false")
	}
	if _, ok := RetryAfter(errors.New("plain")); ok {
		t.Fatal("non-ErrorResponse: ok=true, want false")
	}
}
