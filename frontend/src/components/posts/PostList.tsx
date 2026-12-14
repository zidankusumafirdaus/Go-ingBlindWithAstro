import { formatDate } from '../../utils/formatDate';
import type { Post } from '../../types/post';
import { ROUTES } from '../../routes';

type PostListProps = { posts: Post[] };

export default function PostList({ posts }: PostListProps) {
  if (posts.length === 0) return <p>Belum ada tulisan.</p>;
  return (
    <ul>
      {posts.map((p) => (
        <li key={p.id}>
          <a href={ROUTES.post.to(p.id)}>{p.title}</a>
          <br />
          <small>{formatDate(p.publishedAt)}</small>
        </li>
      ))}
    </ul>
  );
}
