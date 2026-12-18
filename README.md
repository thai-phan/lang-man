# LangMan — American English Idioms

Ứng dụng học thành ngữ (idiom) tiếng Anh Mỹ với **React + TypeScript** (frontend), **Go** (backend), và **SQLite** (database).

## Tính năng chính
- **Flashcards (Spaced Repetition SM-2)**: Thẻ lật 3D kèm nghĩa tiếng Việt, nghĩa tiếng Anh, nghĩa đen, ví dụ song ngữ, nguồn gốc thành ngữ và phát âm giọng Anh Mỹ (`en-US` Web Speech API).
- **Quiz Mode**: Trắc nghiệm 4 lựa chọn ngẫu nhiên theo chủ đề, tự động cập nhật tiến độ ôn tập vào SQLite.
- **Library**: Tìm kiếm, lọc theo chủ đề / độ khó / trạng thái (`new`, `learning`, `mastered`) / yêu thích, và thêm thành ngữ mới.

## Chạy dự án (Development)

### 1. Chạy Backend (Go + SQLite)
```bash
cd backend
go run ./cmd/server
```
Backend chạy tại `http://localhost:8080` và tự động tạo SQLite database tại `backend/data/langman.db` kèm 30 thành ngữ tiếng Anh Mỹ phổ biến.

### 2. Chạy Frontend (React + TypeScript + Vite)
```bash
cd frontend
npm install
npm run dev
```
Frontend chạy tại `http://localhost:3000` (đã cấu hình proxy `/api` sang `http://localhost:8080`).

## Chạy Production Build (1 server duy nhất)
```bash
cd frontend && npm run build
cd ../backend && go run ./cmd/server
```
Truy cập trực tiếp `http://localhost:8080`.
