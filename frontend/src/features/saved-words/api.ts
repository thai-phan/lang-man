import { request } from '../../shared/api/client';
import type { SavedWord } from './types';

export function fetchSavedWords(q?: string, source?: string): Promise<SavedWord[]> {
  const search = new URLSearchParams();
  if (q?.trim()) search.set('q', q.trim());
  if (source && source !== 'All') search.set('source', source);
  const qs = search.toString();
  return request<SavedWord[]>(`/api/phonetics${qs ? `?${qs}` : ''}`);
}

export function deleteSavedWord(word: string): Promise<{ deleted: string }> {
  return request<{ deleted: string }>(`/api/phonetics/${encodeURIComponent(word)}`, {
    method: 'DELETE',
  });
}
