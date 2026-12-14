import { useEffect, useState } from 'react';
import { ChevronLeft, ChevronRight, RotateCw, Star } from 'lucide-react';
import type { IdiomWithProgress, ReviewQuality } from '../types';

interface FlashcardDeckProps {
  idioms: IdiomWithProgress[];
  categories: string[];
  selectedCategory: string;
  onCategoryChange: (cat: string) => void;
  dueOnly: boolean;
  onDueOnlyChange: (due: boolean) => void;
  onReview: (id: number, quality: ReviewQuality) => Promise<void>;
  onToggleFavorite: (id: number) => Promise<void>;
}

export function FlashcardDeck({
  idioms,
  categories,
  selectedCategory,
  onCategoryChange,
  dueOnly,
  onDueOnlyChange,
  onReview,
  onToggleFavorite,
}: FlashcardDeckProps) {
  const [index, setIndex] = useState(0);
  const [flipped, setFlipped] = useState(false);
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    setIndex(0);
    setFlipped(false);
  }, [selectedCategory, dueOnly, idioms.length]);

  const current = idioms[index];

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (!current) return;
      if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement) return;
      if (e.code === 'Space') {
        e.preventDefault();
        setFlipped((f) => !f);
      } else if (e.code === 'ArrowRight') {
        setFlipped(false);
        setIndex((i) => Math.min(idioms.length - 1, i + 1));
      } else if (e.code === 'ArrowLeft') {
        setFlipped(false);
        setIndex((i) => Math.max(0, i - 1));
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [current, idioms.length]);

  const handleRate = async (quality: ReviewQuality) => {
    if (!current || submitting) return;
    setSubmitting(true);
    try {
      await onReview(current.id, quality);
      setFlipped(false);
      if (index < idioms.length - 1) {
        setIndex((i) => i + 1);
      } else {
        setIndex(0);
      }
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="component-box">
      <span className="component-tag component-corner-tag">FlashcardDeck</span>
      <div className="toolbar">
        <div className="toolbar-group">
          <select
            className="select-input"
            value={selectedCategory}
            onChange={(e) => onCategoryChange(e.target.value)}
            aria-label="Filter by category"
          >
            {categories.map((cat) => (
              <option key={cat} value={cat}>
                {cat === 'All' ? 'All Categories' : cat}
              </option>
            ))}
          </select>

          <button
            type="button"
            className={`btn btn-toggle ${dueOnly ? 'active' : ''}`}
            onClick={() => onDueOnlyChange(!dueOnly)}
          >
            Due for Review Only
          </button>
        </div>

        <div className="toolbar-group">
          <span className="hint-text">
            {idioms.length > 0 ? `Card ${index + 1} / ${idioms.length}` : '0 cards'}
          </span>
          <button
            type="button"
            className="btn"
            disabled={index <= 0}
            onClick={() => {
              setFlipped(false);
              setIndex((i) => Math.max(0, i - 1));
            }}
          >
            <ChevronLeft size={16} />
          </button>
          <button
            type="button"
            className="btn"
            disabled={index >= idioms.length - 1}
            onClick={() => {
              setFlipped(false);
              setIndex((i) => Math.min(idioms.length - 1, i + 1));
            }}
          >
            <ChevronRight size={16} />
          </button>
        </div>
      </div>

      {!current ? (
        <div className="empty-state">
          <h3>You're all caught up!</h3>
          <p>No cards match this filter right now. Try switching off "Due for Review Only" or pick another category.</p>
        </div>
      ) : (
        <>
          <div className="flashcard-stage">
            <div
              className={`flashcard ${flipped ? 'flipped' : ''}`}
              onClick={() => setFlipped((f) => !f)}
              role="button"
              tabIndex={0}
            >
              {/* Front Face */}
              <div className="flashcard-face">
                <div className="card-header">
                  <div className="card-badges">
                    <span className="badge badge-category">{current.category}</span>
                    <span className={`badge badge-${current.difficulty}`}>{current.difficulty}</span>
                    <span className={`badge badge-${current.status}`}>{current.status}</span>
                  </div>
                  <div className="toolbar-group" onClick={(e) => e.stopPropagation()}>
                    <button
                      type="button"
                      className={`icon-btn ${current.is_favorite ? 'fav-active' : ''}`}
                      title="Toggle Favorite"
                      onClick={() => onToggleFavorite(current.id)}
                    >
                      <Star size={17} fill={current.is_favorite ? 'currentColor' : 'none'} />
                    </button>
                  </div>
                </div>

                <div className="phrase-center">
                  <h2 className="phrase-title">“{current.phrase}”</h2>
                  <p className="hint-text">Click card or press Space to reveal meaning &amp; example</p>
                </div>

                <div className="card-header">
                  <span className="hint-text">American English Idiom</span>
                  <span className="hint-text" style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                    <RotateCw size={14} /> Flip
                  </span>
                </div>
              </div>

              {/* Back Face */}
              <div className="flashcard-face flashcard-back" onClick={(e) => e.stopPropagation()}>
                <div className="card-header">
                  <strong style={{ fontSize: '1.05rem' }}>{current.phrase}</strong>
                  <div className="toolbar-group">
                    <button
                      type="button"
                      className="icon-btn"
                      title="Flip back"
                      onClick={() => setFlipped(false)}
                    >
                      <RotateCw size={16} />
                    </button>
                  </div>
                </div>

                <div className="back-content">
                  <div className="meaning-vi">{current.meaning_vi}</div>
                  <div className="meaning-en">{current.meaning_en}</div>
                  {current.literal_meaning && (
                    <div className="meta-note">
                      <strong>Literal meaning:</strong> {current.literal_meaning}
                    </div>
                  )}
                  <div className="example-box">
                    <div className="example-en">“{current.example_en}”</div>
                    <div className="example-vi">{current.example_vi}</div>
                  </div>
                  {current.origin && (
                    <div className="meta-note">
                      <strong>Origin:</strong> {current.origin}
                    </div>
                  )}
                </div>

                <div className="hint-text">How well did you remember this idiom?</div>
              </div>
            </div>
          </div>

          <div className="srs-actions">
            <button
              type="button"
              className="srs-btn srs-again"
              disabled={submitting}
              onClick={() => handleRate('again')}
            >
              Again
              <span>10 mins</span>
            </button>
            <button
              type="button"
              className="srs-btn srs-hard"
              disabled={submitting}
              onClick={() => handleRate('hard')}
            >
              Hard
              <span>~1 day</span>
            </button>
            <button
              type="button"
              className="srs-btn srs-good"
              disabled={submitting}
              onClick={() => handleRate('good')}
            >
              Good
              <span>1-3 days</span>
            </button>
            <button
              type="button"
              className="srs-btn srs-easy"
              disabled={submitting}
              onClick={() => handleRate('easy')}
            >
              Easy
              <span>3-6+ days</span>
            </button>
          </div>
        </>
      )}
    </div>
  );
}
