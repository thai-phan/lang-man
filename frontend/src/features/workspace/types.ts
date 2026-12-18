import type { IdiomWithProgress } from '../idioms/types';

export type AnalyticMode = 'phonics' | 'translate';
export type PhoneticMode = 'both' | 'respelling' | 'ipa';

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
  source?: string;
}

export interface PronounceLine {
  line: string;
  words: WordPronunciation[];
}

export interface PronounceResponse {
  words: WordPronunciation[];
  lines: PronounceLine[];
}
