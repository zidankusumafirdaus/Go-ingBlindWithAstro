export type Post = {
  id: string;
  title: string;
  link: string;
  publishedAt: string;
  tags: string[] | null;
  coverImage?: string | null;
  content?: string;
};
