import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  deleteProviderKey,
  deleteProviderModel,
  fetchProviders,
  saveModelConfig,
  saveProviderKey,
  saveProviderModel,
  syncProviderModels,
} from '../api';
import type { AIConfig, BackendModelConfig, ProviderPreset } from '../types';

const PLACEHOLDER_PRESET: ProviderPreset = {
  id: '',
  name: 'Loading provider...',
  kind: 'openai_compat',
  base_url: '',
  default_model: '',
  models: [],
  requires_key: false,
  has_server_key: false,
};

const EMPTY_AI_CONFIG: AIConfig = {
  provider: '',
  model: '',
  baseUrl: '',
  useAIForPhonics: false,
};

function fromBackendConfig(cfg: BackendModelConfig): AIConfig {
  return {
    provider: cfg.provider,
    model: cfg.model,
    baseUrl: cfg.base_url,
    useAIForPhonics: cfg.use_ai_for_phonics,
  };
}

function toBackendConfig(cfg: AIConfig): BackendModelConfig {
  return {
    provider: cfg.provider,
    model: cfg.model,
    base_url: cfg.baseUrl,
    use_ai_for_phonics: cfg.useAIForPhonics,
  };
}

export function useAIConfig() {
  const [providers, setProviders] = useState<ProviderPreset[]>([]);
  const [aiConfig, setAIConfig] = useState<AIConfig>(EMPTY_AI_CONFIG);
  const configRef = useRef<AIConfig>(aiConfig);
  configRef.current = aiConfig;
  const saveTimerRef = useRef<number | null>(null);

  useEffect(() => {
    // Clear any legacy localStorage model configs; backend JSON is now the single source of truth.
    if (typeof window !== 'undefined') {
      window.localStorage.removeItem('langman-ai-config');
      window.localStorage.removeItem('langman-ai-default-v2');
    }

    let cancelled = false;
    fetchProviders()
      .then((res) => {
        if (cancelled) return;
        if (res.providers?.length) {
          setProviders(res.providers);
        }
        if (res.active_config?.provider) {
          setAIConfig(fromBackendConfig(res.active_config));
        }
      })
      .catch(() => {
        // Keep initial empty state if backend is temporarily unreachable.
      });

    return () => {
      cancelled = true;
      if (saveTimerRef.current !== null) {
        window.clearTimeout(saveTimerRef.current);
      }
    };
  }, []);

  const persistConfig = useCallback((next: AIConfig, immediate = false) => {
    if (!next.provider) return;
    if (saveTimerRef.current !== null) {
      window.clearTimeout(saveTimerRef.current);
      saveTimerRef.current = null;
    }
    const flush = () => {
      saveTimerRef.current = null;
      void saveModelConfig(toBackendConfig(next)).catch(() => {
        // Ignore transient network errors during typing.
      });
    };
    if (immediate) {
      flush();
    } else {
      saveTimerRef.current = window.setTimeout(flush, 250);
    }
  }, []);

  const activePreset = useMemo(
    () => providers.find((p) => p.id === aiConfig.provider) ?? providers[0] ?? PLACEHOLDER_PRESET,
    [providers, aiConfig.provider],
  );

  const selectProvider = useCallback(
    (providerId: string) => {
      const target = providers.find((p) => p.id === providerId);
      const next: AIConfig = {
        ...configRef.current,
        provider: providerId,
        model: target?.default_model ?? '',
        baseUrl: target?.base_url ?? '',
        useAIForPhonics: target?.kind === 'openai_compat',
      };
      configRef.current = next;
      setAIConfig(next);
      persistConfig(next, true);
    },
    [providers, persistConfig],
  );

  const updateAIConfig = useCallback(
    (patch: Partial<AIConfig>) => {
      const next: AIConfig = { ...configRef.current, ...patch };
      configRef.current = next;
      setAIConfig(next);
      const immediate =
        typeof patch.useAIForPhonics === 'boolean' ||
        typeof patch.provider === 'string' ||
        typeof patch.model === 'string';
      persistConfig(next, immediate);
    },
    [persistConfig],
  );

  const saveKeyOnBackend = useCallback(async (provider: string, apiKey: string) => {
    const res = await saveProviderKey(provider, apiKey);
    setProviders((prev) =>
      prev.map((p) =>
        p.id === provider
          ? { ...p, has_server_key: res.has_server_key, masked_key: res.masked_key }
          : p,
      ),
    );
  }, []);

  const removeKeyOnBackend = useCallback(async (provider: string) => {
    const res = await deleteProviderKey(provider);
    setProviders((prev) =>
      prev.map((p) =>
        p.id === provider
          ? { ...p, has_server_key: res.has_server_key, masked_key: res.masked_key }
          : p,
      ),
    );
  }, []);

  const addAvailableModel = useCallback(
    async (provider: string, model: string, setDefault = false) => {
      const res = await saveProviderModel(provider, model, setDefault);
      setProviders((prev) =>
        prev.map((p) =>
          p.id === provider
            ? { ...p, models: res.models, default_model: res.default_model }
            : p,
        ),
      );
    },
    [],
  );

  const removeAvailableModel = useCallback(async (provider: string, model: string) => {
    const res = await deleteProviderModel(provider, model);
    setProviders((prev) =>
      prev.map((p) =>
        p.id === provider
          ? { ...p, models: res.models, default_model: res.default_model }
          : p,
      ),
    );
  }, []);

  const reloadProviderModels = useCallback(
    async (provider: string, baseUrl?: string) => {
      const res = await syncProviderModels(provider, baseUrl);
      setProviders((prev) =>
        prev.map((p) =>
          p.id === provider
            ? { ...p, models: res.models, default_model: res.default_model }
            : p,
        ),
      );
      if (!configRef.current.model && res.default_model) {
        const next = { ...configRef.current, model: res.default_model };
        setAIConfig(next);
        persistConfig(next, true);
      }
      return res.models;
    },
    [persistConfig],
  );

  return {
    providers,
    activePreset,
    aiConfig,
    selectProvider,
    updateAIConfig,
    saveKeyOnBackend,
    removeKeyOnBackend,
    addAvailableModel,
    removeAvailableModel,
    reloadProviderModels,
  };
}
