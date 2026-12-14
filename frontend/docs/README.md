# Dokumentasi Frontend (Astro)

## Prinsip kunci

- URL ditentukan file di `src/pages/`.
- Data diambil di server lewat `src/services/`, bukan di browser.
- JavaScript hanya dikirim untuk island yang butuh interaksi.
- Dependency satu arah: `pages → components → services → types`.
- `src/routes.ts` hanya registry path/title/page, bukan router.
- Styling: CSS global + scoped, tanpa framework.

## Urutan baca

| # | File | Isi | Kapan dibaca |
|---|---|---|---|
| 1 | [`astro-basics.md`](astro-basics.md) | Konsep Astro: server vs browser, island, rendering | Saat belajar model Astro |
| 2 | [`layer-architecture.md`](layer-architecture.md) | Prinsip, folder, layer, penempatan, naming | Sebelum menambah file |
| 3 | [`development.md`](development.md) | Run/build, env, API, troubleshooting | Saat menjalankan atau mengubah setup |

Hierarki: **README** (gambaran umum) → **astro-basics** (konsep) →
**layer-architecture** (aturan proyek) → **development** (operasional).
