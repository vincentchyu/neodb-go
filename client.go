package neodb

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const maxResponseBodyBytes = 8 << 20

// Client 为 NeoDB REST API 的通用轻量客户端。
type Client struct {
	baseURL          string
	token            string
	userAgent        string
	timeout          time.Duration
	httpClient       *http.Client
	customHTTPClient bool
	requestInterval  time.Duration

	rateMu      sync.Mutex
	lastRequest time.Time
}

// NewClient 创建一个新的 NeoDB 客户端；默认使用公开 API 基址且不携带 Token。
func NewClient(opts ...Option) *Client {
	c := &Client{
		baseURL:   DefaultBaseURL,
		userAgent: DefaultUserAgent,
		timeout:   DefaultTimeout,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}

	if c.httpClient == nil {
		c.httpClient = &http.Client{Timeout: c.timeout}
	} else if c.timeout != DefaultTimeout && c.httpClient.Timeout != c.timeout {
		cloned := *c.httpClient
		cloned.Timeout = c.timeout
		c.httpClient = &cloned
	}
	c.baseURL = cmp.Or(strings.TrimRight(c.baseURL, "/"), DefaultBaseURL)
	c.userAgent = cmp.Or(c.userAgent, DefaultUserAgent)
	return c
}

// waitRateLimit 在配置了最小请求间隔时控制并发请求节拍，同时响应上下文取消。
func (c *Client) waitRateLimit(ctx context.Context) error {
	if c.requestInterval <= 0 {
		return nil
	}

	c.rateMu.Lock()
	defer c.rateMu.Unlock()

	if !c.lastRequest.IsZero() {
		wait := c.requestInterval - time.Since(c.lastRequest)
		if wait > 0 {
			timer := time.NewTimer(wait)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-timer.C:
			}
		}
	}
	c.lastRequest = time.Now()
	return nil
}

// doJSON 执行 HTTP JSON 请求并在非 2xx 状态下返回结构化的 *APIError。
func (c *Client) doJSON(
	ctx context.Context,
	method string,
	endpointPath string,
	query url.Values,
	requireAuth bool,
	dst any,
) (int, []byte, error) {
	if requireAuth && c.token == "" {
		return 0, nil, ErrTokenRequired
	}
	if err := c.waitRateLimit(ctx); err != nil {
		return 0, nil, err
	}

	fullURL := c.buildURL(endpointPath, query)
	req, err := http.NewRequestWithContext(ctx, method, fullURL, nil)
	if err != nil {
		return 0, nil, fmt.Errorf("neodb: build request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("neodb: execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes))
	if err != nil {
		return resp.StatusCode, nil, fmt.Errorf("neodb: read response body: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return resp.StatusCode, body, newAPIError(resp.StatusCode, method, fullURL, body)
	}

	if dst != nil && len(body) > 0 {
		if err := json.Unmarshal(body, dst); err != nil {
			return resp.StatusCode, body, fmt.Errorf("neodb: decode json response: %w", err)
		}
	}
	return resp.StatusCode, body, nil
}

func (c *Client) buildURL(endpointPath string, query url.Values) string {
	normalizedPath := "/" + strings.TrimLeft(endpointPath, "/")
	fullURL := c.baseURL + normalizedPath
	if len(query) > 0 {
		fullURL += "?" + query.Encode()
	}
	return fullURL
}

func newAPIError(statusCode int, method, fullURL string, body []byte) *APIError {
	var errPayload struct {
		Message string `json:"message"`
		Detail  string `json:"detail"`
		Error   string `json:"error"`
	}
	_ = json.Unmarshal(body, &errPayload)

	msg := cmp.Or(errPayload.Message, errPayload.Detail, errPayload.Error)
	return &APIError{
		StatusCode: statusCode,
		Method:     method,
		URL:        fullURL,
		Message:    msg,
		Body:       strings.TrimSpace(string(body)),
	}
}
