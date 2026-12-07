package neodb

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ListPostsParams 定义查询条目关联动态/评论的过滤参数。
type ListPostsParams struct {
	Type PostType
	Page int
}

// ListItemPosts 分页获取条目关联的公开短评、长评与标记动态（无需强制鉴权）。
func (c *Client) ListItemPosts(
	ctx context.Context,
	uuid string,
	params ListPostsParams,
) (*PagedResponse[Post], error) {
	trimmedUUID := strings.TrimSpace(uuid)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	query := url.Values{}
	if params.Type != "" {
		query.Set("type", string(params.Type))
	}
	if params.Page > 0 {
		query.Set("page", strconv.Itoa(params.Page))
	}

	var resp PagedResponse[Post]
	endpoint := fmt.Sprintf("/item/%s/posts/", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodGet, endpoint, query, nil, false, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
