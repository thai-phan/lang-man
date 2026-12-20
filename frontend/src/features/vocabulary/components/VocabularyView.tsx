import { useCallback, useEffect, useRef, useState } from 'react';
import {
  AudioLines,
  ChevronLeft,
  ChevronRight,
  Copy,
  Languages,
  Search,
  X,
} from 'lucide-react';
import type { AIConfig } from '../../ai';
import { pronounceText, translateText } from '../../workspace/api';
import {
  fetchVocabulary,
  fetchVocabularyChapters,
  fetchVocabularyPos,
  fetchVocabularyWord,
} from '../api';
import type { VocabChapter, VocabPos, VocabSummary, VocabWord } from '../types';

export function VocabularyView({ aiConfig }: { aiConfig?: AIConfig }) {
  const [initial] = useState(() => new URLSearchParams(window.location.search));
  const [query, setQuery] = useState(initial.get('q') ?? '');
  const [chapter, setChapter] = useState(initial.get('chapter') ?? 'All');
  const [source, setSource] = useState(initial.get('source') ?? 'All');
  const [pos, setPos] = useState(initial.get('pos') ?? 'All');
  const [posList, setPosList] = useState<VocabPos[]>([]);
  const [page, setPage] = useState(Math.max(1, Number(initial.get('page')) || 1));
  const [pageSize, setPageSize] = useState(
    [25, 50, 100].includes(Number(initial.get('size'))) ? Number(initial.get('size')) : 25,
  );
  const [chapters, setChapters] = useState<VocabChapter[]>([]);
  const [words, setWords] = useState<VocabSummary[]>([]);
  const [hasMore, setHasMore] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const [selected, setSelected] = useState('');
  const [detail, setDetail] = useState<VocabWord | null>(null);
  const [detailLoading, setDetailLoading] = useState(false);

  const [selPopup, setSelPopup] = useState<{
    text: string;
    x: number;
    y: number;
  } | null>(null);
  const [selResult, setSelResult] = useState<{
    kind: 'phonics' | 'translate' | 'copy';
    content: string;
  } | null>(null);
  const [selBusy, setSelBusy] = useState(false);
  const modalBodyRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    const params = new URLSearchParams();
    if (query.trim()) params.set('q', query.trim());
    if (chapter !== 'All') params.set('chapter', chapter);
    if (source !== 'All') params.set('source', source);
    if (pos !== 'All') params.set('pos', pos);
    if (page > 1) params.set('page', String(page));
    if (pageSize !== 25) params.set('size', String(pageSize));
    const qs = params.toString();
    const url = `${window.location.pathname}${qs ? `?${qs}` : ''}`;
    if (url !== `${window.location.pathname}${window.location.search}`) {
      window.history.replaceState(null, '', url);
    }
  }, [query, chapter, source, pos, page, pageSize]);

  const reqIdRef = useRef(0);
  const detailReqRef = useRef(0);

  useEffect(() => {
    let cancelled = false;
    fetchVocabularyChapters()
      .then((ch) => {
        if (cancelled) return;
        setChapters(ch);
      })
      .catch(() => {});
    fetchVocabularyPos()
      .then((list) => {
        if (!cancelled) setPosList(list);
      })
      .catch(() => {});
    return () => {
      cancelled = true;
    };
  }, []);

  const loadWords = useCallback(async () => {
    const id = ++reqIdRef.current;
    setLoading(true);
    setError('');
    try {
      const res = await fetchVocabulary({
        q: query,
        chapter,
        source,
        pos,
        limit: pageSize,
        offset: (page - 1) * pageSize,
      });
      if (id !== reqIdRef.current) return;
      setHasMore(Boolean(res.has_more));
      setWords(res.words ?? []);
    } catch (err) {
      if (id !== reqIdRef.current) return;
      setError(err instanceof Error ? err.message : 'Failed to load vocabulary');
    } finally {
      if (id === reqIdRef.current) {
        setLoading(false);
      }
    }
  }, [query, chapter, source, pos, page, pageSize]);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      void loadWords();
    }, 200);
    return () => window.clearTimeout(timer);
  }, [loadWords]);

  const loadDetail = useCallback(async (word: string) => {
    const id = ++detailReqRef.current;
    setSelected(word);
    setDetailLoading(true);
    setSelPopup(null);
    setSelResult(null);
    try {
      const res = await fetchVocabularyWord(word);
      if (id !== detailReqRef.current) return;
      setDetail(res);
    } catch {
      if (id !== detailReqRef.current) return;
      setDetail(null);
    } finally {
      if (id === detailReqRef.current) {
        setDetailLoading(false);
      }
    }
  }, []);

  const handleModalMouseUp = useCallback(() => {
    const sel = window.getSelection();
    if (!sel || sel.isCollapsed || !modalBodyRef.current) {
      return;
    }
    const text = sel.toString().trim();
    if (!text || text.length > 200) {
      setSelPopup(null);
      return;
    }
    const anchor = sel.anchorNode;
    if (!anchor || !modalBodyRef.current.contains(anchor)) {
      return;
    }
    const rect = sel.getRangeAt(0).getBoundingClientRect();
    if (!rect.width && !rect.height) return;
    const x = Math.min(window.innerWidth - 160, Math.max(160, rect.left + rect.width / 2));
    const y = Math.max(16, rect.top - 10);
    setSelPopup({ text, x, y });
    setSelResult(null);
  }, []);

  const handleSelPhonics = async () => {
    if (!selPopup || selBusy) return;
    setSelBusy(true);
    try {
      const res = await pronounceText(selPopup.text, aiConfig);
      const summary = res.words
        .map((w) => `${w.word}: ${w.respelling || w.phonetic || '—'}${w.phonetic ? ` (${w.phonetic})` : ''}`)
        .join(' • ');
      setSelResult({ kind: 'phonics', content: summary || 'No phonics found' });
    } catch (err) {
      setSelResult({
        kind: 'phonics',
        content: err instanceof Error ? err.message : 'Phonics lookup failed',
      });
    } finally {
      setSelBusy(false);
    }
  };

  const handleSelTranslate = async () => {
    if (!selPopup || selBusy) return;
    setSelBusy(true);
    try {
      const res = await translateText(selPopup.text, aiConfig);
      setSelResult({ kind: 'translate', content: res.translated_text || '—' });
    } catch (err) {
      setSelResult({
        kind: 'translate',
        content: err instanceof Error ? err.message : 'Translation failed',
      });
    } finally {
      setSelBusy(false);
    }
  };

  const handleSelCopy = async () => {
    if (!selPopup) return;
    try {
      await navigator.clipboard.writeText(selPopup.text);
      setSelResult({ kind: 'copy', content: 'Copied to clipboard' });
    } catch {
      setSelResult({ kind: 'copy', content: 'Copy failed' });
    }
  };

  const startIdx = words.length === 0 ? 0 : (page - 1) * pageSize + 1;
  const endIdx = (page - 1) * pageSize + words.length;

  return (
    <div className="vocab-page component-box">
      <span className="component-tag component-corner-tag">VocabularyView</span>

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
              style={{ paddingLeft: 32, minWidth: 240 }}
              placeholder="Search words, definitions, etymology..."
              value={query}
              onChange={(e) => {
                setQuery(e.target.value);
                setPage(1);
              }}
            />
          </div>

          <select
            className="select-input"
            value={chapter}
            onChange={(e) => {
              setChapter(e.target.value);
              setPage(1);
            }}
            aria-label="Filter by chapter"
          >
            <option value="All">All Chapters</option>
            {chapters.map((ch) => (
              <option key={ch.chapter} value={ch.chapter}>
                {ch.chapter} ({ch.count})
              </option>
            ))}
          </select>

          <select
            className="select-input"
            value={source}
            onChange={(e) => {
              setSource(e.target.value);
              setPage(1);
            }}
            aria-label="Filter by source"
          >
            <option value="All">All Sources</option>
            <option value="wordpower.md">Word Power Made Easy</option>
            <option value="merriam-webster-11">Merriam-Webster 11th</option>
            <option value="oxford-8">Oxford 8th</option>
            <option value="cambridge-3">Cambridge 3rd</option>
            <option value="american-heritage-4">American Heritage 4th</option>
            <option value="words.txt">words.txt</option>
          </select>

          <select
            className="select-input"
            value={pos}
            onChange={(e) => {
              setPos(e.target.value);
              setPage(1);
            }}
            aria-label="Filter by part of speech"
          >
            <option value="All">All POS</option>
            {posList.map((p) => (
              <option key={p.pos} value={p.pos}>
                {p.pos} ({p.count.toLocaleString()})
              </option>
            ))}
          </select>
        </div>
      </div>

      {error ? (
        <div className="empty-state">
          <p>{error}</p>
          <button type="button" className="btn btn-primary" onClick={() => void loadWords()}>
            Retry
          </button>
        </div>
      ) : loading && words.length === 0 ? (
        <div className="empty-state">Loading vocabulary...</div>
      ) : words.length === 0 ? (
        <div className="empty-state">No words match your search.</div>
      ) : (
        <>
          <div className="saved-words-table-wrap">
            <table className="saved-words-table">
              <thead>
                <tr>
                  <th>Word</th>
                  <th>Pronunciation</th>
                  <th>Definition</th>
                  <th>Vietnamese</th>
                  <th>Source</th>
                </tr>
              </thead>
              <tbody>
                {words.map((item) => (
                  <tr
                    key={item.id}
                    onClick={() => void loadDetail(item.word)}
                    style={{
                      cursor: 'pointer',
                      background: selected === item.word ? 'var(--bg)' : undefined,
                    }}
                  >
                    <td className="sw-word">{item.word}</td>
                    <td>
                      {item.respelling || item.pronunciation ? (
                        <div style={{ display: 'flex', alignItems: 'center', gap: 6, flexWrap: 'wrap' }}>
                          {item.respelling && <span className="pw-respelling">{item.respelling}</span>}
                          {item.pronunciation && <span className="sw-ipa">\{item.pronunciation}\</span>}
                        </div>
                      ) : (
                        '—'
                      )}
                    </td>
                    <td style={{ maxWidth: 420 }}>{item.definition || '—'}</td>
                    <td style={{ maxWidth: 260 }}>{item.meaning_vi || ''}</td>
                    <td>
                      <span className="badge badge-category">{item.source}</span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <div className="saved-words-pagination">
            <div className="hint-text">
              Showing {startIdx.toLocaleString()}–{endIdx.toLocaleString()}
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

              <span className="hint-text" style={{ minWidth: 72, textAlign: 'center' }}>
                Page {page.toLocaleString()}
              </span>

              <button
                type="button"
                className="btn"
                disabled={!hasMore || loading}
                onClick={() => setPage((p) => p + 1)}
              >
                Next <ChevronRight size={15} />
              </button>
            </div>
          </div>
        </>
      )}

      {selected && (
        <div
          className="modal-backdrop"
          onClick={() => {
            setSelected('');
            setDetail(null);
          }}
        >
          <div
            ref={modalBodyRef}
            className="modal modal-wide"
            role="dialog"
            aria-modal="true"
            aria-labelledby="vocab-detail-title"
            onClick={(e) => e.stopPropagation()}
            onMouseUp={handleModalMouseUp}
            onMouseDown={() => {
              if (selPopup) {
                setSelPopup(null);
                setSelResult(null);
              }
            }}
          >
            <div className="card-header" style={{ marginBottom: 12 }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap' }}>
                <h2 id="vocab-detail-title" style={{ margin: 0, fontSize: '1.35rem' }}>
                  {detail?.word || selected}
                </h2>
                {detail?.pos && <span className="badge badge-category">{detail.pos}</span>}
                {detail?.respelling && <span className="pw-respelling">{detail.respelling}</span>}
                {detail?.pronunciation && <span className="sw-ipa">\{detail.pronunciation}\</span>}
                {detail?.word_date && <span className="badge badge-learning">{detail.word_date}</span>}
                {detail?.source && <span className="badge badge-category">{detail.source}</span>}
              </div>
              <button
                type="button"
                className="icon-btn"
                aria-label="Close detail"
                onClick={() => {
                  setSelected('');
                  setDetail(null);
                }}
              >
                <X size={16} />
              </button>
            </div>

            {detailLoading && !detail ? (
              <div className="hint-text">Loading details...</div>
            ) : detail ? (
              <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                {detail.definitions?.length ? (
                  <ol style={{ margin: 0, paddingLeft: 20, display: 'flex', flexDirection: 'column', gap: 4 }}>
                    {detail.definitions.map((d, i) => (
                      <li key={i} style={{ lineHeight: 1.5 }}>
                        {d}
                      </li>
                    ))}
                  </ol>
                ) : (
                  detail.definition && <div>{detail.definition}</div>
                )}
                {detail.etymology && (
                  <div className="hint-text">
                    <strong>Etymology:</strong> {detail.etymology}
                  </div>
                )}
                {detail.examples?.length > 0 && (
                  <div className="hint-text">
                    <strong>Examples:</strong> {detail.examples.map((ex) => ex.text).join(' • ')}
                  </div>
                )}
                {detail.chapter && (
                  <div className="hint-text">
                    <strong>Chapter:</strong> {detail.chapter}
                    {detail.sessions?.length > 0 ? ` (Sessions: ${detail.sessions.join(', ')})` : ''}
                  </div>
                )}
              </div>
            ) : (
              <div className="hint-text">Word details unavailable.</div>
            )}

            {selPopup && (
              <div
                onMouseDown={(e) => e.stopPropagation()}
                onMouseUp={(e) => e.stopPropagation()}
                style={{
                  position: 'fixed',
                  left: selPopup.x,
                  top: selPopup.y,
                  transform: 'translate(-50%, -100%)',
                  zIndex: 1100,
                  background: 'var(--bg)',
                  border: '1px solid var(--line)',
                  borderRadius: '14px',
                  padding: '6px 8px',
                  display: 'flex',
                  flexDirection: 'column',
                  gap: 6,
                  maxWidth: 360,
                }}
              >
                <div style={{ display: 'flex', alignItems: 'center', gap: 4, flexWrap: 'wrap' }}>
                  <button
                    type="button"
                    className="btn"
                    style={{ padding: '4px 10px', minHeight: 28, fontSize: '0.78rem' }}
                    disabled={selBusy}
                    onClick={() => void handleSelPhonics()}
                  >
                    <AudioLines size={13} /> Phonics
                  </button>
                  <button
                    type="button"
                    className="btn"
                    style={{ padding: '4px 10px', minHeight: 28, fontSize: '0.78rem' }}
                    disabled={selBusy}
                    onClick={() => void handleSelTranslate()}
                  >
                    <Languages size={13} /> Translate
                  </button>
                  {!/\s/.test(selPopup.text) && (
                    <button
                      type="button"
                      className="btn"
                      style={{ padding: '4px 10px', minHeight: 28, fontSize: '0.78rem' }}
                      onClick={() =>
                        void loadDetail(selPopup.text.replace(/^[^a-zA-Z]+|[^a-zA-Z'-]+$/g, '').toLowerCase())
                      }
                    >
                      <Search size={13} /> Lookup
                    </button>
                  )}
                  <button
                    type="button"
                    className="btn"
                    style={{ padding: '4px 10px', minHeight: 28, fontSize: '0.78rem' }}
                    onClick={() => void handleSelCopy()}
                  >
                    <Copy size={13} /> Copy
                  </button>
                </div>

                {selResult && (
                  <div
                    style={{
                      borderTop: '1px solid var(--line)',
                      paddingTop: 6,
                      fontSize: '0.82rem',
                      color: 'var(--text)',
                      lineHeight: 1.4,
                    }}
                  >
                    {selResult.content}
                  </div>
                )}
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
