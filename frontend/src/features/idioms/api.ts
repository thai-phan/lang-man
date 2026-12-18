import { request } from '../../shared/api/client';
import type {
  CreateIdiomPayload,
  IdiomWithProgress,
  ReviewQuality,
  Stats,
} from './types';

export function fetchStats(): Promise<Stats> {
  return request<Stats>('/api/stats');
}

export function fetchIdioms(params?: {
  category?: string;
  difficulty?: string;
  status?: string;
  favorite?: boolean;
  due?: boolean;
  q?: string;
}): Promise<IdiomWithProgress[]> {
  const search = new URLSearchParams();
  if (params?.category && params.category !== 'All') search.set('category', params.category);
  if (params?.difficulty && params.difficulty !== 'All') search.set('difficulty', params.difficulty);
  if (params?.status && params.status !== 'All') search.set('status', params.status);
  if (params?.favorite) search.set('favorite', 'true');
  if (params?.due) search.set('due', 'true');
  if (params?.q?.trim()) search.set('q', params.q.trim());

  const qs = search.toString();
  return request<IdiomWithProgress[]>(`/api/idioms${qs ? `?${qs}` : ''}`);
}

export function reviewIdiom(id: number, quality: ReviewQuality): Promise<IdiomWithProgress> {
  return request<IdiomWithProgress>(`/api/idioms/${id}/review`, {
    method: 'POST',
    body: JSON.stringify({ quality }),
  });
}

export function toggleFavorite(id: number): Promise<IdiomWithProgress> {
  return request<IdiomWithProgress>(`/api/idioms/${id}/favorite`, {
    method: 'POST',
  });
}

export function createIdiom(payload: CreateIdiomPayload): Promise<IdiomWithProgress> {
  return request<IdiomWithProgress>('/api/idioms', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}
