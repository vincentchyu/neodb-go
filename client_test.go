package neodb

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestClientSearchAndCatalog(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/catalog/search":
			if got := r.URL.Query().Get("query"); got != "白象 如意里" {
				t.Errorf("unexpected query param: %q", got)
			}
			if got := r.URL.Query().Get("category"); got != "music" {
				t.Errorf("unexpected category param: %q", got)
			}
			if got := r.URL.Query().Get("page"); got != "2" {
				t.Errorf("unexpected page param: %q", got)
			}
			_, _ = io.WriteString(w, `{
				"data": [{
					"uuid": "7VVMknuzuiYJnk9bunjO4A",
					"display_title": "如意里",
					"category": "music",
					"rating": 8.0,
					"rating_count": 23
				}],
				"pages": 2,
				"count": 1
			}`)
		case "/album/7VVMknuzuiYJnk9bunjO4A":
			_, _ = io.WriteString(w, `{
				"id": "https://neodb.social/album/7VVMknuzuiYJnk9bunjO4A",
				"type": "Album",
				"uuid": "7VVMknuzuiYJnk9bunjO4A",
				"category": "music",
				"display_title": "如意里",
				"title": "Ruyi Lane",
				"description": "fallback description",
				"localized_title": [{"lang": "en", "text": "Ruyi Lane"}, {"lang": "zh-cn", "text": "如意里"}],
				"localized_description": [{"lang": "zh-CN", "text": "南京白象乐队配乐朗诵专辑"}],
				"rating": 8.0,
				"rating_count": 23,
				"rating_distribution": [4, 0, 13, 57, 26],
				"tags": ["摇滚", "南京", "兵马司"],
				"credits": [{"role": "artist", "name": "白象", "character_name": "", "person_url": null}],
				"genre": ["rock"],
				"artist": ["白象"],
				"company": ["兵马司唱片 Maybe Mars"],
				"release_date": "2020-01-13",
				"track_list": "1. 路口左拐就是如意里"
			}`)
		case "/book/book-1":
			_, _ = io.WriteString(w, `{
				"uuid": "book-1",
				"title": "Test Book",
				"pub_year": 2021,
				"pub_month": 5
			}`)
		case "/catalog/item/7VVMknuzuiYJnk9bunjO4A/similar":
			if got := r.URL.Query().Get("limit"); got != "5" {
				t.Errorf("unexpected limit param: %q", got)
			}
			_, _ = io.WriteString(w, `{"data": [{"uuid": "sim-1", "display_title": "相似专辑"}], "pages": 1, "count": 1}`)
		case "/item/7VVMknuzuiYJnk9bunjO4A/collection/":
			_, _ = io.WriteString(w, `{
				"data": [{
					"id": "https://neodb.social/collection/col-1",
					"uuid": "col-1",
					"title": "华语独立佳作",
					"description": "精选独立音乐专辑",
					"is_dynamic": true,
					"item_count_by_category": {"music": 12},
					"owner": {"username": "curator", "display_name": "策展人", "url": "https://neodb.social/users/curator"}
				}],
				"pages": 1,
				"count": 1
			}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithUserAgent("test-agent/1.0"))

	searchResp, err := client.Search(t.Context(), SearchParams{
		Query:    "白象 如意里",
		Category: CategoryMusic,
		Page:     2,
	})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if searchResp.Count != 1 || len(searchResp.Data) != 1 || searchResp.Data[0].UUID != "7VVMknuzuiYJnk9bunjO4A" {
		t.Fatalf("unexpected search response: %+v", searchResp)
	}

	album, err := client.GetAlbum(t.Context(), "7VVMknuzuiYJnk9bunjO4A")
	if err != nil {
		t.Fatalf("GetAlbum failed: %v", err)
	}
	if album.LocalizedTitleZH() != "如意里" {
		t.Errorf("unexpected LocalizedTitleZH: %q", album.LocalizedTitleZH())
	}
	if album.LocalizedDescriptionZH() != "南京白象乐队配乐朗诵专辑" {
		t.Errorf("unexpected LocalizedDescriptionZH: %q", album.LocalizedDescriptionZH())
	}
	if album.Rating == nil || *album.Rating != 8.0 || len(album.RatingDistribution) != 5 {
		t.Errorf("unexpected rating fields: rating=%v dist=%v", album.Rating, album.RatingDistribution)
	}
	if len(album.Tags) != 3 || len(album.Company) != 1 || album.Company[0] != "兵马司唱片 Maybe Mars" {
		t.Errorf("unexpected album metadata: tags=%v company=%v", album.Tags, album.Company)
	}

	musicDetail, err := client.GetItemDetail(t.Context(), CategoryMusic, "7VVMknuzuiYJnk9bunjO4A")
	if err != nil {
		t.Fatalf("GetItemDetail(music) failed: %v", err)
	}
	if musicDetail.BestReleaseDate() != "2020-01-13" {
		t.Errorf("unexpected music BestReleaseDate: %q", musicDetail.BestReleaseDate())
	}

	bookDetail, err := client.GetItemDetail(t.Context(), CategoryBook, "book-1")
	if err != nil {
		t.Fatalf("GetItemDetail(book) failed: %v", err)
	}
	if bookDetail.BestReleaseDate() != "2021-05" {
		t.Errorf("unexpected book BestReleaseDate: %q", bookDetail.BestReleaseDate())
	}

	if _, err := client.GetItemDetail(t.Context(), Category("unknown"), "id-1"); !errors.Is(err, ErrUnsupportedCategory) {
		t.Errorf("expected ErrUnsupportedCategory, got %v", err)
	}

	similar, err := client.GetSimilarItems(t.Context(), "7VVMknuzuiYJnk9bunjO4A", 5)
	if err != nil || len(similar) != 1 || similar[0].UUID != "sim-1" {
		t.Fatalf("unexpected GetSimilarItems result: similar=%+v err=%v", similar, err)
	}

	cols, err := client.ListItemCollections(t.Context(), "7VVMknuzuiYJnk9bunjO4A", 1, 10)
	if err != nil || len(cols.Data) != 1 || cols.Data[0].Title != "华语独立佳作" {
		t.Fatalf("unexpected ListItemCollections result: cols=%+v err=%v", cols, err)
	}
	if !cols.Data[0].IsDynamic || cols.Data[0].Description != "精选独立音乐专辑" || cols.Data[0].Owner == nil || cols.Data[0].Owner.Username != "curator" {
		t.Fatalf("unexpected collection metadata: %+v", cols.Data[0])
	}
}

func TestPickLocalizedTextAndItemDetailReleaseDate(t *testing.T) {
	t.Parallel()

	item := Item{
		Title:       "Original Title",
		Description: "Original Desc",
		LocalizedTitle: []LocalizedText{
			{Lang: "zh-tw", Text: "繁體標題"},
			{Lang: "zh-hans", Text: "简体标题"},
		},
	}
	if got := item.LocalizedTitleZH(); got != "简体标题" {
		t.Errorf("expected 简体标题, got %q", got)
	}
	if got := item.LocalizedDescriptionZH(); got != "Original Desc" {
		t.Errorf("expected fallback Original Desc, got %q", got)
	}

	cases := []struct {
		name   string
		detail ItemDetail
		want   string
	}{
		{name: "release_date", detail: ItemDetail{ReleaseDate: "2020-01-13", Year: 2019}, want: "2020-01-13"},
		{name: "opening_date", detail: ItemDetail{OpeningDate: "2024-06-01", PubYear: 2023}, want: "2024-06-01"},
		{name: "pub_year_month", detail: ItemDetail{PubYear: 2022, PubMonth: 3, Year: 2020}, want: "2022-03"},
		{name: "year_only", detail: ItemDetail{Year: 2018, PubYear: 2017}, want: "2018"},
		{name: "release_year_only", detail: ItemDetail{ReleaseYear: 2023, PubYear: 2017}, want: "2023"},
		{name: "pub_year_only", detail: ItemDetail{PubYear: 2016}, want: "2016"},
		{name: "empty", detail: ItemDetail{}, want: ""},
	}
	for _, tc := range cases {
		if got := tc.detail.BestReleaseDate(); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestListItemPostsAndExtractions(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/item/7VVMknuzuiYJnk9bunjO4A/posts/" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if got := r.URL.Query().Get("type"); got != "comment" {
			t.Errorf("unexpected type param: %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{
			"data": [
				{
					"id": "p1",
					"favourites_count": 3,
					"account": {"username": "earth"},
					"content": "<p>HTML noisy content</p>",
					"ext_neodb": {
						"relatedWith": [
							{"type": "Status", "status": "complete"},
							{"type": "Comment", "content": "器乐极好，念白故事很有画面感"},
							{"type": "Rating", "value": 10, "best": 10, "worst": 1}
						]
					}
				},
				{
					"id": "p2",
					"account": {"username": "reviewer"},
					"ext_neodb": {
						"relatedWith": [
							{"type": "Review", "content": "# 长评标题\n\n完整 Markdown 正文"}
						]
					}
				}
			],
			"pages": 1,
			"count": 2
		}`)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL))
	resp, err := client.ListItemPosts(t.Context(), "7VVMknuzuiYJnk9bunjO4A", ListPostsParams{Type: PostTypeComment})
	if err != nil {
		t.Fatalf("ListItemPosts failed: %v", err)
	}
	if len(resp.Data) != 2 {
		t.Fatalf("expected 2 posts, got %d", len(resp.Data))
	}

	p1 := resp.Data[0]
	if got := p1.ExtractComment(); got != "器乐极好，念白故事很有画面感" {
		t.Errorf("unexpected ExtractComment: %q", got)
	}
	if got := p1.ExtractShelfStatus(); got != "complete" {
		t.Errorf("unexpected ExtractShelfStatus: %q", got)
	}
	rating, ok := p1.ExtractRating()
	if !ok || rating != 10 {
		t.Errorf("unexpected ExtractRating: rating=%d ok=%v", rating, ok)
	}

	p2 := resp.Data[1]
	if got := p2.ExtractReview(); !strings.Contains(got, "完整 Markdown 正文") {
		t.Errorf("unexpected ExtractReview: %q", got)
	}
	if _, ok := p2.ExtractRating(); ok {
		t.Errorf("expected no rating on p2")
	}
}

func TestShelfAuthAndPagination(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/me/shelf/complete" {
			if got := r.Header.Get("Authorization"); got != "Bearer secret-token" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = io.WriteString(w, `{"detail":"Invalid token"}`)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.URL.Query().Get("page") {
			case "1":
				_, _ = io.WriteString(w, `{
					"data": [{"shelf_type": "complete", "post_id": 1, "item": {"uuid": "a1", "title": "Album 1"}}],
					"pages": 2,
					"count": 2
				}`)
			case "2":
				_, _ = io.WriteString(w, `{
					"data": [{"shelf_type": "complete", "post_id": 2, "item": {"uuid": "a2", "title": "Album 2"}}],
					"pages": 2,
					"count": 2
				}`)
			default:
				_, _ = io.WriteString(w, `{"data": [], "pages": 2, "count": 2}`)
			}
			return
		}
		if r.URL.Path == "/user/vincentchyu/shelf/complete" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"data": [{"shelf_type": "complete", "post_id": 9, "item": {"uuid": "u1"}}], "pages": 1, "count": 1}`)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	anonClient := NewClient(WithBaseURL(srv.URL))
	if _, err := anonClient.ListMyShelf(t.Context(), ShelfComplete, ListShelfParams{}); !errors.Is(err, ErrTokenRequired) {
		t.Fatalf("expected ErrTokenRequired, got %v", err)
	}

	userShelf, err := anonClient.ListUserShelf(t.Context(), "vincentchyu", ShelfComplete, ListShelfParams{Category: CategoryMusic})
	if err != nil || len(userShelf.Data) != 1 || userShelf.Data[0].Item.UUID != "u1" {
		t.Fatalf("unexpected ListUserShelf result: %+v err=%v", userShelf, err)
	}

	authedClient := NewClient(WithBaseURL(srv.URL), WithToken("secret-token"))
	all, err := authedClient.ListAllMyShelf(t.Context(), ShelfComplete, CategoryMusic)
	if err != nil {
		t.Fatalf("ListAllMyShelf failed: %v", err)
	}
	if len(all) != 2 || all[0].Item.UUID != "a1" || all[1].Item.UUID != "a2" {
		t.Fatalf("unexpected ListAllMyShelf items: %+v", all)
	}
}

func TestFetchByURLAndErrorHelpers(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/catalog/fetch":
			target := r.URL.Query().Get("url")
			if strings.Contains(target, "musicbrainz") {
				w.WriteHeader(http.StatusAccepted)
				_, _ = io.WriteString(w, `{"message": "Fetch in progress"}`)
				return
			}
			_, _ = io.WriteString(w, `{"uuid": "7VVMknuzuiYJnk9bunjO4A", "display_title": "如意里"}`)
		case "/album/missing":
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"detail": "Not found."}`)
		case "/album/rate-limit":
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = io.WriteString(w, `{"message": "Too Many Requests"}`)
		case "/album/unauth":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, `{"detail": "Authentication credentials were not provided."}`)
		}
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL))

	res200, err := client.FetchByURL(t.Context(), "https://music.douban.com/subject/34947296/")
	if err != nil {
		t.Fatalf("FetchByURL(200) failed: %v", err)
	}
	if res200.StatusCode != http.StatusOK || res200.Item == nil || res200.Item.UUID != "7VVMknuzuiYJnk9bunjO4A" {
		t.Fatalf("unexpected FetchByURL(200) result: %+v", res200)
	}

	res202, err := client.FetchByURL(t.Context(), "https://musicbrainz.org/release-group/b1392450")
	if err != nil {
		t.Fatalf("FetchByURL(202) failed: %v", err)
	}
	if res202.StatusCode != http.StatusAccepted || res202.Item != nil || res202.Message != "Fetch in progress" {
		t.Fatalf("unexpected FetchByURL(202) result: %+v", res202)
	}

	if _, err := client.GetAlbum(t.Context(), "missing"); !IsNotFound(err) {
		t.Errorf("expected IsNotFound(err) == true, got %v", err)
	}
	if _, err := client.GetAlbum(t.Context(), "rate-limit"); !IsRateLimited(err) {
		t.Errorf("expected IsRateLimited(err) == true, got %v", err)
	}
	if _, err := client.GetAlbum(t.Context(), "unauth"); !IsUnauthorized(err) {
		t.Errorf("expected IsUnauthorized(err) == true, got %v", err)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestRateLimitCancelAndCustomHTTPClient(t *testing.T) {
	t.Parallel()

	var customCalls atomic.Int32
	customHTTP := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			customCalls.Add(1)
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(`{"uuid":"ok-1","display_title":"Custom"}`)),
			}, nil
		}),
	}

	client := NewClient(
		WithHTTPClient(customHTTP),
		WithTimeout(3*time.Second),
		WithRequestInterval(80*time.Millisecond),
	)

	if _, err := client.GetAlbum(t.Context(), "ok-1"); err != nil {
		t.Fatalf("first GetAlbum failed: %v", err)
	}
	if customCalls.Load() != 1 {
		t.Fatalf("expected custom http client to be called once, got %d", customCalls.Load())
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := client.GetAlbum(ctx, "ok-1"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled during rate limit wait, got %v", err)
	}
}

func TestListItemPostsFlexibleExtNeoDBAndAccountMoved(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/item/2JijjtZBJhIH8uahKKKQtz/posts/" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{
			"data": [
				{
					"id": "p-array",
					"account": {"username": "u1", "moved": false},
					"ext_neodb": {
						"tag": [{"href": "https://neodb.social/album/2JijjtZBJhIH8uahKKKQtz", "name": "OK Computer", "type": "Album"}],
						"relatedWith": [{"type": "Comment", "content": "数组标签短评"}, {"type": "Rating", "value": 9}]
					}
				},
				{
					"id": "p-single-obj",
					"account": {"username": "u2", "moved": null},
					"ext_neodb": {
						"tag": {"href": "https://neodb.deadvey.com/album/6t8tN1J6VL7P5ANYkf6tVX", "name": "OK Computer", "type": "Album"},
						"relatedWith": {"type": "Comment", "content": "单对象标签与关系短评"}
					}
				},
				{
					"id": "p-null-tag",
					"account": {"username": "u3", "moved": {"id": "acc-new", "username": "u3_new"}},
					"ext_neodb": {
						"tag": null,
						"relatedWith": [{"type": "Comment", "content": "账号已迁移短评"}, {"type": "Rating", "value": 10}]
					}
				}
			],
			"pages": 1,
			"count": 3
		}`)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL))
	resp, err := client.ListItemPosts(t.Context(), "2JijjtZBJhIH8uahKKKQtz", ListPostsParams{Type: PostTypeComment})
	if err != nil {
		t.Fatalf("ListItemPosts failed on flexible ext_neodb/moved payload: %v", err)
	}
	if len(resp.Data) != 3 {
		t.Fatalf("expected 3 posts, got %d", len(resp.Data))
	}

	if len(resp.Data[0].ExtNeoDB.Tag) != 1 || resp.Data[0].ExtractComment() != "数组标签短评" {
		t.Errorf("unexpected p0 decode: %+v", resp.Data[0])
	}
	if resp.Data[0].Account.Moved == nil || resp.Data[0].Account.Moved.Moved {
		t.Errorf("expected p0 moved=false, got %+v", resp.Data[0].Account.Moved)
	}

	if len(resp.Data[1].ExtNeoDB.Tag) != 1 || resp.Data[1].ExtNeoDB.Tag[0].Name != "OK Computer" {
		t.Errorf("expected single object tag wrapped to slice, got %+v", resp.Data[1].ExtNeoDB.Tag)
	}
	if got := resp.Data[1].ExtractComment(); got != "单对象标签与关系短评" {
		t.Errorf("expected single object relatedWith decoded, got %q", got)
	}

	if resp.Data[2].ExtNeoDB.Tag != nil {
		t.Errorf("expected null tag to decode as nil, got %+v", resp.Data[2].ExtNeoDB.Tag)
	}
	if resp.Data[2].Account.Moved == nil || !resp.Data[2].Account.Moved.Moved || resp.Data[2].Account.Moved.Account == nil || resp.Data[2].Account.Moved.Account.Username != "u3_new" {
		t.Errorf("expected nested moved account decoded, got %+v", resp.Data[2].Account.Moved)
	}
	if rating, ok := resp.Data[2].ExtractRating(); !ok || rating != 10 {
		t.Errorf("unexpected rating on p2: rating=%d ok=%v", rating, ok)
	}
}
