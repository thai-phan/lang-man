export type ReviewQuality = 'again' | 'hard' | 'good' | 'easy';

export interface IdiomWithProgress {
  id: number;
  phrase: string;
  meaning_en: string;
  meaning_vi: string;
  literal_meaning: string;
  example_en: string;
  example_vi: string;
  category: string;
  difficulty: 'Beginner' | 'Intermediate' | 'Advanced' | string;
  origin: string;
  created_at: string;
  idiom_id: number;
  status: 'new' | 'learning' | 'mastered';
  repetitions: number;
  ease_factor: number;
  interval_days: number;
  next_review_at: string | null;
  last_reviewed_at: string | null;
  correct_count: number;
  wrong_count: number;
  is_favorite: boolean;
}

export interface Stats {
  total_idioms: number;
  mastered_count: number;
  learning_count: number;
  new_count: number;
  favorite_count: number;
  due_count: number;
  total_reviews: number;
  accuracy_rate: number;
}

export interface CreateIdiomPayload {
  phrase: string;
  meaning_en: string;
  meaning_vi: string;
  literal_meaning: string;
  example_en: string;
  example_vi: string;
  category: string;
  difficulty: string;
  origin: string;
}
