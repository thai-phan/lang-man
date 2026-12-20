import { useEffect } from 'react';
import { useLocalStorage } from '../../../shared/hooks/useLocalStorage';
import type { FontFamily, Theme } from '../types';

export const FONT_STACKS: Record<FontFamily, string> = {
  system: "-apple-system, BlinkMacSystemFont, 'Inter', 'Segoe UI', Roboto, sans-serif",
  sans: "'Inter', 'Helvetica Neue', Arial, sans-serif",
  serif: "Georgia, 'Times New Roman', Times, serif",
  mono: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
};

function parseFontFamily(raw: string): FontFamily {
  if (raw === 'system' || raw === 'sans' || raw === 'serif' || raw === 'mono') {
    return raw;
  }
  return 'system';
}

function parseFontSize(raw: string): number {
  const n = Number(raw);
  if (Number.isFinite(n) && n >= 13 && n <= 22) {
    return Math.round(n);
  }
  return 16;
}

export function useSettings() {
  const [theme, setTheme] = useLocalStorage<Theme>(
    'langman-theme',
    'light',
    (raw) => (raw === 'dark' || raw === 'light' ? raw : 'light'),
  );

  const [sidebarCollapsed, setSidebarCollapsed] = useLocalStorage<boolean>(
    'langman-sidebar-collapsed',
    false,
    (raw) => raw === 'true',
  );

  const [autoTranslate, setAutoTranslate] = useLocalStorage<boolean>(
    'langman-auto-translate',
    true,
    (raw) => raw === 'true',
  );

  const [fontFamily, setFontFamily] = useLocalStorage<FontFamily>(
    'langman-font-family',
    'system',
    parseFontFamily,
  );

  const [fontSize, setFontSize] = useLocalStorage<number>(
    'langman-font-size',
    16,
    parseFontSize,
    String,
  );

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', theme);
  }, [theme]);

  useEffect(() => {
    document.documentElement.style.setProperty('--font', FONT_STACKS[fontFamily]);
  }, [fontFamily]);

  useEffect(() => {
    document.documentElement.style.fontSize = `${fontSize}px`;
  }, [fontSize]);

  return {
    theme,
    setTheme,
    sidebarCollapsed,
    setSidebarCollapsed,
    autoTranslate,
    setAutoTranslate,
    fontFamily,
    setFontFamily,
    fontSize,
    setFontSize,
  };
}
