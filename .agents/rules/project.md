---
trigger: always_on
---

# LangMan Project Guidelines

- **Project**: American English Idioms learning app (`lang-man`).
- **Backend**: Go (`backend/`), SQLite via `modernc.org/sqlite` (`backend/data/langman.db`), HTTP server on `:8080`.
- **Frontend**: React + TypeScript + Vite (`frontend/`), dev server on port `3000` with `/api` proxy to `:8080`, supports Light/Dark theme via `data-theme`.
- **Design Language**: Flat, solid surfaces inspired by `apple.com` (see `doc/design-guidelines.md`): solid `--bg` (`#ffffff`/`#000000`) & `--bg-alt` (`#f5f5f7`/`#1c1c1e`), single accent `--accent: #0071e3`, `--r-card: 24px`, `--r-control: 980px`, `1px solid var(--line)`, system fonts only. **Strictly NO** glassmorphism, `backdrop-filter`, translucent backgrounds, gradients, or heavy shadows.
- **Vocabulary POS Filter**: When importing or merging dictionary entries into `vocabulary` / `word_phonetics`, always exclude capitalized headwords, empty POS (`pos = ''`), `See ...` cross-references, and non-learning POS categories: `geographical name`, `biographical name`, `biographical name, adjective`, `abbreviation`, `trademark`, `foreign term`, `symbol`, `service mark`, `collective mark`, `certification mark` (enforced in `backend/scripts/merge_vocabulary.py`, `backend/scripts/import_extra_dicts.py`, and `backend/scripts/import_stardict_mw.py`).
- **Verification**:
  - Backend: `cd backend && go test -v ./...`
  - Frontend: `cd frontend && npm run build`
