# Development — Menjalankan & Build

Konsep Astro ada di `astro-basics.md`; aturan struktur di
`layer-architecture.md`.

## Prasyarat

| Kebutuhan | Versi/nilai | Catatan |
|---|---|---|
| Node.js | >=22.23.4 | Batas `astro@7.4.13`; ada di `engines` `package.json`. |
| npm | >=9.6.5 | Package manager; lockfile `package-lock.json`. |
| Backend Go | `http://127.0.0.1:8080` | Jalankan dari `backend/` sebelum `npm run dev`. |

Pakai npm saja; jangan menambah lockfile lain.

## Menjalankan

Dari folder `frontend/`:

```powershell
npm install      # pasang dependency
npm run dev      # astro dev -> http://localhost:4321
npm run build    # astro build -> dist/
```

`astro dev` menjalankan SSR: frontmatter dieksekusi di server, jadi backend Go
sebaiknya sudah jalan. Kalau tidak, halaman yang memanggil API akan error.

## Environment

| Variabel | Wajib | Dipakai | Keterangan |
|---|---|---|---|
| `API_URL` | Tidak | Server Astro | Base URL backend; dibaca `src/services/api.ts` via `process.env`. Default `http://127.0.0.1:8080`. |
| `HOST` | Tidak | Standalone & preview | Host server hasil build. |
| `PORT` | Tidak | Standalone | Port server standalone; default adapter **8080**. |

Kode membaca `process.env`, jadi set lewat environment proses (shell/OS),
bukan `VITE_*`:

```powershell
$env:API_URL="http://127.0.0.1:8080"
npm run dev
```

- `process.env` — environment proses nyata. Ini yang dipakai `api.ts`.
- `import.meta.env` — jalur Vite/Astro, membaca `.env`. Hanya variabel berprefix
  `PUBLIC_` yang boleh sampai ke client.
- `.env*` tidak di-commit. Ubah env = restart dev/server.
- `API_URL` tidak masuk bundle client, tapi jangan dirender ke template.

## Build & produksi

`npm run build` menghasilkan:

```
dist/
├── client/              # aset statis
└── server/entry.mjs     # server standalone (@astrojs/node)
```

Konfigurasi: `output: 'server'` + adapter `node({ mode: 'standalone' })`.

Jalankan hasil build:

```powershell
$env:PORT=4321
node .\dist\server\entry.mjs
```

Default port adapter **8080** (sama dengan backend Go), jadi set `PORT` lain
(mis. 4321/3000). Untuk coba hasil build lokal, `npx astro preview` juga bisa
(default port 4321, setelah build).

## API backend

| Method | Endpoint | Respons |
|---|---|---|
| `GET` | `/api/posts` | Daftar post; field `content` dikosongkan. |
| `GET` | `/api/posts/{id}` | Detail post + `content`. |

Status/error:

- `400` — id tidak valid (endpoint detail).
- `404` — post tidak ditemukan; `getPost(id)` mengembalikan `null`, lalu
  `src/pages/posts/[id].astro` jadi `Response` 404.
- Status selain 200/404 dilempar sebagai error oleh `postService.ts`.

Catatan:

- Fetch terjadi di server, jadi tidak ada CORS browser.
- URL harus absolut; `api.ts` menempelkan `API_URL` ke path.
- `formatDate` memakai locale `id-ID` dan zona `Asia/Jakarta`.

## File di root `frontend/`

| File | Apa itu | Boleh dihapus? | Auto-generate? |
|---|---|---|---|
| `package.json` | Manifest dependency + script | **Jangan** (commit) | Tidak |
| `package-lock.json` | Kunci versi dependency | Jangan (commit) | Ya, saat `npm install` |
| `astro.config.mjs` | Konfigurasi Astro | **Jangan** (commit) | Tidak |
| `tsconfig.json` | Warisan `astro/tsconfigs/strict` + JSX React | **Jangan** (commit) | Tidak |
| `.astro/` | Tipe & cache generate Astro | **Ya** | Ya, saat dev/build |
| `node_modules/` | Dependency terpasang | **Ya** | Ya, saat `npm install` |
| `dist/` | Hasil build | **Ya** | Ya, saat `npm run build` |

Tidak ada `index.html` di root; halaman `/` ada di `src/pages/index.astro`.

## Script yang ada

| Script | Isi |
|---|---|
| `npm run dev` | `astro dev` |
| `npm run build` | `astro build` |