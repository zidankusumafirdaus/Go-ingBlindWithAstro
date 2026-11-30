package services

import (
	"testing"
	"time"

	"Go-ingBlindWithAstro/internal/models"
)

func TestParseFeed(t *testing.T) {
	data := []byte(`<rss><channel><item>
		<title>T</title>
		<link>https://x/1?utm=1</link>
		<guid>https://x/1-abcdef</guid>
		<pubDate>Mon, 01 Jan 2024 00:00:00 GMT</pubDate>
		<category>go</category>
		<description>D</description>
	</item></channel></rss>`)

	posts, err := parseFeed(data)
	if err != nil {
		t.Fatalf("parseFeed error: %v", err)
	}
	if len(posts) != 1 {
		t.Fatalf("dapat %d post, mau 1", len(posts))
	}
	p := posts[0]
	if p.ID != "abcdef" {
		t.Errorf("ID = %q, mau %q", p.ID, "abcdef")
	}
	if p.Link != "https://x/1" {
		t.Errorf("Link = %q, mau tanpa query", p.Link)
	}
	if p.Content != "D" {
		t.Errorf("Content = %q, mau fallback ke description", p.Content)
	}
}

func TestMerge(t *testing.T) {
	d := func(s string) time.Time {
		v, _ := time.Parse(time.RFC3339, s)
		return v
	}
	old := []models.Post{
		{ID: "a", PublishedAt: d("2024-01-01T00:00:00Z")},
		{ID: "b", PublishedAt: d("2024-01-03T00:00:00Z")},
	}
	fresh := []models.Post{
		{ID: "b", PublishedAt: d("2024-01-03T00:00:00Z")},
		{ID: "c", PublishedAt: d("2024-01-05T00:00:00Z")},
	}

	got := merge(old, fresh)
	want := []string{"c", "b", "a"}
	if len(got) != len(want) {
		t.Fatalf("dapat %d post, mau %d", len(got), len(want))
	}
	for i, id := range want {
		if got[i].ID != id {
			t.Errorf("posisi %d = %q, mau %q", i, got[i].ID, id)
		}
	}
}
