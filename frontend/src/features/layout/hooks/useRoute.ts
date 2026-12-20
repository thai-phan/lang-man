import { useCallback, useEffect, useState } from 'react';
import type { AnalyticMode, Tab } from '../types';

export interface RouteState {
  tab: Tab;
  analyticMode: AnalyticMode;
}

const PATH_TO_ROUTE: Record<string, RouteState> = {
  '/': { tab: 'translate', analyticMode: 'phonics' },
  '/phonics': { tab: 'translate', analyticMode: 'phonics' },
  '/translate': { tab: 'translate', analyticMode: 'translate' },
  '/flashcards': { tab: 'flashcards', analyticMode: 'phonics' },
  '/quiz': { tab: 'quiz', analyticMode: 'phonics' },
  '/library': { tab: 'library', analyticMode: 'phonics' },
  '/vocabulary': { tab: 'vocabulary', analyticMode: 'phonics' },
  '/models': { tab: 'models', analyticMode: 'phonics' },
};

export function routeToPath(tab: Tab, analyticMode: AnalyticMode): string {
  if (tab === 'translate') {
    return analyticMode === 'translate' ? '/translate' : '/phonics';
  }
  return `/${tab}`;
}

function parsePathname(pathname: string): RouteState {
  const normalized = pathname.length > 1 ? pathname.replace(/\/+$/, '') : pathname;
  return PATH_TO_ROUTE[normalized] ?? { tab: 'translate', analyticMode: 'phonics' };
}

export function useRoute() {
  const [route, setRoute] = useState<RouteState>(() => parsePathname(window.location.pathname));

  useEffect(() => {
    const handlePopState = () => {
      setRoute(parsePathname(window.location.pathname));
    };
    window.addEventListener('popstate', handlePopState);
    return () => window.removeEventListener('popstate', handlePopState);
  }, []);

  const navigate = useCallback((tab: Tab, analyticMode?: AnalyticMode) => {
    setRoute((prev) => {
      const nextMode = analyticMode ?? prev.analyticMode;
      const nextPath = routeToPath(tab, nextMode);
      if (window.location.pathname !== nextPath) {
        window.history.pushState(null, '', nextPath);
      }
      return { tab, analyticMode: nextMode };
    });
  }, []);

  return {
    tab: route.tab,
    analyticMode: route.analyticMode,
    navigate,
  };
}
