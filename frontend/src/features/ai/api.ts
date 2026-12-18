import { request } from '../../shared/api/client';
import type {
  BackendModelConfig,
  ProviderModelsResponse,
  ProvidersResponse,
  SaveConfigResponse,
  SaveKeyResponse,
} from './types';

export function fetchProviders(): Promise<ProvidersResponse> {
  return request<ProvidersResponse>('/api/providers');
}

export function saveModelConfig(config: BackendModelConfig): Promise<SaveConfigResponse> {
  return request<SaveConfigResponse>('/api/providers/config', {
    method: 'PUT',
    body: JSON.stringify(config),
  });
}

export function saveProviderKey(provider: string, apiKey: string): Promise<SaveKeyResponse> {
  return request<SaveKeyResponse>('/api/providers/key', {
    method: 'POST',
    body: JSON.stringify({ provider, api_key: apiKey }),
  });
}

export function deleteProviderKey(provider: string): Promise<SaveKeyResponse> {
  const qs = new URLSearchParams({ provider }).toString();
  return request<SaveKeyResponse>(`/api/providers/key?${qs}`, {
    method: 'DELETE',
  });
}

export function saveProviderModel(
  provider: string,
  model: string,
  setDefault = false,
): Promise<ProviderModelsResponse> {
  return request<ProviderModelsResponse>('/api/providers/models', {
    method: 'POST',
    body: JSON.stringify({ provider, model, set_default: setDefault }),
  });
}

export function deleteProviderModel(
  provider: string,
  model: string,
): Promise<ProviderModelsResponse> {
  const qs = new URLSearchParams({ provider, model }).toString();
  return request<ProviderModelsResponse>(`/api/providers/models?${qs}`, {
    method: 'DELETE',
  });
}

export function syncProviderModels(
  provider: string,
  baseUrl?: string,
): Promise<ProviderModelsResponse> {
  return request<ProviderModelsResponse>('/api/providers/models/sync', {
    method: 'POST',
    body: JSON.stringify({ provider, base_url: baseUrl ?? '' }),
  });
}
