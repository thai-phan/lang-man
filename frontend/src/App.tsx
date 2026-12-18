import { useMemo, useState } from 'react';
import { ModelsView, useAIConfig } from './features/ai';
import { FlashcardDeck, LibraryView, useIdioms } from './features/idioms';
import {
  SettingsModal,
  Sidebar,
  StatsGrid,
  useSettings,
  type Tab,
} from './features/layout';
import { QuizMode } from './features/quiz';
import { SavedWordsView } from './features/saved-words';
import { TranslateWorkspace, type AnalyticMode } from './features/workspace';

export function App() {
  const [tab, setTab] = useState<Tab>('translate');
  const [analyticMode, setAnalyticMode] = useState<AnalyticMode>('phonics');
  const [settingsOpen, setSettingsOpen] = useState(false);

  const [deckCategory, setDeckCategory] = useState('All');
  const [dueOnly, setDueOnly] = useState(false);

  const {
    theme,
    setTheme,
    sidebarCollapsed,
    setSidebarCollapsed,
    autoTranslate,
    setAutoTranslate,
  } = useSettings();

  const {
    providers,
    activePreset,
    aiConfig,
    selectProvider,
    updateAIConfig,
    saveKeyOnBackend,
    removeKeyOnBackend,
    addAvailableModel,
    removeAvailableModel,
    reloadProviderModels,
  } = useAIConfig();

  const {
    idioms,
    stats,
    categories,
    loading,
    error,
    reload,
    review,
    toggleFavorite,
    createIdiom,
  } = useIdioms();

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

  return (
    <div className="app-layout">
      <Sidebar
        tab={tab}
        onTabChange={setTab}
        analyticMode={analyticMode}
        onAnalyticModeChange={setAnalyticMode}
        collapsed={sidebarCollapsed}
        onToggleCollapsed={() => setSidebarCollapsed((c) => !c)}
        onOpenSettings={() => setSettingsOpen(true)}
      />

      <div className="main-content">
        {tab !== 'translate' && tab !== 'words' && tab !== 'models' && stats && (
          <StatsGrid stats={stats} />
        )}

        {loading ? (
          <div className="empty-state">Loading your American idioms...</div>
        ) : error ? (
          <div className="empty-state">
            <p>{error}</p>
            <button type="button" className="btn btn-primary" onClick={() => void reload()}>
              Retry
            </button>
          </div>
        ) : (
          <main>
            {tab === 'translate' && (
              <TranslateWorkspace
                autoTranslate={autoTranslate}
                analyticMode={analyticMode}
                aiConfig={aiConfig}
                activePreset={activePreset}
                onOpenSettings={() => setSettingsOpen(true)}
              />
            )}
            {tab === 'flashcards' && (
              <FlashcardDeck
                idioms={deckIdioms}
                categories={categories}
                selectedCategory={deckCategory}
                onCategoryChange={setDeckCategory}
                dueOnly={dueOnly}
                onDueOnlyChange={setDueOnly}
                onReview={review}
                onToggleFavorite={toggleFavorite}
              />
            )}
            {tab === 'quiz' && (
              <QuizMode categories={categories} onRecordResult={review} />
            )}
            {tab === 'library' && (
              <LibraryView
                idioms={idioms}
                categories={categories}
                onToggleFavorite={toggleFavorite}
                onCreateIdiom={createIdiom}
              />
            )}
            {tab === 'words' && <SavedWordsView />}
            {tab === 'models' && (
              <ModelsView
                providers={providers}
                activePreset={activePreset}
                aiConfig={aiConfig}
                onSelectProvider={selectProvider}
                onUpdateAIConfig={updateAIConfig}
                onSaveKey={saveKeyOnBackend}
                onRemoveKey={removeKeyOnBackend}
                onSaveModel={addAvailableModel}
                onRemoveModel={removeAvailableModel}
                onReloadModels={reloadProviderModels}
              />
            )}
          </main>
        )}
      </div>

      <SettingsModal
        open={settingsOpen}
        onClose={() => setSettingsOpen(false)}
        autoTranslate={autoTranslate}
        onToggleAutoTranslate={() => setAutoTranslate((v) => !v)}
        theme={theme}
        onThemeChange={setTheme}
        providers={providers}
        activePreset={activePreset}
        aiConfig={aiConfig}
        onSelectProvider={selectProvider}
        onUpdateAIConfig={updateAIConfig}
        onSaveKey={saveKeyOnBackend}
        onRemoveKey={removeKeyOnBackend}
        onSaveModel={addAvailableModel}
        onRemoveModel={removeAvailableModel}
        onReloadModels={reloadProviderModels}
      />
    </div>
  );
}

export default App;
