import { useEffect } from 'react';
import { useLocalStorage } from '../../../shared/hooks/useLocalStorage';
import type { Theme } from '../types';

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

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', theme);
  }, [theme]);

  return {
    theme,
    setTheme,
    sidebarCollapsed,
    setSidebarCollapsed,
    autoTranslate,
    setAutoTranslate,
  };
}
