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

export interface QuizOption {
  id: number;
  label: string;
}

export interface QuizQuestion {
  idiom_id: number;
  prompt: string;
  sub_prompt: string;
  type: 'meaning_vi' | 'phrase_match';
  options: QuizOption[];
  answer_id: number;
  phrase: string;
  example_en: string;
  meaning_vi: string;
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

export interface TranslateResponse {
  source_text: string;
  translated_text: string;
  detected_idioms: IdiomWithProgress[];
}

export interface WordPronunciation {
  word: string;
  clean_word: string;
  phonetic: string;
  phonetics: string[];
  respelling: string;
  respellings: string[];
}

export interface PronounceLine {
  line: string;
  words: WordPronunciation[];
}

export interface PronounceResponse {
  words: WordPronunciation[];
  lines: PronounceLine[];
}
