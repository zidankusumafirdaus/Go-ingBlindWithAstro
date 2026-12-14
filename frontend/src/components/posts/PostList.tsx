import { formatDate } from '../../utils/formatDate';
import type { Post } from '../../types/post';
import { ROUTES } from '../../routes';

type PostListProps = { posts: Post[] };

export default function PostList({ posts }: PostListProps) {
  if (posts.length === 0) return <p className="meta">Belum ada tulisan.</p>;
  return (
    <ul className="post-list">
      {posts.map((p) => (
        <li key={p.id}>
          <a className="post-entry" href={ROUTES.post.to(p.id)}>
            {p.coverImage ? (
              <img
                className="post-thumb"
                src={p.coverImage}
                alt=""
                loading="lazy"
                decoding="async"
                width={84}
                height={84}
              />
            ) : null}
            <span className="post-text">
              <span className="post-title">{p.title}</span>
              <time dateTime={p.publishedAt}>{formatDate(p.publishedAt)}</time>
            </span>
          </a>
        </li>
      ))}
    </ul>
  );
}
