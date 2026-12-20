import { useCallback, useEffect, useState } from 'react';
import { BookText, ChevronLeft, ChevronRight, RefreshCw, Search } from 'lucide-react';
import { fetchDictionarySample } from '../api';
import type { StarDictEntry } from '../types';

export function DictionaryReviewView() {
  const [entries, setEntries] = useState<StarDictEntry[]>([]);
  const [query, setQuery] = useState('');
  const [count, setCount] = useState(100);
  const [offset, setOffset] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const load = useCallback(async (q: string, off: number, limit: number) => {
    setLoading(true);
    setError('');
    try {
      const list = await fetchDictionarySample({ q, offset: off, count: limit });
      setEntries(list);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load dictionary sample');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    const t = window.setTimeout(() => {
      void load(query, offset, count);
    }, 200);
    return () => window.clearTimeout(t);
  }, [query, offset, count, load]);

  return (
    <div className="component-box" style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
      <span className="component-tag component-corner-tag">DictionaryReviewView</span>

      <div className="toolbar">
        <div className="toolbar-group">
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <BookText size={18} />
            <strong>Merriam-Webster 11th Ed. — {count}-Word Review</strong>
          </div>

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
              style={{ paddingLeft: 32, minWidth: 220 }}
              placeholder="Search word in StarDict..."
              value={query}
              onChange={(e) => {
                setQuery(e.target.value);
                setOffset(0);
              }}
            />
          </div>

          <span className="badge badge-category">{entries.length} words loaded</span>
        </div>

        <div className="toolbar-group">
          <select
            className="select-input"
            aria-label="Words to load"
            value={count}
            onChange={(e) => {
              setCount(Number(e.target.value));
              setOffset(0);
            }}
          >
            <option value={10}>10 words</option>
            <option value={50}>50 words</option>
            <option value={100}>100 words</option>
          </select>
          <button
            type="button"
            className="btn"
            disabled={offset === 0 || loading}
            onClick={() => setOffset((o) => Math.max(0, o - count))}
          >
            <ChevronLeft size={15} /> Prev {count}
          </button>
          <button
            type="button"
            className="btn"
            disabled={loading || entries.length < count}
            onClick={() => setOffset((o) => o + count)}
          >
            Next {count} <ChevronRight size={15} />
          </button>
          <button
            type="button"
            className="btn"
            disabled={loading}
            onClick={() => void load(query, offset, count)}
          >
            <RefreshCw size={15} /> Reload
          </button>
        </div>
      </div>

      {loading ? (
        <div className="empty-state">Loading {count} words from Merriam-Webster StarDict...</div>
      ) : error ? (
        <div className="empty-state">
          <p>{error}</p>
          <button
            type="button"
            className="btn btn-primary"
            onClick={() => void load(query, offset, count)}
          >
            Retry
          </button>
        </div>
      ) : entries.length === 0 ? (
        <div className="empty-state">No matching entries found in StarDict.</div>
      ) : (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
          {entries.map((item) => (
            <article
              key={`${item.word}-${item.pronunciation}`}
              style={{
                background: 'var(--bg-alt)',
                border: '1px solid var(--line)',
                borderRadius: 'var(--r-card)',
                padding: 20,
                display: 'flex',
                flexDirection: 'column',
                gap: 10,
              }}
            >
              <div className="card-header" style={{ flexWrap: 'wrap', gap: 8 }}>
                <div style={{ display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap' }}>
                  <h3 style={{ margin: 0, fontSize: '1.25rem' }}>{item.word}</h3>
                  {item.part_of_speech && (
                    <span className="badge badge-category">{item.part_of_speech}</span>
                  )}
                  {item.date && <span className="badge badge-learning">Date: {item.date}</span>}
                </div>

                <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
                  {item.respelling && <span className="pw-respelling">{item.respelling}</span>}
                  {item.pronunciation && <span className="sw-ipa">\{item.pronunciation}\</span>}
                </div>
              </div>

              {item.definitions.length > 0 && (
                <div>
                  <div className="hint-text" style={{ fontWeight: 600, marginBottom: 4 }}>
                    Definitions
                  </div>
                  <ol style={{ margin: 0, paddingLeft: 20, display: 'flex', flexDirection: 'column', gap: 4 }}>
                    {item.definitions.map((def, idx) => (
                      <li key={idx} style={{ lineHeight: 1.45 }}>
                        {def}
                      </li>
                    ))}
                  </ol>
                </div>
              )}

              {item.etymology && (
                <div className="hint-text">
                  <strong>Etymology:</strong> {item.etymology}
                </div>
              )}

              <details style={{ marginTop: 4 }}>
                <summary className="hint-text" style={{ cursor: 'pointer', fontWeight: 500 }}>
                  Raw StarDict Entry
                </summary>
                <pre
                  style={{
                    marginTop: 8,
                    padding: 12,
                    borderRadius: 12,
                    background: 'var(--bg)',
                    border: '1px solid var(--line)',
                    fontSize: '0.78rem',
                    whiteSpace: 'pre-wrap',
                    wordBreak: 'break-word',
                    overflowX: 'auto',
                  }}
                >
                  {item.raw_entry}
                </pre>
              </details>
            </article>
          ))}
        </div>
      )}
    </div>
  );
}
