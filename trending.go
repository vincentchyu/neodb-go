package neodb

import (
	"context"
	"fmt"
	"net/http"
)

// Gallery 表示目录首页画廊展示的热门分组（对齐 Gallery Schema）。
type Gallery struct {
	Name  string `json:"name"`
	Items []Item `json:"items"`
}

// ListTrending 获取指定分类的公开热门条目榜单（支持 book/movie/tv/music/game/podcast/performance）。
func (c *Client) ListTrending(ctx context.Context, category Category) ([]Item, error) {
	segment, ok := trendingCategorySegment(category)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedCategory, category)
	}

	var items []Item
	endpoint := fmt.Sprintf("/trending/%s/", segment)
	if _, _, err := c.doJSON(ctx, http.MethodGet, endpoint, nil, nil, false, &items); err != nil {
		return nil, err
	}
	return items, nil
}

// ListTrendingCollections 获取公开热门歌单/书单/片单列表。
func (c *Client) ListTrendingCollections(ctx context.Context) ([]Collection, error) {
	var collections []Collection
	if _, _, err := c.doJSON(ctx, http.MethodGet, "/trending/collection/", nil, nil, false, &collections); err != nil {
		return nil, err
	}
	return collections, nil
}

// ListTrendingTags 获取公开热门社区标签列表。
func (c *Client) ListTrendingTags(ctx context.Context) ([]string, error) {
	var tags []string
	if _, _, err := c.doJSON(ctx, http.MethodGet, "/trending/tag/", nil, nil, false, &tags); err != nil {
		return nil, err
	}
	return tags, nil
}

// ListCatalogGallery 获取目录首页各分类热门条目画廊。
func (c *Client) ListCatalogGallery(ctx context.Context) ([]Gallery, error) {
	var galleries []Gallery
	if _, _, err := c.doJSON(ctx, http.MethodGet, "/catalog/gallery/", nil, nil, false, &galleries); err != nil {
		return nil, err
	}
	return galleries, nil
}

func trendingCategorySegment(category Category) (string, bool) {
	switch category {
	case CategoryBook, CategoryMovie, CategoryTV, CategoryMusic, CategoryGame, CategoryPodcast, CategoryPerformance:
		return string(category), true
	default:
		return "", false
	}
}
