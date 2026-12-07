package neodb

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
)

var (
	// ErrEmptyUUID 表示调用方未传入有效的条目标识 UUID。
	ErrEmptyUUID = errors.New("neodb: 条目或资源 UUID 不能为空")
	// ErrEmptyQuery 表示搜索关键词为空。
	ErrEmptyQuery = errors.New("neodb: 搜索关键词不能为空")
	// ErrEmptyURL 表示外部资源反查 URL 为空。
	ErrEmptyURL = errors.New("neodb: 目标 URL 不能为空")
	// ErrTokenRequired 表示当前接口需要 Bearer Token 鉴权但未配置。
	ErrTokenRequired = errors.New("neodb: 该接口需要配置 API Token")
	// ErrUnsupportedCategory 表示传入了不支持的条目分类。
	ErrUnsupportedCategory = errors.New("neodb: 不支持的条目分类")
	// ErrEmptyHandle 表示用户 handle 为空。
	ErrEmptyHandle = errors.New("neodb: 用户 handle 不能为空")
)

// APIError 表示 NeoDB HTTP 接口返回的非 2xx 错误响应。
type APIError struct {
	StatusCode int
	Method     string
	URL        string
	Message    string
	Body       string
}

// Error 返回可读的接口错误描述。
func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("neodb: %s %s 请求失败（状态码 %d）: %s", e.Method, e.URL, e.StatusCode, e.Message)
	}
	if e.Body != "" {
		return fmt.Sprintf("neodb: %s %s 请求失败（状态码 %d）: %s", e.Method, e.URL, e.StatusCode, e.Body)
	}
	return fmt.Sprintf("neodb: %s %s 请求失败（状态码 %d）", e.Method, e.URL, e.StatusCode)
}

// IsNotFound 判断错误是否为 HTTP 404 未找到。
func IsNotFound(err error) bool {
	return hasAPIStatus(err, http.StatusNotFound)
}

// IsUnauthorized 判断错误是否为 HTTP 401 未授权或 403 禁止访问。
func IsUnauthorized(err error) bool {
	return hasAPIStatus(err, http.StatusUnauthorized, http.StatusForbidden)
}

// IsRateLimited 判断错误是否为 HTTP 429 请求过于频繁。
func IsRateLimited(err error) bool {
	return hasAPIStatus(err, http.StatusTooManyRequests)
}

func hasAPIStatus(err error, codes ...int) bool {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	return slices.Contains(codes, apiErr.StatusCode)
}
