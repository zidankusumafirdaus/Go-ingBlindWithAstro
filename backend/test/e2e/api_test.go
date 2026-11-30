package e2e

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"Go-ingBlindWithAstro/internal/controllers"
	"Go-ingBlindWithAstro/internal/models"
	"Go-ingBlindWithAstro/internal/routes"
	"Go-ingBlindWithAstro/internal/services"
	"Go-ingBlindWithAstro/internal/store"
)

// newServer membangun stack tanpa scheduler, agar test tidak menyentuh jaringan.
func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	file := filepath.Join(t.TempDir(), "posts.json")
	st := store.New(file)
	seed := []models.Post{
		{ID: "a", Title: "A", Content: "isi-a"},
		{ID: "b", Title: "B", Content: "isi-b"},
	}
	if err := st.Replace(seed); err != nil {
		t.Fatalf("seed: %v", err)
	}

	svc := services.NewPostService(st, "http://unused")
	ctrl := controllers.NewPostController(svc)
	srv := httptest.NewServer(routes.New(ctrl))
	t.Cleanup(srv.Close)
	return srv
}

func TestList(t *testing.T) {
	srv := newServer(t)
	res, err := http.Get(srv.URL + "/api/posts")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d, mau 200", res.StatusCode)
	}

	var posts []models.Post
	if err := json.NewDecoder(res.Body).Decode(&posts); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(posts) != 2 {
		t.Fatalf("dapat %d post, mau 2", len(posts))
	}
	for _, p := range posts {
		if p.Content != "" {
			t.Errorf("content harus kosong di list, dapat %q", p.Content)
		}
	}
}

func TestGet(t *testing.T) {
	srv := newServer(t)
	res, err := http.Get(srv.URL + "/api/posts/a")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d, mau 200", res.StatusCode)
	}

	var p models.Post
	if err := json.NewDecoder(res.Body).Decode(&p); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if p.ID != "a" {
		t.Errorf("ID = %q, mau a", p.ID)
	}
	if p.Content != "isi-a" {
		t.Errorf("Content = %q, mau isi-a", p.Content)
	}
}

func TestGetNotFound(t *testing.T) {
	srv := newServer(t)
	res, err := http.Get(srv.URL + "/api/posts/tidak-ada")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d, mau 404", res.StatusCode)
	}
}
