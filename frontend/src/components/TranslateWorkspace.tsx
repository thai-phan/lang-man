import { useEffect, useRef, useState } from 'react';
import { AudioLines, Languages } from 'lucide-react';
import { pronounceText, translateText } from '../api';
import type { PronounceLine, WordPronunciation } from '../types';
import { AnalyticPanel, type AnalyticMode, type PhoneticMode } from './AnalyticPanel';
import { SourcePanel } from './SourcePanel';

interface TranslateWorkspaceProps {
  autoTranslate: boolean;
}

const SAMPLE_TEXT =
  "Before we dive into the budget, let's break the ice.\nOur team burned the midnight oil last week to hit the nail on the head, and we don't want to cut corners before launch.";

export function TranslateWorkspace({ autoTranslate }: TranslateWorkspaceProps) {
  const [sourceText, setSourceText] = useState('');
  const [analyticMode, setAnalyticMode] = useState<AnalyticMode>('phonics');
  const [copied, setCopied] = useState(false);

  // Phonics state
  const [byLine, setByLine] = useState(true);
  const [phoneticMode, setPhoneticMode] = useState<PhoneticMode>('respelling');
  const [pronunciations, setPronunciations] = useState<WordPronunciation[]>([]);
  const [pronounceLines, setPronounceLines] = useState<PronounceLine[]>([]);
  const [loadingPhonetics, setLoadingPhonetics] = useState(false);
  const [phoneticError, setPhoneticError] = useState('');

  // Translate state
  const [translatedText, setTranslatedText] = useState('');
  const [loadingTranslate, setLoadingTranslate] = useState(false);
  const [translateError, setTranslateError] = useState('');

  const phoneticReqIdRef = useRef(0);
  const translateReqIdRef = useRef(0);

  const runPronounce = async (text: string) => {
    if (!text.trim()) {
      setPronunciations([]);
      setPronounceLines([]);
      setPhoneticError('');
      setLoadingPhonetics(false);
      return;
    }

    const currentId = ++phoneticReqIdRef.current;
    setLoadingPhonetics(true);
    setPhoneticError('');
    try {
      const res = await pronounceText(text);
      if (currentId === phoneticReqIdRef.current) {
        setPronunciations(res.words ?? []);
        setPronounceLines(res.lines ?? []);
      }
    } catch (err) {
      if (currentId === phoneticReqIdRef.current) {
        setPronunciations([]);
        setPronounceLines([]);
        setPhoneticError(err instanceof Error ? err.message : 'Failed to load phonetics');
      }
    } finally {
      if (currentId === phoneticReqIdRef.current) {
        setLoadingPhonetics(false);
      }
    }
  };

  const runTranslate = async (text: string) => {
    if (!text.trim()) {
      setTranslatedText('');
      setTranslateError('');
      setLoadingTranslate(false);
      return;
    }

    const currentId = ++translateReqIdRef.current;
    setLoadingTranslate(true);
    setTranslateError('');
    try {
      const res = await translateText(text);
      if (currentId === translateReqIdRef.current) {
        setTranslatedText(res.translated_text);
      }
    } catch (err) {
      if (currentId === translateReqIdRef.current) {
        setTranslateError(err instanceof Error ? err.message : 'Translation failed');
      }
    } finally {
      if (currentId === translateReqIdRef.current) {
        setLoadingTranslate(false);
      }
    }
  };

  useEffect(() => {
    if (!sourceText.trim()) {
      phoneticReqIdRef.current++;
      translateReqIdRef.current++;
      setPronunciations([]);
      setPronounceLines([]);
      setPhoneticError('');
      setTranslatedText('');
      setTranslateError('');
      setLoadingPhonetics(false);
      setLoadingTranslate(false);
      return;
    }

    if (!autoTranslate) {
      return;
    }

    const timer = window.setTimeout(() => {
      if (analyticMode === 'phonics') {
        void runPronounce(sourceText);
      } else {
        void runTranslate(sourceText);
      }
    }, 350);

    return () => window.clearTimeout(timer);
  }, [sourceText, analyticMode, autoTranslate]);

  const formattedPhonicCopy = (() => {
    if (byLine && pronounceLines.length > 0) {
      return pronounceLines
        .map((line) =>
          line.words
            .map((w) => {
              if (phoneticMode === 'ipa') return w.phonetics?.join('/') || w.phonetic || w.word;
              return w.respellings?.join('/') || w.respelling || w.word;
            })
            .join(' '),
        )
        .join('\n');
    }
    return pronunciations
      .map((w) => {
        if (phoneticMode === 'ipa') return w.phonetics?.join('/') || w.phonetic || w.word;
        return w.respellings?.join('/') || w.respelling || w.word;
      })
      .join(' ');
  })();

  const copyText = analyticMode === 'phonics' ? formattedPhonicCopy : translatedText;

  const handleCopy = async () => {
    if (!copyText) return;
    await navigator.clipboard.writeText(copyText);
    setCopied(true);
    window.setTimeout(() => setCopied(false), 1500);
  };

  const isBusy = analyticMode === 'phonics' ? loadingPhonetics : loadingTranslate;

  return (
    <div className="translate-workspace">
      <div className="translate-grid">
        <SourcePanel
          sourceText={sourceText}
          onSourceChange={setSourceText}
          onUseSample={() => setSourceText(SAMPLE_TEXT)}
          autoUpdate={autoTranslate}
          loading={isBusy}
          onAnalyze={() =>
            analyticMode === 'phonics'
              ? void runPronounce(sourceText)
              : void runTranslate(sourceText)
          }
          actionLabel={analyticMode === 'phonics' ? 'Analyze Phonics' : 'Translate'}
        />

        <aside className="translate-taskbar component-box" role="toolbar" aria-label="Workspace taskbar">
          <span className="component-tag component-corner-tag">TranslateTaskbar</span>
          <div className="taskbar-actions">
            <button
              type="button"
              className={`btn btn-toggle taskbar-btn ${analyticMode === 'phonics' ? 'active' : ''}`}
              onClick={() => setAnalyticMode('phonics')}
            >
              <AudioLines size={15} /> Word Phonics
            </button>
            <button
              type="button"
              className={`btn btn-toggle taskbar-btn ${analyticMode === 'translate' ? 'active' : ''}`}
              onClick={() => setAnalyticMode('translate')}
            >
              <Languages size={15} /> Translate (VI)
            </button>
          </div>
        </aside>

        <AnalyticPanel
          analyticMode={analyticMode}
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
