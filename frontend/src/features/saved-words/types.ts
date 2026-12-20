export interface SavedWord {
  word: string;
  phonetic: string;
  phonetics: string[];
  respelling: string;
  respellings: string[];
  source: string;
  updated_at: string;
}

export interface SavedWordsPage {
  items: SavedWord[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
  sources: string[];
}

export interface StarDictEntry {
  word: string;
  pronunciation: string;
  respelling: string;
  part_of_speech: string;
  etymology: string;
  date: string;
  definitions: string[];
  raw_entry: string;
}
