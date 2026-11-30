package services

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"Go-ingBlindWithAstro/internal/models"
	"Go-ingBlindWithAstro/internal/store"
)

type PostService struct {
	store  *store.Store
	client *http.Client
	url    string
}

func NewPostService(st *store.Store, url string) *PostService {
	return &PostService{
		store:  st,
		client: &http.Client{Timeout: 15 * time.Second},
		url:    url,
	}
}

func (s *PostService) List() []models.Post {
	return s.store.List()
}

func (s *PostService) Get(id string) (models.Post, bool) {
	return s.store.Get(id)
}

// Sync mengambil feed, mem-parse, menggabung dengan data lama, lalu menyimpan.
func (s *PostService) Sync() error {
	res, err := s.client.Get(s.url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("feed membalas status %d", res.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 10<<20))
	if err != nil {
		return err
	}
	fresh, err := parseFeed(data)
	if err != nil {
		return err
	}
	return s.store.Replace(merge(s.store.List(), fresh))
}

var idPattern = regexp.MustCompile(`[0-9a-f]+$`)

type rss struct {
	XMLName xml.Name `xml:"rss"`
	Items   []struct {
		Title   string   `xml:"title"`
		Link    string   `xml:"link"`
		GUID    string   `xml:"guid"`
		PubDate string   `xml:"pubDate"`
		Tags    []string `xml:"category"`
		Content string   `xml:"http://purl.org/rss/1.0/modules/content/ encoded"`
		Desc    string   `xml:"description"`
	} `xml:"channel>item"`
}

func parseFeed(data []byte) ([]models.Post, error) {
	var f rss
	if err := xml.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	var posts []models.Post
	for _, it := range f.Items {
		id := idPattern.FindString(it.GUID)
		date, err := time.Parse(time.RFC1123, it.PubDate)
		if id == "" || err != nil {
			return nil, fmt.Errorf("item tidak valid: guid=%q date=%q", it.GUID, it.PubDate)
		}
		body := it.Content
		if body == "" {
			body = it.Desc
		}
		link, _, _ := strings.Cut(it.Link, "?")
		posts = append(posts, models.Post{
			ID:          id,
			Title:       it.Title,
			Link:        link,
			PublishedAt: date,
			Tags:        it.Tags,
			Content:     body,
		})
	}
	return posts, nil
}

// merge: data feed menimpa data lama. Tulisan lama yang sudah keluar dari
// jendela feed disimpan; yang hilang dari dalam jendela dianggap dihapus.
func merge(old, fresh []models.Post) []models.Post {
	if len(fresh) == 0 {
		return old
	}
	oldest := fresh[0].PublishedAt
	seen := map[string]bool{}
	for _, p := range fresh {
		seen[p.ID] = true
		if p.PublishedAt.Before(oldest) {
			oldest = p.PublishedAt
		}
	}
	out := slices.Clone(fresh)
	for _, p := range old {
		if !seen[p.ID] && p.PublishedAt.Before(oldest) {
			out = append(out, p)
		}
	}
	slices.SortFunc(out, func(a, b models.Post) int { return b.PublishedAt.Compare(a.PublishedAt) })
	return out
}
