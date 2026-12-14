import { Sparkles, Trash2 } from 'lucide-react';

interface SourcePanelProps {
  sourceText: string;
  onSourceChange: (text: string) => void;
  onUseSample: () => void;
  autoUpdate: boolean;
  loading: boolean;
  onAnalyze: () => void;
  actionLabel: string;
}

export function SourcePanel({
  sourceText,
  onSourceChange,
  onUseSample,
  autoUpdate,
  loading,
  onAnalyze,
  actionLabel,
}: SourcePanelProps) {
  const wordCount = sourceText.trim() ? sourceText.trim().split(/\s+/).length : 0;

  return (
    <section className="translate-box component-box" aria-label="English source text">
      <span className="component-tag component-corner-tag">SourcePanel</span>
      <div className="translate-box-header">
        <div className="toolbar-group">
          <span className="badge badge-category">English (US)</span>
          <span className="hint-text">
            {wordCount} words • {sourceText.length}/5000
          </span>
        </div>
        <div className="toolbar-group">
          <button
            type="button"
            className="btn"
            style={{ padding: '6px 12px', fontSize: '0.8rem', minHeight: 36 }}
            onClick={onUseSample}
          >
            <Sparkles size={14} /> Sample
          </button>
          <button
            type="button"
            className="icon-btn"
            title="Clear text"
            disabled={!sourceText}
            onClick={() => onSourceChange('')}
          >
            <Trash2 size={16} />
          </button>
        </div>
      </div>

      <textarea
        className="translate-textarea"
        placeholder="Paste or type English text here to analyze phonics or translate..."
        value={sourceText}
        maxLength={5000}
        onChange={(e) => onSourceChange(e.target.value)}
      />

      <div className="translate-box-footer">
        <span className="hint-text">
          {autoUpdate
            ? 'Auto-updates as you type or paste'
            : `Auto-update is off — click ${actionLabel}`}
        </span>
        <button
          type="button"
          className="btn btn-primary"
          disabled={!sourceText.trim() || loading}
          onClick={onAnalyze}
        >
          {loading ? 'Loading...' : actionLabel}
        </button>
      </div>
    </section>
  );
}
