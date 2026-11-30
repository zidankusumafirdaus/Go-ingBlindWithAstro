package config

import (
	"os"
	"time"
)

type Config struct {
	FeedURL  string
	DataFile string
	Addr     string
	Interval time.Duration
}

func Load() Config {
	return Config{
		FeedURL:  env("FEED_URL", "https://medium.com/feed/@imly.zs"),
		DataFile: env("DATA_FILE", "posts.json"),
		Addr:     env("ADDR", "127.0.0.1:8080"),
		Interval: 10 * time.Minute,
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
