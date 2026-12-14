export type Post = {
  id: string;
  title: string;
  link: string;
  publishedAt: string;
  tags: string[] | null;
  content?: string;
};
