package neodb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// SearchParams 定义目录搜索接口的查询条件。
type SearchParams struct {
	Query    string
	Category Category
	Page     int
}

// Search 按关键词与可选分类检索 NeoDB 公开目录条目（无需强制鉴权）。
func (c *Client) Search(ctx context.Context, params SearchParams) (*PagedResponse[Item], error) {
	trimmedQuery := strings.TrimSpace(params.Query)
	if trimmedQuery == "" {
		return nil, ErrEmptyQuery
	}

	query := url.Values{}
	query.Set("query", trimmedQuery)
	if params.Category != "" {
		query.Set("category", string(params.Category))
	}
	if params.Page > 0 {
		query.Set("page", strconv.Itoa(params.Page))
	}

	var resp PagedResponse[Item]
	if _, _, err := c.doJSON(ctx, http.MethodGet, "/catalog/search", query, nil, false, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetAlbum 按 UUID 获取公开专辑详情（包含中文简介、厂牌、曲目表、评分分布与社区标签）。
func (c *Client) GetAlbum(ctx context.Context, uuid string) (*Album, error) {
	trimmedUUID := strings.TrimSpace(uuid)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	var album Album
	endpoint := fmt.Sprintf("/album/%s", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodGet, endpoint, nil, nil, false, &album); err != nil {
		return nil, err
	}
	return &album, nil
}

// GetItemDetail 按作品分类和 UUID 获取详情，便于跨书影音分类统一提取发行/出版日期。
func (c *Client) GetItemDetail(ctx context.Context, category Category, uuid string) (*ItemDetail, error) {
	trimmedUUID := strings.TrimSpace(uuid)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}
	segment, ok := detailEndpointSegment(category)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedCategory, category)
	}

	var detail ItemDetail
	endpoint := fmt.Sprintf("/%s/%s", segment, url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodGet, endpoint, nil, nil, false, &detail); err != nil {
		return nil, err
	}
	return &detail, nil
}

// People 表示 NeoDB 人物或机构条目详情（对齐 PeopleSchema）。
type People struct {
	ID            string          `json:"id"`
	UUID          string          `json:"uuid"`
	URL           string          `json:"url"`
	APIURL        string          `json:"api_url"`
	PeopleType    string          `json:"people_type"`
	DisplayName   string          `json:"display_name"`
	Name          string          `json:"name"`
	Bio           string          `json:"bio,omitempty"`
	LocalizedName []LocalizedText `json:"localized_name,omitempty"`
	LocalizedBio  []LocalizedText `json:"localized_bio,omitempty"`
	CoverImageURL string          `json:"cover_image_url"`
	BirthDate     *string         `json:"birth_date,omitempty"`
	DeathDate     *string         `json:"death_date,omitempty"`
	OfficialSite  *string         `json:"official_site,omitempty"`
	IMDB          *string         `json:"imdb,omitempty"`
}

// GetPeople 按 UUID 获取公开人物或机构条目详情。
func (c *Client) GetPeople(ctx context.Context, peopleUUID string) (*People, error) {
	trimmedUUID := strings.TrimSpace(peopleUUID)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	var people People
	endpoint := fmt.Sprintf("/people/%s", url.PathEscape(trimmedUUID))
	if _, _, err := c.doJSON(ctx, http.MethodGet, endpoint, nil, nil, false, &people); err != nil {
		return nil, err
	}
	return &people, nil
}

// GetSimilarItems 获取与指定条目相似的推荐作品列表。
// 对齐 OpenAPI RecommendationResult（{"data": [...], "pages": ..., "count": ...}），同时兼容纯数组格式。
func (c *Client) GetSimilarItems(ctx context.Context, uuid string, limit int) ([]Item, error) {
	trimmedUUID := strings.TrimSpace(uuid)
	if trimmedUUID == "" {
		return nil, ErrEmptyUUID
	}

	query := url.Values{}
	if limit > 0 {
		query.Set("limit", strconv.Itoa(limit))
	}

	endpoint := fmt.Sprintf("/catalog/item/%s/similar", url.PathEscape(trimmedUUID))
	_, body, err := c.doJSON(ctx, http.MethodGet, endpoint, query, nil, false, nil)
	if err != nil {
		return nil, err
	}

	trimmedBody := bytes.TrimSpace(body)
	if len(trimmedBody) == 0 {
		return []Item{}, nil
	}
	if trimmedBody[0] == '[' {
		var items []Item
		if unmarshalErr := json.Unmarshal(trimmedBody, &items); unmarshalErr != nil {
			return nil, fmt.Errorf("neodb: 解析相似条目数组失败: %w", unmarshalErr)
		}
		return items, nil
	}

	var resp PagedResponse[Item]
	if unmarshalErr := json.Unmarshal(trimmedBody, &resp); unmarshalErr != nil {
		return nil, fmt.Errorf("neodb: 解析相似条目推荐结果失败: %w", unmarshalErr)
	}
	return resp.Data, nil
}

// FetchByURL 通过外部支持的站点链接（如豆瓣、MusicBrainz、Spotify）反查或触发抓取条目。
// 当 NeoDB 触发后台异步抓取并返回 HTTP 202 时，FetchResult.StatusCode 为 202 且 Item 为 nil。
func (c *Client) FetchByURL(ctx context.Context, targetURL string) (*FetchResult, error) {
	trimmedURL := strings.TrimSpace(targetURL)
	if trimmedURL == "" {
		return nil, ErrEmptyURL
	}

	query := url.Values{}
	query.Set("url", trimmedURL)

	statusCode, body, err := c.doJSON(ctx, http.MethodGet, "/catalog/fetch", query, nil, false, nil)
	if err != nil {
		return nil, err
	}

	result := &FetchResult{StatusCode: statusCode}
	if statusCode == http.StatusAccepted {
		var asyncPayload struct {
			Message string `json:"message"`
		}
		if len(body) > 0 {
			if unmarshalErr := json.Unmarshal(body, &asyncPayload); unmarshalErr != nil {
				return nil, fmt.Errorf("neodb: 解析异步抓取响应失败: %w", unmarshalErr)
			}
		}
		result.Message = asyncPayload.Message
		return result, nil
	}

	if len(body) > 0 {
		var item Item
		if unmarshalErr := json.Unmarshal(body, &item); unmarshalErr != nil {
			return nil, fmt.Errorf("neodb: 解析抓取条目响应失败: %w", unmarshalErr)
		}
		result.Item = &item
	}
	return result, nil
}

func detailEndpointSegment(category Category) (string, bool) {
	switch category {
	case CategoryMusic:
		return "album", true
	case CategoryBook, CategoryMovie, CategoryTV, CategoryGame, CategoryPodcast, CategoryPerformance:
		return string(category), true
	default:
		return "", false
	}
}
