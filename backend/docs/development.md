# Development — Menjalankan & Testing

## Menjalankan server

Dari folder `backend/`:

```powershell
go run ./cmd/api                  # jalankan server
go build -o api.exe ./cmd/api     # build binary
.\api.exe
```

## Testing

- **Unit (white-box)**: Test komponen individual secara terpisah.
- **Integration (black-box)**: Test interaksi antar komponen.
- **E2E (black-box)**: Test perilaku aplikasi dari awal hingga akhir.

### Menjalankan test

```powershell
go test ./...                                       # semua: unit + integration + e2e
go test ./internal/services/...                     # unit saja
go test ./test/integration/...                      # integration saja
go test ./test/e2e/...                              # e2e saja
go test -v ./...                                    # tampilkan tiap test
go test -run TestMerge ./internal/services/...      # satu test
go test -count=1 ./...                              # paksa ulang (abaikan cache)
```

Cek kualitas: `go build ./...` dan `go vet ./...`.

### Filosofi: test perilaku

| Paket | Cara teruji |
|---|---|
| `services` | unit langsung (`parseFeed`, `merge`) + integration (`Sync`, jalur error) |
| `store` | integration (`Replace`/`Load`, file belum ada) |
| `controllers`, `routes`, `helpers`, `models` | tidak langsung via e2e (HTTP → JSON) |
| `config`, `middlewares`, `schedulers`, `validators` | sengaja tanpa test (trivial / tak bernilai) |

### Mengukur coverage

```powershell
go test -cover ./...                    # coverage per paket
go test -coverprofile=cover.out ./...   # profil gabungan
go tool cover -func cover.out           # rincian per fungsi
```

Catatan: test di `test/integration` dan `test/e2e` **mengeksekusi** paket `internal/*`,
tapi `go test -cover` hanya menghitung paket yang punya file test sendiri. Untuk
mengatribusikan eksekusi integration ke paket tertentu, pakai `-coverpkg`:

```powershell
go test -coverpkg=Go-ingBlindWithAstro/internal/store -cover ./test/integration/
```

Yang penting bukan angka 100%, tapi paket berlogika (`services`, `store`) punya
jalur sukses **dan** gagal yang teruji.

## File di root `backend/`

| File | Apa itu | Boleh dihapus? | Auto-generate? |
|---|---|---|---|
| `go.mod` | Manifest module (`module medium-blog`, `go 1.22`). Dibaca semua perintah `go`. | **Jangan** (commit) | **Tidak**; buat manual via `go mod init medium-blog` |
| `go.sum` | Checksum dependency eksternal | — | Otomatis **hanya** saat menambah dependency (sekarang belum ada) |
| `posts.json` | Data runtime store (di-gitignore) | Jangan (data) | Dibuat saat store menyimpan |
| `*.exe` | Artefak `go build` (mis. `api.exe`) | **Ya**, bebas | **Tidak**; hanya muncul saat `go build` |