import { Check, Copy } from 'lucide-react';
import type {
  AnalyticMode,
  PhoneticMode,
  PronounceLine,
  WordPronunciation,
} from '../types';

interface AnalyticPanelProps {
  analyticMode: AnalyticMode;
  engineLabel: string;
  onOpenSettings: () => void;
  sourceText: string;
  byLine: boolean;
  onByLineChange: (byLine: boolean) => void;
  phoneticMode: PhoneticMode;
  onPhoneticModeChange: (mode: PhoneticMode) => void;
  pronunciations: WordPronunciation[];
  pronounceLines: PronounceLine[];
  loadingPhonetics: boolean;
  phoneticError: string;
  translatedText: string;
  loadingTranslate: boolean;
  translateError: string;
  copyText: string;
  copied: boolean;
  onCopy: () => void;
}

export function AnalyticPanel({
  analyticMode,
  engineLabel,
  onOpenSettings,
  sourceText,
  byLine,
  onByLineChange,
  phoneticMode,
  onPhoneticModeChange,
  pronunciations,
  pronounceLines,
  loadingPhonetics,
  phoneticError,
  translatedText,
  loadingTranslate,
  translateError,
  copyText,
  copied,
  onCopy,
}: AnalyticPanelProps) {
  const renderWordChip = (item: WordPronunciation, idx: number) => {
    const respellings =
      item.respellings?.length > 0
        ? item.respellings
        : item.respelling
          ? [item.respelling]
          : [];
    const ipas =
      item.phonetics?.length > 0
        ? item.phonetics
        : item.phonetic
          ? [item.phonetic]
          : [];

    return (
      <div
        key={`${item.word}-${idx}`}
        className="phonetic-word-chip"
        title={item.source ? `Source: ${item.source}` : undefined}
      >
        <span className="pw-en">{item.word}</span>
        {(phoneticMode === 'both' || phoneticMode === 'respelling') && (
          <div className="pw-respelling-list">
            {respellings.length > 0 ? (
              respellings.map((r, rIdx) => (
                <span key={`${r}-${rIdx}`} className="pw-respelling">
                  {r}
                </span>
              ))
            ) : (
              <span className="pw-respelling">—</span>
            )}
          </div>
        )}
        {(phoneticMode === 'both' || phoneticMode === 'ipa') && (
          <span className="pw-ipa">{ipas.length > 0 ? ipas.join(' / ') : '—'}</span>
        )}
      </div>
    );
  };

  return (
    <section className="translate-box component-box" aria-label="Text analytic output">
      <span className="component-tag component-corner-tag">AnalyticPanel</span>
      <div className="translate-box-header">
        <div className="toolbar-group">
          <span className="badge badge-category">
            {analyticMode === 'phonics' ? 'Word Phonics' : 'Vietnamese Translation'}
          </span>
          <button
            type="button"
            className="mode-pill"
            onClick={onOpenSettings}
            title="Change API Provider or Model"
          >
            {engineLabel}
          </button>
        </div>

        <div className="phonetic-mode-pills">
          {analyticMode === 'phonics' && (
            <>
              <button
                type="button"
                className={`mode-pill ${byLine ? 'active' : ''}`}
                onClick={() => onByLineChange(!byLine)}
                title="Display phonics under each line"
              >
                Line by line
              </button>
              <button
                type="button"
                className={`mode-pill ${phoneticMode === 'respelling' ? 'active' : ''}`}
                onClick={() => onPhoneticModeChange('respelling')}
              >
                Respelling
              </button>
              <button
                type="button"
                className={`mode-pill ${phoneticMode === 'both' ? 'active' : ''}`}
                onClick={() => onPhoneticModeChange('both')}
              >
                Both
              </button>
              <button
                type="button"
                className={`mode-pill ${phoneticMode === 'ipa' ? 'active' : ''}`}
                onClick={() => onPhoneticModeChange('ipa')}
              >
                IPA
              </button>
            </>
          )}
          <button
            type="button"
            className="btn"
            style={{ padding: '4px 10px', fontSize: '0.76rem', minHeight: 30, marginLeft: 4 }}
            disabled={!copyText}
            onClick={onCopy}
          >
            {copied ? <Check size={13} /> : <Copy size={13} />}
            {copied ? 'Copied' : 'Copy'}
          </button>
        </div>
      </div>

      <div className="translate-output phonic-panel-body">
        {analyticMode === 'phonics' ? (
          !sourceText.trim() ? (
            <span className="hint-text">Phonetic respelling &amp; IPA will appear here...</span>
          ) : phoneticError ? (
            <span className="feedback-wrong" style={{ fontSize: '0.9rem' }}>
              {phoneticError}
            </span>
          ) : loadingPhonetics && pronunciations.length === 0 ? (
            <span className="hint-text">Loading phonetics...</span>
          ) : byLine && pronounceLines.length > 0 ? (
            <div className="phonetic-lines">
              {pronounceLines.map((lineItem, lineIdx) => (
                <div key={`line-${lineIdx}`} className="phonetic-line-block">
                  <div className="phonetic-words">
                    {lineItem.words.map((item, idx) => renderWordChip(item, idx))}
                  </div>
                </div>
              ))}
            </div>
          ) : (
            <div className="phonetic-words">
              {pronunciations.map((item, idx) => renderWordChip(item, idx))}
            </div>
          )
        ) : !sourceText.trim() ? (
          <span className="hint-text">Vietnamese translation will appear here...</span>
        ) : translateError ? (
          <span className="feedback-wrong" style={{ fontSize: '0.9rem' }}>
            {translateError}
          </span>
        ) : loadingTranslate && !translatedText ? (
          <span className="hint-text">Translating to Vietnamese...</span>
        ) : (
          translatedText
        )}
      </div>

      <div className="translate-box-footer">
        <span className="hint-text">
          {analyticMode === 'phonics'
            ? loadingPhonetics
              ? 'Updating phonetics...'
              : pronunciations.length > 0
                ? `${pronunciations.length} words analyzed`
                : 'Waiting for English input'
            : loadingTranslate
              ? 'Translating...'
              : translatedText
                ? 'Translation ready'
                : 'Waiting for English input'}
        </span>
      </div>
    </section>
  );
}
