//go:build integration

package neodb

import (
	"slices"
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
	hasComment := slices.ContainsFunc(posts.Data, func(post Post) bool {
		return strings.TrimSpace(post.ExtractComment()) != ""
	})
	if !hasComment {
		t.Fatalf("expected at least one extracted pure-text comment from live posts")
	}

	const okComputerUUID = "2JijjtZBJhIH8uahKKKQtz"
	okPosts, err := client.ListItemPosts(t.Context(), okComputerUUID, ListPostsParams{Type: PostTypeComment})
	if err != nil {
		t.Fatalf("ListItemPosts(%s) live failed: %v", okComputerUUID, err)
	}
	if len(okPosts.Data) == 0 {
		t.Fatalf("expected non-empty live comments for %s", okComputerUUID)
	}
	hasOKComment := slices.ContainsFunc(okPosts.Data, func(post Post) bool {
		return strings.TrimSpace(post.ExtractComment()) != ""
	})
	if !hasOKComment {
		t.Fatalf("expected at least one extracted pure-text comment from %s live posts", okComputerUUID)
	}
}
