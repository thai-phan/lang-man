import { useEffect, useRef, useState } from 'react';
import { ArrowRightLeft, AudioLines, Check, Copy, Sparkles, Trash2 } from 'lucide-react';
import { pronounceText, translateText } from '../api';
import type { PronounceLine, WordPronunciation } from '../types';

type PhoneticMode = 'both' | 'respelling' | 'ipa';

const SAMPLE_TEXT =
  "Before we dive into the budget, let's break the ice. Our team burned the midnight oil last week to hit the nail on the head, and we don't want to cut corners before launch.";

interface TranslateWorkspaceProps {
  autoTranslate: boolean;
}

export function TranslateWorkspace({ autoTranslate }: TranslateWorkspaceProps) {
  const [sourceText, setSourceText] = useState('');
  const [translatedText, setTranslatedText] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [copied, setCopied] = useState(false);
  const [showPronunciation, setShowPronunciation] = useState(false);
  const [byLine, setByLine] = useState(true);
  const [phoneticMode, setPhoneticMode] = useState<PhoneticMode>('respelling');
  const [pronunciations, setPronunciations] = useState<WordPronunciation[]>([]);
  const [pronounceLines, setPronounceLines] = useState<PronounceLine[]>([]);
  const [loadingPhonetics, setLoadingPhonetics] = useState(false);
  const reqIdRef = useRef(0);
  const phoneticReqIdRef = useRef(0);

  const runTranslate = async (text: string) => {
    const trimmed = text.trim();
    if (!trimmed) {
      setTranslatedText('');
      setError('');
      setLoading(false);
      return;
    }

    const currentReqId = ++reqIdRef.current;
    setLoading(true);
    setError('');
    try {
      const res = await translateText(text);
      if (currentReqId !== reqIdRef.current) return;
      setTranslatedText(res.translated_text);
    } catch (err) {
      if (currentReqId !== reqIdRef.current) return;
      setError(err instanceof Error ? err.message : 'Translation failed');
    } finally {
      if (currentReqId === reqIdRef.current) {
        setLoading(false);
      }
    }
  };

  useEffect(() => {
    const trimmed = sourceText.trim();
    if (!trimmed) {
      reqIdRef.current++;
      setTranslatedText('');
      setError('');
      setLoading(false);
      return;
    }

    if (!autoTranslate) {
      return;
    }

    const timer = window.setTimeout(() => {
      void runTranslate(sourceText);
    }, 450);

    return () => window.clearTimeout(timer);
  }, [sourceText, autoTranslate]);

  useEffect(() => {
    if (!showPronunciation || !sourceText.trim()) {
      phoneticReqIdRef.current++;
      if (!sourceText.trim()) {
        setPronunciations([]);
        setPronounceLines([]);
      }
      setLoadingPhonetics(false);
      return;
    }

    const currentId = ++phoneticReqIdRef.current;
    setLoadingPhonetics(true);
    const timer = window.setTimeout(async () => {
      try {
        const res = await pronounceText(sourceText);
        if (currentId === phoneticReqIdRef.current) {
          setPronunciations(res.words ?? []);
          setPronounceLines(res.lines ?? []);
        }
      } catch {
        if (currentId === phoneticReqIdRef.current) {
          setPronunciations([]);
          setPronounceLines([]);
        }
      } finally {
        if (currentId === phoneticReqIdRef.current) {
          setLoadingPhonetics(false);
        }
      }
    }, 300);

    return () => window.clearTimeout(timer);
  }, [showPronunciation, sourceText]);

  const handleCopy = async () => {
    if (!translatedText) return;
    await navigator.clipboard.writeText(translatedText);
    setCopied(true);
    window.setTimeout(() => setCopied(false), 1500);
  };

  const wordCount = sourceText.trim() ? sourceText.trim().split(/\s+/).length : 0;

  return (
    <div className="translate-workspace component-box">
      <div className="translate-grid component-box">
        <span className="component-tag component-corner-tag">TranslateWorkspace</span>
        {/* Left Box: English Input */}
        <section className="translate-box" aria-label="English source text">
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
                onClick={() => setSourceText(SAMPLE_TEXT)}
              >
                <Sparkles size={14} /> Sample
              </button>
              <button
                type="button"
                className="icon-btn"
                title="Clear text"
                disabled={!sourceText}
                onClick={() => setSourceText('')}
              >
                <Trash2 size={16} />
              </button>
            </div>
          </div>

          <textarea
            className="translate-textarea"
            placeholder="Paste or type English text here to translate into Vietnamese..."
            value={sourceText}
            maxLength={5000}
            onChange={(e) => setSourceText(e.target.value)}
          />

          {showPronunciation && sourceText.trim() && (
            <div className="phonetic-strip" aria-label="Word-by-word pronunciation">
              <div className="phonetic-strip-header">
                <span>Phonetic respelling (ưu tiên) &amp; IPA</span>
                <div className="phonetic-mode-pills">
                  {loadingPhonetics && <span style={{ marginRight: 8 }}>Loading...</span>}
                  <button
                    type="button"
                    className={`mode-pill ${byLine ? 'active' : ''}`}
                    onClick={() => setByLine((v) => !v)}
                    title="Hiển thị phonic dưới từng dòng"
                  >
                    Theo từng dòng
                  </button>
                  <button
                    type="button"
                    className={`mode-pill ${phoneticMode === 'respelling' ? 'active' : ''}`}
                    onClick={() => setPhoneticMode('respelling')}
                  >
                    Respelling
                  </button>
                  <button
                    type="button"
                    className={`mode-pill ${phoneticMode === 'both' ? 'active' : ''}`}
                    onClick={() => setPhoneticMode('both')}
                  >
                    Both
                  </button>
                  <button
                    type="button"
                    className={`mode-pill ${phoneticMode === 'ipa' ? 'active' : ''}`}
                    onClick={() => setPhoneticMode('ipa')}
                  >
                    IPA
                  </button>
                </div>
              </div>
              {byLine && pronounceLines.length > 0 ? (
                <div className="phonetic-lines">
                  {pronounceLines.map((lineItem, lineIdx) => (
                    <div key={`line-${lineIdx}`} className="phonetic-line-block">
                      <div className="phonetic-words">
                        {lineItem.words.map((item, idx) => {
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
                            <div key={`${item.word}-${idx}`} className="phonetic-word-chip">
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
                                <span className="pw-ipa">
                                  {ipas.length > 0 ? ipas.join(' / ') : '—'}
                                </span>
                              )}
                            </div>
                          );
                        })}
                      </div>
                    </div>
                  ))}
                </div>
              ) : (
                <div className="phonetic-words">
                  {pronunciations.map((item, idx) => {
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
                      <div key={`${item.word}-${idx}`} className="phonetic-word-chip">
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
                          <span className="pw-ipa">
                            {ipas.length > 0 ? ipas.join(' / ') : '—'}
                          </span>
                        )}
                      </div>
                    );
                  })}
                </div>
              )}
            </div>
          )}

          <div className="translate-box-footer">
            <span className="hint-text">
              {autoTranslate
                ? 'Auto-translates as you type or paste'
                : 'Auto-translate is off — click Translate'}
            </span>
            <button
              type="button"
              className="btn btn-primary"
              disabled={!sourceText.trim() || loading}
              onClick={() => runTranslate(sourceText)}
            >
              <ArrowRightLeft size={15} /> {loading ? 'Translating...' : 'Translate'}
            </button>
          </div>
        </section>

        {/* Right Box: Vietnamese Output */}
        <section className="translate-box" aria-label="Vietnamese translation">
          <div className="translate-box-header">
            <span className="badge badge-mastered">Tiếng Việt</span>
            <button
              type="button"
              className="btn"
              style={{ padding: '6px 12px', fontSize: '0.8rem', minHeight: 36 }}
              disabled={!translatedText}
              onClick={handleCopy}
            >
              {copied ? <Check size={14} /> : <Copy size={14} />}
              {copied ? 'Copied' : 'Copy'}
            </button>
          </div>

          <div className="translate-output">
            {error ? (
              <span className="feedback-wrong">{error}</span>
            ) : loading && !translatedText ? (
              <span className="hint-text">Đang dịch sang tiếng Việt...</span>
            ) : translatedText ? (
              translatedText
            ) : (
              <span className="hint-text">Bản dịch tiếng Việt sẽ hiển thị tại đây...</span>
            )}
          </div>

          <div className="translate-box-footer">
            <span className="hint-text">
              {loading ? 'Updating translation...' : translatedText ? 'Ready' : 'Waiting for English input'}
            </span>
          </div>
        </section>
      </div>

      <aside className="translate-taskbar component-box" role="toolbar" aria-label="Translation taskbar">
        <span className="component-tag component-corner-tag">TranslateTaskbar</span>
        <div className="taskbar-actions">
          <button
            type="button"
            className="btn taskbar-btn"
            onClick={() => setSourceText(SAMPLE_TEXT)}
          >
            <Sparkles size={15} /> Sample
          </button>
          <button
            type="button"
            className={`btn btn-toggle taskbar-btn ${showPronunciation ? 'active' : ''}`}
            onClick={() => setShowPronunciation((v) => !v)}
          >
            <AudioLines size={15} /> Cách đọc từng từ
          </button>
          <button
            type="button"
            className="btn taskbar-btn"
            disabled={!translatedText}
            onClick={handleCopy}
          >
            {copied ? <Check size={15} /> : <Copy size={15} />}
            {copied ? 'Copied' : 'Copy'}
          </button>
          <button
            type="button"
            className="btn taskbar-btn"
            disabled={!sourceText}
            onClick={() => setSourceText('')}
          >
            <Trash2 size={15} /> Clear
          </button>
        </div>

        <div className="taskbar-footer">
          <span className="hint-text">
            {loading ? 'Translating...' : translatedText ? 'Ready' : 'Idle'}
          </span>
        </div>
      </aside>
    </div>
  );
}
