import { useEffect, useState } from 'react';
import { RefreshCw, X } from 'lucide-react';
import type { AIConfig, ProviderPreset } from '../../ai';
import type { Theme } from '../types';

interface SettingsModalProps {
  open: boolean;
  onClose: () => void;
  autoTranslate: boolean;
  onToggleAutoTranslate: () => void;
  theme: Theme;
  onThemeChange: (theme: Theme) => void;
  providers: ProviderPreset[];
  activePreset: ProviderPreset;
  aiConfig: AIConfig;
  onSelectProvider: (providerId: string) => void;
  onUpdateAIConfig: (patch: Partial<AIConfig>) => void;
  onSaveKey: (provider: string, apiKey: string) => Promise<void>;
  onRemoveKey: (provider: string) => Promise<void>;
  onSaveModel: (provider: string, model: string) => Promise<void>;
  onRemoveModel: (provider: string, model: string) => Promise<void>;
  onReloadModels: (provider: string, baseUrl?: string) => Promise<string[]>;
}

export function SettingsModal({
  open,
  onClose,
  autoTranslate,
  onToggleAutoTranslate,
  theme,
  onThemeChange,
  providers,
  activePreset,
  aiConfig,
  onSelectProvider,
  onUpdateAIConfig,
  onSaveKey,
  onRemoveKey,
  onSaveModel,
  onRemoveModel,
  onReloadModels,
}: SettingsModalProps) {
  const [keyInput, setKeyInput] = useState('');
  const [keyBusy, setKeyBusy] = useState(false);
  const [keyMessage, setKeyMessage] = useState('');
  const [keyError, setKeyError] = useState('');
  const [modelBusy, setModelBusy] = useState(false);
  const [modelMessage, setModelMessage] = useState('');
  const [modelError, setModelError] = useState('');

  useEffect(() => {
    setKeyInput('');
    setKeyMessage('');
    setKeyError('');
    setModelMessage('');
    setModelError('');
  }, [aiConfig.provider, open]);

  if (!open) return null;

  const isLLM = activePreset.kind === 'openai_compat';
  const presetHasModel = activePreset.models.includes(aiConfig.model);

  const handleSaveKey = async () => {
    if (!keyInput.trim() || keyBusy) return;
    setKeyBusy(true);
    setKeyError('');
    setKeyMessage('');
    try {
      await onSaveKey(aiConfig.provider, keyInput.trim());
      setKeyInput('');
      setKeyMessage('API key saved in backend/config.local.json');
    } catch (err) {
      setKeyError(err instanceof Error ? err.message : 'Failed to save key');
    } finally {
      setKeyBusy(false);
    }
  };

  const handleRemoveKey = async () => {
    if (keyBusy) return;
    setKeyBusy(true);
    setKeyError('');
    setKeyMessage('');
    try {
      await onRemoveKey(aiConfig.provider);
      setKeyMessage('Stored key removed from backend');
    } catch (err) {
      setKeyError(err instanceof Error ? err.message : 'Failed to remove key');
    } finally {
      setKeyBusy(false);
    }
  };

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div
        className="modal modal-wide component-box"
        role="dialog"
        aria-modal="true"
        aria-labelledby="settings-title"
        onClick={(e) => e.stopPropagation()}
      >
        <span className="component-tag component-corner-tag">SettingsModal</span>
        <div className="card-header">
          <h2 id="settings-title" style={{ margin: 0, fontSize: '1.25rem' }}>
            Settings
          </h2>
          <button
            type="button"
            className="icon-btn"
            aria-label="Close settings"
            onClick={onClose}
          >
            <X size={16} />
          </button>
        </div>

        <div className="settings-list">
          <div className="setting-block">
            <div className="setting-title">API Provider &amp; Model</div>
            <div className="hint-text" style={{ marginBottom: 12 }}>
              Available models are stored in SQLite (<code>langman.db</code>); active selection and API keys are saved in <code>backend/config.local.json</code>.
            </div>

            <div className="form-grid" style={{ marginTop: 0 }}>
              <label className="field-label">
                <span>Provider</span>
                <select
                  className="select-input"
                  value={aiConfig.provider}
                  onChange={(e) => onSelectProvider(e.target.value)}
                >
                  {providers.map((p) => (
                    <option key={p.id} value={p.id}>
                      {p.name}
                    </option>
                  ))}
                </select>
              </label>

              {isLLM && (
                <>
                  <div className="field-label">
                    <div className="card-header">
                      <span>Model</span>
                      <button
                        type="button"
                        className="btn"
                        style={{ padding: '4px 10px', minHeight: 28, fontSize: '0.78rem' }}
                        disabled={modelBusy}
                        onClick={() => {
                          setModelBusy(true);
                          setModelMessage('');
                          setModelError('');
                          void onReloadModels(aiConfig.provider, aiConfig.baseUrl)
                            .then((models) => {
                              setModelMessage(`Reloaded ${models.length} models from provider`);
                            })
                            .catch((err) => {
                              setModelError(
                                err instanceof Error ? err.message : 'Failed to reload models',
                              );
                            })
                            .finally(() => setModelBusy(false));
                        }}
                      >
                        <RefreshCw size={12} />
                        <span>{modelBusy ? 'Reloading...' : 'Reload'}</span>
                      </button>
                    </div>
                    {activePreset.models.length > 0 ? (
                      <div className="form-row">
                        <select
                          className="select-input"
                          value={presetHasModel ? aiConfig.model : '__custom__'}
                          onChange={(e) => {
                            if (e.target.value !== '__custom__') {
                              onUpdateAIConfig({ model: e.target.value });
                            }
                          }}
                        >
                          {activePreset.models.map((m) => (
                            <option key={m} value={m}>
                              {m}
                            </option>
                          ))}
                          <option value="__custom__">Custom model...</option>
                        </select>
                        <input
                          type="text"
                          className="text-input"
                          placeholder="e.g. DeepSeek-V4-Flash"
                          value={aiConfig.model}
                          onChange={(e) => onUpdateAIConfig({ model: e.target.value })}
                        />
                        {!presetHasModel && aiConfig.model.trim() && (
                          <button
                            type="button"
                            className="btn"
                            disabled={modelBusy}
                            onClick={() => {
                              setModelBusy(true);
                              void onSaveModel(aiConfig.provider, aiConfig.model.trim()).finally(
                                () => setModelBusy(false),
                              );
                            }}
                          >
                            Save to DB
                          </button>
                        )}
                        {presetHasModel && activePreset.models.length > 1 && (
                          <button
                            type="button"
                            className="btn"
                            disabled={modelBusy}
                            onClick={() => {
                              setModelBusy(true);
                              void onRemoveModel(aiConfig.provider, aiConfig.model).finally(() =>
                                setModelBusy(false),
                              );
                            }}
                          >
                            Remove
                          </button>
                        )}
                      </div>
                    ) : (
                      <input
                        type="text"
                        className="text-input"
                        placeholder="Model ID (e.g. DeepSeek-V4-Flash)"
                        value={aiConfig.model}
                        onChange={(e) => onUpdateAIConfig({ model: e.target.value })}
                      />
                    )}
                    {modelMessage && (
                      <span className="feedback-correct" style={{ fontSize: '0.8rem' }}>
                        {modelMessage}
                      </span>
                    )}
                    {modelError && (
                      <span className="feedback-wrong" style={{ fontSize: '0.8rem' }}>
                        {modelError}
                      </span>
                    )}
                  </div>

                  <label className="field-label">
                    <span>Base URL</span>
                    <input
                      type="url"
                      className="text-input"
                      placeholder="https://api.tokenlab.amd.com/v1"
                      value={aiConfig.baseUrl}
                      onChange={(e) => onUpdateAIConfig({ baseUrl: e.target.value })}
                    />
                  </label>

                  <div className="field-label">
                    <div className="card-header">
                      <span>API Key (saved in backend/config.local.json)</span>
                      {activePreset.has_server_key && (
                        <span className="badge badge-mastered">
                          Saved {activePreset.masked_key || ''}
                        </span>
                      )}
                    </div>
                    <div className="toolbar-group">
                      <input
                        type="password"
                        className="text-input"
                        style={{ flex: 1 }}
                        placeholder={
                          activePreset.has_server_key
                            ? 'Enter new key to replace saved key'
                            : 'Paste Bearer API key to save on backend'
                        }
                        value={keyInput}
                        onChange={(e) => setKeyInput(e.target.value)}
                      />
                      <button
                        type="button"
                        className="btn btn-primary"
                        disabled={!keyInput.trim() || keyBusy}
                        onClick={() => void handleSaveKey()}
                      >
                        {keyBusy ? 'Saving...' : 'Save Key'}
                      </button>
                      {activePreset.has_server_key && (
                        <button
                          type="button"
                          className="btn"
                          disabled={keyBusy}
                          onClick={() => void handleRemoveKey()}
                        >
                          Remove
                        </button>
                      )}
                    </div>
                    {keyMessage && <span className="feedback-correct" style={{ fontSize: '0.8rem' }}>{keyMessage}</span>}
                    {keyError && <span className="feedback-wrong" style={{ fontSize: '0.8rem' }}>{keyError}</span>}
                  </div>

                  <div className="setting-inline">
                    <div>
                      <div className="setting-title" style={{ fontSize: '0.88rem' }}>
                        Use AI model for Word Phonics
                      </div>
                      <div className="hint-text">
                        Generate American English respelling &amp; IPA with {aiConfig.model || 'selected model'}
                      </div>
                    </div>
                    <button
                      type="button"
                      role="switch"
                      aria-checked={aiConfig.useAIForPhonics}
                      className={`switch-btn ${aiConfig.useAIForPhonics ? 'on' : ''}`}
                      onClick={() =>
                        onUpdateAIConfig({ useAIForPhonics: !aiConfig.useAIForPhonics })
                      }
                    >
                      <span className="switch-thumb" />
                    </button>
                  </div>
                </>
              )}
            </div>
          </div>

          <div className="setting-row">
            <div>
              <div className="setting-title">Auto-update</div>
              <div className="hint-text">
                Automatically analyze or translate as you type or paste
              </div>
            </div>
            <button
              type="button"
              role="switch"
              aria-checked={autoTranslate}
              className={`switch-btn ${autoTranslate ? 'on' : ''}`}
              onClick={onToggleAutoTranslate}
            >
              <span className="switch-thumb" />
            </button>
          </div>

          <div className="setting-row">
            <div>
              <div className="setting-title">Theme</div>
              <div className="hint-text">Choose Light or Dark appearance</div>
            </div>
            <div className="phonetic-mode-pills">
              <button
                type="button"
                className={`mode-pill ${theme === 'light' ? 'active' : ''}`}
                onClick={() => onThemeChange('light')}
              >
                Light
              </button>
              <button
                type="button"
                className={`mode-pill ${theme === 'dark' ? 'active' : ''}`}
                onClick={() => onThemeChange('dark')}
              >
                Dark
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
