# Layer Architecture — Backend Go

## Prinsip inti

- Satu folder = satu package.
- Dependency **satu arah**: dari layer atas ke layer bawah.
- Tidak boleh ada panah balik (import cycle). Di Go, cycle = error compile.
- Python bisa lolos cycle dengan menunda import. Go tidak bisa.
- Solusi Go: **balik arah lewat parameter/interface**, bukan tunda import.

## Struktur folder

```
backend/
├── cmd/
│   └── api/                  # entrypoint server         (≈ server.py)
│                             # entrypoint lain (mis. seed/) ≈ seed_policies.py
├── internal/
│   ├── app/                  # rangkai semua layer       (≈ __init__.py)
│   ├── config/               # baca env                  (≈ config.py)
│   ├── models/               # bentuk data               (≈ Models)
│   ├── store/                # simpan/muat data + mutex  (≈ Repository)
│   ├── services/             # logika bisnis             (≈ Services)
│   ├── schedulers/           # job berkala               (≈ Schedulers)
│   ├── validators/           # validasi input            (≈ Validators)
│   ├── helpers/              # fungsi kecil              (≈ Helpers)
│   ├── middlewares/          # bungkus handler           (≈ Middlewares)
│   ├── controllers/          # request → service         (≈ Controllers)
│   └── routes/               # URL → controller          (≈ Routes)
├── test/
│   ├── integration/          # test integrasi (black-box)
│   └── e2e/                  # test end-to-end (black-box)
└── go.mod
```

## Penamaan file (refernsi sendiri)

Pola: `<fitur>_<layer>.go`. Nama folder = layer; nama file = fitur + layer.

- Fitur `blog` di tiap layer: `blog_model.go`, `blog_store.go`, `blog_service.go`, `blog_scheduler.go`, `blog_validator.go`, `blog_controller.go`, `blog_routes.go`.
- File lintas-fitur (dipakai semua fitur): `response_helpers.go`, `logging_middleware.go`.
- `app.go` dan `config.go` tidak berfitur (setara `__init__.py` dan `config.py`).

## Tanggung jawab tiap layer

| Layer | Tugas | Isi utama |
|---|---|---|
| config | Baca konfigurasi dari env | `Load` |
| models | Bentuk data | `Post` |
| store | Simpan/muat data + atur akses bersamaan | `New`, `Load`, `List`, `Get`, `Replace` |
| services | Logika bisnis + orkestrasi | `Sync`, `parseFeed`, `merge` |
| schedulers | Jalankan service berkala | `Run` |
| validators | Validasi input | `PostID` |
| helpers | Fungsi kecil tanpa state | `WriteJSON` |
| middlewares | Bungkus handler HTTP | `Logging` |
| controllers | Request → service → response | `List`, `Get` |
| routes | Petakan URL ke controller | `New` |
| app | Rangkai dependency | `New` |
| cmd/api | Jalankan server | `main` |

## Arah dependency

```
cmd/api → app → routes → controllers → services → store → models
                        ├→ validators → models
                        └→ helpers
        app → schedulers → services
        app → middlewares
        app → config
```

Aturan:

- Panah hanya **turun** (ke level sama atau lebih rendah).
- **Lompat turun boleh** (mis. controllers langsung ke models).
- **Naik = haram**, walau cuma satu tingkat.

## Padanan Python

| Python | Go |
|---|---|
| server.py | cmd/api/main.go |
| seed_policies.py (`__main__`) | cmd/seed/main.go (entrypoint) + internal/seed (logika) |
| config.py | internal/config |
| app/__init__.py | internal/app |
| app/extensions.py | tidak ada global; dependency disuntik di app |
| Routes | internal/routes |
| Controllers | internal/controllers |
| Services | internal/services |
| Schedulers | internal/schedulers |
| Validators | internal/validators |
| Helpers | internal/helpers |
| Middlewares | internal/middlewares |
| Models | internal/models |