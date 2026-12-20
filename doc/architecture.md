# Kiến trúc Modular — LangMan

## Tổng quan
**LangMan** áp dụng kiến trúc **Feature-Based Modular Architecture** đồng bộ ở cả Backend (Go) và Frontend (React + TypeScript + Vite), đồng thời được index bằng **CodeGraph (`@colbymchenry/codegraph`)**.

---

## 1. Backend Modular Architecture (`backend/`)
- `cmd/server/main.go`: Entrypoint mỏng — nạp cấu hình, mở kết nối SQLite và khởi chạy `server.New`.
- `internal/config/`: Đọc biến môi trường (`PORT`, `DB_PATH`, `STATIC_DIR`).
- `internal/db/`: Mở kết nối SQLite (`modernc.org/sqlite`), chạy migration (`migrate.go`) và seed dữ liệu (`seed_data.go`).
- API keys của AI provider được lưu trong bảng `ai_provider_keys` của SQLite; cấu hình model đang hoạt động vẫn được lưu trong `backend/config.local.json`.
- `internal/httpx/`: Helper HTTP dùng chung (`WriteJSON`, `WriteError`, `CORSMiddleware`).
- `internal/idiom/`: Module domain thành ngữ (`model.go`, `repository.go`, `service.go`, `srs.go` thuật toán SM-2, `handler.go`, `srs_test.go`).
- `internal/phonetics/`: Module phiên âm Phonetic Respelling & IPA (`model.go`, `dictionary.go`, `source.go`, `respelling.go`, `service.go`, `handler.go`, `respelling_test.go`).
- `internal/quiz/`: Module sinh bài trắc nghiệm (`model.go`, `service.go`, `handler.go`, `service_test.go`).
- `internal/vocabulary/`: Module từ vựng Word Power Made Easy (`model.go`, `repository.go`, `handler.go`) — API `/api/vocabulary`, seed từ `internal/db/vocab_seed.json` (974 từ kèm respelling, definition, etymology, examples).
- `internal/translate/`: Module dịch Anh → Việt (`model.go`, `service.go`, `mymemory.go`, `handler.go`, `service_test.go`).
- `internal/server/`: Composition root gắn kết toàn bộ feature handlers vào `http.ServeMux` (`server.go`, `server_test.go`).

---

## 2. Frontend Modular Architecture (`frontend/src/`)
- `shared/` — Hạ tầng dùng chung không phụ thuộc domain:
  - `api/client.ts`: Typed HTTP wrapper `request<T>`.
  - `hooks/useLocalStorage.ts`: Hook đồng bộ state với `localStorage`.
  - `styles/tokens.css`, `styles/ui.css`: Design tokens (phẳng, nền đặc theo `apple.com`) và các UI primitives dùng chung.
- `features/` — Các module tính năng độc lập (mỗi module tự đóng gói `types.ts`, `api.ts`, `hooks/`, `components/`, `*.css`, `index.ts`):
  - `features/layout/`: `Sidebar`, `StatsGrid`, `SettingsModal`, `useSettings`, `layout.css`.
  - `features/workspace/`: `TranslateWorkspace`, `SourcePanel`, `AnalyticPanel`, `useWorkspaceAnalysis`, `workspace.css`.
  - `features/idioms/`: `FlashcardDeck`, `LibraryView`, `CreateIdiomModal`, `useIdioms`, `idioms.css`.
  - `features/quiz/`: `QuizMode`, `fetchQuiz`, `quiz.css`.
  - `features/vocabulary/`: `VocabularyView`, `api.ts`, `vocabulary.css` — duyệt/tìm từ vựng kèm etymology & ví dụ.
- `App.tsx` & `index.css`: Composition root mỏng kết nối các feature modules.

---

## 3. CodeGraph Intelligence
- `.codegraph/.gitignore`: Đánh dấu dự án sử dụng CodeGraph (giữ `codegraph.db*` ở local).
- `.agents/rules/codegraph.md`: Hướng dẫn agent ưu tiên truy vấn đồ thị mã nguồn qua MCP tool `codegraph_explore` (hoặc CLI `codegraph explore`).
