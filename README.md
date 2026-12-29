<div align="center">

# Bấm Đỡ (v2.0)

### Stream Deck 0 Đồng cho Windows + Điện thoại / Tablet

*Muốn có Elgato Stream Deck 4 triệu nhưng ví không cho phép — cay cú quá bật **Antigravity** vibe-code luôn một con app về **bấm đỡ**.*

[![Platform](https://img.shields.io/badge/Windows-10%20%2F%2011%20(64--bit)-3b82f6?style=flat-square)](https://github.com/huythuanmkt/BamDo/releases)
[![Budget](https://img.shields.io/badge/Ngân%20sách-0%20đồng-10b981?style=flat-square)](#so-sánh-nhanh-không-dìm-hàng-ai-cả)
[![Stack](https://img.shields.io/badge/Go%20Single%20Binary-WebView2%20%2B%20PWA-6366f1?style=flat-square)](#tự-build-từ-mã-nguồn)
[![Languages](https://img.shields.io/badge/Language-Tiếng%20Việt%20%7C%20English-8b5cf6?style=flat-square)](#tính-năng-nổi-bật)

> **English TL;DR:** *Bấm Đỡ* ("Tap-Along / Makeshift Tapper") is a zero-budget, single-binary Windows Stream Deck alternative built in Go + WebView2 + Mobile PWA — born out of pure petty determination to not pay $150 for hardware buttons. Turn any old phone or tablet into a 1:1 Stream Deck with live PC telemetry, 32 native Win32/OBS/Smart-Home/AI actions, 7 ready-made workflow profiles, system-tray quick profile switching, and full Vietnamese / English UI.

</div>

---

## Câu chuyện ra đời

Mọi chuyện bắt đầu rất đơn giản:
1. Lướt Shopee thấy chiếc **Elgato Stream Deck** đẹp mê hồn → xem giá xong nhẹ nhàng đóng tab.
2. Nhìn sang chiếc điện thoại cũ nằm chỏng chơ trên bàn.
3. Cay cú quá mở **Antigravity** lên *vibe-code* nguyên một con Stream Deck chạy native trên Windows, nhồi nhét đủ đồ chơi từ cắt video Premiere, OBS, Smart Home cho đến AI dịch nhanh — và đặt tên cực kỳ khiêm tốn: **Bấm Đỡ**.

> Kết quả: mang tiếng *"bấm đỡ"*, nhưng bấm riết rồi... đỡ luôn tiền mua hàng thật.

---

## So sánh nhanh *(không dìm hàng ai cả)*

| Tiêu chí | Stream Deck hàng hiệu (~4.000.000₫) | **Bấm Đỡ** (0₫) |
| :--- | :--- | :--- |
| **Chi phí đầu tư** | Bay nửa tháng tiền cà phê | **0 đồng** + chiếc điện thoại đang có sẵn |
| **Kết nối** | Dây USB loằng ngoằng trên bàn | Quét **QR / mã 6 số** qua Wi-Fi hoặc Tailscale |
| **Màn hình thông số PC** | Phải tự cài plugin từng ô | **Trang 1 cố định**: Đồng hồ, Thời tiết, Pomodoro, CPU/RAM/GPU/Nhiệt độ, Internet, Media Play |
| **Số nút & kích thước** | Cố định theo phần cứng đã mua | Tùy biến lưới `4×3`, `5×3`, `6×4`, `8×4`, `8×5` + nút to `2×1`, `2×2` + Thanh kéo cảm ứng |
| **Giao diện chỉnh nút** | Chuẩn Elgato 3 vùng | **Chuẩn Elgato 3 vùng** — 155 icon đơn sắc + ảnh nền tràn nút + **không phải lăn chuột** |
| **Mức độ tự hào** | "Mới mua đồ mới nè" | *"App này tao tự vibe-code đó, mày dùng thử không?"* |

---

## Hình ảnh thực tế của **Bấm Đỡ**

### 1. Trang 1 cố định · Tổng quan (PC & Điện thoại)
Mở điện thoại lên là thấy ngay bảng đồng hồ, thời tiết theo vị trí, bộ đếm Pomodoro, vòng đo **CPU / RAM / GPU / Nhiệt độ**, tốc độ mạng, nút Mic và trình điều khiển **Media Play** thời gian thực. Vuốt sang trái là qua ngay bảng nút điều khiển!

![Bấm Đỡ Studio — Trang 1 Tổng quan](docs/screenshots/studio-overview.png)

### 2. Bấm Đỡ Studio — Bố cục 3 vùng chuẩn Elgato
- **Giữa:** Bàn phím nút vuông 1:1 kéo-thả trực quan.
- **Cột phải:** 32 tính năng đơn sắc gọn gàng + kho 155 icon vector & gói `.sdIconPack` + tải ảnh nền tràn nút.
- **Thanh dưới:** Chỉnh mọi thuộc tính trên 3 dòng ngang gọn gàng, **không cần lăn chuột**.
- Có nút **Ẩn thanh bên (`Ctrl+B`)** mở rộng tối đa không gian làm việc.

![Bấm Đỡ Studio — Trình chỉnh nút chuẩn Elgato](docs/screenshots/studio-editor.png)

### 3. Thư viện `+ Mẫu` công việc — Cài 1 chạm
Không cần ngồi nhớ từng phím tắt! Bấm **`+ Mẫu`** để cài ngay 7 bộ phím tắt thực chiến cho **Adobe Premiere Pro (2 trang — 30 nút)**, **CapCut PC**, **Photoshop**, **Figma**, **VS Code / Cursor**, **Trình duyệt & Văn phòng**, và **Họp Online & Livestream**.

![Bấm Đỡ Studio — Thư viện mẫu công việc](docs/screenshots/studio-templates.png)

### 4. Hiển thị trên Điện thoại / Tablet (1:1 Elgato Keycaps)
Nút tỷ lệ vuông 1:1 sắc nét, hỗ trợ **rung phản hồi (Android & iOS Taptic)**, vuốt chuyển trang mượt, chấm báo trang nhỏ gọn. Chuyển Profile cực nhanh bằng **chuột phải vào icon Bấm Đỡ ở khay hệ thống Windows** → tự động đồng bộ tức thì sang điện thoại!

![Bấm Đỡ — Xem trước trên thiết bị di động](docs/screenshots/phone-preview.png)

---

## Tính năng nổi bật

- **1 file `.exe` duy nhất (~14 MB, không cần cài Node/Python/Docker):** Biên dịch Go thuần (`CGO_ENABLED=0`), đóng gói sẵn font Google Sans, WebView2 Studio và PWA điện thoại.
- **32 tính năng điều khiển Win32 Native:**
  - **Phổ biến & Cửa sổ:** Phím tắt (`F1–F24`), Mở App, Mở Website (+ tự lấy Favicon), Gõ / Dán đoạn chữ, **Minimize App**, **Maximize App**, **Close App**, **Chuyển ứng dụng** (`Alt+Tab` hoặc Focus/Mở thẳng app cụ thể), **Chia màn hình / Đẩy sang màn hình phụ**, **Ghim cửa sổ luôn nổi (Always On Top)**, **Chuyển Tab nhanh**, **Desktop ảo**, Hệ thống PC (`Khóa máy`, `Chụp màn hình`, `Desktop`, `Sleep`, `Shutdown`).
  - **Âm thanh & Media:** Media Play/Pause/Chuyển bài, **Bật/Tắt Mic toàn cục (Live)**, **Âm lượng riêng từng ứng dụng** (Core Audio Mixer), **Đổi nhanh Loa ↔ Tai nghe 1 chạm**, **Soundboard** (`.mp3` / `.wav`), **Thanh kéo cảm ứng (Touch Slider)** chỉnh âm lượng / độ sáng mượt mà.
  - **Stream & Thông minh:** **OBS Studio WebSocket v5** (chuyển Scene, Live/REC, Replay Buffer, Mute nguồn âm), **Home Assistant**, **AI Quick Action** (bôi đen chữ trên PC → AI Gemini/OpenAI tự dịch, sửa chính tả, tóm tắt rồi dán lại), Chuỗi Macro nhiều bước, chạy Script (PowerShell/CMD/Python), Webhook/API.
- **Menu chuột phải khay hệ thống:** Chuyển nhanh giữa các Profile (`Premiere Pro`, `Photoshop`, `VS Code`, `Điều khiển chung`…) chỉ bằng 1 cú nhấp chuột, tự đồng bộ sang điện thoại.
- **Đa thiết bị (Multi-Deck) & An toàn nội bộ:** Ghép đôi bằng QR / mã 6 số, xác thực chữ ký Ed25519 (ghi nhớ thiết bị an toàn), khóa riêng Profile cho từng điện thoại/iPad nếu bạn dư nhiều máy cũ, chạy hoàn toàn trong mạng LAN / Tailscale không đi qua server trung gian.
- **Song ngữ đầy đủ Tiếng Việt / English:** Chuyển ngôn ngữ ngay trong **Cài đặt**, đổi tức thì cả PC Studio, menu khay hệ thống lẫn giao diện trên điện thoại.

---

## Dùng ngay trong 30 giây

1. Vào mục [**Releases**](https://github.com/huythuanmkt/BamDo/releases) tải file **`BamDo-v2.0.0-windows-amd64-portable.zip`**.
2. Giải nén và chạy **`BamDo.exe`** (Windows 10/11 64-bit, yêu cầu WebView2 có sẵn trên Windows).
3. Vào tab **Kết nối thiết bị** → mở camera điện thoại/iPad **quét mã QR** (cùng Wi-Fi hoặc Tailscale).
4. Trên điện thoại có thể chọn **"Thêm vào màn hình chính" (Add to Home Screen)** để dùng toàn màn hình như app xịn.
5. Vào tab **Điều khiển** → bấm **`+ Mẫu`** nếu muốn cài sẵn bộ phím Premiere Pro, CapCut, Photoshop, VS Code… rồi **bấm đỡ thôi!**

---

## Tự build từ mã nguồn

Yêu cầu: Windows 10/11 + [Go 1.22+](https://go.dev/) (và Node.js 20+ nếu muốn chạy UI unit tests).

```powershell
# Chạy toàn bộ test (14 Go packages + 14 Node UI tests)
go test ./...
node --test internal/server/web/deck.test.mjs cmd/deckhop/studio/studio.test.mjs

# Build file BamDo.exe duy nhất
.\scripts\build.ps1

# Hoặc đóng gói luôn file portable .zip (và bộ cài Inno Setup nếu có iscc.exe)
.\scripts\build-release.ps1
```

---

## Ghi công & Cảm hứng

- Kiến trúc Go single-binary + PWA + giao diện dashboard Trang 1 lấy cảm hứng từ [**StatHop**](https://github.com/qthanhfc/StatHop).
- Bộ icon vector tích hợp sẵn từ [**Lucide Icons**](https://lucide.dev/) (ISC) và [**Simple Icons**](https://simpleicons.org/) (CC0).
- Đồng phạm *vibe-code*: **Google Antigravity**.

---

<div align="center">
<sub>Nếu thấy hay và giúp bạn tiết kiệm được 4 triệu, cho repo xin 1 ⭐ cho đỡ cay nhé!</sub>
</div>
