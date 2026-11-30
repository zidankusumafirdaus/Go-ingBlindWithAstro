package integration

import (
	"path/filepath"
	"testing"

	"Go-ingBlindWithAstro/internal/models"
	"Go-ingBlindWithAstro/internal/store"
)

func TestStoreReplaceLoad(t *testing.T) {
	file := filepath.Join(t.TempDir(), "posts.json")
	want := []models.Post{
		{ID: "a", Title: "A"},
		{ID: "b", Title: "B"},
	}

	s := store.New(file)
	if err := s.Replace(want); err != nil {
		t.Fatalf("Replace: %v", err)
	}

	s2 := store.New(file)
	if err := s2.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	got := s2.List()
	if len(got) != len(want) {
		t.Fatalf("dapat %d post, mau %d", len(got), len(want))
	}
	for i := range want {
		if got[i].ID != want[i].ID {
			t.Errorf("posisi %d = %q, mau %q", i, got[i].ID, want[i].ID)
		}
	}
}

func TestStoreLoadMissing(t *testing.T) {
	s := store.New(filepath.Join(t.TempDir(), "belum-ada.json"))
	if err := s.Load(); err != nil {
		t.Fatalf("file belum ada harus bukan error, dapat: %v", err)
	}
	if len(s.List()) != 0 {
		t.Fatalf("harus kosong, dapat %d post", len(s.List()))
	}
}
