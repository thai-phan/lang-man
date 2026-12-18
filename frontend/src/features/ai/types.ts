export interface ProviderPreset {
  id: string;
  name: string;
  kind: 'mymemory' | 'openai_compat';
  base_url: string;
  default_model: string;
  models: string[];
  requires_key: boolean;
  has_server_key: boolean;
  masked_key?: string;
}

export interface BackendModelConfig {
  provider: string;
  model: string;
  base_url: string;
  use_ai_for_phonics: boolean;
}

export interface ProvidersResponse {
  default_provider: string;
  default_model: string;
  active_config: BackendModelConfig;
  providers: ProviderPreset[];
}

export interface SaveConfigResponse {
  active_config: BackendModelConfig;
}

export interface SaveKeyResponse {
  provider: string;
  has_server_key: boolean;
  masked_key?: string;
}

export interface ProviderModelsResponse {
  provider: string;
  models: string[];
  default_model: string;
}

export interface AIConfig {
  provider: string;
  model: string;
  baseUrl: string;
  useAIForPhonics: boolean;
}
