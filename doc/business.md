# Tài liệu Nghiệp vụ (Business Document) — LangMan

## 1. Mục tiêu sản phẩm
**LangMan** là ứng dụng web hỗ trợ người Việt học tiếng Anh Mỹ thông qua:
- Dịch nhanh nội dung tiếng Anh sang tiếng Việt theo ngữ cảnh.
- Học và ghi nhớ thành ngữ (American English Idioms) bằng Flashcards (lặp lại ngắt quãng SM-2), Quiz trắc nghiệm và Kho thành ngữ.

## 2. Đối tượng sử dụng
- Người học tiếng Anh Mỹ ở mọi trình độ (Beginner, Intermediate, Advanced) muốn đọc hiểu văn bản tiếng Anh và nắm vững thành ngữ giao tiếp/công sở.

## 3. Phạm vi tính năng (Scope)
1. **Dịch Anh → Việt (Homepage)**:
   - Giao diện 2 ô lớn song song: nhập/dán tiếng Anh bên trái, xem bản dịch tiếng Việt bên phải.
   - Taskbar thao tác nhanh (Sample, Copy, Clear, bật/tắt cách đọc từng từ).
   - Hiển thị **Phonetic respelling** và **IPA** ngay bên dưới từng từ tiếng Anh.
2. **Flashcards (SM-2)**:
   - Lật thẻ 2 mặt với nghĩa tiếng Việt, nghĩa tiếng Anh, nghĩa đen, ví dụ song ngữ và nguồn gốc thành ngữ.
   - Đánh giá mức độ nhớ (`Again`, `Hard`, `Good`, `Easy`) để tự động lên lịch ôn tập.
3. **Quiz Mode**:
   - Sinh câu hỏi trắc nghiệm 4 lựa chọn ngẫu nhiên theo chủ đề và cập nhật tiến độ vào database.
4. **Library**:
   - Tìm kiếm, lọc thành ngữ theo chủ đề, độ khó, trạng thái, yêu thích và thêm thành ngữ mới.
5. **Giao diện**:
   - Tuân thủ ngôn ngữ thiết kế Apple (Apple Design Language), hỗ trợ Light/Dark mode và sidebar thu gọn.

## 4. Ràng buộc & Giới hạn hệ thống (Out of Scope)
- **Không hỗ trợ âm thanh**: Hệ thống **không** cung cấp tính năng phát âm thanh (audio/TTS/voice playback) cho văn bản, từ vựng hay thành ngữ.
- **Chuẩn hiển thị cách đọc**: Hệ thống **chỉ** hỗ trợ cách đọc bằng **Phonetic respelling** và **IPA** (không dùng audio), trong đó **Phonetic respelling** là hình thức ưu tiên quan trọng nhất (luôn ưu tiên tìm kiếm và hỗ trợ hiển thị **nhiều cách đọc Phonetic respelling** cho 1 từ nếu từ có nhiều biến thể phát âm; IPA là tùy chọn bổ sung).
