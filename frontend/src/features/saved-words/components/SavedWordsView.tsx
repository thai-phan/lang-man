import { useCallback, useEffect, useState } from 'react';
import { ChevronLeft, ChevronRight, RefreshCw, Search, Trash2 } from 'lucide-react';
import { deleteSavedWord, fetchSavedWordsPage } from '../api';
import type { SavedWord } from '../types';

export function SavedWordsView() {
  const [words, setWords] = useState<SavedWord[]>([]);
  const [sources, setSources] = useState<string[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(25);
  const [totalPages, setTotalPages] = useState(1);
  const [search, setSearch] = useState('');
  const [debouncedSearch, setDebouncedSearch] = useState('');
  const [sourceFilter, setSourceFilter] = useState('All');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    const t = window.setTimeout(() => {
      setDebouncedSearch(search);
      setPage(1);
    }, 200);
    return () => window.clearTimeout(t);
  }, [search]);

  const load = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const res = await fetchSavedWordsPage({
        q: debouncedSearch,
        source: sourceFilter,
        page,
        pageSize,
      });
      setWords(res.items ?? []);
      setTotal(res.total ?? 0);
      setTotalPages(Math.max(1, res.total_pages ?? 1));
      setSources(res.sources ?? []);
      if (res.page && res.page !== page) {
        setPage(res.page);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load saved words');
    } finally {
      setLoading(false);
    }
  }, [debouncedSearch, sourceFilter, page, pageSize]);

  useEffect(() => {
    void load();
  }, [load]);

  const handleDelete = async (word: string) => {
    await deleteSavedWord(word);
    if (words.length === 1 && page > 1) {
      setPage((p) => p - 1);
    } else {
      void load();
    }
  };

  const startIdx = total === 0 ? 0 : (page - 1) * pageSize + 1;
  const endIdx = Math.min(total, page * pageSize);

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
            onChange={(e) => {
              setSourceFilter(e.target.value);
              setPage(1);
            }}
            aria-label="Filter by source"
          >
            <option value="All">All Sources</option>
            {sources.map((src) => (
              <option key={src} value={src}>
                {src}
              </option>
            ))}
          </select>

          <span className="badge badge-category">{total.toLocaleString()} words in DB</span>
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
      ) : words.length === 0 ? (
        <div className="empty-state">
          No words match your filter. Analyze text in Word Phonics to save words and their lookup sources.
        </div>
      ) : (
        <>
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
                {words.map((item) => (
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

          <div className="saved-words-pagination">
            <div className="hint-text">
              Showing {startIdx.toLocaleString()}–{endIdx.toLocaleString()} of {total.toLocaleString()}
            </div>

            <div className="toolbar-group">
              <select
                className="select-input"
                aria-label="Rows per page"
                value={pageSize}
                onChange={(e) => {
                  setPageSize(Number(e.target.value));
                  setPage(1);
                }}
              >
                <option value={25}>25 / page</option>
                <option value={50}>50 / page</option>
                <option value={100}>100 / page</option>
              </select>

              <button
                type="button"
                className="btn"
                disabled={page <= 1 || loading}
                onClick={() => setPage((p) => Math.max(1, p - 1))}
              >
                <ChevronLeft size={15} /> Prev
              </button>

              <span className="hint-text" style={{ minWidth: 96, textAlign: 'center' }}>
                Page {page.toLocaleString()} / {totalPages.toLocaleString()}
              </span>

              <button
                type="button"
                className="btn"
                disabled={page >= totalPages || loading}
                onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
              >
                Next <ChevronRight size={15} />
              </button>
            </div>
          </div>
        </>
      )}
    </div>
  );
}
