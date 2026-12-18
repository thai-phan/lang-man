import { useEffect, useState } from 'react';
import { CheckCircle2, RefreshCw, XCircle } from 'lucide-react';
import type { ReviewQuality } from '../../idioms';
import { fetchQuiz } from '../api';
import type { QuizQuestion } from '../types';

interface QuizModeProps {
  categories: string[];
  onRecordResult: (idiomId: number, quality: ReviewQuality) => Promise<void>;
}

export function QuizMode({ categories, onRecordResult }: QuizModeProps) {
  const [category, setCategory] = useState('All');
  const [questions, setQuestions] = useState<QuizQuestion[]>([]);
  const [currentIdx, setCurrentIdx] = useState(0);
  const [selectedId, setSelectedId] = useState<number | null>(null);
  const [score, setScore] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const loadQuiz = async (cat = category) => {
    setLoading(true);
    setError('');
    setCurrentIdx(0);
    setSelectedId(null);
    setScore(0);
    try {
      const data = await fetchQuiz(10, cat);
      setQuestions(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load quiz');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void loadQuiz(category);
  }, [category]);

  const current = questions[currentIdx];
  const isFinished = !loading && questions.length > 0 && currentIdx >= questions.length;

  const handleSelect = async (optionId: number) => {
    if (!current || selectedId !== null) return;
    setSelectedId(optionId);
    const isCorrect = optionId === current.answer_id;
    if (isCorrect) {
      setScore((s) => s + 1);
    }
    await onRecordResult(current.idiom_id, isCorrect ? 'good' : 'again');
  };

  return (
    <div className="component-box">
      <span className="component-tag component-corner-tag">QuizMode</span>
      <div className="toolbar">
        <div className="toolbar-group">
          <select
            className="select-input"
            value={category}
            onChange={(e) => setCategory(e.target.value)}
            aria-label="Quiz category"
          >
            {categories.map((cat) => (
              <option key={cat} value={cat}>
                {cat === 'All' ? 'All Categories' : cat}
              </option>
            ))}
          </select>
        </div>

        <button type="button" className="btn" onClick={() => loadQuiz(category)}>
          <RefreshCw size={15} /> New Quiz
        </button>
      </div>

      {loading && <div className="empty-state">Generating quiz questions...</div>}
      {error && <div className="empty-state">{error}</div>}

      {isFinished && (
        <div className="quiz-card" style={{ textAlign: 'center' }}>
          <h2 style={{ marginTop: 0 }}>Quiz Complete!</h2>
          <p style={{ fontSize: '2rem', fontWeight: 800, margin: '12px 0' }}>
            {score} / {questions.length}
          </p>
          <p className="hint-text">
            Accuracy: {Math.round((score / questions.length) * 100)}% — Your spaced repetition progress has been updated.
          </p>
          <button
            type="button"
            className="btn btn-primary"
            style={{ marginTop: 16 }}
            onClick={() => loadQuiz(category)}
          >
            <RefreshCw size={16} /> Try Another Round
          </button>
        </div>
      )}

      {!loading && !error && current && (
        <div className="quiz-card">
          <div className="card-header" style={{ marginBottom: 14 }}>
            <span className="badge badge-category">
              Question {currentIdx + 1} of {questions.length}
            </span>
            <span className="hint-text">Score: {score}</span>
          </div>

          <div>
            <h2 style={{ margin: 0, fontSize: '1.3rem' }}>{current.prompt}</h2>
          </div>

          <p className="hint-text" style={{ marginTop: 8 }}>
            {current.sub_prompt}
          </p>

          <div className="quiz-options">
            {current.options.map((opt) => {
              const answered = selectedId !== null;
              const isCorrectOption = opt.id === current.answer_id;
              const isSelected = opt.id === selectedId;
              let cls = 'quiz-option';
              if (answered && isCorrectOption) cls += ' correct';
              else if (answered && isSelected && !isCorrectOption) cls += ' wrong';

              return (
                <button
                  key={opt.id}
                  type="button"
                  className={cls}
                  disabled={answered}
                  onClick={() => handleSelect(opt.id)}
                >
                  {opt.label}
                </button>
              );
            })}
          </div>

          {selectedId !== null && (
            <div style={{ marginTop: 20, display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 12, flexWrap: 'wrap' }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                {selectedId === current.answer_id ? (
                  <>
                    <CheckCircle2 size={20} color="var(--success-text)" />
                    <span className="feedback-correct">Nice job!</span>
                  </>
                ) : (
                  <>
                    <XCircle size={20} color="var(--danger-text)" />
                    <span className="feedback-wrong">
                      Answer: {current.phrase} — {current.meaning_vi}
                    </span>
                  </>
                )}
              </div>

              <button
                type="button"
                className="btn btn-primary"
                onClick={() => {
                  setSelectedId(null);
                  setCurrentIdx((i) => i + 1);
                }}
              >
                {currentIdx + 1 < questions.length ? 'Next Question' : 'See Results'}
              </button>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
