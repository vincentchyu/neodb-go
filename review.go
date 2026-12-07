package neodb

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Review 表示 NeoDB 条目的长评完整模型（对齐 ReviewSchema）。
type Review struct {
	ID          string       `json:"id"`
	UUID        string       `json:"uuid"`
	URL         string       `json:"url"`
	APIURL      string       `json:"api_url"`
	Visibility  int          `json:"visibility"`
	PostID      *int64       `json:"post_id,omitzero"`
	Item        Item         `json:"item"`
	Owner       UserIdentity `json:"owner"`
	CreatedTime time.Time    `json:"created_time"`
	Title       string       `json:"title"`
	Body        string       `json:"body"`
	Content     string       `json:"content"`
	HTMLContent string       `json:"html_content"`
}

// ReviewInput 定义创建或更新条目长评的请求体（对齐 ReviewInSchema）。
type ReviewInput struct {
	Visibility      int     `json:"visibility"`
	CreatedTime     *string `json:"created_time,omitempty"`
	Title           string  `json:"title"`
	Content         string  `json:"content"`
	Body            *string `json:"body,omitempty"`
	PostToFediverse bool    `json:"post_to_fediverse,omitzero"`
}

// ListReviewsParams 定义查询当前用户长评列表的过滤与分页条件。
type ListReviewsParams struct {
	Category Category
	Page     int
	PageSize int
}

// ListMyReviews 分页获取当前已授权用户的长评列表（必须配置 Token）。
func (c *Client) ListMyReviews(ctx context.Context, params ListReviewsParams) (*PagedResponse[Review], error) {
	query := buildPageQuery(params.Page, params.PageSize)
	if params.Category != "" {
		query.Set("category", string(params.Category))
	}

	var resp PagedResponse[Review]
	if _, _, err := c.doJSON(ctx, http.MethodGet, "/me/review/", query, nil, true, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetMyReviewByItem 获取当前用户针对指定条目的长评（必须配置 Token）。
func (c *Client) GetMyReviewByItem(ctx context.Context, itemUUID string) (*Review, error) {
	trimmedUUID := strings.TrimSpace(itemUUID)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	var review Review
	endpoint := fmt.Sprintf("/me/review/item/%s", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodGet, endpoint, nil, nil, true, &review); err != nil {
		return nil, err
	}
	return &review, nil
}

// UpsertReview 创建或更新当前用户针对指定条目的长评（必须配置 Token）。
func (c *Client) UpsertReview(ctx context.Context, itemUUID string, input ReviewInput) (*ActionResult, error) {
	trimmedUUID := strings.TrimSpace(itemUUID)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	var res ActionResult
	endpoint := fmt.Sprintf("/me/review/item/%s", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodPost, endpoint, nil, input, true, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// DeleteReview 删除当前用户针对指定条目的长评（必须配置 Token）。
func (c *Client) DeleteReview(ctx context.Context, itemUUID string) (*ActionResult, error) {
	trimmedUUID := strings.TrimSpace(itemUUID)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	var res ActionResult
	endpoint := fmt.Sprintf("/me/review/item/%s", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodDelete, endpoint, nil, nil, true, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// GetReview 按 UUID 获取公开长评详情（无需强制鉴权，受长评可见性限制）。
func (c *Client) GetReview(ctx context.Context, reviewUUID string) (*Review, error) {
	trimmedUUID := strings.TrimSpace(reviewUUID)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	var review Review
	endpoint := fmt.Sprintf("/review/%s", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodGet, endpoint, nil, nil, false, &review); err != nil {
		return nil, err
	}
	return &review, nil
}
