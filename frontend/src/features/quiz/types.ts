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
