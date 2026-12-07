package neodb

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func BenchmarkFlexibleListUnmarshal(b *testing.B) {
	arrayPayload := []byte(`[{"type":"Status","status":"complete"},{"type":"Comment","content":"非常好听"},{"type":"Rating","value":9}]`)
	singlePayload := []byte(`{"type":"Comment","content":"单对象短评"}`)

	b.Run("Array", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			var list FlexibleList[ExtNeoDBRelation]
			if err := json.Unmarshal(arrayPayload, &list); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("SingleObject", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			var list FlexibleList[ExtNeoDBRelation]
			if err := json.Unmarshal(singlePayload, &list); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkPostExtractions(b *testing.B) {
	rating := 9
	post := Post{
		ExtNeoDB: &ExtNeoDB{
			RelatedWith: FlexibleList[ExtNeoDBRelation]{
				{Type: "Status", Status: "complete"},
				{Type: "Comment", Content: "旋律与编曲极其抓耳"},
				{Type: "Rating", Value: &rating},
			},
		},
	}

	b.ReportAllocs()
	for b.Loop() {
		_ = post.ExtractShelfStatus()
		_ = post.ExtractComment()
		_, _ = post.ExtractRating()
	}
}

func BenchmarkClientGetAlbum(b *testing.B) {
	payload := `{"id":"https://neodb.social/album/1","type":"Album","uuid":"1","category":"music","display_title":"如意里","title":"Ruyi Lane","localized_title":[{"lang":"zh-cn","text":"如意里"}],"rating":8.0,"rating_count":23,"artist":["白象"],"release_date":"2020-01-13"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, payload)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL))
	ctx := b.Context()

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := client.GetAlbum(ctx, "1"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkListAllMyShelf(b *testing.B) {
	page1 := `{"data":[` + buildMockShelfItemsJSON(20) + `],"pages":3,"count":60}`
	page2 := `{"data":[` + buildMockShelfItemsJSON(20) + `],"pages":3,"count":60}`
	page3 := `{"data":[` + buildMockShelfItemsJSON(20) + `],"pages":3,"count":60}`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("page") {
		case "1":
			_, _ = io.WriteString(w, page1)
		case "2":
			_, _ = io.WriteString(w, page2)
		default:
			_, _ = io.WriteString(w, page3)
		}
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithToken("bench-token"))
	ctx := b.Context()

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		records, err := client.ListAllMyShelf(ctx, ShelfComplete, CategoryMusic)
		if err != nil {
			b.Fatal(err)
		}
		if len(records) != 60 {
			b.Fatalf("expected 60 records, got %d", len(records))
		}
	}
}

func buildMockShelfItemsJSON(n int) string {
	out := make([]byte, 0, n*64)
	for i := range n {
		if i > 0 {
			out = append(out, ',')
		}
		out = append(out, `{"shelf_type":"complete","visibility":0,"post_id":`...)
		out = strconv.AppendInt(out, int64(i+1), 10)
		out = append(out, `,"item":{"uuid":"u-`...)
		out = strconv.AppendInt(out, int64(i+1), 10)
		out = append(out, `","title":"Album"}}`...)
	}
	return string(out)
}
