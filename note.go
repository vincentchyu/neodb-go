package neodb

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Note 表示用户针对某个作品记录的阅读/观影笔记（对齐 NoteSchema）。
type Note struct {
	UUID          string        `json:"uuid"`
	APIURL        string        `json:"api_url"`
	PostID        *int64        `json:"post_id,omitzero"`
	Item          Item          `json:"item"`
	Owner         UserIdentity  `json:"owner"`
	Title         *string       `json:"title,omitempty"`
	Content       string        `json:"content"`
	Sensitive     bool          `json:"sensitive,omitzero"`
	ProgressType  *ProgressType `json:"progress_type,omitempty"`
	ProgressValue *string       `json:"progress_value,omitempty"`
	Visibility    int           `json:"visibility"`
	CreatedTime   time.Time     `json:"created_time"`
}

// NoteInput 定义创建或更新笔记的请求体（对齐 NoteInSchema）。
type NoteInput struct {
	Title           string        `json:"title"`
	Content         string        `json:"content"`
	Sensitive       bool          `json:"sensitive,omitzero"`
	ProgressType    *ProgressType `json:"progress_type,omitempty"`
	ProgressValue   *string       `json:"progress_value,omitempty"`
	Visibility      int           `json:"visibility"`
	PostToFediverse bool          `json:"post_to_fediverse,omitzero"`
}

// ListItemNotes 分页获取当前用户针对指定条目的笔记列表（必须配置 Token）。
func (c *Client) ListItemNotes(
	ctx context.Context,
	itemUUID string,
	page int,
	pageSize int,
) (*PagedResponse[Note], error) {
	trimmedUUID := strings.TrimSpace(itemUUID)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	query := buildPageQuery(page, pageSize)
	var resp PagedResponse[Note]
	endpoint := fmt.Sprintf("/me/note/item/%s/", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodGet, endpoint, query, nil, true, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateItemNote 为指定条目新增一条笔记（必须配置 Token）。
func (c *Client) CreateItemNote(ctx context.Context, itemUUID string, input NoteInput) (*Note, error) {
	trimmedUUID := strings.TrimSpace(itemUUID)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	var note Note
	endpoint := fmt.Sprintf("/me/note/item/%s/", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodPost, endpoint, nil, input, true, &note); err != nil {
		return nil, err
	}
	return &note, nil
}

// UpdateNote 更新指定的笔记内容（必须配置 Token）。
func (c *Client) UpdateNote(ctx context.Context, noteUUID string, input NoteInput) (*Note, error) {
	trimmedUUID := strings.TrimSpace(noteUUID)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	var note Note
	endpoint := fmt.Sprintf("/me/note/%s", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodPut, endpoint, nil, input, true, &note); err != nil {
		return nil, err
	}
	return &note, nil
}

// DeleteNote 删除指定的笔记（必须配置 Token）。
func (c *Client) DeleteNote(ctx context.Context, noteUUID string) (*ActionResult, error) {
	trimmedUUID := strings.TrimSpace(noteUUID)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	var res ActionResult
	endpoint := fmt.Sprintf("/me/note/%s", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodDelete, endpoint, nil, nil, true, &res); err != nil {
		return nil, err
	}
	return &res, nil
}
