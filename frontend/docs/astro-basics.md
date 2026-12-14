# Konsep Astro

Model mental yang perlu dipahami, *kenapa* dan *kapan*. Aturan penempatan file ada di
`layer-architecture.md`.

## 1. Satu file, dua bagian

```astro
---
// Frontmatter — jalan di server
const posts = await getPosts();
---
<!-- Template — dikirim sebagai HTML -->
<ul>{posts.map((p) => <li>{p.title}</li>)}</ul>
```

- Frontmatter (di antara `---`) jalan di server, boleh `await` dan akses API.
- Yang sampai ke browser hanya hasil render template, bukan kode frontmatter.

## 2. Server-first

Halaman `.astro` mengambil data di server lewat `services/`. HTML yang dikirim
sudah terisi. Tidak perlu `useEffect` atau axios di browser.

## 3. Pilih jenis file

| Ekstensi | Untuk | Jalan di |
|---|---|---|
| `.astro` | Halaman, layout, UI statis | Server |
| `.tsx` | Komponen interaktif (island) | Server untuk HTML awal; browser jika `client:*` |
| `.ts` | Logika murni: services, tipe, util | Server/build |

Aturan: statis → `.astro`; butuh state/event → `.tsx` + `client:*`; logika → `.ts`.

## 4. Island — kapan JS dikirim

Default Astro: **tanpa JavaScript**. Komponen `.tsx` hanya hidup di browser jika
diberi directive saat dipakai di `.astro`:

```astro
<PostList client:visible posts={posts} />
```

| Directive | Aktif saat |
|---|---|
| `client:load` | Langsung saat halaman dimuat |
| `client:visible` | Komponen terlihat di viewport |
| `client:idle` | Browser senggang |
| `client:only="react"` | Hanya di browser, tanpa render server |

`client:*` hanya untuk `.tsx`, bukan komponen `.astro`.

## 5. Batasan island

- Hook React hanya boleh di dalam island `.tsx`.
- Props harus serializable (string, number, array, object); bukan fungsi/class.
- Tiap island root terpisah: Context tidak otomatis berbagi state.
- Event handler (`onClick`, dll.) hanya di `.tsx`; template `.astro` tidak punya
  event client.

## 6. Rendering

| Mode | Dirender | Cocok untuk |
|---|---|---|
| `static` (default) | Saat build | Halaman yang isinya jarang berubah |
| `server` | Tiap request (SSR) | Data terbaru dari API/DB |

Proyek ini memakai `output: 'server'`, jadi halaman dirender saat request. Satu
halaman bisa dipaksa statis:

```astro
---
export const prerender = true;
---
```

Halaman `prerender = true` mengambil data **saat build**, jadi backend harus
hidup ketika `npm run build`.

## 7. Jebakan

- Frontmatter jalan di server: `window`, `document`, `localStorage` tidak ada.
- `set:html` tidak di-escape → wajib sanitasi dulu.
- Pakai `class`, bukan `className` (kecuali di dalam `.tsx`).
- Jangan render secret; semua yang dirender terkirim ke browser.
- Komponen `.astro` selalu dirender di server, tidak pernah interaktif.
