import { useMemo, useState } from 'react';
import { ModelsView, useAIConfig } from './features/ai';
import { FlashcardDeck, LibraryView, useIdioms } from './features/idioms';
import {
  SettingsModal,
  Sidebar,
  StatsGrid,
  useRoute,
  useSettings,
} from './features/layout';
import { QuizMode } from './features/quiz';
import { VocabularyView } from './features/vocabulary';
import { TranslateWorkspace } from './features/workspace';

const PAGE_TITLES: Record<string, [string, string]> = {
  phonics: ['Word Phonics', 'Hear and read every word clearly.'],
  translate: ['Translate', 'Understand English in Vietnamese.'],
  flashcards: ['Flashcards', 'Review idioms at the right moment.'],
  quiz: ['Quiz', 'Test what you have learned.'],
  library: ['Library', 'Every American idiom, in one place.'],
  vocabulary: ['Vocabulary', 'Build your word power.'],
  words: ['Saved Words', 'Your personal word collection.'],
  dictionary: ['MW Review', 'Merriam-Webster definitions to check.'],
  models: ['Models', 'Choose the AI behind LangMan.'],
};

export function App() {
  const { tab, analyticMode, navigate } = useRoute();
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
    fontFamily,
    setFontFamily,
    fontSize,
    setFontSize,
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
        onTabChange={(nextTab) => navigate(nextTab)}
        analyticMode={analyticMode}
        onAnalyticModeChange={(nextMode) => navigate('translate', nextMode)}
        collapsed={sidebarCollapsed}
        onToggleCollapsed={() => setSidebarCollapsed((c) => !c)}
        onOpenSettings={() => setSettingsOpen(true)}
      />

      <div className="main-content">
        <header className="page-header page-enter" key={`h-${tab}-${analyticMode}`}>
          <h2>{PAGE_TITLES[tab === 'translate' && analyticMode === 'phonics' ? 'phonics' : tab][0]}</h2>
          <p>{PAGE_TITLES[tab === 'translate' && analyticMode === 'phonics' ? 'phonics' : tab][1]}</p>
        </header>

        {tab !== 'translate' && tab !== 'vocabulary' && tab !== 'models' && stats && (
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
          <main className="page-enter" key={`${tab}-${analyticMode}`}>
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
            {tab === 'vocabulary' && <VocabularyView aiConfig={aiConfig} />}
            {tab === 'models' && (
              <ModelsView
                providers={providers}
                activePreset={activePreset}
                aiConfig={aiConfig}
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
        fontFamily={fontFamily}
        onFontFamilyChange={setFontFamily}
        fontSize={fontSize}
        onFontSizeChange={setFontSize}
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
