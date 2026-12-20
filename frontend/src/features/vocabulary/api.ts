import { request } from '../../shared/api/client';
import type {
  VocabChapter,
  VocabListResponse,
  VocabPos,
  VocabStats,
  VocabWord,
} from './types';

export function fetchVocabulary(
  params: { q?: string; chapter?: string; source?: string; pos?: string; limit?: number; offset?: number } = {},
): Promise<VocabListResponse> {
  const search = new URLSearchParams();
  if (params.q?.trim()) search.set('q', params.q.trim());
  if (params.chapter && params.chapter !== 'All') search.set('chapter', params.chapter);
  if (params.source && params.source !== 'All') search.set('source', params.source);
  if (params.pos && params.pos !== 'All') search.set('pos', params.pos);
  if (params.limit) search.set('limit', String(params.limit));
  if (params.offset) search.set('offset', String(params.offset));
  const qs = search.toString();
  return request<VocabListResponse>(`/api/vocabulary${qs ? `?${qs}` : ''}`);
}

export function fetchVocabularyWord(word: string): Promise<VocabWord> {
  return request<VocabWord>(`/api/vocabulary/${encodeURIComponent(word)}`);
}

export function fetchVocabularyChapters(): Promise<VocabChapter[]> {
  return request<VocabChapter[]>('/api/vocabulary/chapters');
}

export function fetchVocabularyPos(): Promise<VocabPos[]> {
  return request<VocabPos[]>('/api/vocabulary/pos');
}

export function fetchVocabularyStats(): Promise<VocabStats> {
  return request<VocabStats>('/api/vocabulary/stats');
}
