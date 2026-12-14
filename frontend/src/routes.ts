export const ROUTES = {
  home: {
    path: '/',
    title: 'Tulisan Saya',
    page: 'src/pages/index.astro',
  },
  list: {
    path: '/tulisan',
    title: 'Semua tulisan',
    page: 'src/pages/tulisan.astro',
  },
  post: {
    pattern: '/posts/:id',
    to: (id: string) => `/posts/${encodeURIComponent(id)}`,
    title: 'Detail Tulisan',
    page: 'src/pages/posts/[id].astro',
  },
} as const;
