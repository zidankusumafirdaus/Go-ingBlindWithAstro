# Arsitektur Layer

Bagian ini menjelaskan aturan struktur proyek. Konsep Astro (island, rendering)
ada di `astro-basics.md`.

## Prinsip inti

- Satu folder = satu tanggung jawab.
- Dependency **satu arah**; tidak ada impor balik.
- `services/` adalah TypeScript murni: tanpa Astro, React, atau DOM.
- Halaman **tipis**: rakit komponen + ambil data, bukan logika bisnis.
- Folder lahir saat file pertama dibutuhkan, bukan lebih awal.

## Arah dependency

```
pages       → layouts
pages       → components
pages       → services
pages       → utils, types, routes.ts
layouts     → components
components  → hooks
components  → services, utils, types, constants, routes.ts
hooks       → services, utils, types, constants
services    → types
utils       → types
routes.ts / types / constants → daun (tanpa impor UI)
```

- Panah hanya **turun**; lompat turun boleh.
- Naik = haram (`components → pages`, `services → components`, dst.).
- Akses jaringan (`fetch`) hanya di `services/`.

### Tanpa Astro (SPA React)

Padanan saat memakai React SPA murni (mis. Serenity). Data diambil di browser,
jadi hook jadi perantara wajib:

```
pages → components → hooks/services → utils
```

| Layer | Boleh impor |
|---|---|
| `pages` | components, hooks, services, utils, constants, types |
| `components` | components, hooks, utils, constants, types |
| `hooks` | services, utils, constants, types |
| `services` | types, utils (tanpa React) |
| `utils` | utils, types (tanpa React, tanpa `fetch`) |

- `components/ui` tidak impor domain.
- Tidak ada impor mundur (`utils → services`, `components → pages`).
- Tidak ada `layouts/` dan island; layout jadi komponen, routing lewat
  `routes.tsx`.

## Struktur folder

Tanda **(ada)** = sudah dipakai; **(nanti)** = dibuat saat kebutuhannya muncul.

```
frontend/
├── src/
│   ├── pages/                 # (ada) URL = lokasi file (router Astro)
│   │   ├── index.astro        # /
│   │   └── posts/[id].astro   # /posts/:id
│   ├── layouts/               # (ada) kerangka HTML + <slot />
│   │   └── Layout.astro
│   ├── components/            # (ada)
│   │   ├── ui/                # (nanti) primitif: Button, Input, Modal
│   │   └── posts/             # (ada) komponen domain blog
│   │       └── PostList.tsx
│   ├── services/              # (ada) panggilan API (TS murni)
│   │   ├── api.ts             # client HTTP dasar: get()
│   │   └── postService.ts     # fungsi domain: getPosts(), getPost()
│   ├── hooks/                 # (nanti) state/efek untuk island
│   ├── types/                 # (ada) tipe bersama
│   ├── constants/             # (nanti) nilai tetap
│   ├── utils/                 # (ada) fungsi murni non-API
│   ├── styles/                # (ada) CSS global
│   └── routes.ts              # (ada) registry path + title + page
├── public/                    # (ada) aset statis
├── tests/                     # (nanti) test logika murni
├── astro.config.mjs
├── tsconfig.json
└── package.json
```

## Tanggung jawab layer

| Layer | Tugas | Batasan |
|---|---|---|
| `pages/` | Petakan URL, panggil service, rakit komponen | Tanpa logika bisnis, tanpa `fetch` mentah |
| `layouts/` | Kerangka `<html>/<head>/<body>`, `<slot />` | Tidak tahu halaman spesifik; tanpa impor `pages/` |
| `components/` | UI reusable / island | Tanpa impor `pages/`/`layouts/`; interaktif pakai `client:*` |
| `components/ui/` | Primitif presentational | Tanpa impor domain (`posts/`) |
| `components/<domain>/` | Komposisi UI per domain | Tanpa `fetch`; data lewat props |
| `hooks/` | State/efek untuk island | Hanya untuk `.tsx`; tanpa render UI |
| `services/` | Panggilan API + orkestrasi data | Tanpa Astro/React/DOM |
| `types/` | Tipe DTO/domain bersama | Tanpa kode runtime |
| `constants/` | Nilai tetap: status, opsi, nav | Tanpa state/efek |
| `utils/` | Fungsi murni non-API | Tanpa React, tanpa `fetch` |
| `styles/` | CSS global/token bersama | Hanya CSS |
| `routes.ts` | Registry path + title + page | Tanpa impor UI |
| `public/` | Aset statis tanpa proses build | Tanpa logika/impor |

## Alur data

```
Page .astro (server) → services/postService.ts → services/api.ts → API Go
```

- `api.ts` = client HTTP dasar (`get`); `postService.ts` = fungsi domain.
- `services/api.ts` memakai `process.env`, jadi **server-only**. Island jangan
  mengimpornya langsung.
- **Hooks bukan layer wajib.** Hook hanya untuk island `.tsx` yang butuh
  state/effect di browser.
- `utils/` untuk fungsi murni (`formatDate`); `types/` hanya bentuk data.

## `routes.ts` — registry, bukan router

Astro menentukan route dari file di `src/pages/`; tidak ada file pusat yang
mendaftarkan route. `routes.ts` hanya mencatat path + title + page (padanan
`src/constants/paths.ts` di Serenity).

```ts
export const ROUTES = {
  home: {
    path: '/',
    title: 'Tulisan Saya',
    page: 'src/pages/index.astro',
  },
  post: {
    pattern: '/posts/:id',
    to: (id: string) => `/posts/${encodeURIComponent(id)}`,
    title: 'Detail Tulisan',
    page: 'src/pages/posts/[id].astro',
  },
} as const;
```

| Key | URL | File halaman | Title |
|---|---|---|---|
| `home` | `/` | `src/pages/index.astro` | Tulisan Saya |
| `post` | `/posts/:id` | `src/pages/posts/[id].astro` | Detail Tulisan |

Aturan:

- Hanya path + helper + title + page; bukan router, tanpa impor UI.
- `page` hanya metadata tracking; kalau file halaman dipindah, ubah juga.
- Path/title yang dipakai berulang ditulis di sini; link sekali pakai boleh
  inline.

## Routing file-based

| File | URL |
|---|---|
| `pages/index.astro` | `/` |
| `pages/posts/[id].astro` | `/posts/:id` |
| `pages/about.astro` (nanti) | `/about` |

- Parameter dinamis dibaca dari `Astro.params` (mis. `Astro.params.id`).
- 404: `return new Response('Tidak ditemukan', { status: 404 })` dari frontmatter.
- Halaman baru = file baru di `src/pages/`. Tidak ada pemetaan route lain.
- `index.astro` harus di `src/pages/`; `index.html` milik Vite bukan route Astro.

## Taruh file baru di mana

| File yang mau dibuat | Lokasi |
|---|---|
| Halaman/route baru | `src/pages/` (nama file = URL; dinamis `[param].astro`) |
| Kerangka halaman lintas halaman | `src/layouts/` |
| UI reusable: kartu, daftar, tombol | `src/components/` |
| Komponen interaktif | `src/components/` + `client:*` saat dipakai |
| State/efek reusable untuk island | `src/hooks/` |
| Panggilan API | `src/services/` |
| Tipe DTO/domain bersama | `src/types/` |
| Nilai tetap: status, opsi, nav | `src/constants/` |
| Fungsi murni: formatter, validator | `src/utils/` |
| Path/URL + title yang dipakai berulang | `src/routes.ts` |
| CSS/token bersama | `src/styles/` |
| Aset statis (favicon, gambar) | `public/` |
| Test logika murni | `tests/` (belum ada setup; tambah saat butuh) |

## Naming conventions

| Jenis | Konvensi | Contoh |
|---|---|---|
| Halaman | `kebab-case.astro` / `index.astro` / `[param].astro` | `posts/[id].astro` |
| Layout/komponen | `PascalCase.astro` / `PascalCase.tsx` | `Layout.astro`, `PostList.tsx` |
| Logika/services | `camelCase.ts` | `api.ts`, `formatDate.ts` |
| Registry route | `routes.ts` | `src/routes.ts` |
| Tipe | `PascalCase` | `Post` |
| Props | `type XxxProps = { ... }` | `type PostListProps` |

- Satu komponen utama per file.
- Props memakai `type`, hindari `React.FC`.
- Tanpa `any`; data eksternal pakai `unknown` + narrowing.

## Styling

- CSS global di `src/styles/global.css`, diimpor dari `layouts/Layout.astro`.
- `<style>` di file `.astro` otomatis **scoped** ke komponen itu.
- `<style is:global>` hanya untuk kasus khusus.
- Tailwind belum terpasang; tambah hanya jika dibutuhkan.
