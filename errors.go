package gongfeng

import (
	"errors"
	"net/http"
	"time"

	oekiterrors "github.com/oekit/pkg/errors"
	"github.com/oekit/pkg/httpjson"
)

// StatusCode 从错误链中提取 HTTP 状态码：err（或其包装链）携带
// *ErrorResponse 时返回其状态码，否则第二个返回值为 false。
func StatusCode(err error) (int, bool) {
	var er *ErrorResponse
	if errors.As(err, &er) && er.Response != nil {
		return er.Response.StatusCode, true
	}
	return 0, false
}

// IsNotFound 报告 err 是否为 404（工蜂对无权限资源同样返回 404 防撞库）。
func IsNotFound(err error) bool {
	code, ok := StatusCode(err)
	return ok && code == http.StatusNotFound
}

// IsUnauthorized 报告 err 是否为 401 认证失败（token 缺失/过期）。
func IsUnauthorized(err error) bool {
	code, ok := StatusCode(err)
	return ok && code == http.StatusUnauthorized
}

// IsForbidden 报告 err 是否为 403 权限不足。
func IsForbidden(err error) bool {
	code, ok := StatusCode(err)
	return ok && code == http.StatusForbidden
}

// IsRateLimited 报告 err 是否为 429 限流。
func IsRateLimited(err error) bool {
	code, ok := StatusCode(err)
	return ok && code == http.StatusTooManyRequests
}

// RetryAfter 从错误链中的 ErrorResponse 响应头解析 Retry-After 建议等待
// 时长（RFC 9110 双形态；与 WithRetry 内部退避同一解析单源）。非限流/
// 降级错误或头缺失时 (0, false)。WithRetry 关闭时消费方可据此自行退避
// ——对称 StatusCode/Is* 助手的出口面。
func RetryAfter(err error) (time.Duration, bool) {
	var er *ErrorResponse
	if !errors.As(err, &er) || er.Response == nil {
		return 0, false
	}
	return httpjson.ParseRetryAfter(er.Response.Header.Get("Retry-After"), time.Now())
}

// retryAfter 从 429/503 响应里解析 Retry-After：委托 oekit pkg/httpjson
// ParseRetryAfter（全矩阵唯一规范实现；concurrency v0.53.0 删除了
// retry/httpx 的兼容薄转发）。RFC 9110 双形态单源；秒数含 "0"、HTTP-date
// 过去/恰为 now 钳 0 但 ok=true——「已过期 = 立即重试」的 RFC 口径；负数
// 秒与溢出值拒绝，缺失/非法回落本地指数退避。
func retryAfter(r *http.Response) (time.Duration, bool) {
	if r == nil {
		return 0, false
	}
	return httpjson.ParseRetryAfter(r.Header.Get("Retry-After"), time.Now())
}

// errRetryExhausted 在重试预算耗尽后返回的哨兵包装：cause 是最后一次的
// 响应错误，kv 带 attempts。
func errRetryExhausted(attempts int, cause error) error {
	return oekiterrors.Wrap(cause, "gongfeng: retries exhausted", "attempts", attempts)
}
