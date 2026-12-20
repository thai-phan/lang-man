export interface VocabExample {
  id: number;
  text: string;
  type: string;
}

export interface VocabSummary {
  id: number;
  word: string;
  pos: string;
  respelling: string;
  pronunciation: string;
  definition: string;
  meaning_vi: string;
  chapter: string;
  source: string;
}

export interface VocabWord extends VocabSummary {
  definitions: string[];
  etymology: string;
  word_date: string;
  sessions: number[];
  examples: VocabExample[];
  created_at: string;
}

export interface VocabListResponse {
  words: VocabSummary[];
  has_more: boolean;
}

export interface VocabPos {
  pos: string;
  count: number;
}

export interface VocabChapter {
  chapter: string;
  count: number;
}

export interface VocabStats {
  total_words: number;
  total_examples: number;
  total_chapters: number;
}
