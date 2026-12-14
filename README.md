# Go-ing Blind With Astro

Jurnal pribadi **imly.zs**. Isinya tulisan dari Medium yang ditampilkan dengan tampilan sederhana dan nyaman dibaca.

## Pratinjau

![Halaman beranda](./preview/home.png)

## Fitur

- Beranda berisi ringkasan, maskot, dan tulisan terbaru.
- Ada daftar tulisan dan halaman detail.
- Tema terang dan gelap.
- Tampilan responsif untuk ponsel dan desktop.
- HTML dari Medium dibersihkan dulu sebelum ditampilkan.

## Cara kerja

1. Backend Go mengambil feed RSS Medium setiap 10 menit.
2. Tulisan disimpan di `posts.json`.
3. Backend menyediakan API untuk daftar dan detail tulisan.
4. Frontend Astro mengambil data dari API, lalu menampilkan halaman.

## Struktur folder

| Folder | Isi |
|---|---|
| `backend/` | Server Go: pengambilan feed, penyimpanan, dan API |
| `frontend/` | Halaman Astro, tampilan, dan pengambilan data |
| `preview/` | Gambar pratinjau untuk README |
| `backend/docs/`, `frontend/docs/` | Dokumentasi tambahan |

## Menjalankan

### Kebutuhan

- Go 1.22 atau lebih baru.
- Node.js 22 atau lebih baru, dengan npm.

### 1. Backend

```powershell
cd backend
go run ./cmd/api
```

Berjalan di `http://127.0.0.1:8080`.

### 2. Frontend

```powershell
cd frontend
npm install
npm run dev
```

Buka `http://localhost:4321`. Jalankan backend lebih dulu.

### Build produksi

```powershell
cd frontend
npm run build
$env:PORT=4321
node .\dist\server\entry.mjs
```

## Pengaturan

- `frontend/src/config/site.ts` — nama penulis, bio, dan tautan sosial.
- `FEED_URL` — alamat feed Medium. Default: `https://medium.com/feed/@imly.zs`.
- `API_URL` — alamat backend untuk frontend. Default: `http://127.0.0.1:8080`.
- `ADDR` — alamat server backend. Default: `127.0.0.1:8080`.
- `DATA_FILE` — lokasi file data. Default: `posts.json`.

## Halaman

| Alamat | Isi |
|---|---|
| `/` | Beranda |
| `/tulisan` | Daftar semua tulisan |
| `/posts/{id}` | Detail tulisan |

## API

| Method | Endpoint | Isi |
|---|---|---|
| `GET` | `/api/posts` | Daftar tulisan tanpa isi lengkap |
| `GET` | `/api/posts/{id}` | Detail tulisan |

## Testing

```powershell
cd backend
go test ./...
go vet ./...
```

```powershell
cd frontend
npm run build
```

## Dokumentasi

- `backend/docs/layer-architecture.md` — susunan kode backend.
- `backend/docs/development.md` — cara menjalankan dan testing backend.
- `frontend/docs/layer-architecture.md` — susunan kode frontend.
- `frontend/docs/development.md` — cara menjalankan dan build frontend.
- `frontend/docs/astro-basics.md` — dasar-dasar Astro.
