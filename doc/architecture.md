# Kiến trúc dự án LangMan

## Tổng quan
**LangMan** là ứng dụng học thành ngữ (idiom) tiếng Anh Mỹ sử dụng:
- **Frontend**: React + TypeScript + Vite (`frontend/`), dev server chạy trên port `3000`, hỗ trợ chuyển đổi giao diện Sáng / Tối (`Light` / `Dark`).
- **Backend**: Go (`backend/`), HTTP server (`net/http`) chạy trên port `8080`.
- **Database**: SQLite (`backend/data/idioms.db`) thông qua driver pure-Go `modernc.org/sqlite`.

## Cấu trúc thư mục
- `backend/cmd/server/main.go`: Entrypoint khởi tạo DB, đăng ký API routes, CORS middleware và phục vụ static build (`frontend/dist`).
- `backend/internal/db/db.go`: Kết nối SQLite, chạy migration bảng `idioms` & `user_progress`, và seed sẵn 30 thành ngữ tiếng Anh Mỹ.
- `backend/internal/handlers/api.go`: Xử lý REST API và thuật toán lặp lại ngắt quãng (SM-2).
- `backend/internal/models/idiom.go`: Định nghĩa các struct dữ liệu.
- `frontend/src/App.tsx`: Shell chính, quản lý tab (`Flashcards`, `Quiz`, `Library`) và theme (`dark` / `light`).
- `frontend/src/components/`: `FlashcardDeck.tsx`, `QuizMode.tsx`, `LibraryView.tsx`.

## API Endpoints chính
- `GET /api/health` — Kiểm tra kết nối database.
- `GET /api/stats` — Thống kê tổng số thành ngữ, đã thuộc (`mastered`), đang học (`learning`), đến hạn ôn (`due`), độ chính xác.
- `GET /api/idioms` — Lấy danh sách thành ngữ (hỗ trợ lọc `category`, `difficulty`, `status`, `favorite`, `due`, `q`).
- `POST /api/idioms` — Thêm thành ngữ mới.
- `POST /api/idioms/{id}/favorite` — Bật/tắt yêu thích.
- `POST /api/idioms/{id}/review` — Ghi nhận kết quả ôn tập (`again`, `hard`, `good`, `easy`) theo SM-2.
- `GET /api/quiz` — Sinh câu hỏi trắc nghiệm 4 lựa chọn (`count`, `category`).
