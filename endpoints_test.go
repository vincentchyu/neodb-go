package neodb

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUserAndAuthEndpoints(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/me", "/me/preference", "/token":
			if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			switch r.URL.Path {
			case "/me":
				_, _ = io.WriteString(w, `{"username":"vincent","display_name":"Vincent","external_accounts":[{"platform":"mastodon","handle":"@v@m.io","url":null}],"roles":["member"]}`)
			case "/me/preference":
				_, _ = io.WriteString(w, `{"default_crosspost":true,"default_visibility":0,"hidden_categories":["game"],"catalog_languages":["zh-hans"],"language":"zh-hans"}`)
			case "/token":
				_, _ = io.WriteString(w, `{"active":true}`)
			}
		case "/user/vincent":
			_, _ = io.WriteString(w, `{"username":"vincent","display_name":"Vincent","external_accounts":[],"roles":[]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	anon := NewClient(WithBaseURL(srv.URL))
	if _, err := anon.GetMe(t.Context()); !errors.Is(err, ErrTokenRequired) {
		t.Fatalf("expected ErrTokenRequired for GetMe, got %v", err)
	}
	if _, err := anon.GetMyPreference(t.Context()); !errors.Is(err, ErrTokenRequired) {
		t.Fatalf("expected ErrTokenRequired for GetMyPreference, got %v", err)
	}
	if _, err := anon.GetTokenInfo(t.Context()); !errors.Is(err, ErrTokenRequired) {
		t.Fatalf("expected ErrTokenRequired for GetTokenInfo, got %v", err)
	}
	if _, err := anon.GetUser(t.Context(), "  "); !errors.Is(err, ErrEmptyHandle) {
		t.Fatalf("expected ErrEmptyHandle for GetUser, got %v", err)
	}

	pubUser, err := anon.GetUser(t.Context(), "vincent")
	if err != nil || pubUser.Username != "vincent" {
		t.Fatalf("unexpected GetUser result: %+v err=%v", pubUser, err)
	}

	authed := NewClient(WithBaseURL(srv.URL), WithToken("test-token"))
	me, err := authed.GetMe(t.Context())
	if err != nil || me.DisplayName != "Vincent" || len(me.ExternalAccounts) != 1 || me.ExternalAccounts[0].Platform != "mastodon" {
		t.Fatalf("unexpected GetMe result: %+v err=%v", me, err)
	}
	pref, err := authed.GetMyPreference(t.Context())
	if err != nil || !pref.DefaultCrosspost || pref.Language != "zh-hans" {
		t.Fatalf("unexpected GetMyPreference result: %+v err=%v", pref, err)
	}
	tok, err := authed.GetTokenInfo(t.Context())
	if err != nil || !tok.Active {
		t.Fatalf("unexpected GetTokenInfo result: %+v err=%v", tok, err)
	}
}

func TestShelfWriteLogsAndProgressEndpoints(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/me/shelf/item/item-1":
			_, _ = io.WriteString(w, `{"shelf_type":"complete","visibility":0,"post_id":12,"item":{"uuid":"item-1","title":"Album 1"}}`)
		case r.Method == http.MethodPost && r.URL.Path == "/me/shelf/item/item-1":
			var body MarkInput
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode MarkInput failed: %v", err)
			}
			if body.ShelfType != ShelfComplete || body.RatingGrade == nil || *body.RatingGrade != 9 {
				t.Errorf("unexpected MarkInput: %+v", body)
			}
			_, _ = io.WriteString(w, `{"message":"ok"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/me/shelf/item/item-1":
			_, _ = io.WriteString(w, `{"message":"deleted"}`)
		case r.Method == http.MethodGet && r.URL.Path == "/me/shelf/items/item-1,item-2":
			_, _ = io.WriteString(w, `[{"shelf_type":"complete","item":{"uuid":"item-1"}},{"shelf_type":"wishlist","item":{"uuid":"item-2"}}]`)
		case r.Method == http.MethodGet && r.URL.Path == "/me/shelf/item/item-1/logs":
			if r.URL.Query().Get("page") != "2" || r.URL.Query().Get("page_size") != "5" {
				t.Errorf("unexpected logs query: %s", r.URL.RawQuery)
			}
			_, _ = io.WriteString(w, `{"data":[{"shelf_type":"progress","timestamp":"2026-01-01T10:00:00Z","progress_type":"episode","progress_value":"3"}],"pages":1,"count":1}`)
		case r.Method == http.MethodGet && r.URL.Path == "/me/shelf/item/item-1/progress":
			_, _ = io.WriteString(w, `{"type":"page","value":"120"}`)
		case r.Method == http.MethodPost && r.URL.Path == "/me/shelf/item/item-1/progress":
			var body ProgressInput
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode ProgressInput failed: %v", err)
			}
			if body.Type == nil || *body.Type != ProgressPage || body.Value == nil || *body.Value != "150" {
				t.Errorf("unexpected ProgressInput: %+v", body)
			}
			_, _ = io.WriteString(w, `{"type":"page","value":"150"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/me/shelf/item/item-1/progress":
			_, _ = io.WriteString(w, `{"message":"progress cleared"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithToken("tok"))

	if _, err := client.GetMyMark(t.Context(), ""); !errors.Is(err, ErrEmptyUUID) {
		t.Fatalf("expected ErrEmptyUUID, got %v", err)
	}
	if _, err := client.GetMyMarksByItems(t.Context(), []string{"", "  "}); !errors.Is(err, ErrEmptyUUID) {
		t.Fatalf("expected ErrEmptyUUID for empty slice, got %v", err)
	}

	mark, err := client.GetMyMark(t.Context(), "item-1")
	if err != nil || mark.Item.UUID != "item-1" {
		t.Fatalf("unexpected GetMyMark: %+v err=%v", mark, err)
	}

	grade := 9
	res, err := client.MarkItem(t.Context(), "item-1", MarkInput{
		ShelfType:   ShelfComplete,
		Visibility:  0,
		CommentText: "好专辑",
		RatingGrade: &grade,
	})
	if err != nil || res.Message != "ok" {
		t.Fatalf("unexpected MarkItem: %+v err=%v", res, err)
	}

	batch, err := client.GetMyMarksByItems(t.Context(), []string{"item-1", "item-1", "item-2"})
	if err != nil || len(batch) != 2 {
		t.Fatalf("unexpected GetMyMarksByItems: %+v err=%v", batch, err)
	}

	logs, err := client.ListMyMarkLogs(t.Context(), "item-1", 2, 5)
	if err != nil || len(logs.Data) != 1 || logs.Data[0].ProgressValue == nil || *logs.Data[0].ProgressValue != "3" {
		t.Fatalf("unexpected ListMyMarkLogs: %+v err=%v", logs, err)
	}

	prog, err := client.GetItemProgress(t.Context(), "item-1")
	if err != nil || prog.Type == nil || *prog.Type != ProgressPage || *prog.Value != "120" {
		t.Fatalf("unexpected GetItemProgress: %+v err=%v", prog, err)
	}

	pt := ProgressPage
	pv := "150"
	updatedProg, err := client.SetItemProgress(t.Context(), "item-1", ProgressInput{Type: &pt, Value: &pv})
	if err != nil || updatedProg.Value == nil || *updatedProg.Value != "150" {
		t.Fatalf("unexpected SetItemProgress: %+v err=%v", updatedProg, err)
	}

	delProg, err := client.DeleteItemProgress(t.Context(), "item-1")
	if err != nil || delProg.Message != "progress cleared" {
		t.Fatalf("unexpected DeleteItemProgress: %+v err=%v", delProg, err)
	}

	delMark, err := client.DeleteMark(t.Context(), "item-1")
	if err != nil || delMark.Message != "deleted" {
		t.Fatalf("unexpected DeleteMark: %+v err=%v", delMark, err)
	}
}

func TestReviewAndNoteEndpoints(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/review/rev-1":
			_, _ = io.WriteString(w, `{"uuid":"rev-1","title":"深度长评","content":"正文","owner":{"username":"alice"}}`)
		case r.Header.Get("Authorization") != "Bearer tok":
			w.WriteHeader(http.StatusUnauthorized)
		case r.Method == http.MethodGet && r.URL.Path == "/me/review/":
			if r.URL.Query().Get("category") != "music" {
				t.Errorf("unexpected category query: %s", r.URL.RawQuery)
			}
			_, _ = io.WriteString(w, `{"data":[{"uuid":"rev-1","title":"深度长评","content":"正文"}],"pages":1,"count":1}`)
		case r.Method == http.MethodGet && r.URL.Path == "/me/review/item/item-1":
			_, _ = io.WriteString(w, `{"uuid":"rev-1","title":"深度长评","content":"正文"}`)
		case r.Method == http.MethodPost && r.URL.Path == "/me/review/item/item-1":
			var body ReviewInput
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode ReviewInput failed: %v", err)
			}
			if body.Title != "新标题" || body.Content != "长评正文" {
				t.Errorf("unexpected ReviewInput: %+v", body)
			}
			_, _ = io.WriteString(w, `{"message":"saved"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/me/review/item/item-1":
			_, _ = io.WriteString(w, `{"message":"review deleted"}`)
		case r.Method == http.MethodGet && r.URL.Path == "/me/note/item/item-1/":
			_, _ = io.WriteString(w, `{"data":[{"uuid":"note-1","content":"第3章笔记","progress_type":"chapter","progress_value":"3"}],"pages":1,"count":1}`)
		case r.Method == http.MethodPost && r.URL.Path == "/me/note/item/item-1/":
			var body NoteInput
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode NoteInput failed: %v", err)
			}
			_, _ = io.WriteString(w, `{"uuid":"note-1","content":"`+body.Content+`"}`)
		case r.Method == http.MethodPut && r.URL.Path == "/me/note/note-1":
			var body NoteInput
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode NoteInput update failed: %v", err)
			}
			_, _ = io.WriteString(w, `{"uuid":"note-1","content":"`+body.Content+`"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/me/note/note-1":
			_, _ = io.WriteString(w, `{"message":"note deleted"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	anon := NewClient(WithBaseURL(srv.URL))
	pubRev, err := anon.GetReview(t.Context(), "rev-1")
	if err != nil || pubRev.Title != "深度长评" {
		t.Fatalf("unexpected GetReview: %+v err=%v", pubRev, err)
	}
	if _, err := anon.ListMyReviews(t.Context(), ListReviewsParams{}); !errors.Is(err, ErrTokenRequired) {
		t.Fatalf("expected ErrTokenRequired, got %v", err)
	}
	if _, err := anon.ListItemNotes(t.Context(), "item-1", 1, 10); !errors.Is(err, ErrTokenRequired) {
		t.Fatalf("expected ErrTokenRequired for ListItemNotes, got %v", err)
	}

	authed := NewClient(WithBaseURL(srv.URL), WithToken("tok"))
	revs, err := authed.ListMyReviews(t.Context(), ListReviewsParams{Category: CategoryMusic, Page: 1, PageSize: 10})
	if err != nil || len(revs.Data) != 1 {
		t.Fatalf("unexpected ListMyReviews: %+v err=%v", revs, err)
	}
	myRev, err := authed.GetMyReviewByItem(t.Context(), "item-1")
	if err != nil || myRev.UUID != "rev-1" {
		t.Fatalf("unexpected GetMyReviewByItem: %+v err=%v", myRev, err)
	}
	if res, err := authed.UpsertReview(t.Context(), "item-1", ReviewInput{Title: "新标题", Content: "长评正文"}); err != nil || res.Message != "saved" {
		t.Fatalf("unexpected UpsertReview: %+v err=%v", res, err)
	}
	if res, err := authed.DeleteReview(t.Context(), "item-1"); err != nil || res.Message != "review deleted" {
		t.Fatalf("unexpected DeleteReview: %+v err=%v", res, err)
	}

	notes, err := authed.ListItemNotes(t.Context(), "item-1", 1, 10)
	if err != nil || len(notes.Data) != 1 || notes.Data[0].UUID != "note-1" {
		t.Fatalf("unexpected ListItemNotes: %+v err=%v", notes, err)
	}
	createdNote, err := authed.CreateItemNote(t.Context(), "item-1", NoteInput{Title: "标题", Content: "新建笔记"})
	if err != nil || createdNote.Content != "新建笔记" {
		t.Fatalf("unexpected CreateItemNote: %+v err=%v", createdNote, err)
	}
	updatedNote, err := authed.UpdateNote(t.Context(), "note-1", NoteInput{Title: "标题", Content: "更新笔记"})
	if err != nil || updatedNote.Content != "更新笔记" {
		t.Fatalf("unexpected UpdateNote: %+v err=%v", updatedNote, err)
	}
	if res, err := authed.DeleteNote(t.Context(), "note-1"); err != nil || res.Message != "note deleted" {
		t.Fatalf("unexpected DeleteNote: %+v err=%v", res, err)
	}
}

func TestCollectionPeopleAndTrendingEndpoints(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/collection/col-1":
			_, _ = io.WriteString(w, `{"uuid":"col-1","title":"独立精选"}`)
		case r.Method == http.MethodGet && r.URL.Path == "/collection/col-1/item/":
			_, _ = io.WriteString(w, `{"data":[{"item":{"uuid":"item-1","title":"专辑1"},"note":"推荐理由"}],"pages":1,"count":1}`)
		case r.Method == http.MethodGet && r.URL.Path == "/collection/search":
			if r.URL.Query().Get("query") != "独立" {
				t.Errorf("unexpected collection search query: %s", r.URL.RawQuery)
			}
			_, _ = io.WriteString(w, `{"data":[{"uuid":"col-1","title":"独立精选"}],"pages":1,"count":1}`)
		case r.Method == http.MethodGet && r.URL.Path == "/user/alice/collection/":
			_, _ = io.WriteString(w, `{"data":[{"uuid":"col-1","title":"独立精选"}],"pages":1,"count":1}`)
		case r.Method == http.MethodGet && r.URL.Path == "/people/ppl-1":
			_, _ = io.WriteString(w, `{"uuid":"ppl-1","people_type":"Person","display_name":"坂本龙一","name":"Ryuichi Sakamoto"}`)
		case r.Method == http.MethodGet && r.URL.Path == "/trending/music/":
			_, _ = io.WriteString(w, `[{"uuid":"m-1","display_title":"热门专辑"}]`)
		case r.Method == http.MethodGet && r.URL.Path == "/trending/collection/":
			_, _ = io.WriteString(w, `[{"uuid":"col-1","title":"热门歌单"}]`)
		case r.Method == http.MethodGet && r.URL.Path == "/trending/tag/":
			_, _ = io.WriteString(w, `["摇滚","独立"]`)
		case r.Method == http.MethodGet && r.URL.Path == "/catalog/gallery/":
			_, _ = io.WriteString(w, `[{"name":"music","items":[{"uuid":"m-1","display_title":"画廊专辑"}]}]`)
		case r.Header.Get("Authorization") != "Bearer tok":
			w.WriteHeader(http.StatusUnauthorized)
		case r.Method == http.MethodGet && r.URL.Path == "/me/collection/":
			_, _ = io.WriteString(w, `{"data":[{"uuid":"col-1","title":"我的歌单"}],"pages":1,"count":1}`)
		case r.Method == http.MethodPost && r.URL.Path == "/me/collection/":
			_, _ = io.WriteString(w, `{"uuid":"col-2","title":"新建歌单"}`)
		case r.Method == http.MethodPut && r.URL.Path == "/me/collection/col-2":
			_, _ = io.WriteString(w, `{"uuid":"col-2","title":"修改歌单"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/me/collection/col-2":
			_, _ = io.WriteString(w, `{"message":"collection deleted"}`)
		case r.Method == http.MethodPost && r.URL.Path == "/me/collection/col-1/item/":
			_, _ = io.WriteString(w, `{"message":"added"}`)
		case r.Method == http.MethodPut && r.URL.Path == "/me/collection/col-1/item/item-1":
			_, _ = io.WriteString(w, `{"message":"note updated"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/me/collection/col-1/item/item-1":
			_, _ = io.WriteString(w, `{"message":"item removed"}`)
		case r.Method == http.MethodPost && r.URL.Path == "/me/collection/col-1/reorder_items":
			var body CollectionItemReorderInput
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode reorder body failed: %v", err)
			}
			if len(body.ItemUUIDs) != 2 || body.ItemUUIDs[0] != "item-2" {
				t.Errorf("unexpected reorder body: %+v", body)
			}
			_, _ = io.WriteString(w, `{"message":"reordered"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	anon := NewClient(WithBaseURL(srv.URL))
	if col, err := anon.GetCollection(t.Context(), "col-1"); err != nil || col.Title != "独立精选" {
		t.Fatalf("unexpected GetCollection: %+v err=%v", col, err)
	}
	if items, err := anon.ListCollectionItems(t.Context(), "col-1", 1, 10); err != nil || len(items.Data) != 1 || items.Data[0].Note != "推荐理由" {
		t.Fatalf("unexpected ListCollectionItems: %+v err=%v", items, err)
	}
	if _, err := anon.SearchCollections(t.Context(), "", 1); !errors.Is(err, ErrEmptyQuery) {
		t.Fatalf("expected ErrEmptyQuery, got %v", err)
	}
	if cols, err := anon.SearchCollections(t.Context(), "独立", 1); err != nil || len(cols.Data) != 1 {
		t.Fatalf("unexpected SearchCollections: %+v err=%v", cols, err)
	}
	if cols, err := anon.ListUserCollections(t.Context(), "alice", 1, 10); err != nil || len(cols.Data) != 1 {
		t.Fatalf("unexpected ListUserCollections: %+v err=%v", cols, err)
	}
	if ppl, err := anon.GetPeople(t.Context(), "ppl-1"); err != nil || ppl.DisplayName != "坂本龙一" {
		t.Fatalf("unexpected GetPeople: %+v err=%v", ppl, err)
	}
	if _, err := anon.ListTrending(t.Context(), CategoryPeople); !errors.Is(err, ErrUnsupportedCategory) {
		t.Fatalf("expected ErrUnsupportedCategory for CategoryPeople trending, got %v", err)
	}
	if trend, err := anon.ListTrending(t.Context(), CategoryMusic); err != nil || len(trend) != 1 {
		t.Fatalf("unexpected ListTrending: %+v err=%v", trend, err)
	}
	if tCols, err := anon.ListTrendingCollections(t.Context()); err != nil || len(tCols) != 1 {
		t.Fatalf("unexpected ListTrendingCollections: %+v err=%v", tCols, err)
	}
	if tags, err := anon.ListTrendingTags(t.Context()); err != nil || len(tags) != 2 {
		t.Fatalf("unexpected ListTrendingTags: %+v err=%v", tags, err)
	}
	if gal, err := anon.ListCatalogGallery(t.Context()); err != nil || len(gal) != 1 || gal[0].Name != "music" {
		t.Fatalf("unexpected ListCatalogGallery: %+v err=%v", gal, err)
	}

	authed := NewClient(WithBaseURL(srv.URL), WithToken("tok"))
	if myCols, err := authed.ListMyCollections(t.Context(), 1, 10); err != nil || len(myCols.Data) != 1 {
		t.Fatalf("unexpected ListMyCollections: %+v err=%v", myCols, err)
	}
	if col, err := authed.CreateCollection(t.Context(), CollectionInput{Title: "新建歌单"}); err != nil || col.UUID != "col-2" {
		t.Fatalf("unexpected CreateCollection: %+v err=%v", col, err)
	}
	if col, err := authed.UpdateCollection(t.Context(), "col-2", CollectionInput{Title: "修改歌单"}); err != nil || col.Title != "修改歌单" {
		t.Fatalf("unexpected UpdateCollection: %+v err=%v", col, err)
	}
	if res, err := authed.AddCollectionItem(t.Context(), "col-1", CollectionItemInput{ItemUUID: "item-1", Note: "好听"}); err != nil || res.Message != "added" {
		t.Fatalf("unexpected AddCollectionItem: %+v err=%v", res, err)
	}
	if res, err := authed.UpdateCollectionItemNote(t.Context(), "col-1", "item-1", "新备注"); err != nil || res.Message != "note updated" {
		t.Fatalf("unexpected UpdateCollectionItemNote: %+v err=%v", res, err)
	}
	if res, err := authed.ReorderCollectionItems(t.Context(), "col-1", []string{"item-2", "item-1"}); err != nil || res.Message != "reordered" {
		t.Fatalf("unexpected ReorderCollectionItems: %+v err=%v", res, err)
	}
	if res, err := authed.DeleteCollectionItem(t.Context(), "col-1", "item-1"); err != nil || res.Message != "item removed" {
		t.Fatalf("unexpected DeleteCollectionItem: %+v err=%v", res, err)
	}
	if res, err := authed.DeleteCollection(t.Context(), "col-2"); err != nil || res.Message != "collection deleted" {
		t.Fatalf("unexpected DeleteCollection: %+v err=%v", res, err)
	}
}
