package neodb

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

const defaultShelfPageSize = 20

// ListShelfParams 定义查询用户书影音架记录的分页与筛选条件。
type ListShelfParams struct {
	Category Category
	Page     int
	PageSize int
}

// MarkInput 定义创建或更新个人书影音架标记的请求体（对齐 MarkInSchema）。
type MarkInput struct {
	ShelfType       ShelfType `json:"shelf_type"`
	Visibility      int       `json:"visibility"`
	CommentText     string    `json:"comment_text,omitempty"`
	RatingGrade     *int      `json:"rating_grade,omitzero"`
	Tags            []string  `json:"tags,omitempty"`
	CreatedTime     *string   `json:"created_time,omitempty"`
	PostToFediverse bool      `json:"post_to_fediverse,omitzero"`
}

// MarkLog 表示个人对某一作品的历史标记或进度变更日志（对齐 MarkLogSchema）。
type MarkLog struct {
	ShelfType     *ShelfType    `json:"shelf_type,omitempty"`
	Timestamp     time.Time     `json:"timestamp"`
	CommentText   *string       `json:"comment_text,omitempty"`
	RatingGrade   *int          `json:"rating_grade,omitzero"`
	ProgressType  *ProgressType `json:"progress_type,omitempty"`
	ProgressValue *string       `json:"progress_value,omitempty"`
}

// Progress 表示条目当前的观看/阅读进度（对齐 ProgressSchema）。
type Progress struct {
	Type  *ProgressType `json:"type,omitempty"`
	Value *string       `json:"value,omitempty"`
}

// ProgressInput 定义设置条目进度的请求体（对齐 ProgressInSchema）。
type ProgressInput struct {
	Type  *ProgressType `json:"type,omitempty"`
	Value *string       `json:"value,omitempty"`
}

// ListMyShelf 分页获取当前已授权用户的个人书影音架记录（必须配置 Token）。
func (c *Client) ListMyShelf(
	ctx context.Context,
	shelfType ShelfType,
	params ListShelfParams,
) (*PagedResponse[ShelfRecord], error) {
	query := buildShelfQuery(params)
	var resp PagedResponse[ShelfRecord]
	endpoint := fmt.Sprintf("/me/shelf/%s", url.PathEscape(string(shelfType)))
	if _, _, err := c.doJSON(ctx, http.MethodGet, endpoint, query, nil, true, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListAllMyShelf 自动循环翻页拉取当前用户在指定状态与分类下的全量书影音架记录。
func (c *Client) ListAllMyShelf(
	ctx context.Context,
	shelfType ShelfType,
	category Category,
) ([]ShelfRecord, error) {
	allRecords := make([]ShelfRecord, 0)
	page := 1

	for {
		resp, err := c.ListMyShelf(
			ctx,
			shelfType,
			ListShelfParams{
				Category: category,
				Page:     page,
				PageSize: defaultShelfPageSize,
			},
		)
		if err != nil {
			return nil, err
		}
		if len(resp.Data) == 0 {
			break
		}
		if page == 1 && resp.Count > 0 {
			allRecords = slices.Grow(allRecords, min(resp.Count, 10000))
		}

		allRecords = append(allRecords, resp.Data...)
		if resp.Pages > 0 && page >= resp.Pages {
			break
		}
		if resp.Pages == 0 && len(resp.Data) < defaultShelfPageSize {
			break
		}
		page++
	}
	return allRecords, nil
}

// ListUserShelf 分页获取指定公开用户的书影音架记录（无需强制鉴权，按对方隐私设置返回）。
func (c *Client) ListUserShelf(
	ctx context.Context,
	handle string,
	shelfType ShelfType,
	params ListShelfParams,
) (*PagedResponse[ShelfRecord], error) {
	trimmedHandle := strings.TrimSpace(handle)
	if trimmedHandle == "" {
		return nil, ErrEmptyHandle
	}

	query := buildShelfQuery(params)
	var resp PagedResponse[ShelfRecord]
	endpoint := fmt.Sprintf("/user/%s/shelf/%s", url.PathEscape(trimmedHandle), url.PathEscape(string(shelfType)))
	if _, _, err := c.doJSON(ctx, http.MethodGet, endpoint, query, nil, false, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetMyMark 获取当前用户对指定条目的书影音架标记记录（必须配置 Token）。
func (c *Client) GetMyMark(ctx context.Context, itemUUID string) (*ShelfRecord, error) {
	trimmedUUID := strings.TrimSpace(itemUUID)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	var record ShelfRecord
	endpoint := fmt.Sprintf("/me/shelf/item/%s", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodGet, endpoint, nil, nil, true, &record); err != nil {
		return nil, err
	}
	return &record, nil
}

// GetMyMarksByItems 批量查询当前用户对多个条目的标记状态（必须配置 Token）。
func (c *Client) GetMyMarksByItems(ctx context.Context, itemUUIDs []string) ([]ShelfRecord, error) {
	cleaned := make([]string, 0, len(itemUUIDs))
	seen := make(map[string]struct{}, len(itemUUIDs))
	for _, raw := range itemUUIDs {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		if _, exists := seen[trimmed]; exists {
			continue
		}
		seen[trimmed] = struct{}{}
		cleaned = append(cleaned, trimmed)
	}
	if len(cleaned) == 0 {
		return nil, ErrEmptyUUID
	}

	var records []ShelfRecord
	endpoint := fmt.Sprintf("/me/shelf/items/%s", url.PathEscape(strings.Join(cleaned, ",")))
	if _, _, err := c.doJSON(ctx, http.MethodGet, endpoint, nil, nil, true, &records); err != nil {
		return nil, err
	}
	return records, nil
}

// MarkItem 创建或更新当前用户对指定条目的标记（必须配置 Token）。
func (c *Client) MarkItem(ctx context.Context, itemUUID string, input MarkInput) (*ActionResult, error) {
	trimmedUUID := strings.TrimSpace(itemUUID)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	var res ActionResult
	endpoint := fmt.Sprintf("/me/shelf/item/%s", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodPost, endpoint, nil, input, true, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// DeleteMark 删除当前用户对指定条目的书影音架标记（必须配置 Token）。
func (c *Client) DeleteMark(ctx context.Context, itemUUID string) (*ActionResult, error) {
	trimmedUUID := strings.TrimSpace(itemUUID)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	var res ActionResult
	endpoint := fmt.Sprintf("/me/shelf/item/%s", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodDelete, endpoint, nil, nil, true, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// ListMyMarkLogs 分页查询当前用户对指定条目的标记变更历史（必须配置 Token）。
func (c *Client) ListMyMarkLogs(
	ctx context.Context,
	itemUUID string,
	page int,
	pageSize int,
) (*PagedResponse[MarkLog], error) {
	trimmedUUID := strings.TrimSpace(itemUUID)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	query := buildPageQuery(page, pageSize)
	var resp PagedResponse[MarkLog]
	endpoint := fmt.Sprintf("/me/shelf/item/%s/logs", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodGet, endpoint, query, nil, true, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetItemProgress 获取当前用户对指定条目的消费/阅读进度（必须配置 Token）。
func (c *Client) GetItemProgress(ctx context.Context, itemUUID string) (*Progress, error) {
	trimmedUUID := strings.TrimSpace(itemUUID)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	var progress Progress
	endpoint := fmt.Sprintf("/me/shelf/item/%s/progress", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodGet, endpoint, nil, nil, true, &progress); err != nil {
		return nil, err
	}
	return &progress, nil
}

// SetItemProgress 更新当前用户对指定条目的消费/阅读进度（必须配置 Token）。
func (c *Client) SetItemProgress(ctx context.Context, itemUUID string, input ProgressInput) (*Progress, error) {
	trimmedUUID := strings.TrimSpace(itemUUID)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	var progress Progress
	endpoint := fmt.Sprintf("/me/shelf/item/%s/progress", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodPost, endpoint, nil, input, true, &progress); err != nil {
		return nil, err
	}
	return &progress, nil
}

// DeleteItemProgress 清除当前用户对指定条目的进度记录（必须配置 Token）。
func (c *Client) DeleteItemProgress(ctx context.Context, itemUUID string) (*ActionResult, error) {
	trimmedUUID := strings.TrimSpace(itemUUID)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	var res ActionResult
	endpoint := fmt.Sprintf("/me/shelf/item/%s/progress", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodDelete, endpoint, nil, nil, true, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

func buildShelfQuery(params ListShelfParams) url.Values {
	query := buildPageQuery(params.Page, params.PageSize)
	if params.Category != "" {
		query.Set("category", string(params.Category))
	}
	return query
}
