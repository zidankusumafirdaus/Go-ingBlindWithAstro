package schedulers

import (
	"log"
	"time"

	"Go-ingBlindWithAstro/internal/services"
)

// Run menjalankan sinkronisasi berkala sampai proses berhenti.
func Run(interval time.Duration, svc *services.PostService) {
	for {
		if err := svc.Sync(); err != nil {
			log.Printf("sinkronisasi gagal: %v", err)
		} else {
			log.Print("sinkronisasi berhasil")
		}
		time.Sleep(interval)
	}
}
