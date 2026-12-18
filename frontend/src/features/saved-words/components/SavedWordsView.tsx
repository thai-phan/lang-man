import { useCallback, useEffect, useMemo, useState } from 'react';
import { RefreshCw, Search, Trash2 } from 'lucide-react';
import { deleteSavedWord, fetchSavedWords } from '../api';
import type { SavedWord } from '../types';

export function SavedWordsView() {
  const [words, setWords] = useState<SavedWord[]>([]);
  const [search, setSearch] = useState('');
  const [sourceFilter, setSourceFilter] = useState('All');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const load = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const list = await fetchSavedWords();
      setWords(list);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load saved words');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const sources = useMemo(() => {
    const set = new Set<string>(['All']);
    for (const w of words) {
      if (w.source) set.add(w.source);
    }
    return Array.from(set);
  }, [words]);

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase();
    return words.filter((item) => {
      if (sourceFilter !== 'All' && item.source !== sourceFilter) return false;
      if (q) {
        const hay = `${item.word} ${item.respelling} ${item.phonetic} ${item.source}`.toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });
  }, [words, search, sourceFilter]);

  const handleDelete = async (word: string) => {
    await deleteSavedWord(word);
    setWords((prev) => prev.filter((w) => w.word !== word));
  };

  return (
    <div className="component-box">
      <span className="component-tag component-corner-tag">SavedWordsView</span>
      <div className="toolbar">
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
              style={{ paddingLeft: 32, minWidth: 220 }}
              placeholder="Search saved words, respelling, IPA..."
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
          </div>

          <select
            className="select-input"
            value={sourceFilter}
            onChange={(e) => setSourceFilter(e.target.value)}
            aria-label="Filter by source"
          >
            {sources.map((src) => (
              <option key={src} value={src}>
                {src === 'All' ? 'All Sources' : src}
              </option>
            ))}
          </select>

          <span className="badge badge-category">{filtered.length} words in DB</span>
        </div>

        <button type="button" className="btn" onClick={() => void load()} disabled={loading}>
          <RefreshCw size={15} /> Refresh
        </button>
      </div>

      {loading ? (
        <div className="empty-state">Loading saved words from database...</div>
      ) : error ? (
        <div className="empty-state">
          <p>{error}</p>
          <button type="button" className="btn btn-primary" onClick={() => void load()}>
            Retry
          </button>
        </div>
      ) : filtered.length === 0 ? (
        <div className="empty-state">
          No words saved yet. Analyze text in Word Phonics to save words and their lookup sources.
        </div>
      ) : (
        <div className="saved-words-table-wrap">
          <table className="saved-words-table">
            <thead>
              <tr>
                <th>Word</th>
                <th>Phonetic Respelling</th>
                <th>IPA</th>
                <th>Source</th>
                <th>Updated</th>
                <th style={{ width: 56 }} />
              </tr>
            </thead>
            <tbody>
              {filtered.map((item) => (
                <tr key={item.word}>
                  <td className="sw-word">{item.word}</td>
                  <td>
                    <div className="sw-respellings">
                      {(item.respellings?.length ? item.respellings : [item.respelling])
                        .filter(Boolean)
                        .map((r, i) => (
                          <span key={`${r}-${i}`} className="pw-respelling">
                            {r}
                          </span>
                        ))}
                    </div>
                  </td>
                  <td className="sw-ipa">
                    {(item.phonetics?.length ? item.phonetics : [item.phonetic])
                      .filter(Boolean)
                      .join(' / ') || '—'}
                  </td>
                  <td>
                    <span className="badge badge-category">{item.source || 'dictionary'}</span>
                  </td>
                  <td className="hint-text">{item.updated_at || '—'}</td>
                  <td>
                    <button
                      type="button"
                      className="icon-btn"
                      title={`Remove "${item.word}" from cache`}
                      aria-label={`Remove ${item.word}`}
                      onClick={() => void handleDelete(item.word)}
                    >
                      <Trash2 size={15} />
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
