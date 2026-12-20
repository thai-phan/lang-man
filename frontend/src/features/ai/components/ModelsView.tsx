import { Fragment, useEffect, useMemo, useState } from 'react';
import { Check, Cpu, KeyRound, Plus, RefreshCw, Search, Star, Trash2 } from 'lucide-react';
import { useLocalStorage } from '../../../shared/hooks/useLocalStorage';
import type { AIConfig, ProviderPreset } from '../types';
import { groupModels, isFreeModel } from '../utils/models';

interface ModelsViewProps {
  providers: ProviderPreset[];
  activePreset: ProviderPreset;
  aiConfig: AIConfig;
  onUpdateAIConfig: (patch: Partial<AIConfig>) => void;
  onSaveKey: (provider: string, apiKey: string) => Promise<void>;
  onRemoveKey: (provider: string) => Promise<void>;
  onSaveModel: (provider: string, model: string, setDefault?: boolean) => Promise<void>;
  onRemoveModel: (provider: string, model: string) => Promise<void>;
  onReloadModels: (provider: string, baseUrl?: string) => Promise<string[]>;
}

export function ModelsView({
  providers,
  activePreset,
  aiConfig,
  onUpdateAIConfig,
  onSaveKey,
  onRemoveKey,
  onSaveModel,
  onRemoveModel,
  onReloadModels,
}: ModelsViewProps) {
  const [selectedProviderId, setSelectedProviderId] = useState(
    aiConfig.provider || providers[0]?.id || 'amd',
  );
  const [search, setSearch] = useState('');
  const [freeOnly, setFreeOnly] = useLocalStorage<boolean>(
    'langman-models-free-only',
    false,
    (raw) => raw === 'true',
  );
  const [newModel, setNewModel] = useState('');
  const [baseUrlDraft, setBaseUrlDraft] = useState('');
  const [keyInput, setKeyInput] = useState('');
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState('');
  const [error, setError] = useState('');

  useEffect(() => {
    if (!selectedProviderId && aiConfig.provider) {
      setSelectedProviderId(aiConfig.provider);
    }
  }, [aiConfig.provider, selectedProviderId]);

  const selectedProvider = useMemo(
    () =>
      providers.find((p) => p.id === selectedProviderId) ??
      providers.find((p) => p.id === aiConfig.provider) ??
      activePreset,
    [providers, selectedProviderId, aiConfig.provider, activePreset],
  );

  useEffect(() => {
    setBaseUrlDraft(
      selectedProvider.id === aiConfig.provider
        ? aiConfig.baseUrl || selectedProvider.base_url
        : selectedProvider.base_url,
    );
    setKeyInput('');
    setMessage('');
    setError('');
  }, [selectedProvider.id, selectedProvider.base_url, aiConfig.provider, aiConfig.baseUrl]);

  const isLLM = selectedProvider.kind === 'openai_compat';

  const freeCount = useMemo(
    () => selectedProvider.models.filter(isFreeModel).length,
    [selectedProvider.models],
  );

  const filteredModels = useMemo(() => {
    const q = search.trim().toLowerCase();
    return selectedProvider.models.filter((m) => {
      if (freeOnly && !isFreeModel(m)) return false;
      if (q && !m.toLowerCase().includes(q)) return false;
      return true;
    });
  }, [selectedProvider.models, search, freeOnly]);

  const shouldGroup =
    selectedProvider.id === 'openrouter' ||
    filteredModels.some((m) => m.includes('/'));

  const modelGroups = useMemo(
    () => (shouldGroup ? groupModels(filteredModels) : [{ group: '', models: filteredModels, freeCount }]),
    [shouldGroup, filteredModels, freeCount],
  );

  const handleUseModel = (modelId: string) => {
    onUpdateAIConfig({
      provider: selectedProvider.id,
      model: modelId,
      baseUrl: baseUrlDraft.trim() || selectedProvider.base_url,
      useAIForPhonics: selectedProvider.kind === 'openai_compat',
    });
    setMessage(`Active model set to ${selectedProvider.name} / ${modelId}`);
    setError('');
  };

  const handleReload = async () => {
    if (busy || !isLLM) return;
    setBusy(true);
    setMessage('');
    setError('');
    try {
      const models = await onReloadModels(selectedProvider.id, baseUrlDraft.trim());
      setMessage(`Reloaded ${models.length} models from ${selectedProvider.name}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to reload models');
    } finally {
      setBusy(false);
    }
  };

  const handleAddModel = async () => {
    const trimmed = newModel.trim();
    if (!trimmed || busy) return;
    setBusy(true);
    setMessage('');
    setError('');
    try {
      await onSaveModel(selectedProvider.id, trimmed, false);
      setNewModel('');
      setMessage(`Saved model "${trimmed}" to langman.db`);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to save model');
    } finally {
      setBusy(false);
    }
  };

  const handleSetDefault = async (modelId: string) => {
    if (busy) return;
    setBusy(true);
    setMessage('');
    setError('');
    try {
      await onSaveModel(selectedProvider.id, modelId, true);
      setMessage(`Set "${modelId}" as default model for ${selectedProvider.name}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to update default model');
    } finally {
      setBusy(false);
    }
  };

  const handleDeleteModel = async (modelId: string) => {
    if (busy) return;
    setBusy(true);
    setMessage('');
    setError('');
    try {
      await onRemoveModel(selectedProvider.id, modelId);
      setMessage(`Removed "${modelId}" from ${selectedProvider.name}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to remove model');
    } finally {
      setBusy(false);
    }
  };

  const handleSaveKey = async () => {
    if (!keyInput.trim() || busy) return;
    setBusy(true);
    setMessage('');
    setError('');
    try {
      await onSaveKey(selectedProvider.id, keyInput.trim());
      setKeyInput('');
      setMessage(`Saved API key for ${selectedProvider.name} in langman.db`);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to save API key');
    } finally {
      setBusy(false);
    }
  };

  const handleRemoveKey = async () => {
    if (busy) return;
    setBusy(true);
    setMessage('');
    setError('');
    try {
      await onRemoveKey(selectedProvider.id);
      setMessage(`Removed API key for ${selectedProvider.name}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to remove API key');
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="models-page component-box">
      <span className="component-tag component-corner-tag">ModelsView</span>

      <div className="models-header-card">
        <div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 4 }}>
            <Cpu size={18} />
            <h2 style={{ margin: 0, fontSize: '1.2rem' }}>AI Providers &amp; Models</h2>
          </div>
          <div className="hint-text">
            Available models and API keys are persisted in <code>langman.db</code>; active selection lives in{' '}
            <code>backend/config.local.json</code>.
          </div>
        </div>

        <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: 10 }}>
          <span className="badge badge-category">
            Active: {activePreset.name} • {aiConfig.model || '—'}
          </span>
          <button
            type="button"
            className="btn btn-sm"
            onClick={() => onUpdateAIConfig({ useAIForPhonics: !aiConfig.useAIForPhonics })}
          >
            AI Phonics: {aiConfig.useAIForPhonics ? 'ON' : 'OFF'}
          </button>
        </div>
      </div>

      <div className="models-provider-tabs" role="tablist" aria-label="AI Providers">
        {providers.map((p) => (
          <button
            key={p.id}
            type="button"
            role="tab"
            aria-selected={selectedProvider.id === p.id}
            className={`provider-tab ${selectedProvider.id === p.id ? 'active' : ''}`}
            onClick={() => setSelectedProviderId(p.id)}
          >
            <span>{p.name}</span>
            <span className="count-pill">{p.models.length}</span>
          </button>
        ))}
      </div>

      <div className="models-grid">
        <div className="models-panel">
          <div className="card-header">
            <h3 style={{ margin: 0, fontSize: '1rem' }}>{selectedProvider.name}</h3>
            {selectedProvider.requires_key ? (
              selectedProvider.has_server_key ? (
                <span className="badge badge-mastered">Key {selectedProvider.masked_key || 'saved'}</span>
              ) : (
                <span className="badge badge-learning">Key required</span>
              )
            ) : (
              <span className="badge badge-category">No key needed</span>
            )}
          </div>

          <label className="field-label">
            <span>Base URL</span>
            <input
              type="url"
              className="text-input"
              value={baseUrlDraft}
              placeholder="https://api.tokenlab.amd.com/v1"
              onChange={(e) => {
                setBaseUrlDraft(e.target.value);
                if (aiConfig.provider === selectedProvider.id) {
                  onUpdateAIConfig({ baseUrl: e.target.value });
                }
              }}
            />
          </label>

          {isLLM && (
            <div className="field-label">
              <span>API Key (langman.db)</span>
              <div className="toolbar-group">
                <input
                  type="password"
                  className="text-input"
                  style={{ flex: 1 }}
                  placeholder={
                    selectedProvider.has_server_key
                      ? 'Replace saved key...'
                      : 'Paste Bearer API key...'
                  }
                  value={keyInput}
                  onChange={(e) => setKeyInput(e.target.value)}
                />
                <button
                  type="button"
                  className="btn btn-primary btn-sm"
                  disabled={!keyInput.trim() || busy}
                  onClick={() => void handleSaveKey()}
                >
                  <KeyRound size={13} /> Save
                </button>
                {selectedProvider.has_server_key && (
                  <button
                    type="button"
                    className="btn btn-sm"
                    disabled={busy}
                    onClick={() => void handleRemoveKey()}
                  >
                    Remove
                  </button>
                )}
              </div>
            </div>
          )}

          {isLLM && (
            <div className="field-label">
              <span>Add Model to DB</span>
              <div className="toolbar-group">
                <input
                  type="text"
                  className="text-input"
                  style={{ flex: 1 }}
                  placeholder="e.g. DeepSeek-V4.1-Flash"
                  value={newModel}
                  onChange={(e) => setNewModel(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') {
                      e.preventDefault();
                      void handleAddModel();
                    }
                  }}
                />
                <button
                  type="button"
                  className="btn btn-sm"
                  disabled={!newModel.trim() || busy}
                  onClick={() => void handleAddModel()}
                >
                  <Plus size={13} /> Add
                </button>
              </div>
            </div>
          )}

          {message && <div className="feedback-correct" style={{ fontSize: '0.82rem' }}>{message}</div>}
          {error && <div className="feedback-wrong" style={{ fontSize: '0.82rem' }}>{error}</div>}
        </div>

        <div className="models-panel">
          <div className="toolbar" style={{ marginBottom: 0 }}>
            <div className="toolbar-group">
              <div style={{ position: 'relative' }}>
                <Search
                  size={15}
                  style={{
                    position: 'absolute',
                    left: 11,
                    top: '50%',
                    transform: 'translateY(-50%)',
                    color: 'var(--text-2)',
                  }}
                />
                <input
                  type="text"
                  className="text-input"
                  style={{ paddingLeft: 32, minWidth: 200 }}
                  placeholder="Filter models..."
                  value={search}
                  onChange={(e) => setSearch(e.target.value)}
                />
              </div>
              <span className="badge badge-category">{filteredModels.length} models</span>
              {(selectedProvider.id === 'openrouter' || freeCount > 0) && (
                <button
                  type="button"
                  className={`mode-pill ${freeOnly ? 'active' : ''}`}
                  onClick={() => setFreeOnly((v) => !v)}
                >
                  Show free only ({freeCount})
                </button>
              )}
            </div>

            {isLLM && (
              <button
                type="button"
                className="btn btn-primary btn-sm"
                disabled={busy}
                onClick={() => void handleReload()}
              >
                <RefreshCw size={14} />
                <span>{busy ? 'Reloading...' : 'Reload from /models'}</span>
              </button>
            )}
          </div>

          {filteredModels.length === 0 ? (
            <div className="empty-state" style={{ padding: 24 }}>
              No models found for {selectedProvider.name}.
            </div>
          ) : (
            <div className="models-list-table-wrap">
              <table className="models-table">
                <thead>
                  <tr>
                    <th>Model ID</th>
                    <th>Status</th>
                    <th style={{ textAlign: 'right' }}>Actions</th>
                  </tr>
                </thead>
                <tbody>
                  {modelGroups.map((grp) => (
                    <Fragment key={grp.group || '_all'}>
                      {shouldGroup && grp.group && (
                        <tr className="model-group-row">
                          <td colSpan={3}>
                            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                              <span>{grp.group}</span>
                              <span>
                                {grp.models.length} models
                                {grp.freeCount > 0 ? ` • ${grp.freeCount} free` : ''}
                              </span>
                            </div>
                          </td>
                        </tr>
                      )}
                      {grp.models.map((modelId) => {
                        const isActive =
                          aiConfig.provider === selectedProvider.id && aiConfig.model === modelId;
                        const isDefault = selectedProvider.default_model === modelId;
                        const isFree = isFreeModel(modelId);
                        return (
                          <tr key={modelId}>
                            <td className="model-id-cell">{modelId}</td>
                            <td>
                              <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
                                {isFree && <span className="badge badge-mastered">Free</span>}
                                {isActive && <span className="badge badge-mastered">Active</span>}
                                {isDefault && <span className="badge badge-category">Default</span>}
                                {!isFree && !isActive && !isDefault && (
                                  <span style={{ color: 'var(--text-2)', fontSize: '0.78rem' }}>
                                    Available
                                  </span>
                                )}
                              </div>
                            </td>
                            <td>
                              <div className="model-actions">
                                {!isActive && (
                                  <button
                                    type="button"
                                    className="btn btn-primary btn-sm"
                                    onClick={() => handleUseModel(modelId)}
                                  >
                                    <Check size={13} /> Use
                                  </button>
                                )}
                                {!isDefault && (
                                  <button
                                    type="button"
                                    className="btn btn-sm"
                                    disabled={busy}
                                    onClick={() => void handleSetDefault(modelId)}
                                    title="Set as default model for this provider"
                                  >
                                    <Star size={13} /> Default
                                  </button>
                                )}
                                {selectedProvider.models.length > 1 && (
                                  <button
                                    type="button"
                                    className="icon-btn"
                                    disabled={busy}
                                    aria-label={`Remove ${modelId}`}
                                    title={`Remove ${modelId}`}
                                    onClick={() => void handleDeleteModel(modelId)}
                                  >
                                    <Trash2 size={14} />
                                  </button>
                                )}
                              </div>
                            </td>
                          </tr>
                        );
                      })}
                    </Fragment>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
