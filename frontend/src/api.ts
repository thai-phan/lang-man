import type {
  CreateIdiomPayload,
  IdiomWithProgress,
  PronounceResponse,
  QuizQuestion,
  ReviewQuality,
  Stats,
  TranslateResponse,
} from './types';

async function request<T>(url: string, options?: RequestInit): Promise<T> {
  const res = await fetch(url, {
    headers: {
      'Content-Type': 'application/json',
      ...(options?.headers ?? {}),
    },
    ...options,
  });
  if (!res.ok) {
    const errBody = await res.json().catch(() => ({}));
    throw new Error(errBody.error || `Request failed (${res.status})`);
  }
  return res.json();
}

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

export function fetchQuiz(count = 10, category = 'All'): Promise<QuizQuestion[]> {
  const search = new URLSearchParams({ count: String(count) });
  if (category !== 'All') search.set('category', category);
  return request<QuizQuestion[]>(`/api/quiz?${search.toString()}`);
}

export function translateText(text: string): Promise<TranslateResponse> {
  return request<TranslateResponse>('/api/translate', {
    method: 'POST',
    body: JSON.stringify({ text }),
  });
}

export function pronounceText(text: string): Promise<PronounceResponse> {
  return request<PronounceResponse>('/api/pronounce', {
    method: 'POST',
    body: JSON.stringify({ text }),
  });
}
