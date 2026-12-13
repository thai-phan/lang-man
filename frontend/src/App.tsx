import { useCallback, useEffect, useMemo, useState } from 'react';
import {
  BookOpen,
  BrainCircuit,
  Languages,
  Layers,
  Moon,
  PanelLeftClose,
  PanelLeftOpen,
  Sun,
} from 'lucide-react';
import {
  createIdiom,
  fetchIdioms,
  fetchStats,
  reviewIdiom,
  toggleFavorite,
} from './api';
import { FlashcardDeck } from './components/FlashcardDeck';
import { LibraryView } from './components/LibraryView';
import { QuizMode } from './components/QuizMode';
import { TranslateWorkspace } from './components/TranslateWorkspace';
import type {
  CreateIdiomPayload,
  IdiomWithProgress,
  ReviewQuality,
  Stats,
} from './types';

type Tab = 'translate' | 'flashcards' | 'quiz' | 'library';
type Theme = 'dark' | 'light';

function getInitialTheme(): Theme {
  if (typeof window === 'undefined') return 'light';
  const saved = window.localStorage.getItem('langman-theme');
  if (saved === 'light' || saved === 'dark') return saved;
  return 'light';
}

export function App() {
  const [tab, setTab] = useState<Tab>('translate');
  const [theme, setTheme] = useState<Theme>(getInitialTheme);
  const [sidebarCollapsed, setSidebarCollapsed] = useState<boolean>(() => {
    if (typeof window === 'undefined') return false;
    return window.localStorage.getItem('langman-sidebar-collapsed') === 'true';
  });
  const [idioms, setIdioms] = useState<IdiomWithProgress[]>([]);
  const [stats, setStats] = useState<Stats | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  // Flashcard filters
  const [deckCategory, setDeckCategory] = useState('All');
  const [dueOnly, setDueOnly] = useState(false);

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', theme);
    window.localStorage.setItem('langman-theme', theme);
  }, [theme]);

  useEffect(() => {
    window.localStorage.setItem('langman-sidebar-collapsed', String(sidebarCollapsed));
  }, [sidebarCollapsed]);

  const loadAll = useCallback(async () => {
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
    void loadAll();
  }, [loadAll]);

  const categories = useMemo(() => {
    const set = new Set<string>(['All']);
    for (const item of idioms) {
      set.add(item.category);
    }
    return Array.from(set);
  }, [idioms]);

  const deckIdioms = useMemo(() => {
    const now = Date.now();
    return idioms.filter((item) => {
      if (deckCategory !== 'All' && item.category !== deckCategory) return false;
      if (dueOnly && item.next_review_at && new Date(item.next_review_at).getTime() > now) {
        return false;
      }
      return true;
    });
  }, [idioms, deckCategory, dueOnly]);

  const handleReview = async (id: number, quality: ReviewQuality) => {
    const updated = await reviewIdiom(id, quality);
    setIdioms((prev) => prev.map((item) => (item.id === id ? updated : item)));
    const s = await fetchStats();
    setStats(s);
  };

  const handleToggleFavorite = async (id: number) => {
    const updated = await toggleFavorite(id);
    setIdioms((prev) => prev.map((item) => (item.id === id ? updated : item)));
    const s = await fetchStats();
    setStats(s);
  };

  const handleCreateIdiom = async (payload: CreateIdiomPayload) => {
    const created = await createIdiom(payload);
    setIdioms((prev) => [...prev, created]);
    const s = await fetchStats();
    setStats(s);
  };

  return (
    <div className="app-layout">
      <aside
        className={`sidebar ${sidebarCollapsed ? 'collapsed' : ''}`}
        aria-label="Sidebar navigation"
      >
        <div className="sidebar-top">
          <div className="sidebar-header">
            <div className="brand">
              <div className="brand-logo">
                <img src="/logo.svg" alt="LangMan logo" className="brand-logo-img" />
              </div>
              {!sidebarCollapsed && (
                <div>
                  <h1>LangMan</h1>
                  <p>American English</p>
                </div>
              )}
            </div>
            <button
              type="button"
              className="icon-btn"
              onClick={() => setSidebarCollapsed((c) => !c)}
              title={sidebarCollapsed ? 'Expand sidebar' : 'Collapse sidebar'}
              aria-label={sidebarCollapsed ? 'Expand sidebar' : 'Collapse sidebar'}
            >
              {sidebarCollapsed ? <PanelLeftOpen size={16} /> : <PanelLeftClose size={16} />}
            </button>
          </div>

          <nav className="nav-menu" aria-label="Main navigation">
            <button
              type="button"
              className={`nav-item ${tab === 'translate' ? 'active' : ''}`}
              onClick={() => setTab('translate')}
              title="Translate"
            >
              <Languages size={18} />
              {!sidebarCollapsed && <span>Translate</span>}
            </button>
            <button
              type="button"
              className={`nav-item ${tab === 'flashcards' ? 'active' : ''}`}
              onClick={() => setTab('flashcards')}
              title="Flashcards"
            >
              <Layers size={18} />
              {!sidebarCollapsed && <span>Flashcards</span>}
            </button>
            <button
              type="button"
              className={`nav-item ${tab === 'quiz' ? 'active' : ''}`}
              onClick={() => setTab('quiz')}
              title="Quiz"
            >
              <BrainCircuit size={18} />
              {!sidebarCollapsed && <span>Quiz</span>}
            </button>
            <button
              type="button"
              className={`nav-item ${tab === 'library' ? 'active' : ''}`}
              onClick={() => setTab('library')}
              title="Library"
            >
              <BookOpen size={18} />
              {!sidebarCollapsed && <span>Library</span>}
            </button>
          </nav>
        </div>

        <div className="sidebar-bottom">
          <button
            type="button"
            className="theme-btn"
            onClick={() => setTheme((t) => (t === 'dark' ? 'light' : 'dark'))}
            aria-label={`Switch to ${theme === 'dark' ? 'light' : 'dark'} theme`}
            title={theme === 'dark' ? 'Light Mode' : 'Dark Mode'}
          >
            {theme === 'dark' ? <Sun size={16} /> : <Moon size={16} />}
            {!sidebarCollapsed && <span>{theme === 'dark' ? 'Light Mode' : 'Dark Mode'}</span>}
          </button>
        </div>
        {!sidebarCollapsed && (
          <span className="component-tag sidebar-corner-tag">App / Sidebar</span>
        )}
      </aside>

      <div className="main-content">
        {tab !== 'translate' && stats && (
          <section className="component-box" aria-label="Learning statistics" style={{ marginBottom: 24 }}>
            <span className="component-tag component-corner-tag">StatsGrid</span>
            <div className="stats-grid">
              <div className="stat-card">
                <div className="stat-label">Total Idioms</div>
                <div className="stat-value">{stats.total_idioms}</div>
                <div className="stat-sub">{stats.new_count} new</div>
              </div>
              <div className="stat-card">
                <div className="stat-label">Mastered</div>
                <div className="stat-value mastered">{stats.mastered_count}</div>
                <div className="stat-sub">{stats.learning_count} learning</div>
              </div>
              <div className="stat-card">
                <div className="stat-label">Due Today</div>
                <div className="stat-value due">{stats.due_count}</div>
                <div className="stat-sub">{stats.favorite_count} favorites</div>
              </div>
              <div className="stat-card">
                <div className="stat-label">Accuracy</div>
                <div className="stat-value">{stats.accuracy_rate}%</div>
                <div className="stat-sub">{stats.total_reviews} total reviews</div>
              </div>
            </div>
          </section>
        )}

        {loading ? (
          <div className="empty-state">Loading your American idioms...</div>
        ) : error ? (
          <div className="empty-state">
            <p>{error}</p>
            <button type="button" className="btn btn-primary" onClick={() => loadAll()}>
              Retry
            </button>
          </div>
        ) : (
          <main>
            {tab === 'translate' && <TranslateWorkspace />}
            {tab === 'flashcards' && (
              <FlashcardDeck
                idioms={deckIdioms}
                categories={categories}
                selectedCategory={deckCategory}
                onCategoryChange={setDeckCategory}
                dueOnly={dueOnly}
                onDueOnlyChange={setDueOnly}
                onReview={handleReview}
                onToggleFavorite={handleToggleFavorite}
              />
            )}
            {tab === 'quiz' && (
              <QuizMode categories={categories} onRecordResult={handleReview} />
            )}
            {tab === 'library' && (
              <LibraryView
                idioms={idioms}
                categories={categories}
                onToggleFavorite={handleToggleFavorite}
                onCreateIdiom={handleCreateIdiom}
              />
            )}
          </main>
        )}
      </div>
    </div>
  );
}

export default App;
