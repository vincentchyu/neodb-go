package neodb

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// CollectionInput 定义创建或更新集合（歌单/书单/片单）的请求体（对齐 CollectionInSchema）。
type CollectionInput struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Brief       *string `json:"brief,omitempty"`
	Visibility  int     `json:"visibility"`
	Query       *string `json:"query,omitempty"`
}

// CollectionItem 表示集合内包含的条目及其附注（对齐 CollectionItemSchema）。
type CollectionItem struct {
	Item Item   `json:"item"`
	Note string `json:"note"`
}

// CollectionItemInput 定义向集合添加条目的请求体（对齐 CollectionItemInSchema）。
type CollectionItemInput struct {
	ItemUUID string `json:"item_uuid"`
	Note     string `json:"note"`
}

// CollectionItemNoteInput 定义更新集合内条目附注的请求体（对齐 CollectionItemNoteInSchema）。
type CollectionItemNoteInput struct {
	Note string `json:"note"`
}

// CollectionItemReorderInput 定义集合条目重排序的请求体（对齐 CollectionItemReorderInSchema）。
type CollectionItemReorderInput struct {
	ItemUUIDs []string `json:"item_uuids"`
}

// ListItemCollections 分页查询包含指定条目的公开歌单/片单。
func (c *Client) ListItemCollections(
	ctx context.Context,
	uuid string,
	page int,
	pageSize int,
) (*PagedResponse[Collection], error) {
	trimmedUUID := strings.TrimSpace(uuid)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	query := buildPageQuery(page, pageSize)
	var resp PagedResponse[Collection]
	endpoint := fmt.Sprintf("/item/%s/collection/", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodGet, endpoint, query, nil, false, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetCollection 按 UUID 获取公开集合详情（无需强制鉴权）。
func (c *Client) GetCollection(ctx context.Context, collectionUUID string) (*Collection, error) {
	trimmedUUID := strings.TrimSpace(collectionUUID)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	var col Collection
	endpoint := fmt.Sprintf("/collection/%s", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodGet, endpoint, nil, nil, false, &col); err != nil {
		return nil, err
	}
	return &col, nil
}

// ListCollectionItems 分页获取公开集合内的条目列表（无需强制鉴权）。
func (c *Client) ListCollectionItems(
	ctx context.Context,
	collectionUUID string,
	page int,
	pageSize int,
) (*PagedResponse[CollectionItem], error) {
	trimmedUUID := strings.TrimSpace(collectionUUID)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	query := buildPageQuery(page, pageSize)
	var resp PagedResponse[CollectionItem]
	endpoint := fmt.Sprintf("/collection/%s/item/", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodGet, endpoint, query, nil, false, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SearchCollections 按关键词分页搜索公开集合（无需强制鉴权）。
func (c *Client) SearchCollections(ctx context.Context, queryStr string, page int) (*PagedResponse[Collection], error) {
	trimmedQuery := strings.TrimSpace(queryStr)
	if trimmedQuery == "" {
		return nil, ErrEmptyQuery
	}

	query := url.Values{}
	query.Set("query", trimmedQuery)
	if page > 0 {
		query.Set("page", strconv.Itoa(page))
	}

	var resp PagedResponse[Collection]
	if _, _, err := c.doJSON(ctx, http.MethodGet, "/collection/search", query, nil, false, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListUserCollections 分页获取指定用户创建的公开集合（无需强制鉴权）。
func (c *Client) ListUserCollections(
	ctx context.Context,
	handle string,
	page int,
	pageSize int,
) (*PagedResponse[Collection], error) {
	trimmedHandle := strings.TrimSpace(handle)
	if trimmedHandle == "" {
		return nil, ErrEmptyHandle
	}

	query := buildPageQuery(page, pageSize)
	var resp PagedResponse[Collection]
	endpoint := fmt.Sprintf("/user/%s/collection/", url.PathEscape(trimmedHandle))
	if _, _, err := c.doJSON(ctx, http.MethodGet, endpoint, query, nil, false, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListMyCollections 分页获取当前已授权用户的个人集合列表（必须配置 Token）。
func (c *Client) ListMyCollections(ctx context.Context, page, pageSize int) (*PagedResponse[Collection], error) {
	query := buildPageQuery(page, pageSize)
	var resp PagedResponse[Collection]
	if _, _, err := c.doJSON(ctx, http.MethodGet, "/me/collection/", query, nil, true, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateCollection 创建一个新的个人集合（必须配置 Token）。
func (c *Client) CreateCollection(ctx context.Context, input CollectionInput) (*Collection, error) {
	var col Collection
	if _, _, err := c.doJSON(ctx, http.MethodPost, "/me/collection/", nil, input, true, &col); err != nil {
		return nil, err
	}
	return &col, nil
}

// UpdateCollection 更新个人集合的标题、描述与可见性设置（必须配置 Token）。
func (c *Client) UpdateCollection(ctx context.Context, collectionUUID string, input CollectionInput) (*Collection, error) {
	trimmedUUID := strings.TrimSpace(collectionUUID)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	var col Collection
	endpoint := fmt.Sprintf("/me/collection/%s", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodPut, endpoint, nil, input, true, &col); err != nil {
		return nil, err
	}
	return &col, nil
}

// DeleteCollection 删除个人集合（必须配置 Token）。
func (c *Client) DeleteCollection(ctx context.Context, collectionUUID string) (*ActionResult, error) {
	trimmedUUID := strings.TrimSpace(collectionUUID)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	var res ActionResult
	endpoint := fmt.Sprintf("/me/collection/%s", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodDelete, endpoint, nil, nil, true, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// AddCollectionItem 向个人集合中添加条目并附带备注（必须配置 Token）。
func (c *Client) AddCollectionItem(
	ctx context.Context,
	collectionUUID string,
	input CollectionItemInput,
) (*ActionResult, error) {
	trimmedCol := strings.TrimSpace(collectionUUID)
	if trimmedCol == "" || strings.TrimSpace(input.ItemUUID) == "" {
		return nil, ErrEmptyUUID
	}

	var res ActionResult
	endpoint := fmt.Sprintf("/me/collection/%s/item/", url.PathEscape(trimmedCol))
	if _, _, err := c.doJSON(ctx, http.MethodPost, endpoint, nil, input, true, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// UpdateCollectionItemNote 更新个人集合内指定条目的附注文本（必须配置 Token）。
func (c *Client) UpdateCollectionItemNote(
	ctx context.Context,
	collectionUUID string,
	itemUUID string,
	note string,
) (*ActionResult, error) {
	trimmedCol := strings.TrimSpace(collectionUUID)
	trimmedItem := strings.TrimSpace(itemUUID)
	if trimmedCol == "" || trimmedItem == "" {
		return nil, ErrEmptyUUID
	}

	var res ActionResult
	endpoint := fmt.Sprintf("/me/collection/%s/item/%s", url.PathEscape(trimmedCol), url.PathEscape(trimmedItem))
	if _, _, err := c.doJSON(ctx, http.MethodPut, endpoint, nil, CollectionItemNoteInput{Note: note}, true, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// DeleteCollectionItem 从个人集合中移除指定条目（必须配置 Token）。
func (c *Client) DeleteCollectionItem(
	ctx context.Context,
	collectionUUID string,
	itemUUID string,
) (*ActionResult, error) {
	trimmedCol := strings.TrimSpace(collectionUUID)
	trimmedItem := strings.TrimSpace(itemUUID)
	if trimmedCol == "" || trimmedItem == "" {
		return nil, ErrEmptyUUID
	}

	var res ActionResult
	endpoint := fmt.Sprintf("/me/collection/%s/item/%s", url.PathEscape(trimmedCol), url.PathEscape(trimmedItem))
	if _, _, err := c.doJSON(ctx, http.MethodDelete, endpoint, nil, nil, true, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// ReorderCollectionItems 重新排列个人集合内的条目顺序（必须配置 Token）。
func (c *Client) ReorderCollectionItems(
	ctx context.Context,
	collectionUUID string,
	itemUUIDs []string,
) (*ActionResult, error) {
	trimmedCol := strings.TrimSpace(collectionUUID)
	if trimmedCol == "" {
		return nil, ErrEmptyUUID
	}

	var res ActionResult
	endpoint := fmt.Sprintf("/me/collection/%s/reorder_items", url.PathEscape(trimmedCol))
	if _, _, err := c.doJSON(ctx, http.MethodPost, endpoint, nil, CollectionItemReorderInput{ItemUUIDs: itemUUIDs}, true, &res); err != nil {
		return nil, err
	}
	return &res, nil
}
