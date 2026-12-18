import { request } from '../../shared/api/client';
import type { QuizQuestion } from './types';

export function fetchQuiz(count = 10, category = 'All'): Promise<QuizQuestion[]> {
  const search = new URLSearchParams({ count: String(count) });
  if (category !== 'All') search.set('category', category);
  return request<QuizQuestion[]>(`/api/quiz?${search.toString()}`);
}
