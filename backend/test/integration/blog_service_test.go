package integration

import (
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"Go-ingBlindWithAstro/internal/services"
	"Go-ingBlindWithAstro/internal/store"
)

const sampleRSS = `<rss><channel>
<item>
<title>T1</title>
<link>https://x/1?utm=1</link>
<guid>https://x/1-abcdef</guid>
<pubDate>Mon, 01 Jan 2024 00:00:00 GMT</pubDate>
<category>go</category>
<description>D1</description>
</item>
<item>
<title>T2</title>
<link>https://x/2</link>
<guid>https://x/2-123abc</guid>
<pubDate>Tue, 02 Jan 2024 00:00:00 GMT</pubDate>
<description>D2</description>
</item>
</channel></rss>`

func TestSyncFromFeed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, sampleRSS)
	}))
	defer srv.Close()

	file := filepath.Join(t.TempDir(), "posts.json")
	st := store.New(file)
	svc := services.NewPostService(st, srv.URL)

	if err := svc.Sync(); err != nil {
		t.Fatalf("Sync: %v", err)
	}

	got := svc.List()
	if len(got) != 2 {
		t.Fatalf("dapat %d post, mau 2", len(got))
	}
	if got[0].Title != "T2" || got[1].Title != "T1" {
		t.Fatalf("urutan salah: %q, %q (harus terbaru dulu)", got[0].Title, got[1].Title)
	}

	st2 := store.New(file)
	if err := st2.Load(); err != nil {
		t.Fatalf("Load file hasil sync: %v", err)
	}
	if len(st2.List()) != 2 {
		t.Fatalf("file tidak tersimpan, dapat %d post", len(st2.List()))
	}
}

func TestSyncFeedNon200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	file := filepath.Join(t.TempDir(), "posts.json")
	svc := services.NewPostService(store.New(file), srv.URL)

	if err := svc.Sync(); err == nil {
		t.Fatal("Sync harus error saat feed membalas non-200")
	}
	if len(svc.List()) != 0 {
		t.Fatalf("store harus tetap kosong, dapat %d post", len(svc.List()))
	}
}

func TestSyncFeedMalformedXML(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "<rss><channel><item>rusak")
	}))
	defer srv.Close()

	file := filepath.Join(t.TempDir(), "posts.json")
	svc := services.NewPostService(store.New(file), srv.URL)

	if err := svc.Sync(); err == nil {
		t.Fatal("Sync harus error saat XML tidak valid")
	}
	if len(svc.List()) != 0 {
		t.Fatalf("store harus tetap kosong, dapat %d post", len(svc.List()))
	}
}
