package models

import "time"

type Post struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Link        string    `json:"link"`
	PublishedAt time.Time `json:"publishedAt"`
	Tags        []string  `json:"tags"`
	CoverImage  string    `json:"coverImage,omitempty"`
	Content     string    `json:"content,omitempty"`
}
