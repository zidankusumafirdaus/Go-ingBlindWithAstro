package main

import (
	"log"
	"net/http"

	"Go-ingBlindWithAstro/internal/app"
	"Go-ingBlindWithAstro/internal/config"
)

func main() {
	cfg := config.Load()
	h, err := app.New(cfg)
	if err != nil {
		log.Fatalf("gagal inisialisasi: %v", err)
	}
	log.Printf("API berjalan di %s", cfg.Addr)
	log.Fatal(http.ListenAndServe(cfg.Addr, h))
}
