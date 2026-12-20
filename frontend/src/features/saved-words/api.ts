import { request } from '../../shared/api/client';
import type { SavedWordsPage, StarDictEntry } from './types';

export function fetchSavedWordsPage(params: {
  q?: string;
  source?: string;
  page: number;
  pageSize: number;
}): Promise<SavedWordsPage> {
  const search = new URLSearchParams();
  if (params.q?.trim()) search.set('q', params.q.trim());
  if (params.source && params.source !== 'All') search.set('source', params.source);
  search.set('page', String(params.page));
  search.set('page_size', String(params.pageSize));
  return request<SavedWordsPage>(`/api/phonetics?${search.toString()}`);
}

export function deleteSavedWord(word: string): Promise<{ deleted: string }> {
  return request<{ deleted: string }>(`/api/phonetics/${encodeURIComponent(word)}`, {
    method: 'DELETE',
  });
}

export function fetchDictionarySample(params: {
  q?: string;
  offset?: number;
  count?: number;
}): Promise<StarDictEntry[]> {
  const search = new URLSearchParams();
  if (params.q?.trim()) search.set('q', params.q.trim());
  if (params.offset) search.set('offset', String(params.offset));
  search.set('count', String(params.count ?? 10));
  return request<StarDictEntry[]>(`/api/dictionary/sample?${search.toString()}`);
}
