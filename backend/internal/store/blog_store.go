package store

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"sync"

	"Go-ingBlindWithAstro/internal/models"
)

type Store struct {
	mu    sync.RWMutex
	posts []models.Post
	file  string
}

func New(file string) *Store {
	return &Store{file: file}
}

// Load membaca data dari file. File belum ada bukan error (mulai kosong).
func (s *Store) Load() error {
	b, err := os.ReadFile(s.file)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var posts []models.Post
	if err := json.Unmarshal(b, &posts); err != nil {
		return err
	}
	s.mu.Lock()
	s.posts = posts
	s.mu.Unlock()
	return nil
}

func (s *Store) List() []models.Post {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.posts)
}

func (s *Store) Get(id string) (models.Post, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.posts {
		if p.ID == id {
			return p, true
		}
	}
	return models.Post{}, false
}

// Replace menyimpan daftar baru ke memori dan file sekaligus.
func (s *Store) Replace(posts []models.Post) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.posts = posts
	b, err := json.Marshal(posts)
	if err != nil {
		return err
	}
	return os.WriteFile(s.file, b, 0o644)
}
