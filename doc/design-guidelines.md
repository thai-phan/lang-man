# Hướng dẫn Thiết kế UI (UI Design Language) — LangMan

> Các giá trị CSS là bản mô phỏng cho web, lấy cảm hứng từ `apple.com`, không phải thông số chính thức của Apple.

## 1. Triết lý
- **Nội dung là chính**: Giao diện lùi lại, để chữ và nội dung học tập nổi bật.
- **Phân tầng rõ**: Lớp nội dung nằm dưới và đặc (`--bg` / `--bg-alt`). Lớp điều khiển (sidebar, taskbar, modal, nút) nằm trên, nền đặc và có viền mảnh (`1px solid var(--line)`).
- **Tiết chế**: Mỗi màn hình có một thông điệp và một hành động chính; ưu tiên không gian rộng cho nội dung.
- **Quen thuộc và dễ tiếp cận**: Hành vi dễ đoán, tương phản chữ tối thiểu `4.5:1`, viền `:focus-visible` rõ ràng, dùng được bằng bàn phím.

## 2. Design Tokens
```css
:root {
  color-scheme: light dark;
  --bg: #ffffff;
  --bg-alt: #f5f5f7;
  --text: #1d1d1f;
  --text-2: #6e6e73;
  --accent: #0071e3;
  --link: #0066cc;
  --line: rgba(0,0,0,.1);

  --font: -apple-system, BlinkMacSystemFont, "Inter", "Segoe UI", Roboto, sans-serif;
  --hero: clamp(2.5rem, 7vw, 5rem);
  --h2: clamp(2rem, 4.5vw, 3rem);
  --h3: 1.5rem;
  --body: 1.0625rem;
  --small: .875rem;

  --s1: 8px; --s2: 16px; --s3: 24px; --s4: 48px; --s5: 96px;
  --r-card: 24px;
  --r-control: 980px;
  --ease: cubic-bezier(.25,.1,.25,1);
}
```
- **Dark Mode**: `--bg: #000000`, `--bg-alt: #1c1c1e`, `--text: #f5f5f7`, `--text-2: #a1a1a6`, `--link: #2997ff`, `--line: rgba(255,255,255,.14)`.
- **Mặc định**: Light theme, chuyển đổi qua **Settings Modal** và lưu trong `localStorage`.

## 3. Bố cục & Thành phần (Layout & Components)
- **Left Sidebar (`App / Sidebar`)**: Nhỏ gọn (`184px`, thu gọn `56px`, padding `8px 6px`), nền đặc `--bg-alt`, viền phải `1px solid var(--line)`. Chứa logo phẳng (`logo.svg` đơn sắc `#0071E3`), menu điều hướng (`Translate`, `Flashcards`, `Quiz`, `Library`) và nút **Settings**.
- **Translate Workspace (Homepage)**: Không hiển thị `StatsGrid`. Gồm 2 ô lớn song song (`English (US)` và `Tiếng Việt`) giãn hết không gian, đi kèm **Taskbar bên phải** (`TranslateTaskbar`, `196px`) với các nút `Sample`, `Cách đọc từng từ`, `Copy`, `Clear` và trạng thái dịch.
- **Settings Modal (`SettingsModal`)**: Quản lý bật/tắt **Auto-translate** (lưu `localStorage`) và chuyển đổi **Theme** (`Light` / `Dark`).
- **Component Tags**: Nhãn tên component đặt ở góc của từng component (`component-corner-tag` / `sidebar-corner-tag`).
- **Nút chính**: Hình viên thuốc (`--r-control`), nền `--accent`, chữ trắng.
- **Thẻ**: Bo `--r-card`, nền đặc, không đổ bóng đậm.
- **Biểu tượng**: Nét đơn giản, đồng đều (`lucide-react` và SVG phẳng `#0071E3`).

## 4. Chữ & Chuyển động
- **Tiêu đề lớn**: Đậm `600–700`, `line-height: 1.15` (thoáng cho dấu tiếng Việt), `letter-spacing: -0.015em`.
- **Nội dung**: Đậm `400`, `line-height: 1.5–1.55`, mỗi dòng tối đa `70ch`.
- **Chuyển động**: Thời lượng `200–450ms` dùng `--ease`; hover thẻ `scale(1.02)`; tắt toàn bộ chuyển động khi bật `prefers-reduced-motion: reduce`.

## 5. Không được làm
- **Không** dùng Liquid Glass hay glassmorphism (không `backdrop-filter`, không nền trong mờ, không viền bắt sáng).
- **Không** dùng gradient sặc sỡ, bóng đậm, viền dày, hay quá một màu nhấn (`--accent: #0071e3`).
- **Không** nhồi nhiều nút và chữ vào một màn hình.
- **Không** tự nhúng file phông SF Pro hay dùng SF Symbols; chỉ gọi phông hệ thống như trong token.
- **Không** hỗ trợ âm thanh (chỉ dùng **Phonetic respelling** và **IPA**).
