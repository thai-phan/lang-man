import type { AIConfig, ProviderPreset } from '../../ai';
import { SAMPLE_TEXT, useWorkspaceAnalysis } from '../hooks/useWorkspaceAnalysis';
import type { AnalyticMode } from '../types';
import { AnalyticPanel } from './AnalyticPanel';
import { SourcePanel } from './SourcePanel';

interface TranslateWorkspaceProps {
  autoTranslate: boolean;
  analyticMode: AnalyticMode;
  aiConfig: AIConfig;
  activePreset: ProviderPreset;
  onOpenSettings: () => void;
}

export function TranslateWorkspace({
  autoTranslate,
  analyticMode,
  aiConfig,
  activePreset,
  onOpenSettings,
}: TranslateWorkspaceProps) {
  const {
    sourceText,
    setSourceText,
    byLine,
    setByLine,
    phoneticMode,
    setPhoneticMode,
    pronunciations,
    pronounceLines,
    loadingPhonetics,
    phoneticError,
    translatedText,
    loadingTranslate,
    translateError,
    copyText,
    copied,
    handleCopy,
    analyzeNow,
    isBusy,
  } = useWorkspaceAnalysis(analyticMode, autoTranslate, aiConfig);

  const engineLabel =
    analyticMode === 'phonics'
      ? aiConfig.useAIForPhonics && activePreset.kind === 'openai_compat'
        ? `${activePreset.name} • ${aiConfig.model}`
        : 'Dictionary + IPA'
      : activePreset.kind === 'openai_compat'
        ? `${activePreset.name} • ${aiConfig.model}`
        : activePreset.name;

  return (
    <div className="translate-workspace">
      <div className="translate-grid">
        <SourcePanel
          sourceText={sourceText}
          onSourceChange={setSourceText}
          onUseSample={() => setSourceText(SAMPLE_TEXT)}
          autoUpdate={autoTranslate}
          loading={isBusy}
          onAnalyze={analyzeNow}
          actionLabel={analyticMode === 'phonics' ? 'Analyze Phonics' : 'Translate'}
        />

        <AnalyticPanel
          analyticMode={analyticMode}
          engineLabel={engineLabel}
          onOpenSettings={onOpenSettings}
          sourceText={sourceText}
          byLine={byLine}
          onByLineChange={setByLine}
          phoneticMode={phoneticMode}
          onPhoneticModeChange={setPhoneticMode}
          pronunciations={pronunciations}
          pronounceLines={pronounceLines}
          loadingPhonetics={loadingPhonetics}
          phoneticError={phoneticError}
          translatedText={translatedText}
          loadingTranslate={loadingTranslate}
          translateError={translateError}
          copyText={copyText}
          copied={copied}
          onCopy={handleCopy}
        />
      </div>
    </div>
  );
}
