# Tính năng Dịch Anh → Việt & Học Idiom (Homepage)

## Mục tiêu
Biến trang chủ (`Translate` / Trang chủ) thành không gian học tiếng Anh từ tiếng Việt trực quan:
- **2 ô lớn song song**:
  - **Bên trái (English)**: Dán hoặc nhập đoạn văn/câu tiếng Anh, có nút nghe phát âm Anh-Mỹ (`en-US`), nút dán mẫu nhanh, nút xóa và đếm ký tự/từ.
  - **Bên phải (Tiếng Việt)**: Tự động dịch sang tiếng Việt (debounce 500ms khi gõ/dán hoặc bấm nút Dịch), có nút sao chép bản dịch.
- **Nhận diện thành ngữ (Idiom Detection)**: Tự động đối chiếu đoạn tiếng Anh với kho thành ngữ trong SQLite để hiển thị các idiom xuất hiện trong văn bản kèm nghĩa tiếng Việt và nghĩa đen.

## Backend API
- `POST /api/translate`
  - Request: `{ "text": "..." }`
  - Response: `{ "source_text": "...", "translated_text": "...", "detected_idioms": [...] }`
  - Tự động chia nhỏ đoạn văn dài theo câu/đoạn để gọi dịch ổn định qua MyMemory API (`en|vi`).
