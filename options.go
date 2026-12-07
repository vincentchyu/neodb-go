package neodb

import (
	"net/http"
	"strings"
	"time"
)

const (
	// DefaultBaseURL 为 NeoDB 官方默认 API 基址。
	DefaultBaseURL = "https://neodb.social/api"
	// DefaultUserAgent 为客户端默认携带的 User-Agent 标识。
	DefaultUserAgent = "neodb-go/0.1"
	// DefaultTimeout 为内置 HTTP 客户端的默认请求超时时间。
	DefaultTimeout = 15 * time.Second
)

// Option 定义用于配置 Client 的函数式选项。
type Option func(*Client)

// WithBaseURL 指定 NeoDB 实例的 API 基址（例如自建实例地址），会自动去除末尾斜杠。
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		if trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/"); trimmed != "" {
			c.baseURL = trimmed
		}
	}
}

// WithToken 配置 OAuth Bearer 访问令牌；未配置时仅可访问公开接口。
func WithToken(token string) Option {
	return func(c *Client) {
		c.token = strings.TrimSpace(token)
	}
}

// WithHTTPClient 注入自定义 HTTP 客户端，便于上层接入链路追踪（如 OTel）或自定义传输池。
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		if httpClient != nil {
			c.httpClient = httpClient
			c.customHTTPClient = true
		}
	}
}

// WithUserAgent 覆盖请求头中的 User-Agent 字段。
func WithUserAgent(userAgent string) Option {
	return func(c *Client) {
		if trimmed := strings.TrimSpace(userAgent); trimmed != "" {
			c.userAgent = trimmed
		}
	}
}

// WithTimeout 设置请求超时时间；若注入了自定义 HTTPClient，则会浅拷贝后再应用超时以避免污染原实例。
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) {
		if timeout > 0 {
			c.timeout = timeout
		}
	}
}

// WithRequestInterval 设置相邻两次请求间的最小时间间隔，用于批量拉取时进行礼貌限速。
func WithRequestInterval(interval time.Duration) Option {
	return func(c *Client) {
		if interval > 0 {
			c.requestInterval = interval
		}
	}
}
