package neodb

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const defaultShelfPageSize = 20

// ListShelfParams 定义查询用户书影音架记录的分页与筛选条件。
type ListShelfParams struct {
	Category Category
	Page     int
	PageSize int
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
	if _, _, err := c.doJSON(ctx, http.MethodGet, endpoint, query, true, &resp); err != nil {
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
	if _, _, err := c.doJSON(ctx, http.MethodGet, endpoint, query, false, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func buildShelfQuery(params ListShelfParams) url.Values {
	query := url.Values{}
	if params.Category != "" {
		query.Set("category", string(params.Category))
	}
	if params.Page > 0 {
		query.Set("page", strconv.Itoa(params.Page))
	}
	if params.PageSize > 0 {
		query.Set("page_size", strconv.Itoa(params.PageSize))
	}
	return query
}
