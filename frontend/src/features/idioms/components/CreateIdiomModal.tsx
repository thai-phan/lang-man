import { useState, type FormEvent } from 'react';
import { X } from 'lucide-react';
import type { CreateIdiomPayload } from '../types';

interface CreateIdiomModalProps {
  open: boolean;
  onClose: () => void;
  onCreateIdiom: (payload: CreateIdiomPayload) => Promise<void>;
}

const INITIAL_FORM: CreateIdiomPayload = {
  phrase: '',
  meaning_en: '',
  meaning_vi: '',
  literal_meaning: '',
  example_en: '',
  example_vi: '',
  category: 'Everyday',
  difficulty: 'Intermediate',
  origin: '',
};

export function CreateIdiomModal({ open, onClose, onCreateIdiom }: CreateIdiomModalProps) {
  const [form, setForm] = useState<CreateIdiomPayload>(INITIAL_FORM);
  const [saving, setSaving] = useState(false);
  const [formError, setFormError] = useState('');

  if (!open) return null;

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setFormError('');
    setSaving(true);
    try {
      await onCreateIdiom(form);
      setForm(INITIAL_FORM);
      onClose();
    } catch (err) {
      setFormError(err instanceof Error ? err.message : 'Failed to save idiom');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal" onClick={(e) => e.stopPropagation()}>
        <div className="card-header">
          <h2 style={{ margin: 0, fontSize: '1.2rem' }}>Add New American Idiom</h2>
          <button type="button" className="icon-btn" onClick={onClose}>
            <X size={16} />
          </button>
        </div>

        <form className="form-grid" onSubmit={handleSubmit}>
          <input
            required
            className="text-input"
            placeholder="Idiom phrase (e.g., Piece of cake)"
            value={form.phrase}
            onChange={(e) => setForm({ ...form, phrase: e.target.value })}
          />
          <input
            required
            className="text-input"
            placeholder="Vietnamese meaning (e.g., Dễ như ăn bánh)"
            value={form.meaning_vi}
            onChange={(e) => setForm({ ...form, meaning_vi: e.target.value })}
          />
          <input
            required
            className="text-input"
            placeholder="English meaning (e.g., Something very easy to do)"
            value={form.meaning_en}
            onChange={(e) => setForm({ ...form, meaning_en: e.target.value })}
          />
          <input
            required
            className="text-input"
            placeholder="Example sentence (English)"
            value={form.example_en}
            onChange={(e) => setForm({ ...form, example_en: e.target.value })}
          />
          <input
            className="text-input"
            placeholder="Example translation (Vietnamese)"
            value={form.example_vi}
            onChange={(e) => setForm({ ...form, example_vi: e.target.value })}
          />
          <div className="form-row">
            <select
              className="select-input"
              value={form.category}
              onChange={(e) => setForm({ ...form, category: e.target.value })}
            >
              <option value="Everyday">Everyday</option>
              <option value="Work & Business">Work &amp; Business</option>
              <option value="Social">Social</option>
              <option value="Emotions">Emotions</option>
              <option value="Money & Success">Money &amp; Success</option>
            </select>
            <select
              className="select-input"
              value={form.difficulty}
              onChange={(e) => setForm({ ...form, difficulty: e.target.value })}
            >
              <option value="Beginner">Beginner</option>
              <option value="Intermediate">Intermediate</option>
              <option value="Advanced">Advanced</option>
            </select>
          </div>
          <input
            className="text-input"
            placeholder="Literal meaning (optional)"
            value={form.literal_meaning}
            onChange={(e) => setForm({ ...form, literal_meaning: e.target.value })}
          />

          {formError && <div className="feedback-wrong" style={{ fontSize: '0.88rem' }}>{formError}</div>}

          <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10, marginTop: 6 }}>
            <button type="button" className="btn" onClick={onClose}>
              Cancel
            </button>
            <button type="submit" className="btn btn-primary" disabled={saving}>
              {saving ? 'Saving...' : 'Save Idiom'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
