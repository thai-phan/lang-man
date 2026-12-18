import { useCallback, useEffect, useMemo, useState } from 'react';
import {
  createIdiom,
  fetchIdioms,
  fetchStats,
  reviewIdiom,
  toggleFavorite,
} from '../api';
import type {
  CreateIdiomPayload,
  IdiomWithProgress,
  ReviewQuality,
  Stats,
} from '../types';

export function useIdioms() {
  const [idioms, setIdioms] = useState<IdiomWithProgress[]>([]);
  const [stats, setStats] = useState<Stats | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const reload = useCallback(async () => {
    try {
      const [allIdioms, s] = await Promise.all([fetchIdioms(), fetchStats()]);
      setIdioms(allIdioms);
      setStats(s);
      setError('');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to connect to Go backend');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void reload();
  }, [reload]);

  const categories = useMemo(() => {
    const set = new Set<string>(['All']);
    for (const item of idioms) {
      set.add(item.category);
    }
    return Array.from(set);
  }, [idioms]);

  const review = useCallback(async (id: number, quality: ReviewQuality) => {
    const updated = await reviewIdiom(id, quality);
    setIdioms((prev) => prev.map((item) => (item.id === id ? updated : item)));
    const s = await fetchStats();
    setStats(s);
  }, []);

  const toggleFav = useCallback(async (id: number) => {
    const updated = await toggleFavorite(id);
    setIdioms((prev) => prev.map((item) => (item.id === id ? updated : item)));
    const s = await fetchStats();
    setStats(s);
  }, []);

  const create = useCallback(async (payload: CreateIdiomPayload) => {
    const created = await createIdiom(payload);
    setIdioms((prev) => [...prev, created]);
    const s = await fetchStats();
    setStats(s);
  }, []);

  return {
    idioms,
    stats,
    categories,
    loading,
    error,
    reload,
    review,
    toggleFavorite: toggleFav,
    createIdiom: create,
  };
}
