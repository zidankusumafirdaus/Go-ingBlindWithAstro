import { get } from './api';
import type { Post } from '../types/post';

export async function getPosts(): Promise<Post[]> {
  const res = await get('/api/posts');
  if (!res.ok) throw new Error(`API error ${res.status}`);
  return res.json();
}

export async function getPost(id: string): Promise<Post | null> {
  const res = await get(`/api/posts/${encodeURIComponent(id)}`);
  if (res.status === 404) return null;
  if (!res.ok) throw new Error(`API error ${res.status}`);
  return res.json();
}
