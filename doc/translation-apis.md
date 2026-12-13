# Tài liệu Các API Bên Ngoài cho Việc Dịch (External Translation APIs)

Tài liệu này mô tả API dịch đang được sử dụng hiện tại trong **LangMan** và các phương án API bên ngoài có thể tích hợp/mở rộng trong tương lai.

---

## 1. API đang sử dụng hiện tại: MyMemory Translation API
- **Endpoint**: `GET https://api.mymemory.translated.net/get?q=<text>&langpair=en|vi`
- **Vị trí tích hợp**: `translateChunkMyMemory` trong [api.go](file:///home/thai/sources/lang-man/backend/internal/handlers/api.go#L676-L707)
- **Ưu điểm**:
  - Miễn phí, không cần API key để chạy ngay.
  - Hỗ trợ cặp ngôn ngữ `en|vi` ổn định.
- **Hạn chế**:
  - Giới hạn độ dài mỗi request (~500 ký tự) → Backend đang tự chia nhỏ văn bản thành các đoạn tối đa `420` ký tự rồi ghép lại.
  - Giới hạn quota theo IP miễn phí mỗi ngày (khoảng 5,000 ký tự/ngày nếu không có email/key; cao hơn nếu cấu hình tham số `de=<email>`).
  - Độ tự nhiên với thành ngữ (idiom) tiếng Anh Mỹ ở mức cơ bản.

---

## 2. Các API bên ngoài đề xuất cho mở rộng / Production

| API Provider | Hình thức & Chi phí | Chất lượng dịch Anh → Việt & Idiom | Ghi chú tích hợp |
| :--- | :--- | :--- | :--- |
| **Google Cloud Translation (v2/v3)** | Trả phí theo ký tự (có Free Tier $20/tháng đầu hoặc 500k ký tự/tháng) | Rất tốt, nhanh, hỗ trợ đoạn văn dài | Cần `GOOGLE_TRANSLATE_API_KEY` |
| **DeepL API** | Free Tier (500,000 ký tự/tháng) & Pro | Rất tự nhiên (cần kiểm tra hỗ trợ `VI` theo gói API hiện hành) | Cần `DEEPL_API_KEY` |
| **LLM Translation (Gemini API / OpenAI)** | Trả phí theo token (Gemini có Free Tier) | Xuất sắc nhất cho **idiom**, văn phong giao tiếp Anh-Mỹ và giải thích ngữ cảnh | Có thể trả về bản dịch + giải thích idiom trong 1 lần gọi |
| **LibreTranslate (Self-hosted / Public)** | Mã nguồn mở, tự host miễn phí hoặc thuê server | Khá (dùng Argos Translate), không phụ thuộc bên thứ ba | Phù hợp nếu muốn chạy hoàn toàn offline/private |

---

## 3. API tra cứu phiên âm (Phonetic Respelling & IPA)
*(Không dùng audio — chỉ phục vụ hiển thị Phonetic respelling và IPA)*

- **Free Dictionary API**: `GET https://api.dictionaryapi.dev/api/v2/entries/en/<word>`
  - **Vị trí tích hợp**: `fetchWordPhonetics` trong [api.go](file:///home/thai/sources/lang-man/backend/internal/handlers/api.go#L720-L760).
  - Trả về nhiều biến thể IPA (ưu tiên giọng Anh-Mỹ `-us`), sau đó backend chuyển đổi sang **Phonetic respelling** và cache vào bảng `word_phonetics` trong SQLite.

---

## 4. Kiến trúc mở rộng trong Backend Go
Trong [api.go](file:///home/thai/sources/lang-man/backend/internal/handlers/api.go), `API.translateFn` được tách thành function riêng (`func(ctx context.Context, text string) (string, error)`). Khi chuyển sang nhà cung cấp mới (ví dụ Google Cloud Translation hoặc Gemini API), chỉ cần:
1. Thêm biến môi trường cấu hình (ví dụ `TRANSLATE_PROVIDER`, `TRANSLATE_API_KEY`).
2. Viết adapter tương ứng và gán vào `api.translateFn` mà không làm thay đổi API contract `POST /api/translate` hay frontend.
