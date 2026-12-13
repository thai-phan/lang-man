# Hướng dẫn Thiết kế (Design Guidelines) — LangMan

> Các giá trị CSS là bản mô phỏng cho web, lấy cảm hứng từ `apple.com`, không phải thông số chính thức của Apple.

## 1. Triết lý
- **Nội dung là chính**: Giao diện lùi lại, để chữ và nội dung học tập nổi bật.
- **Phân tầng rõ**: Lớp nội dung nằm dưới và đặc (`--bg` / `--bg-alt`). Lớp điều khiển nằm trên, nền đặc và có viền mảnh (`1px solid var(--line)`).
- **Tiết chế**: Mỗi màn hình có một thông điệp và một hành động chính.
- **Quen thuộc và dễ tiếp cận**: Hành vi dễ đoán, tương phản chữ tối thiểu 4.5:1, viền focus rõ ràng, dùng được bằng bàn phím.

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

## 3. Chữ & Thành phần
- **Tiêu đề lớn**: đậm `600–700`, `line-height: 1.1–1.2`, `letter-spacing: -0.015em`.
- **Nội dung**: đậm `400`, `line-height: 1.5`, mỗi dòng tối đa ~70 ký tự.
- **Nút chính**: hình viên thuốc (`--r-control`), nền `--accent`, chữ trắng, `padding: 12px 22px`, cao tối thiểu `44px`.
- **Thẻ**: bo `--r-card`, nền đặc, gần như không đổ bóng.
- **Chuyển động**: `200–600ms` dùng `--ease`, tắt khi `prefers-reduced-motion: reduce`.

## 4. Không được làm
- **Không** dùng Liquid Glass hay glassmorphism (không `backdrop-filter`, không nền trong mờ, không viền bắt sáng).
- **Không** dùng gradient sặc sỡ, bóng đậm, viền dày, hay quá một màu nhấn.
- **Không** nhồi nhiều nút và chữ vào một màn hình.
- **Không** tự nhúng file phông SF Pro hay dùng SF Symbols.
