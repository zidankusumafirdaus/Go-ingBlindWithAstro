# Entrypoints — `cmd/` vs `internal/`

## Script & Seed (padanan `seed_policies.py`)

Script Python dengan `if __name__ == "__main__"` (mis. `seed_policies.py`) di Go menjadi **binary `package main`** → ditaruh di `cmd/`. Isinya dipisah:

| Bagian `seed_policies.py` | Di Go |
|---|---|
| `if __name__ == "__main__": seed_policies()` | `cmd/seed/main.go` (entrypoint tipis) |
| `create_app()` + `app_context` (buka DB / wiring) | `internal/db` (buka koneksi) atau `app.New` |
| fungsi `seed_policies()` + data + insert | `internal/seed` (logika) |

Struktur kalau nanti dibutuhkan:

```
backend/
├── cmd/
│   └── seed/main.go      # tipis: config → db.Open → seed.Run → keluar
├── internal/
│   ├── db/               # Open(cfg) → koneksi DB
│   └── seed/             # daftar data + logika insert (idempotent)
```

`cmd/seed/main.go` hanya meng-orkestrasi, tanpa SQL/logika:

```go
func main() {
    cfg := config.Load()
    db := db.Open(cfg)   // implementasi di internal/db
    seed.Run(db)         // implementasi di internal/seed
}
```

Aturan pemisahan:

- `cmd/` = entrypoint ("siapkan lalu jalankan"). Boleh memanggil `db.Open`, tapi tanpa logika DB.
- `internal/` = semua logika: buka koneksi, query, seed.
- Arah dependency: `cmd` → `internal`, bukan sebaliknya.