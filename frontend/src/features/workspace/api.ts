import { request } from '../../shared/api/client';
import type { AIConfig } from '../ai';
import type { PronounceResponse, TranslateResponse } from './types';

function aiPayload(aiConfig?: AIConfig) {
  if (!aiConfig) return {};
  return {
    provider: aiConfig.provider,
    model: aiConfig.model,
    base_url: aiConfig.baseUrl,
  };
}

export function translateText(text: string, aiConfig?: AIConfig): Promise<TranslateResponse> {
  return request<TranslateResponse>('/api/translate', {
    method: 'POST',
    body: JSON.stringify({
      text,
      ...aiPayload(aiConfig),
    }),
  });
}

export function pronounceText(text: string, aiConfig?: AIConfig): Promise<PronounceResponse> {
  return request<PronounceResponse>('/api/pronounce', {
    method: 'POST',
    body: JSON.stringify({
      text,
      use_ai: Boolean(aiConfig?.useAIForPhonics && aiConfig?.provider !== 'mymemory'),
      ...aiPayload(aiConfig),
    }),
  });
}
