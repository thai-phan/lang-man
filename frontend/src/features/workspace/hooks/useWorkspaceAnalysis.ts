import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type { AIConfig } from '../../ai';
import { pronounceText, translateText } from '../api';
import type {
  AnalyticMode,
  PhoneticMode,
  PronounceLine,
  WordPronunciation,
} from '../types';

export const SAMPLE_TEXT =
  "Before we dive into the budget, let's break the ice.\nOur team burned the midnight oil last week to hit the nail on the head, and we don't want to cut corners before launch.";

export function useWorkspaceAnalysis(
  analyticMode: AnalyticMode,
  autoTranslate: boolean,
  aiConfig: AIConfig,
) {
  const [sourceText, setSourceText] = useState('');
  const [copied, setCopied] = useState(false);

  const [byLine, setByLine] = useState(true);
  const [phoneticMode, setPhoneticMode] = useState<PhoneticMode>('respelling');
  const [pronunciations, setPronunciations] = useState<WordPronunciation[]>([]);
  const [pronounceLines, setPronounceLines] = useState<PronounceLine[]>([]);
  const [loadingPhonetics, setLoadingPhonetics] = useState(false);
  const [phoneticError, setPhoneticError] = useState('');

  const [translatedText, setTranslatedText] = useState('');
  const [loadingTranslate, setLoadingTranslate] = useState(false);
  const [translateError, setTranslateError] = useState('');

  const phoneticReqIdRef = useRef(0);
  const translateReqIdRef = useRef(0);

  const runPronounce = useCallback(async (text: string) => {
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
      const res = await pronounceText(text, aiConfig);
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
  }, [aiConfig]);

  const runTranslate = useCallback(async (text: string) => {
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
      const res = await translateText(text, aiConfig);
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
  }, [aiConfig]);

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
  }, [sourceText, analyticMode, autoTranslate, runPronounce, runTranslate]);

  const copyText = useMemo(() => {
    if (analyticMode !== 'phonics') {
      return translatedText;
    }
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
  }, [analyticMode, byLine, phoneticMode, pronounceLines, pronunciations, translatedText]);

  const handleCopy = useCallback(async () => {
    if (!copyText) return;
    await navigator.clipboard.writeText(copyText);
    setCopied(true);
    window.setTimeout(() => setCopied(false), 1500);
  }, [copyText]);

  const analyzeNow = useCallback(() => {
    if (analyticMode === 'phonics') {
      void runPronounce(sourceText);
    } else {
      void runTranslate(sourceText);
    }
  }, [analyticMode, runPronounce, runTranslate, sourceText]);

  return {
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
    isBusy: analyticMode === 'phonics' ? loadingPhonetics : loadingTranslate,
  };
}
