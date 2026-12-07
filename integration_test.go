//go:build integration

package neodb

import (
	"strings"
	"testing"
	"time"
)

func TestLivePublicAlbumAndPosts(t *testing.T) {
	client := NewClient(
		WithUserAgent("neodb-go-integration-test/0.1"),
		WithTimeout(15*time.Second),
	)

	const ruyiUUID = "7VVMknuzuiYJnk9bunjO4A"

	album, err := client.GetAlbum(t.Context(), ruyiUUID)
	if err != nil {
		t.Fatalf("GetAlbum live failed: %v", err)
	}
	if album.UUID != ruyiUUID || album.LocalizedTitleZH() != "如意里" {
		t.Fatalf("unexpected live album: uuid=%q title=%q", album.UUID, album.LocalizedTitleZH())
	}
	if !strings.Contains(album.LocalizedDescriptionZH(), "白象") {
		t.Fatalf("expected chinese description containing 白象, got %q", album.LocalizedDescriptionZH())
	}

	searchResp, err := client.Search(t.Context(), SearchParams{
		Query:    "白象 如意里",
		Category: CategoryMusic,
	})
	if err != nil {
		t.Fatalf("Search live failed: %v", err)
	}
	if len(searchResp.Data) == 0 || searchResp.Data[0].UUID != ruyiUUID {
		t.Fatalf("unexpected live search response: %+v", searchResp)
	}

	posts, err := client.ListItemPosts(t.Context(), ruyiUUID, ListPostsParams{Type: PostTypeComment})
	if err != nil {
		t.Fatalf("ListItemPosts live failed: %v", err)
	}
	if len(posts.Data) == 0 {
		t.Fatalf("expected non-empty live comments for %s", ruyiUUID)
	}
	hasComment := false
	for _, post := range posts.Data {
		if strings.TrimSpace(post.ExtractComment()) != "" {
			hasComment = true
			break
		}
	}
	if !hasComment {
		t.Fatalf("expected at least one extracted pure-text comment from live posts")
	}
}
