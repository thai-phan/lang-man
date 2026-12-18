import { useState } from 'react';
import { Plus, Search, Star } from 'lucide-react';
import type { CreateIdiomPayload, IdiomWithProgress } from '../types';
import { CreateIdiomModal } from './CreateIdiomModal';

interface LibraryViewProps {
  idioms: IdiomWithProgress[];
  categories: string[];
  onToggleFavorite: (id: number) => Promise<void>;
  onCreateIdiom: (payload: CreateIdiomPayload) => Promise<void>;
}

export function LibraryView({
  idioms,
  categories,
  onToggleFavorite,
  onCreateIdiom,
}: LibraryViewProps) {
  const [search, setSearch] = useState('');
  const [category, setCategory] = useState('All');
  const [difficulty, setDifficulty] = useState('All');
  const [status, setStatus] = useState('All');
  const [favOnly, setFavOnly] = useState(false);
  const [modalOpen, setModalOpen] = useState(false);

  const filtered = idioms.filter((item) => {
    if (category !== 'All' && item.category !== category) return false;
    if (difficulty !== 'All' && item.difficulty !== difficulty) return false;
    if (status !== 'All' && item.status !== status) return false;
    if (favOnly && !item.is_favorite) return false;
    if (search.trim()) {
      const q = search.toLowerCase();
      const hay = `${item.phrase} ${item.meaning_en} ${item.meaning_vi} ${item.example_en}`.toLowerCase();
      if (!hay.includes(q)) return false;
    }
    return true;
  });

  return (
    <div className="component-box">
      <span className="component-tag component-corner-tag">LibraryView</span>
      <div className="toolbar">
        <div className="toolbar-group">
          <div style={{ position: 'relative' }}>
            <Search
              size={15}
              style={{ position: 'absolute', left: 11, top: '50%', transform: 'translateY(-50%)', color: 'var(--text-2)' }}
            />
            <input
              type="text"
              className="text-input"
              style={{ paddingLeft: 32, minWidth: 220 }}
              placeholder="Search idioms or meanings..."
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
          </div>

          <select className="select-input" value={category} onChange={(e) => setCategory(e.target.value)}>
            {categories.map((cat) => (
              <option key={cat} value={cat}>
                {cat === 'All' ? 'All Categories' : cat}
              </option>
            ))}
          </select>

          <select className="select-input" value={difficulty} onChange={(e) => setDifficulty(e.target.value)}>
            <option value="All">All Levels</option>
            <option value="Beginner">Beginner</option>
            <option value="Intermediate">Intermediate</option>
            <option value="Advanced">Advanced</option>
          </select>

          <select className="select-input" value={status} onChange={(e) => setStatus(e.target.value)}>
            <option value="All">All Status</option>
            <option value="new">New</option>
            <option value="learning">Learning</option>
            <option value="mastered">Mastered</option>
          </select>

          <button
            type="button"
            className={`btn btn-toggle ${favOnly ? 'active' : ''}`}
            onClick={() => setFavOnly((f) => !f)}
          >
            <Star size={15} /> Favorites
          </button>
        </div>

        <div className="toolbar-group">
          <button type="button" className="btn btn-primary" onClick={() => setModalOpen(true)}>
            <Plus size={16} /> Add Idiom
          </button>
        </div>
      </div>

      {filtered.length === 0 ? (
        <div className="empty-state">No idioms match your filters.</div>
      ) : (
        <div className="library-grid">
          {filtered.map((item) => (
            <article key={item.id} className="idiom-card">
              <div className="card-header">
                <div className="card-badges">
                  <span className="badge badge-category">{item.category}</span>
                  <span className={`badge badge-${item.difficulty}`}>{item.difficulty}</span>
                  <span className={`badge badge-${item.status}`}>{item.status}</span>
                </div>
                <div className="toolbar-group">
                  <button
                    type="button"
                    className={`icon-btn ${item.is_favorite ? 'fav-active' : ''}`}
                    title="Toggle Favorite"
                    onClick={() => onToggleFavorite(item.id)}
                  >
                    <Star size={15} fill={item.is_favorite ? 'currentColor' : 'none'} />
                  </button>
                </div>
              </div>

              <h3>{item.phrase}</h3>
              <div className="idiom-meaning-vi">{item.meaning_vi}</div>
              <div className="meaning-en" style={{ fontSize: '0.86rem' }}>{item.meaning_en}</div>

              <div className="example-box">
                <div className="example-en" style={{ fontSize: '0.88rem' }}>“{item.example_en}”</div>
                <div className="example-vi" style={{ fontSize: '0.8rem' }}>{item.example_vi}</div>
              </div>
            </article>
          ))}
        </div>
      )}

      <CreateIdiomModal
        open={modalOpen}
        onClose={() => setModalOpen(false)}
        onCreateIdiom={onCreateIdiom}
      />
    </div>
  );
}
