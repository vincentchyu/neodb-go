package neodb

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// Category 表示 NeoDB 目录支持的作品分类。
type Category string

const (
	CategoryBook        Category = "book"
	CategoryMovie       Category = "movie"
	CategoryTV          Category = "tv"
	CategoryMusic       Category = "music"
	CategoryGame        Category = "game"
	CategoryPodcast     Category = "podcast"
	CategoryPerformance Category = "performance"
)

// ShelfType 表示用户在 NeoDB 书影音架上的标记状态。
type ShelfType string

const (
	ShelfWishlist ShelfType = "wishlist"
	ShelfProgress ShelfType = "progress"
	ShelfComplete ShelfType = "complete"
	ShelfDropped  ShelfType = "dropped"
)

// PostType 表示条目关联动态的类型筛选参数。
type PostType string

const (
	PostTypeAll     PostType = ""
	PostTypeComment PostType = "comment"
	PostTypeReview  PostType = "review"
	PostTypeMark    PostType = "mark"
)

// DefaultZHLangPriority 定义提取中文多语言字段时的默认优先级顺序。
var DefaultZHLangPriority = []string{"zh-cn", "zh-hans", "zh", "zh-hant", "zh-tw", "zh-hk"}

// PagedResponse 表示 NeoDB 分页接口的通用返回包装结构。
type PagedResponse[T any] struct {
	Data  []T `json:"data"`
	Pages int `json:"pages,omitzero"`
	Count int `json:"count,omitzero"`
}

// LocalizedText 表示多语言本地化文本条目。
type LocalizedText struct {
	Lang string `json:"lang"`
	Text string `json:"text"`
}

// ExternalResource 表示条目关联的外部站点资源链接（如豆瓣、MusicBrainz 等）。
type ExternalResource struct {
	URL string `json:"url"`
}

// Credit 表示作品的演职员、音乐人或厂牌署名信息。
type Credit struct {
	Role          string  `json:"role"`
	Name          string  `json:"name"`
	CharacterName string  `json:"character_name"`
	PersonURL     *string `json:"person_url"`
}

// Item 表示 NeoDB 目录条目的通用基础模型。
type Item struct {
	ID                   string             `json:"id"`
	Type                 string             `json:"type"`
	UUID                 string             `json:"uuid"`
	URL                  string             `json:"url"`
	APIURL               string             `json:"api_url"`
	Category             string             `json:"category"`
	ParentUUID           *string            `json:"parent_uuid"`
	DisplayTitle         string             `json:"display_title"`
	Title                string             `json:"title"`
	Description          string             `json:"description"`
	LocalizedTitle       []LocalizedText    `json:"localized_title,omitempty"`
	LocalizedDescription []LocalizedText    `json:"localized_description,omitempty"`
	CoverImageURL        string             `json:"cover_image_url"`
	Rating               *float64           `json:"rating"`
	RatingCount          int                `json:"rating_count"`
	RatingDistribution   []int              `json:"rating_distribution,omitempty"`
	Tags                 []string           `json:"tags,omitempty"`
	Brief                string             `json:"brief"`
	ExternalResources    []ExternalResource `json:"external_resources,omitempty"`
	Credits              []Credit           `json:"credits,omitempty"`
}

// LocalizedTitleZH 按简体优先顺序返回条目中文标题，若缺失则回退至 DisplayTitle 或 Title。
func (i Item) LocalizedTitleZH() string {
	fallback := i.DisplayTitle
	if fallback == "" {
		fallback = i.Title
	}
	return PickLocalizedText(fallback, i.LocalizedTitle, DefaultZHLangPriority...)
}

// LocalizedDescriptionZH 按简体优先顺序返回条目中文简介，若缺失则回退至 Description 或 Brief。
func (i Item) LocalizedDescriptionZH() string {
	fallback := i.Description
	if fallback == "" {
		fallback = i.Brief
	}
	return PickLocalizedText(fallback, i.LocalizedDescription, DefaultZHLangPriority...)
}

// PickLocalizedText 按给定语言优先级从本地化数组中挑选非空文本，匹配时忽略语言码大小写；未命中则返回 fallback。
func PickLocalizedText(fallback string, localized []LocalizedText, langs ...string) string {
	if len(localized) == 0 {
		return fallback
	}
	if len(langs) == 0 {
		langs = DefaultZHLangPriority
	}
	for _, targetLang := range langs {
		for _, item := range localized {
			if strings.EqualFold(strings.TrimSpace(item.Lang), targetLang) && strings.TrimSpace(item.Text) != "" {
				return item.Text
			}
		}
	}
	return fallback
}

// Album 表示 NeoDB 音乐专辑详情接口返回的数据模型。
type Album struct {
	Item
	Genre       []string `json:"genre,omitempty"`
	Artist      []string `json:"artist,omitempty"`
	Company     []string `json:"company,omitempty"`
	Length      *int     `json:"length"`
	Duration    *int     `json:"duration"`
	ReleaseDate string   `json:"release_date"`
	AlbumType   []string `json:"album_type,omitempty"`
	MediaFormat []string `json:"media_format,omitempty"`
	Language    []string `json:"language,omitempty"`
	TrackList   string   `json:"track_list"`
	Media       string   `json:"media"`
	Barcode     *string  `json:"barcode"`
}

// ItemDetail 表示跨分类条目详情（包含各分类共有的发行日期与出版年月字段）。
type ItemDetail struct {
	Item
	ReleaseDate string `json:"release_date"`
	Year        int    `json:"year"`
	PubYear     int    `json:"pub_year"`
	PubMonth    int    `json:"pub_month"`
}

// BestReleaseDate 提取最完整的发行或出版日期字符串（按 release_date -> pub_year-pub_month -> year -> pub_year 降级）。
func (d ItemDetail) BestReleaseDate() string {
	if trimmed := strings.TrimSpace(d.ReleaseDate); trimmed != "" {
		return trimmed
	}
	if d.PubYear > 0 && d.PubMonth > 0 {
		return fmt.Sprintf("%04d-%02d", d.PubYear, d.PubMonth)
	}
	if d.Year > 0 {
		return fmt.Sprintf("%04d", d.Year)
	}
	if d.PubYear > 0 {
		return fmt.Sprintf("%04d", d.PubYear)
	}
	return ""
}

// Account 表示发布动态或评论的 NeoDB / Fediverse 账号信息。
type Account struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	Acct        string `json:"acct"`
	URL         string `json:"url"`
	DisplayName string `json:"display_name"`
	Note        string `json:"note"`
	Avatar      string `json:"avatar"`
}

// ExtNeoDBTag 表示动态关联的 NeoDB 条目卡片标签。
type ExtNeoDBTag struct {
	Href  string `json:"href"`
	Name  string `json:"name"`
	Type  string `json:"type"`
	Image string `json:"image"`
}

// ExtNeoDBRelation 表示 NeoDB 动态内部承载的结构化事实（Status / Comment / Review / Rating）。
type ExtNeoDBRelation struct {
	ID           string `json:"id"`
	Href         string `json:"href"`
	Type         string `json:"type"`
	Status       string `json:"status,omitempty"`
	Content      string `json:"content,omitempty"`
	MediaType    string `json:"mediaType,omitempty"`
	Value        *int   `json:"value,omitzero"`
	Best         *int   `json:"best,omitzero"`
	Worst        *int   `json:"worst,omitzero"`
	Updated      string `json:"updated,omitempty"`
	Published    string `json:"published,omitempty"`
	AttributedTo string `json:"attributedTo,omitempty"`
	WithRegardTo string `json:"withRegardTo,omitempty"`
}

// ExtNeoDB 封装 Mastodon 兼容帖子对象中的 NeoDB 结构化扩展字段。
type ExtNeoDB struct {
	Tag         []ExtNeoDBTag      `json:"tag,omitempty"`
	RelatedWith []ExtNeoDBRelation `json:"relatedWith,omitempty"`
}

// Post 表示条目动态接口返回的 Mastodon 兼容帖子与 NeoDB 结构化评价。
type Post struct {
	ID              string    `json:"id"`
	URI             string    `json:"uri"`
	CreatedAt       time.Time `json:"created_at"`
	Account         Account   `json:"account"`
	Content         string    `json:"content"`
	Visibility      string    `json:"visibility"`
	Sensitive       bool      `json:"sensitive"`
	SpoilerText     string    `json:"spoiler_text"`
	FavouritesCount int       `json:"favourites_count"`
	ReblogsCount    int       `json:"reblogs_count"`
	RepliesCount    int       `json:"replies_count"`
	URL             string    `json:"url"`
	Language        string    `json:"language"`
	Text            string    `json:"text"`
	EditedAt        *string   `json:"edited_at"`
	ExtNeoDB        *ExtNeoDB `json:"ext_neodb,omitempty"`
}

// ExtractComment 从结构化 ext_neodb.relatedWith 中提取无 HTML 噪声的纯文本短评内容。
func (p Post) ExtractComment() string {
	if p.ExtNeoDB == nil {
		return ""
	}
	idx := slices.IndexFunc(p.ExtNeoDB.RelatedWith, func(r ExtNeoDBRelation) bool {
		return r.Type == "Comment" && strings.TrimSpace(r.Content) != ""
	})
	if idx < 0 {
		return ""
	}
	return p.ExtNeoDB.RelatedWith[idx].Content
}

// ExtractReview 从结构化 ext_neodb.relatedWith 中提取长评完整正文（通常为 Markdown 或纯文本）。
func (p Post) ExtractReview() string {
	if p.ExtNeoDB == nil {
		return ""
	}
	idx := slices.IndexFunc(p.ExtNeoDB.RelatedWith, func(r ExtNeoDBRelation) bool {
		return r.Type == "Review" && strings.TrimSpace(r.Content) != ""
	})
	if idx < 0 {
		return ""
	}
	return p.ExtNeoDB.RelatedWith[idx].Content
}

// ExtractRating 从结构化 ext_neodb.relatedWith 中提取 1~10 分制个人评分及是否存在评分的标识。
func (p Post) ExtractRating() (int, bool) {
	if p.ExtNeoDB == nil {
		return 0, false
	}
	idx := slices.IndexFunc(p.ExtNeoDB.RelatedWith, func(r ExtNeoDBRelation) bool {
		return r.Type == "Rating" && r.Value != nil
	})
	if idx < 0 {
		return 0, false
	}
	return *p.ExtNeoDB.RelatedWith[idx].Value, true
}

// ExtractShelfStatus 从结构化 ext_neodb.relatedWith 中提取用户的标记状态（如 complete/wishlist）。
func (p Post) ExtractShelfStatus() string {
	if p.ExtNeoDB == nil {
		return ""
	}
	idx := slices.IndexFunc(p.ExtNeoDB.RelatedWith, func(r ExtNeoDBRelation) bool {
		return r.Type == "Status" && strings.TrimSpace(r.Status) != ""
	})
	if idx < 0 {
		return ""
	}
	return p.ExtNeoDB.RelatedWith[idx].Status
}

// ShelfRecord 表示用户书影音架中的单条收藏/标记记录。
type ShelfRecord struct {
	ShelfType   string    `json:"shelf_type"`
	Visibility  int       `json:"visibility"`
	PostID      int64     `json:"post_id"`
	Item        Item      `json:"item"`
	CreatedTime time.Time `json:"created_time"`
	CommentText *string   `json:"comment_text,omitempty"`
	RatingGrade *int      `json:"rating_grade,omitzero"`
	Tags        []string  `json:"tags,omitempty"`
}

// Collection 表示 NeoDB 用户创建的歌单、书单或片单摘要。
type Collection struct {
	UUID          string    `json:"uuid"`
	Title         string    `json:"title"`
	Brief         string    `json:"brief"`
	URL           string    `json:"url"`
	CoverImageURL string    `json:"cover_image_url"`
	CreatedTime   time.Time `json:"created_time"`
	UpdatedTime   time.Time `json:"updated_time"`
}

// FetchResult 表示通过外部链接反查 NeoDB 条目的结果；当远端触发异步抓取时 StatusCode 为 202 且 Item 为 nil。
type FetchResult struct {
	StatusCode int    `json:"status_code"`
	Message    string `json:"message,omitempty"`
	Item       *Item  `json:"item,omitempty"`
}
