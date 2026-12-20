import {
  AudioLines,
  BookMarked,
  BookOpen,
  BrainCircuit,
  Cpu,
  Languages,
  Layers,
  PanelLeftClose,
  PanelLeftOpen,
  Settings,
} from 'lucide-react';
import type { AnalyticMode, Tab } from '../types';

interface SidebarProps {
  tab: Tab;
  onTabChange: (tab: Tab) => void;
  analyticMode: AnalyticMode;
  onAnalyticModeChange: (mode: AnalyticMode) => void;
  collapsed: boolean;
  onToggleCollapsed: () => void;
  onOpenSettings: () => void;
}

export function Sidebar({
  tab,
  onTabChange,
  analyticMode,
  onAnalyticModeChange,
  collapsed,
  onToggleCollapsed,
  onOpenSettings,
}: SidebarProps) {
  return (
    <aside
      className={`sidebar ${collapsed ? 'collapsed' : ''}`}
      aria-label="Sidebar navigation"
    >
      <div className="sidebar-top">
        <div className="sidebar-header">
          <div className="brand">
            <div className="brand-logo">
              <img src="/logo.svg" alt="LangMan logo" className="brand-logo-img" />
            </div>
            {!collapsed && (
              <div>
                <h1>LangMan</h1>
                <p>American English</p>
              </div>
            )}
          </div>
          <button
            type="button"
            className="icon-btn"
            onClick={onToggleCollapsed}
            title={collapsed ? 'Expand sidebar' : 'Collapse sidebar'}
            aria-label={collapsed ? 'Expand sidebar' : 'Collapse sidebar'}
          >
            {collapsed ? <PanelLeftOpen size={16} /> : <PanelLeftClose size={16} />}
          </button>
        </div>

        <nav className="nav-menu" aria-label="Main navigation">
          <button
            type="button"
            className={`nav-item ${tab === 'translate' && analyticMode === 'phonics' ? 'active' : ''}`}
            onClick={() => {
              onAnalyticModeChange('phonics');
              onTabChange('translate');
            }}
            title="Word Phonics"
          >
            <AudioLines size={18} />
            {!collapsed && <span>Word Phonics</span>}
          </button>
          <button
            type="button"
            className={`nav-item ${tab === 'translate' && analyticMode === 'translate' ? 'active' : ''}`}
            onClick={() => {
              onAnalyticModeChange('translate');
              onTabChange('translate');
            }}
            title="Translate (VI)"
          >
            <Languages size={18} />
            {!collapsed && <span>Translate (VI)</span>}
          </button>
          <button
            type="button"
            className={`nav-item ${tab === 'flashcards' ? 'active' : ''}`}
            onClick={() => onTabChange('flashcards')}
            title="Flashcards"
          >
            <Layers size={18} />
            {!collapsed && <span>Flashcards</span>}
          </button>
          <button
            type="button"
            className={`nav-item ${tab === 'quiz' ? 'active' : ''}`}
            onClick={() => onTabChange('quiz')}
            title="Quiz"
          >
            <BrainCircuit size={18} />
            {!collapsed && <span>Quiz</span>}
          </button>
          <button
            type="button"
            className={`nav-item ${tab === 'library' ? 'active' : ''}`}
            onClick={() => onTabChange('library')}
            title="Library"
          >
            <BookOpen size={18} />
            {!collapsed && <span>Library</span>}
          </button>
          <button
            type="button"
            className={`nav-item ${tab === 'vocabulary' ? 'active' : ''}`}
            onClick={() => onTabChange('vocabulary')}
            title="Vocabulary"
          >
            <BookMarked size={18} />
            {!collapsed && <span>Vocabulary</span>}
          </button>
          <button
            type="button"
            className={`nav-item ${tab === 'models' ? 'active' : ''}`}
            onClick={() => onTabChange('models')}
            title="Models"
          >
            <Cpu size={18} />
            {!collapsed && <span>Models</span>}
          </button>
        </nav>
      </div>

      <div className="sidebar-bottom">
        <button
          type="button"
          className="theme-btn"
          onClick={onOpenSettings}
          aria-label="Open settings"
          title="Settings"
        >
          <Settings size={16} />
          {!collapsed && <span>Settings</span>}
        </button>
      </div>
      {!collapsed && (
        <span className="component-tag sidebar-corner-tag">App / Sidebar</span>
      )}
    </aside>
  );
}
