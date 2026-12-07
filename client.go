package neodb

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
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

// doJSON 执行 HTTP JSON 请求（支持可选 JSON 请求体），并在非 2xx 状态下返回结构化的 *APIError。
func (c *Client) doJSON(
	ctx context.Context,
	method string,
	endpointPath string,
	query url.Values,
	reqBody any,
	requireAuth bool,
	dst any,
) (int, []byte, error) {
	if requireAuth && c.token == "" {
		return 0, nil, ErrTokenRequired
	}
	if err := c.waitRateLimit(ctx); err != nil {
		return 0, nil, err
	}

	var bodyReader io.Reader
	if reqBody != nil {
		payload, err := json.Marshal(reqBody)
		if err != nil {
			return 0, nil, fmt.Errorf("neodb: 序列化请求体失败: %w", err)
		}
		bodyReader = bytes.NewReader(payload)
	}

	fullURL := c.buildURL(endpointPath, query)
	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return 0, nil, fmt.Errorf("neodb: 构造请求失败: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("neodb: 执行请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices && dst != nil {
		// 对常规 2xx 结构化响应采用流式解码，避免中间整包 []byte 分配；并排空尾随空白以复用 Keep-Alive 连接。
		limited := io.LimitReader(resp.Body, maxResponseBodyBytes)
		err := json.NewDecoder(limited).Decode(dst)
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		if err != nil && !errors.Is(err, io.EOF) {
			return resp.StatusCode, nil, fmt.Errorf("neodb: 解析 JSON 响应失败: %w", err)
		}
		return resp.StatusCode, nil, nil
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes))
	if err != nil {
		return resp.StatusCode, nil, fmt.Errorf("neodb: 读取响应体失败: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return resp.StatusCode, body, newAPIError(resp.StatusCode, method, fullURL, body)
	}
	return resp.StatusCode, body, nil
}

// buildPageQuery 统一构造标准的分页查询参数，避免在各业务接口中重复拼接。
func buildPageQuery(page, pageSize int) url.Values {
	query := url.Values{}
	if page > 0 {
		query.Set("page", strconv.Itoa(page))
	}
	if pageSize > 0 {
		query.Set("page_size", strconv.Itoa(pageSize))
	}
	return query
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
