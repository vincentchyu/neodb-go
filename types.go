package neodb

import (
	"bytes"
	"cmp"
	"encoding/json"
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
	CategoryPeople      Category = "people"
	CategoryCollection  Category = "collection"
	// CategoryMovieTV 仅用于目录搜索接口，表示同时检索电影与剧集。
	CategoryMovieTV Category = "movie,tv"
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

// ProgressType 表示书影音等作品的进度计量单位。
type ProgressType string

const (
	ProgressPage       ProgressType = "page"
	ProgressChapter    ProgressType = "chapter"
	ProgressPart       ProgressType = "part"
	ProgressEpisode    ProgressType = "episode"
	ProgressTrack      ProgressType = "track"
	ProgressCycle      ProgressType = "cycle"
	ProgressTimestamp  ProgressType = "timestamp"
	ProgressPercentage ProgressType = "percentage"
)

// ActionResult 表示 NeoDB 写操作或删除接口返回的通用结果（对齐 Result Schema）。
type ActionResult struct {
	Message string `json:"message,omitempty"`
}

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
	fallback := cmp.Or(i.DisplayTitle, i.Title)
	return PickLocalizedText(fallback, i.LocalizedTitle, DefaultZHLangPriority...)
}

// LocalizedDescriptionZH 按简体优先顺序返回条目中文简介，若缺失则回退至 Description 或 Brief。
func (i Item) LocalizedDescriptionZH() string {
	fallback := cmp.Or(i.Description, i.Brief)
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
	OpeningDate string `json:"opening_date,omitempty"`
	Year        int    `json:"year"`
	ReleaseYear int    `json:"release_year,omitzero"`
	PubYear     int    `json:"pub_year"`
	PubMonth    int    `json:"pub_month"`
}

// BestReleaseDate 提取最完整的发行或出版日期字符串（按 release_date -> opening_date -> pub_year-pub_month -> year -> release_year -> pub_year 降级）。
func (d ItemDetail) BestReleaseDate() string {
	if trimmed := strings.TrimSpace(d.ReleaseDate); trimmed != "" {
		return trimmed
	}
	if trimmed := strings.TrimSpace(d.OpeningDate); trimmed != "" {
		return trimmed
	}
	if d.PubYear > 0 && d.PubMonth > 0 {
		return fmt.Sprintf("%04d-%02d", d.PubYear, d.PubMonth)
	}
	if d.Year > 0 {
		return fmt.Sprintf("%04d", d.Year)
	}
	if d.ReleaseYear > 0 {
		return fmt.Sprintf("%04d", d.ReleaseYear)
	}
	if d.PubYear > 0 {
		return fmt.Sprintf("%04d", d.PubYear)
	}
	return ""
}

// AccountField 表示联邦账号资料页中的自定义扩展属性条目。
type AccountField struct {
	Name       string  `json:"name"`
	Value      string  `json:"value"`
	VerifiedAt *string `json:"verified_at,omitempty"`
}

// CustomEmoji 表示帖子或账号资料中引用的自定义表情。
type CustomEmoji struct {
	Shortcode       string `json:"shortcode"`
	URL             string `json:"url"`
	StaticURL       string `json:"static_url"`
	VisibleInPicker bool   `json:"visible_in_picker,omitzero"`
	Category        string `json:"category,omitempty"`
}

// MediaAttachment 表示动态中携带的媒体附件。
type MediaAttachment struct {
	ID          string         `json:"id"`
	Type        string         `json:"type"`
	URL         string         `json:"url"`
	PreviewURL  string         `json:"preview_url"`
	RemoteURL   *string        `json:"remote_url,omitempty"`
	Meta        map[string]any `json:"meta,omitempty"`
	Description *string        `json:"description,omitempty"`
	Blurhash    *string        `json:"blurhash,omitempty"`
}

// StatusMention 表示动态中被提及的用户。
type StatusMention struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	URL      string `json:"url"`
	Acct     string `json:"acct"`
}

// StatusTag 表示动态正文挂载的 Hashtag 标签。
type StatusTag struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// StatusApplication 表示发布动态的客户端应用元数据。
type StatusApplication struct {
	Name    *string `json:"name,omitempty"`
	Website *string `json:"website,omitempty"`
}

// AccountMoved 兼容 OpenAPI 中 Account.moved 的多态定义（boolean | Account | null）。
type AccountMoved struct {
	Account *Account
	Moved   bool
}

// UnmarshalJSON 兼容处理联邦账号迁移字段的布尔值、嵌套账号对象与 null。
func (m *AccountMoved) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*m = AccountMoved{}
		return nil
	}
	if trimmed[0] == '{' {
		var acc Account
		if err := json.Unmarshal(trimmed, &acc); err != nil {
			return err
		}
		m.Account = &acc
		m.Moved = true
		return nil
	}
	var flag bool
	if err := json.Unmarshal(trimmed, &flag); err != nil {
		return err
	}
	m.Account = nil
	m.Moved = flag
	return nil
}

// MarshalJSON 按当前承载值还原为嵌套账号对象或布尔状态。
func (m AccountMoved) MarshalJSON() ([]byte, error) {
	if m.Account != nil {
		return json.Marshal(m.Account)
	}
	return json.Marshal(m.Moved)
}

// FlexibleList 兼容 NeoDB / Fediverse 接口中同一字段返回 JSON 数组、单对象或 null 的异构形态。
type FlexibleList[T any] []T

// UnmarshalJSON 在遇到单对象时自动包装为单元素切片，遇到 null 时置为 nil。
func (l *FlexibleList[T]) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*l = nil
		return nil
	}
	if trimmed[0] == '[' {
		var items []T
		if err := json.Unmarshal(trimmed, &items); err != nil {
			return err
		}
		*l = items
		return nil
	}
	var single T
	if err := json.Unmarshal(trimmed, &single); err != nil {
		return err
	}
	*l = []T{single}
	return nil
}

// Account 表示发布动态或评论的 NeoDB / Fediverse 账号信息。
type Account struct {
	ID           string         `json:"id"`
	Username     string         `json:"username"`
	Acct         string         `json:"acct"`
	URL          string         `json:"url"`
	DisplayName  string         `json:"display_name"`
	Note         string         `json:"note"`
	Avatar       string         `json:"avatar"`
	AvatarStatic string         `json:"avatar_static,omitempty"`
	Header       string         `json:"header,omitempty"`
	HeaderStatic string         `json:"header_static,omitempty"`
	Locked       bool           `json:"locked,omitzero"`
	Fields       []AccountField `json:"fields,omitempty"`
	Emojis       []CustomEmoji  `json:"emojis,omitempty"`
	Bot          bool           `json:"bot,omitzero"`
	Group        bool           `json:"group,omitzero"`
	Discoverable bool           `json:"discoverable,omitzero"`
	Indexable    bool           `json:"indexable,omitzero"`
	Moved        *AccountMoved  `json:"moved,omitempty"`
	Suspended    bool           `json:"suspended,omitzero"`
	Limited      bool           `json:"limited,omitzero"`
	CreatedAt    string         `json:"created_at,omitempty"`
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
	Tag         FlexibleList[ExtNeoDBTag]      `json:"tag,omitempty"`
	RelatedWith FlexibleList[ExtNeoDBRelation] `json:"relatedWith,omitempty"`
}

// Post 表示条目动态接口返回的 Mastodon 兼容帖子与 NeoDB 结构化评价。
type Post struct {
	ID                 string             `json:"id"`
	URI                string             `json:"uri"`
	CreatedAt          time.Time          `json:"created_at"`
	Account            Account            `json:"account"`
	Content            string             `json:"content"`
	Visibility         string             `json:"visibility"`
	Sensitive          bool               `json:"sensitive"`
	SpoilerText        string             `json:"spoiler_text"`
	MediaAttachments   []MediaAttachment  `json:"media_attachments,omitempty"`
	Mentions           []StatusMention    `json:"mentions,omitempty"`
	Tags               []StatusTag        `json:"tags,omitempty"`
	Emojis             []CustomEmoji      `json:"emojis,omitempty"`
	FavouritesCount    int                `json:"favourites_count"`
	ReblogsCount       int                `json:"reblogs_count"`
	RepliesCount       int                `json:"replies_count"`
	URL                string             `json:"url"`
	InReplyToID        *string            `json:"in_reply_to_id,omitempty"`
	InReplyToAccountID *string            `json:"in_reply_to_account_id,omitempty"`
	Language           string             `json:"language"`
	Text               string             `json:"text"`
	EditedAt           *string            `json:"edited_at"`
	Favourited         bool               `json:"favourited,omitzero"`
	Reblogged          bool               `json:"reblogged,omitzero"`
	Muted              bool               `json:"muted,omitzero"`
	Bookmarked         bool               `json:"bookmarked,omitzero"`
	Pinned             bool               `json:"pinned,omitzero"`
	Application        *StatusApplication `json:"application,omitempty"`
	ExtNeoDB           *ExtNeoDB          `json:"ext_neodb,omitempty"`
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

// UserIdentity 表示 NeoDB 用户公开身份摘要（对齐 UserIdentitySchema）。
type UserIdentity struct {
	Username    string `json:"username"`
	URL         string `json:"url"`
	DisplayName string `json:"display_name"`
	Avatar      string `json:"avatar"`
}

// ShelfRecord 表示用户书影音架中的单条收藏/标记记录（对齐 MarkSchema）。
type ShelfRecord struct {
	ShelfType   string        `json:"shelf_type"`
	Visibility  int           `json:"visibility"`
	PostID      int64         `json:"post_id"` // OpenAPI MarkSchema.post_id 允许为 null（反序列化为零值 0），保持 int64 以兼容现有调用方。
	Item        Item          `json:"item"`
	Owner       *UserIdentity `json:"owner,omitempty"`
	CreatedTime time.Time     `json:"created_time"`
	CommentText *string       `json:"comment_text,omitempty"`
	RatingGrade *int          `json:"rating_grade,omitzero"`
	Tags        []string      `json:"tags,omitempty"`
}

// Collection 表示 NeoDB 用户创建的歌单、书单或片单摘要（对齐 CollectionSchema）。
type Collection struct {
	ID                  string         `json:"id,omitempty"`
	UUID                string         `json:"uuid"`
	URL                 string         `json:"url"`
	APIURL              string         `json:"api_url,omitempty"`
	Visibility          int            `json:"visibility,omitzero"`
	PostID              *int64         `json:"post_id,omitzero"`
	CreatedTime         time.Time      `json:"created_time"`
	UpdatedTime         time.Time      `json:"updated_time,omitzero"`
	Title               string         `json:"title"`
	Brief               string         `json:"brief"`
	Description         string         `json:"description,omitempty"`
	CoverImageURL       string         `json:"cover_image_url"`
	Cover               string         `json:"cover,omitempty"`
	HTMLContent         string         `json:"html_content,omitempty"`
	IsDynamic           bool           `json:"is_dynamic,omitzero"`
	Query               *string        `json:"query,omitempty"`
	ItemCountByCategory map[string]int `json:"item_count_by_category,omitempty"`
	Owner               *UserIdentity  `json:"owner,omitempty"`
}

// FetchResult 表示通过外部链接反查 NeoDB 条目的结果；当远端触发异步抓取时 StatusCode 为 202 且 Item 为 nil。
type FetchResult struct {
	StatusCode int    `json:"status_code"`
	Message    string `json:"message,omitempty"`
	Item       *Item  `json:"item,omitempty"`
}
