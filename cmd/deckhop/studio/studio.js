"use strict";

// --- Pure Grid Logic (exported for Node.js tests) ---

function canPlaceTile(tiles, cols, rows, col, row, colSpan, rowSpan, ignoreTileId) {
  if (col < 0 || row < 0 || colSpan < 1 || rowSpan < 1 || col + colSpan > cols || row + rowSpan > rows) {
    return false;
  }
  for (const t of tiles) {
    if (t.id === ignoreTileId) continue;
    const tcs = t.colSpan || 1;
    const trs = t.rowSpan || 1;
    const overlapX = col < t.col + tcs && col + colSpan > t.col;
    const overlapY = row < t.row + trs && row + rowSpan > t.row;
    if (overlapX && overlapY) return false;
  }
  return true;
}

function moveOrSwapTile(tiles, cols, rows, tileId, targetCol, targetRow) {
  const list = tiles.map((t) => ({ ...t }));
  const src = list.find((t) => t.id === tileId);
  if (!src) return { ok: false, tiles };
  const cs = src.colSpan || 1;
  const rs = src.rowSpan || 1;

  if (canPlaceTile(list, cols, rows, targetCol, targetRow, cs, rs, src.id)) {
    src.col = targetCol;
    src.row = targetRow;
    return { ok: true, tiles: list };
  }

  const dst = list.find((t) =>
    t.id !== src.id &&
    targetCol >= t.col && targetCol < t.col + (t.colSpan || 1) &&
    targetRow >= t.row && targetRow < t.row + (t.rowSpan || 1)
  );
  if (!dst) return { ok: false, tiles };

  const oldSrcCol = src.col, oldSrcRow = src.row;
  const oldDstCol = dst.col, oldDstRow = dst.row;
  const others = list.filter((t) => t.id !== src.id && t.id !== dst.id);

  const srcFits = canPlaceTile(others, cols, rows, oldDstCol, oldDstRow, cs, rs, "");
  const dstFits = canPlaceTile(others, cols, rows, oldSrcCol, oldSrcRow, dst.colSpan || 1, dst.rowSpan || 1, "");
  const noSelfOverlap =
    oldDstCol + cs <= oldSrcCol || oldSrcCol + (dst.colSpan || 1) <= oldDstCol ||
    oldDstRow + rs <= oldSrcRow || oldSrcRow + (dst.rowSpan || 1) <= oldDstRow;

  if (srcFits && dstFits && noSelfOverlap) {
    src.col = oldDstCol; src.row = oldDstRow;
    dst.col = oldSrcCol; dst.row = oldSrcRow;
    return { ok: true, tiles: list };
  }
  return { ok: false, tiles };
}

function formatRecordedHotkey(ev) {
  const mods = [];
  if (ev.ctrlKey) mods.push("Ctrl");
  if (ev.altKey) mods.push("Alt");
  if (ev.shiftKey) mods.push("Shift");
  if (ev.metaKey) mods.push("Win");

  const ignore = new Set(["Control", "Alt", "Shift", "Meta"]);
  if (ignore.has(ev.key)) return "";

  const keyMap = {
    " ": "Space",
    "Escape": "Esc",
    "ArrowUp": "Up",
    "ArrowDown": "Down",
    "ArrowLeft": "Left",
    "ArrowRight": "Right",
    "Enter": "Enter",
    "Backspace": "Backspace",
    "Delete": "Delete",
    "Tab": "Tab",
    "Home": "Home",
    "End": "End",
    "PageUp": "PageUp",
    "PageDown": "PageDown",
    "Insert": "Insert",
  };
  let key = keyMap[ev.key] || (ev.key.length === 1 ? ev.key.toUpperCase() : ev.key);
  if (/^F([1-9]|1[0-9]|2[0-4])$/i.test(key)) key = key.toUpperCase();
  return [...mods, key].join("+");
}

function renameProfileInDeck(deck, profileId, rawName) {
  const name = String(rawName || "").trim().slice(0, 40);
  if (!deck || !Array.isArray(deck.profiles) || !name) return { ok: false, name: "" };
  const prof = deck.profiles.find((p) => p.id === profileId);
  if (!prof) return { ok: false, name: "" };
  prof.name = name;
  return { ok: true, name };
}

function findFirstEmptySlot(tiles, cols, rows, colSpan = 1, rowSpan = 1) {
  for (let r = 0; r < rows; r++) {
    for (let c = 0; c < cols; c++) {
      if (canPlaceTile(tiles, cols, rows, c, r, colSpan, rowSpan, "")) {
        return { col: c, row: r };
      }
    }
  }
  return null;
}

if (typeof module !== "undefined" && module.exports) {
  module.exports = { canPlaceTile, moveOrSwapTile, formatRecordedHotkey, renameProfileInDeck, findFirstEmptySlot };
}

if (typeof window !== "undefined" && typeof document !== "undefined") {
  (() => {
    const $ = (sel) => document.querySelector(sel);
    const NONCE = document.documentElement.dataset.nonce || "";

    const COLORS = [
      ["slate", "#262e40"], ["obsidian", "#181c26"], ["blue", "#2563eb"], ["indigo", "#4f46e5"], ["violet", "#7c3aed"],
      ["emerald", "#059669"], ["teal", "#0d9488"], ["amber", "#d97706"], ["rose", "#e11d48"], ["crimson", "#dc2626"],
    ];

    const DEVICE_PRESETS = {
      "phone-land":  { w: 780, h: 360, portrait: false },
      "phone-port":  { w: 380, h: 660, portrait: true },
      "tablet-land": { w: 880, h: 540, portrait: false },
      "wide":        { w: 960, h: 430, portrait: false },
    };

    const I18N = {
      vi: {
        brandSub: "Stream Deck 0đ",
        navBoard: "Tổng quan", navDeck: "Điều khiển", navDevices: "Kết nối thiết bị", navSettings: "Cài đặt",
        pcSystem: "Hệ thống PC", weatherLbl: "Thời tiết",
        hideSidebarTitle: "Ẩn thanh bên (Ctrl+B)", showSidebarTitle: "Hiện thanh bên (Ctrl+B)",
        boardTitle: "Trang 1 cố định · Tổng quan",
        boardSub: "Hiển thị mặc định trên điện thoại/tablet. Vuốt sang trái để mở bảng nút điều khiển.",
        btnPreviewDevice: "Xem trước thiết bị", btnChangeWeather: "Đổi vị trí thời tiết", btnOpenDeck: "Mở bảng điều khiển",
        btnEdit: "Sửa", renameProfileTitle: "Đổi tên Profile", btnAddProfile: "+ Profile",
        btnTemplates: "+ Mẫu", templatesBtnTitle: "Thêm bộ phím tắt sẵn theo công việc (Premiere, CapCut, Photoshop, VS Code…)",
        btnDelete: "Xóa", gridStd: "5 × 3 (Chuẩn)", btnPreview: "Xem trước", btnReset: "Mặc định",
        btnBack: "Quay lại", folderLbl: "Thư mục:", addPage: "+ Trang",
        inspEmptyHint: "Kéo một tính năng từ cột bên phải thả vào phím, hoặc bấm vào bất kỳ nút nào trên bàn phím để chỉnh sửa.",
        inspPreviewTitle: "Bấm để mở kho Icon & Ảnh bên phải", inspUploadBgTitle: "Chọn ảnh làm hình nền tràn nút",
        inspOpenIconsTitle: "Mở kho icon bên phải", btnPhoto: "Ảnh",
        railTabActions: "Tính năng", railTabIcons: "Icon & Ảnh",
        searchActionsPh: "Tìm tính năng…", searchIconsPh: "Tìm trong 155 icon…",
        btnUploadBg: "Tải ảnh nền", btnImportPack: "Nhập Pack", btnImportPackFull: "Nhập .sdIconPack / .zip",
        pairHeading: "Ghép đôi điện thoại / máy tính bảng",
        pairDesc: "Mở camera quét mã QR, hoặc nhập địa chỉ cùng mã 6 số vào trình duyệt trên thiết bị cùng mạng Wi-Fi / Tailscale.",
        accessFull: "Toàn quyền", accessView: "Chỉ xem", btnNewCode: "Tạo mã mới",
        browserAddrLbl: "Địa chỉ trình duyệt:", pairCodeLbl: "Mã ghép đôi 6 số (hiệu lực 2 phút):",
        pairedDevicesHeading: "Thiết bị đã ghép đôi", btnRevokeAll: "Thu hồi tất cả", revoke: "Ngắt",
        settingsTitle: "Cài đặt Bấm Đỡ",
        settingsSub: "Cấu hình chung, ngôn ngữ, thời tiết Trang 1, tích hợp OBS / Home Assistant / AI và đồng bộ thiết bị",
        btnSaveSettings: "Lưu cài đặt", cardGeneral: "Chung & Pomodoro",
        lblLanguage: "Ngôn ngữ giao diện", lblPort: "Cổng mạng (Port)",
        lblPomoWork: "Pomodoro · Tập trung (phút)", lblPomoBreak: "Pomodoro · Nghỉ ngắn (phút)",
        cardWidgets: "Widget Trang 1", wClock: "Đồng hồ", wWeather: "Thời tiết", wComputer: "Máy tính", wStatus: "Trạng thái V2",
        cardPhoneWin: "Điện thoại & Ứng dụng Windows",
        togAwake: "Giữ màn hình điện thoại luôn sáng", togHaptic: "Phản hồi rung nhẹ khi chạm nút",
        togConfirm: "Hỏi xác nhận lệnh nguy hiểm (Sleep / Shutdown)", togStartup: "Khởi động cùng Windows (chạy nền ở khay)",
        togTray: "Đóng cửa sổ sẽ thu nhỏ xuống khay hệ thống",
        cardWeather: "Thời tiết theo vị trí (Trang 1)", wxSearchPh: "Tìm thành phố (VD: Hà Nội, Đà Nẵng, TP HCM…)",
        btnSearch: "Tìm", btnAutoDetect: "Tự định vị", lblCityName: "Tên hiển thị vị trí",
        lblTempUnit: "Đơn vị nhiệt độ", unitC: "Độ C (°C)", unitF: "Độ F (°F)",
        lblLat: "Vĩ độ (Lat)", lblLon: "Kinh độ (Lon)",
        cardIntegrations: "Tích hợp mở rộng", lblObsConnect: "Kết nối OBS Studio WebSocket v5",
        lblObsPass: "Mật khẩu OBS", obsPassPh: "Để trống nếu không đặt",
        lblHaConnect: "Bật kết nối Home Assistant", lblAiProvider: "Nhà cung cấp AI",
        lblBaseUrl: "Base URL (Tùy chọn)", baseUrlPh: "Mặc định theo nhà cung cấp",
        cardVersionPacks: "Phiên bản & Gói tài nguyên", updRepoPh: "GitHub repo (VD: huythuanmkt/BamDo)",
        btnCheckUpdate: "Kiểm tra cập nhật",
        tplModalTitle: "Thư viện mẫu phím tắt theo công việc", tplModalChip: "Chuyển nhanh ở khay hệ thống",
        tplModalDesc: "Chọn bộ phím tắt cho phần mềm bạn sử dụng. Sau khi thêm, bạn có thể chuyển Profile nhanh bằng chuột phải vào biểu tượng Bấm Đỡ ở khay hệ thống hoặc ngay trong Studio.",
        btnClose: "Đóng", btnCancel: "Hủy", btnSave: "Lưu", btnInstallSelected: "Thêm mẫu đã chọn",
        profEditTitle: "Chỉnh sửa Profile", lblProfileName: "Tên Profile", profNamePh: "VD: Làm việc, Stream, Gaming…",
        pvModalTitle: "Xem trước trên thiết bị", pvPhoneLand: "Điện thoại ngang", pvPhonePort: "Điện thoại dọc",
        pvTabletLand: "Tablet ngang", pvWide: "Màn hình rộng",
        openFolder: "Mở thư mục này", recordHotkey: "Ghi phím…", recordingHotkey: "Đang nghe phím…",
        fetchFavicon: "Lấy Favicon",
      },
      en: {
        brandSub: "$0 Stream Deck",
        navBoard: "Overview", navDeck: "Controls", navDevices: "Devices", navSettings: "Settings",
        pcSystem: "PC System", weatherLbl: "Weather",
        hideSidebarTitle: "Hide sidebar (Ctrl+B)", showSidebarTitle: "Show sidebar (Ctrl+B)",
        boardTitle: "Fixed Page 1 · Overview",
        boardSub: "Shown by default on phone/tablet. Swipe left to open your control buttons.",
        btnPreviewDevice: "Device Preview", btnChangeWeather: "Weather Location", btnOpenDeck: "Open Deck Editor",
        btnEdit: "Edit", renameProfileTitle: "Rename Profile", btnAddProfile: "+ Profile",
        btnTemplates: "+ Templates", templatesBtnTitle: "Add ready-made workflow shortcut profiles (Premiere, CapCut, Photoshop, VS Code…)",
        btnDelete: "Delete", gridStd: "5 × 3 (Standard)", btnPreview: "Preview", btnReset: "Reset",
        btnBack: "Back", folderLbl: "Folder:", addPage: "+ Page",
        inspEmptyHint: "Drag an action from the right panel onto any key, or click an existing key to customize it.",
        inspPreviewTitle: "Click to open Icons & Photos on the right", inspUploadBgTitle: "Upload a full-bleed background photo for this key",
        inspOpenIconsTitle: "Open icon library on the right", btnPhoto: "Photo",
        railTabActions: "Actions", railTabIcons: "Icons & Photo",
        searchActionsPh: "Search actions…", searchIconsPh: "Search 155 icons…",
        btnUploadBg: "Upload Photo", btnImportPack: "Import Pack", btnImportPackFull: "Import .sdIconPack / .zip",
        pairHeading: "Pair Phone / Tablet",
        pairDesc: "Scan the QR code with your camera, or enter the address and 6-digit code in your browser on the same Wi-Fi / Tailscale network.",
        accessFull: "Full access", accessView: "View only", btnNewCode: "New code",
        browserAddrLbl: "Browser address:", pairCodeLbl: "6-digit pairing code (valid 2 min):",
        pairedDevicesHeading: "Paired Devices", btnRevokeAll: "Revoke all", revoke: "Revoke",
        settingsTitle: "Bấm Đỡ Settings",
        settingsSub: "General preferences, language, Page 1 weather, OBS / Home Assistant / AI integrations, and device sync",
        btnSaveSettings: "Save Settings", cardGeneral: "General & Pomodoro",
        lblLanguage: "Interface Language", lblPort: "Network Port",
        lblPomoWork: "Pomodoro · Focus (min)", lblPomoBreak: "Pomodoro · Short Break (min)",
        cardWidgets: "Page 1 Widgets", wClock: "Clock", wWeather: "Weather", wComputer: "Computer", wStatus: "V2 Status",
        cardPhoneWin: "Phone & Windows App",
        togAwake: "Keep phone screen awake", togHaptic: "Light haptic feedback on tap",
        togConfirm: "Confirm dangerous actions (Sleep / Shutdown)", togStartup: "Launch on Windows startup (in tray)",
        togTray: "Minimize to system tray when closing window",
        cardWeather: "Weather Location (Page 1)", wxSearchPh: "Search city (e.g. Hanoi, London, Tokyo…)",
        btnSearch: "Search", btnAutoDetect: "Auto-detect", lblCityName: "Location display name",
        lblTempUnit: "Temperature unit", unitC: "Celsius (°C)", unitF: "Fahrenheit (°F)",
        lblLat: "Latitude", lblLon: "Longitude",
        cardIntegrations: "Integrations", lblObsConnect: "Connect OBS Studio WebSocket v5",
        lblObsPass: "OBS Password", obsPassPh: "Leave blank if none",
        lblHaConnect: "Enable Home Assistant", lblAiProvider: "AI Provider",
        lblBaseUrl: "Base URL (Optional)", baseUrlPh: "Provider default",
        cardVersionPacks: "Version & Asset Packs", updRepoPh: "GitHub repo (e.g. huythuanmkt/BamDo)",
        btnCheckUpdate: "Check for Updates",
        tplModalTitle: "Workflow Shortcut Templates", tplModalChip: "Quick-switch in system tray",
        tplModalDesc: "Pick ready-made shortcut profiles for your apps. Right-click the Bấm Đỡ tray icon anytime to switch profiles instantly.",
        btnClose: "Close", btnCancel: "Cancel", btnSave: "Save", btnInstallSelected: "Add Selected",
        profEditTitle: "Edit Profile", lblProfileName: "Profile Name", profNamePh: "e.g. Work, Streaming, Gaming…",
        pvModalTitle: "Device Preview", pvPhoneLand: "Phone Landscape", pvPhonePort: "Phone Portrait",
        pvTabletLand: "Tablet Landscape", pvWide: "Wide Display",
        openFolder: "Open folder", recordHotkey: "Record…", recordingHotkey: "Press keys…",
        fetchFavicon: "Fetch Favicon",
      },
    };

    const ICON_CAT_EN = {
      all: "All", stream: "Stream", apps: "Apps & Dev", gaming: "Game & AI", smart: "Smart & Macro", system: "System",
    };

    // Authentic Elgato-style monochrome action catalog (bilingual VI / EN, zero colorful emojis)
    const ACTION_GROUPS = [
      {
        id: "common",
        label: "Phổ biến",
        labelEn: "Common",
        items: [
          { kind: "hotkey", icon: "command", color: "slate", name: "Phím tắt", nameEn: "Hotkey", desc: "Gửi tổ hợp phím như bấm trực tiếp trên bàn phím PC (VD: Ctrl+C, Alt+Tab, F13–F24).", descEn: "Send any keyboard shortcut directly to Windows (e.g. Ctrl+C, Alt+Tab, F13–F24)." },
          { kind: "app", icon: "rocket", color: "blue", name: "Mở ứng dụng", nameEn: "Open App", desc: "Mở nhanh phần mềm bất kỳ trên Windows bằng 1 chạm (VD: Chrome, VS Code, Spotify).", descEn: "Launch any Windows application with one tap (e.g. Chrome, VS Code, Spotify)." },
          { kind: "url", icon: "globe", color: "indigo", name: "Mở Website", nameEn: "Open Website", desc: "Mở thẳng trang web trên trình duyệt mặc định (VD: YouTube, Gmail, ChatGPT).", descEn: "Open a URL directly in your default browser (e.g. YouTube, Gmail, ChatGPT)." },
          { kind: "text", icon: "text", color: "slate", name: "Gõ / Dán chữ", nameEn: "Type / Paste Text", desc: "Tự động gõ hoặc dán sẵn đoạn văn bản, email, câu chào hoặc prompt hay dùng.", descEn: "Automatically type or paste reusable text snippets, emails, or prompts." },
          { kind: "minimize_app", icon: "minimize", color: "slate", name: "Minimize App", nameEn: "Minimize App", desc: "Thu nhỏ nhanh cửa sổ ứng dụng đang mở (hoặc một ứng dụng chỉ định) xuống khay tác vụ.", descEn: "Minimize the active window (or a specific app) to the Windows taskbar." },
          { kind: "maximize_app", icon: "maximize", color: "slate", name: "Maximize App", nameEn: "Maximize App", desc: "Phóng to toàn màn hình hoặc khôi phục lại kích thước cửa sổ ứng dụng.", descEn: "Maximize or restore the active window (or a specific app)." },
          { kind: "close_app", icon: "x-square", color: "rose", name: "Close App", nameEn: "Close App", desc: "Đóng nhanh cửa sổ ứng dụng đang mở (hoặc một ứng dụng chỉ định).", descEn: "Gracefully close the active window (or a specific app)." },
          { kind: "switch_app", icon: "arrow-left-right", color: "blue", name: "Chuyển ứng dụng", nameEn: "Switch App", desc: "Đảo nhanh giữa 2 app gần nhất (Alt+Tab) hoặc nhảy thẳng tới 1 app cụ thể (tự mở nếu chưa chạy).", descEn: "Toggle between your 2 latest apps (Alt+Tab) or focus/launch a specific app." },
          { kind: "snap_window", icon: "columns-2", color: "slate", name: "Chia / Đổi màn hình", nameEn: "Snap / Move Window", desc: "Ghim cửa sổ nửa trái/phải màn hình hoặc đẩy sang màn hình phụ bằng 1 chạm.", descEn: "Snap window left/right or send it to another monitor in one tap." },
          { kind: "pin_window", icon: "pin", color: "violet", name: "Ghim cửa sổ nổi", nameEn: "Pin Window On Top", desc: "Bật/tắt ghim cửa sổ luôn nổi đè trên các ứng dụng khác (Always On Top).", descEn: "Toggle Always-On-Top for the active window or a chosen app." },
          { kind: "switch_tab", icon: "panel-top", color: "indigo", name: "Chuyển Tab nhanh", nameEn: "Switch Tab", desc: "Mở tab mới, đóng tab, mở lại tab vừa đóng hoặc chuyển tab trước/sau (Chrome, VS Code, Explorer).", descEn: "New tab, close tab, reopen closed tab, or switch previous/next tab." },
          { kind: "virtual_desktop", icon: "layers", color: "slate", name: "Desktop ảo", nameEn: "Virtual Desktop", desc: "Trượt nhanh giữa các màn hình Desktop ảo trên Windows hoặc mở tổng quan cửa sổ.", descEn: "Switch Windows virtual desktops left/right or open Task View." },
          { kind: "system", icon: "monitor", color: "slate", name: "Hệ thống PC", nameEn: "PC System", desc: "Chụp màn hình, hiện Desktop, khóa máy, chế độ ngủ (Sleep) hoặc tắt máy.", descEn: "Screenshot, show Desktop, lock PC, Sleep, or Shutdown." },
        ],
      },
      {
        id: "audio",
        label: "Âm thanh & Media",
        labelEn: "Audio & Media",
        items: [
          { kind: "media", icon: "music", color: "blue", name: "Media & Loa", nameEn: "Media & Volume", desc: "Play/Pause nhạc, chuyển bài, tăng/giảm hoặc tắt tiếng âm lượng tổng.", descEn: "Play/Pause music, skip tracks, adjust or mute system volume." },
          { kind: "mic", icon: "mic", color: "emerald", name: "Bật / Tắt Mic", nameEn: "Mic Mute / Unmute", desc: "Bật hoặc tắt nhanh Micro toàn cục (tiện khi họp Zoom, Meet, Discord).", descEn: "Instantly mute or unmute your global microphone across all apps." },
          { kind: "slider", icon: "sliders", color: "blue", name: "Thanh kéo cảm ứng", nameEn: "Touch Slider", desc: "Kéo ngón tay trực tiếp trên nút điện thoại để chỉnh âm lượng hoặc độ sáng mượt mà.", descEn: "Slide your finger on the phone key to adjust volume or brightness smoothly." },
          { kind: "app_audio", icon: "volume-up", color: "teal", name: "Âm lượng từng App", nameEn: "Per-App Volume", desc: "Chỉnh riêng âm lượng hoặc tắt tiếng cho từng ứng dụng (Spotify, Discord, Chrome…).", descEn: "Control or mute volume individually for any running app." },
          { kind: "audio_device", icon: "headphones", color: "indigo", name: "Đổi Loa / Tai nghe", nameEn: "Switch Audio Output", desc: "Chuyển nhanh thiết bị phát âm thanh giữa Loa ngoài và Tai nghe bằng 1 chạm.", descEn: "Switch Windows audio output between Speakers and Headphones in one tap." },
          { kind: "soundboard", icon: "audio-lines", color: "violet", name: "Soundboard", nameEn: "Soundboard", desc: "Phát nhanh đoạn âm thanh ngắn (.mp3/.wav) khi họp hoặc livestream.", descEn: "Play short audio clips (.mp3/.wav) during meetings or streams." },
        ],
      },
      {
        id: "stream",
        label: "Stream & Thông minh",
        labelEn: "Streaming & Smart",
        items: [
          { kind: "obs", icon: "si-obs", color: "obsidian", name: "OBS Studio", nameEn: "OBS Studio", desc: "Chuyển Scene, bật/dừng Live & Record, lưu Highlight trực tiếp qua OBS WebSocket v5.", descEn: "Switch scenes, toggle Live/Record, and save Replay Buffer via OBS WebSocket v5." },
          { kind: "ha", icon: "home", color: "amber", name: "Smart Home", nameEn: "Smart Home", desc: "Bật/tắt đèn, quạt, công tắc thông minh kết nối qua Home Assistant.", descEn: "Toggle smart lights, fans, and switches via Home Assistant." },
          { kind: "ai_quick", icon: "sparkles", color: "violet", name: "AI Dịch / Tóm tắt", nameEn: "AI Quick Action", desc: "Bôi đen chữ trên PC rồi bấm nút: AI tự dịch, sửa chính tả hoặc tóm tắt rồi dán lại.", descEn: "Copy text on PC and tap: AI translates, fixes grammar, or summarizes and pastes back." },
          { kind: "macro", icon: "zap", color: "amber", name: "Chuỗi Macro", nameEn: "Multi-Action Macro", desc: "Chạy liên tiếp nhiều thao tác tự động chỉ bằng 1 lần chạm.", descEn: "Run a sequence of actions automatically with a single press." },
          { kind: "script", icon: "terminal", color: "obsidian", name: "Chạy Script", nameEn: "Run Script", desc: "Chạy lệnh PowerShell, CMD hoặc Python trên Windows.", descEn: "Execute PowerShell, CMD, or Python commands on Windows." },
          { kind: "webhook", icon: "webhook", color: "slate", name: "Webhook / API", nameEn: "Webhook / API", desc: "Gửi yêu cầu HTTP (POST/GET) đến server nội bộ hoặc thiết bị IoT.", descEn: "Send HTTP requests (POST/GET) to local services or IoT devices." },
        ],
      },
      {
        id: "nav",
        label: "Điều hướng & Tiện ích",
        labelEn: "Navigation & Utility",
        items: [
          { kind: "pomodoro", icon: "timer", color: "amber", name: "Pomodoro", nameEn: "Pomodoro Timer", desc: "Bắt đầu, tạm dừng hoặc đặt lại bộ đếm tập trung Pomodoro.", descEn: "Start, pause, reset, or skip Pomodoro focus sessions." },
          { kind: "folder", icon: "folder", color: "violet", name: "Thư mục nút", nameEn: "Folder", desc: "Gom nhiều nút vào thư mục con cho gọn (nhấp đúp trên bàn phím để mở bên trong).", descEn: "Group buttons inside a sub-folder (double-click on the grid to enter)." },
          { kind: "page", icon: "layers", color: "slate", name: "Chuyển trang", nameEn: "Switch Page", desc: "Nhảy nhanh tới Trang Tổng quan hoặc trang nút điều khiển khác.", descEn: "Jump directly to Overview or another deck page." },
          { kind: "profile", icon: "grid", color: "slate", name: "Đổi Profile", nameEn: "Switch Profile", desc: "Chuyển sang bộ phím khác (VD: Làm việc, Gaming, Stream).", descEn: "Switch to another profile (e.g. Work, Gaming, Stream)." },
          { kind: "weather", icon: "cloud-sun", color: "teal", name: "Cập nhật thời tiết", nameEn: "Refresh Weather", desc: "Làm mới ngay thông số nhiệt độ và thời tiết theo vị trí.", descEn: "Refresh current weather telemetry immediately." },
          { kind: "back", icon: "back", color: "slate", name: "Quay lại", nameEn: "Back", desc: "Quay ra ngoài khi đang ở bên trong một thư mục con.", descEn: "Return to the parent view from inside a folder." },
          { kind: "none", icon: "activity", color: "slate", name: "Chỉ hiển thị (Live)", nameEn: "Display Only (Live)", desc: "Không chạy lệnh khi bấm — dùng làm ô hiển thị số liệu PC, đồng hồ hoặc trang trí.", descEn: "No action on tap — use for live PC metrics, clock, or artwork tiles." },
        ],
      },
    ];

    const ACTION_INFO_MAP = {};
    for (const grp of ACTION_GROUPS) {
      for (const item of grp.items) ACTION_INFO_MAP[item.kind] = item;
    }

    const st = {
      page: "board",
      lang: "vi",
      appVersion: "2.0.0",
      hostName: "Bấm Đỡ PC",
      boardCtrl: null,
      deck: null,
      settings: null,
      telemetry: null,
      pairing: null,
      networks: [],
      activeNetwork: "",
      activeAddress: "",
      devices: [],
      soundClips: [],
      iconPacks: [],
      audioApps: [],
      audioDevices: [],
      runningApps: [],
      templates: [],
      templatesOpen: false,
      selectedTemplates: new Set(),
      profileId: "",
      lastServerActiveProfileId: "",
      pageIndex: 0,
      folderStack: [],
      selectedTileId: "",
      railTab: "actions", // "actions" | "icons"
      railActionQuery: "",
      collapsedGroups: { stream: true, nav: true },
      sidebarHidden: (() => { try { return localStorage.getItem("deckhop_sidebar_hidden") === "1"; } catch { return false; } })(),
      profileModalMode: "", // "rename" | "create"
      iconFilterCat: "all",
      iconFilterQuery: "",
      dragTileId: "",
      dragActionKind: "",
      wasDragging: false,
      recordingHotkey: false,
      pairAccess: "full",
      // Interactive Device Preview modal state
      previewOpen: false,
      previewDevice: "phone-land",
      previewView: "deck", // "board" or "deck"
      previewPageIndex: 0,
      previewFolderStack: [],
      previewBoardCtrl: null,
      iconDataUrls: {},
      iconPending: new Set(),
      packDataUrls: {},
      packPending: new Set(),
    };

    const t = (k) => (I18N[st.lang] || I18N.vi)[k] || I18N.en[k] || k;
    const L = (vi, en) => (st.lang === "en" ? en : vi);
    const actionName = (item) => (st.lang === "en" && item.nameEn ? item.nameEn : item.name);
    const actionDesc = (item) => (st.lang === "en" && item.descEn ? item.descEn : item.desc);
    const groupLabel = (grp) => (st.lang === "en" && grp.labelEn ? grp.labelEn : grp.label);

    function applyI18n() {
      document.documentElement.lang = st.lang;
      document.querySelectorAll("[data-i18n]").forEach((el) => {
        el.textContent = t(el.dataset.i18n);
      });
      document.querySelectorAll("[data-i18n-ph]").forEach((el) => {
        el.placeholder = t(el.dataset.i18nPh);
      });
      document.querySelectorAll("[data-i18n-title]").forEach((el) => {
        el.title = t(el.dataset.i18nTitle);
      });
    }

    let toastTimer = null;
    function showToast(msg) {
      const el = $("#status-toast");
      el.textContent = msg;
      el.classList.add("show");
      clearTimeout(toastTimer);
      toastTimer = setTimeout(() => el.classList.remove("show"), 2200);
    }

    function sendHost(action, payload = {}) {
      const msg = JSON.stringify({ nonce: NONCE, action, ...payload });
      if (window.chrome && window.chrome.webview) {
        window.chrome.webview.postMessage(msg);
      }
    }

    function uid(prefix) {
      return prefix + "_" + Math.random().toString(36).slice(2, 9);
    }

    function currentProfile() {
      if (!st.deck || !st.deck.profiles || !st.deck.profiles.length) return null;
      return st.deck.profiles.find((p) => p.id === st.profileId) || st.deck.profiles[0];
    }

    function currentContainer() {
      const prof = currentProfile();
      if (!prof) return null;
      if (st.folderStack.length > 0 && prof.folders) {
        const fid = st.folderStack[st.folderStack.length - 1];
        if (prof.folders[fid]) return { isFolder: true, id: fid, obj: prof.folders[fid], grid: prof.folders[fid].grid || prof.grid };
      }
      st.folderStack = [];
      const pages = prof.pages || [];
      st.pageIndex = Math.max(0, Math.min(st.pageIndex, Math.max(0, pages.length - 1)));
      return { isFolder: false, id: pages[st.pageIndex].id, obj: pages[st.pageIndex], grid: prof.grid };
    }

    function currentTile() {
      const c = currentContainer();
      if (!c) return null;
      return (c.obj.tiles || []).find((tile) => tile.id === st.selectedTileId) || null;
    }

    let saveDebounce = null;
    function commitDeck(immediate) {
      if (!st.deck) return;
      clearTimeout(saveDebounce);
      const fire = () => sendHost("save_deck", { deck: st.deck });
      if (immediate) fire();
      else saveDebounce = setTimeout(fire, 180);
    }

    function fmtMMSS(sec) {
      const s = Math.max(0, Math.floor(Number(sec) || 0));
      return String(Math.floor(s / 60)).padStart(2, "0") + ":" + String(s % 60).padStart(2, "0");
    }

    function fmtRate(bps) {
      const v = Math.max(0, Number(bps) || 0);
      if (v >= 1024 * 1024) return (v / (1024 * 1024)).toFixed(1) + " MB/s";
      if (v >= 1024) return Math.round(v / 1024) + " KB/s";
      return Math.round(v) + " B/s";
    }

    function fmtUptime(sec) {
      const s = Math.max(0, Math.floor(Number(sec) || 0));
      const d = Math.floor(s / 86400);
      const h = Math.floor((s % 86400) / 3600);
      const m = Math.floor((s % 3600) / 60);
      if (d > 0) return `${d}d ${h}h`;
      if (h > 0) return `${h}h ${m}m`;
      return `${m}m`;
    }

    function liveDisplayFor(kind) {
      const tel = st.telemetry;
      const now = new Date();
      if (kind === "clock") {
        return {
          val: now.toLocaleTimeString(st.lang === "vi" ? "vi-VN" : "en-US", { hour: "2-digit", minute: "2-digit", hour12: false }),
          sub: now.toLocaleDateString(st.lang === "vi" ? "vi-VN" : "en-US", { weekday: "short", day: "2-digit", month: "2-digit" }),
        };
      }
      if (!tel) return { val: "--", sub: "" };
      switch (kind) {
        case "cpu": return { val: tel.cpuOk ? `${Math.round(tel.cpu)}%` : "--%", sub: tel.cpuCores ? `${tel.cpuCores}T` : "" };
        case "ram": return { val: tel.ramTotalGb ? `${Math.round(tel.ramPercent)}%` : "--%", sub: tel.ramTotalGb ? `${tel.ramUsedGb}/${tel.ramTotalGb}G` : "" };
        case "gpu": {
          const g = tel.gpu || {};
          return { val: g.ok ? `${Math.round(g.usage)}%` : "--%", sub: g.tempOk ? `${g.tempC}°C` : (g.vramTotalGb ? `${g.vramUsedGb}/${g.vramTotalGb}G` : "") };
        }
        case "disk": return { val: tel.diskOk ? `${Math.round(tel.diskPercent)}%` : "--%", sub: tel.diskOk ? `${tel.diskFreeGb}G free` : "" };
        case "network": return { val: tel.netOk ? `↓ ${fmtRate(tel.netDownBps)}` : "--", sub: tel.netOk ? `↑ ${fmtRate(tel.netUpBps)}` : "" };
        case "uptime": return { val: tel.uptimeSec ? fmtUptime(tel.uptimeSec) : "--", sub: "" };
        case "weather": {
          const w = tel.weather || {};
          return { val: w.ok ? `${Math.round(w.temp)}°${w.unit || "C"}` : "--°", sub: w.ok ? `${st.lang === "vi" ? w.descVi : w.descEn} · ${w.city}` : (w.city || "") };
        }
        case "pomodoro": {
          const p = tel.pomodoro || {};
          return { val: fmtMMSS(p.remainingSec), sub: p.phase === "break" ? L("Nghỉ ngắn", "Break") : L("Tập trung", "Focus") };
        }
        case "mic": return { val: tel.micOk ? (tel.micMuted ? L("MIC TẮT", "MIC MUTED") : L("MIC BẬT", "MIC ON")) : "MIC", sub: "" };
        case "media": {
          const m = tel.media || {};
          return { val: m.title || L("Chưa phát", "Idle"), sub: tel.audioOk ? (tel.audioMuted ? "MUTE" : `${tel.volume}%`) : "" };
        }
        case "obs_stream": {
          const o = tel.obs || {};
          return { val: o.connected ? (o.streaming ? "LIVE" : "OFF") : "OBS--", sub: o.connected ? (o.streaming ? (o.streamTime || "Live") : (o.scene || "Ready")) : L("Chưa kết nối", "Disconnected") };
        }
        case "obs_record": {
          const o = tel.obs || {};
          return { val: o.connected ? (o.recording ? "REC" : "IDLE") : "OBS--", sub: o.connected ? (o.recordTime || "Ready") : L("Chưa kết nối", "Disconnected") };
        }
        case "obs_scene": {
          const o = tel.obs || {};
          return { val: o.connected ? (o.scene || "Scene") : "OBS--", sub: "OBS Scene" };
        }
        case "ha_entity": return { val: "HA", sub: tel.haOk ? "Online" : "Offline" };
        case "app_audio": return { val: "APP", sub: "Mixer" };
        default: return { val: "", sub: "" };
      }
    }

    function playAnim(el, cls) {
      if (!el || !cls) return;
      el.classList.remove("anim-slide-next", "anim-slide-prev", "anim-zoom-in", "anim-zoom-out");
      void el.offsetWidth;
      el.classList.add(cls);
    }

    // --- Navigation ---
    function switchPage(name) {
      st.page = name;
      document.querySelectorAll(".nav-btn").forEach((b) => b.classList.toggle("active", b.dataset.nav === name));
      document.querySelectorAll(".page").forEach((p) => { p.hidden = p.id !== "page-" + name; });
      if (name === "devices") renderDevices();
      if (name === "settings") renderSettings();
      if (name === "deck") renderEditor();
    }

    function renderAll() {
      st.lang = (st.settings && st.settings.language) || "vi";
      applyI18n();
      const onlineCount = st.devices.filter((d) => d.online).length;
      const badge = $("#online-badge");
      badge.textContent = String(onlineCount);
      badge.hidden = onlineCount === 0;

      ensureStudioBoard();
      updateFooterTelemetry();

      if (st.deck) {
        if (!st.profileId || !st.deck.profiles.some((p) => p.id === st.profileId)) {
          st.profileId = st.deck.activeProfileId || (st.deck.profiles[0] && st.deck.profiles[0].id) || "";
        }
        renderEditor();
        if (st.previewOpen) renderPreviewContent();
      }
      renderDevices();
      renderSettings();
    }

    function ensureStudioBoard() {
      if (st.boardCtrl || typeof StatHopBoard === "undefined") return;
      const host = $("#studio-board-host");
      if (!host) return;
      st.boardCtrl = StatHopBoard.mount(host, {
        onWeatherRefresh: () => sendHost("board_weather_refresh"),
        onPomodoro: (mode) => sendHost("board_pomodoro", { value: mode }),
        onMicToggle: () => sendHost("board_mic"),
        onMedia: (target) => sendHost("board_media", { value: target }),
      });
    }

    function updateFooterTelemetry() {
      const widgets = st.settings ? st.settings.boardWidgets : null;
      if (st.boardCtrl) {
        st.boardCtrl.update({ tel: st.telemetry, host: st.hostName, online: true, lang: st.lang, widgets });
      }
      if (st.previewOpen) {
        updatePreviewLive();
      }
      updateCanvasLiveValues();

      if (!st.telemetry) return;
      $("#foot-cpu").textContent = st.telemetry.cpuOk ? `${Math.round(st.telemetry.cpu)}%` : "--";
      $("#foot-ram").textContent = st.telemetry.ramTotalGb ? `${Math.round(st.telemetry.ramPercent)}%` : "--";
      const g = st.telemetry.gpu || {};
      $("#foot-gpu").textContent = g.ok ? `${Math.round(g.usage)}%${g.tempOk ? " · " + g.tempC + "°C" : ""}` : "--";
      const w = st.telemetry.weather || {};
      $("#foot-wx").textContent = w.ok ? `${Math.round(w.temp)}°${w.unit || "C"} · ${w.city || ""}` : (w.city || "--");
      $("#foot-mic").textContent = st.telemetry.micOk ? (st.telemetry.micMuted ? "MUTED" : "ON") : "--";
      const obsBadge = $("#set-obs-badge");
      if (obsBadge && st.telemetry.obs) {
        const o = st.telemetry.obs;
        obsBadge.textContent = o.connected
          ? L(`Đã kết nối (${o.scene || "OBS"})`, `Connected (${o.scene || "OBS"})`)
          : (o.enabled ? (o.error || L("Đang kết nối…", "Connecting…")) : L("Tắt", "Off"));
      }
    }

    function updateCanvasLiveValues() {
      document.querySelectorAll("#deck-canvas [data-ed-live]").forEach((el) => {
        const kind = el.dataset.edLive;
        const info = liveDisplayFor(kind);
        const valEl = el.querySelector(".ed-tile-live");
        const subEl = el.querySelector(".ed-tile-sub");
        if (valEl && info.val) valEl.textContent = info.val;
        if (subEl && info.sub) subEl.textContent = info.sub;
      });
    }

    function calcSquareCell(availW, availH, cols, rows, gap, pad, maxCell) {
      const w = Math.max(80, availW - pad);
      const h = Math.max(80, availH - pad);
      const byW = (w - (cols - 1) * gap) / cols;
      const byH = (h - (rows - 1) * gap) / rows;
      return Math.max(44, Math.min(maxCell || 128, Math.floor(Math.min(byW, byH))));
    }

    function fitEditorSquareGrid() {
      const wrap = document.querySelector(".deck-frame-wrap");
      const canvas = $("#deck-canvas");
      const container = currentContainer();
      if (!wrap || !canvas || !container) return;
      const cols = container.grid.cols || 5;
      const rows = container.grid.rows || 3;
      const gap = 11;
      const cell = calcSquareCell(wrap.clientWidth, wrap.clientHeight, cols, rows, gap, 68, 126);
      canvas.style.setProperty("--gap", gap + "px");
      canvas.style.setProperty("--cell", cell + "px");
    }

    function fitPreviewSquareGrid(cols, rows) {
      const screen = $("#pv-screen");
      const grid = $("#pv-grid");
      if (!screen || !grid) return;
      const gap = screen.clientWidth < 420 ? 7 : 9;
      const cell = calcSquareCell(screen.clientWidth, screen.clientHeight, cols, rows, gap, 32, 118);
      grid.style.setProperty("--gap", gap + "px");
      grid.style.setProperty("--cell", cell + "px");
    }

    // --- Full-Width Deck Editor ---
    function renderEditor() {
      const prof = currentProfile();
      const container = currentContainer();
      if (!prof || !container) return;

      const sel = $("#ed-profile");
      sel.innerHTML = st.deck.profiles.map((p) => `<option value="${escapeHtml(p.id)}"${p.id === prof.id ? " selected" : ""}>${escapeHtml(p.name)}</option>`).join("");
      $("#ed-grid-preset").value = `${container.grid.cols}x${container.grid.rows}`;

      const folderBar = $("#ed-folder-bar");
      const pageTabs = $("#ed-page-tabs");
      if (container.isFolder) {
        folderBar.hidden = false;
        pageTabs.hidden = true;
        $("#ed-folder-name").textContent = container.obj.name || container.id;
      } else {
        folderBar.hidden = true;
        pageTabs.hidden = false;
        pageTabs.innerHTML = prof.pages
          .map((pg, idx) => `<button type="button" class="page-tab${idx === st.pageIndex ? " active" : ""}" data-pg="${idx}">${escapeHtml(pg.name)}</button>`)
          .join("") + `<button type="button" class="page-tab" id="btn-add-page">${t("addPage")}</button>`;
        pageTabs.querySelectorAll("[data-pg]").forEach((btn) => {
          btn.addEventListener("click", () => {
            const nextIdx = Number(btn.dataset.pg);
            if (nextIdx === st.pageIndex) return;
            const cls = nextIdx > st.pageIndex ? "anim-slide-next" : "anim-slide-prev";
            st.pageIndex = nextIdx;
            st.selectedTileId = "";
            renderEditor();
            playAnim($("#deck-canvas"), cls);
          });
        });
        $("#btn-add-page").addEventListener("click", () => {
          prof.pages.push({ id: uid("pg"), name: `${L("Trang", "Page")} ${prof.pages.length + 1}`, tiles: [] });
          st.pageIndex = prof.pages.length - 1;
          st.selectedTileId = "";
          commitDeck(true);
          renderEditor();
          playAnim($("#deck-canvas"), "anim-slide-next");
        });
      }

      const canvas = $("#deck-canvas");
      const cols = container.grid.cols;
      const rows = container.grid.rows;
      canvas.style.setProperty("--cols", String(cols));
      canvas.style.setProperty("--rows", String(rows));
      fitEditorSquareGrid();
      canvas.innerHTML = "";

      const tiles = container.obj.tiles || [];
      const occupied = new Set();

      for (const tile of tiles) {
        const cs = tile.colSpan || 1;
        const rs = tile.rowSpan || 1;
        for (let r = tile.row; r < tile.row + rs; r++) {
          for (let c = tile.col; c < tile.col + cs; c++) occupied.add(`${c},${r}`);
        }

        const el = document.createElement("div");
        el.className = "ed-tile" + (tile.id === st.selectedTileId ? " selected" : "");
        el.draggable = true;
        el.dataset.color = tile.color || "slate";
        el.style.gridColumn = `${tile.col + 1} / span ${cs}`;
        el.style.gridRow = `${tile.row + 1} / span ${rs}`;
        applyStudioTileStyle(el, tile.style);

        const isSlider = Boolean(tile.slider && tile.slider.kind);
        const liveKind = !isSlider && tile.live && tile.live.kind;
        if (liveKind) {
          el.dataset.edLive = liveKind;
          el.classList.add("is-live");
        }

        const bgUrl = !isSlider ? customBgUrl(tile.icon) : "";
        if (bgUrl) {
          el.classList.add("has-bg-img");
          const hiddenLbl = tile.style && tile.style.labelPos === "hidden";
          if ((!tile.label && !tile.sublabel && !liveKind) || (hiddenLbl && !liveKind)) el.classList.add("no-label");
        }
        const bgImg = bgUrl ? `<img class="ed-bg-img" src="${bgUrl}" alt="" draggable="false">` : "";

        const tag = isSlider ? "SLIDER" :
          liveKind ? `LIVE:${liveKind}` :
          tile.toggle && tile.toggle.enabled ? "TOGGLE" :
          tile.action && tile.action.kind === "folder" ? "FOLDER" :
          tile.action && tile.action.kind === "macro" ? "MACRO" : "";

        if (isSlider) {
          el.innerHTML = `
            <span class="ed-tile-tag">SLIDER</span>
            <div class="ed-tile-label">${escapeHtml(tile.label || tile.slider.kind)}</div>
            <div class="ed-slider-bar"><div class="ed-slider-fill" style="width:65%"></div></div>
            <div class="ed-tile-sub">${escapeHtml(tile.slider.target || tile.slider.kind)}</div>
          `;
        } else if (liveKind) {
          const info = liveDisplayFor(liveKind);
          el.innerHTML = `
            ${bgImg}
            ${tag ? `<span class="ed-tile-tag">${escapeHtml(tag)}</span>` : ""}
            ${bgUrl ? "" : `<div class="tile-icon">${renderStudioIcon(tile.icon, liveKind)}</div>`}
            <div class="ed-tile-live">${escapeHtml(info.val || "--")}</div>
            <div class="ed-tile-label">${escapeHtml(tile.label || liveKind.toUpperCase())}</div>
            <div class="ed-tile-sub">${escapeHtml(info.sub || tile.sublabel || "")}</div>
          `;
        } else if (bgUrl) {
          el.innerHTML = `
            ${bgImg}
            ${tag ? `<span class="ed-tile-tag">${escapeHtml(tag)}</span>` : ""}
            ${(tile.label || tile.sublabel) ? `<div class="tile-bg-overlay">
              ${tile.label ? `<div class="ed-tile-label">${escapeHtml(tile.label)}</div>` : ""}
              ${tile.sublabel ? `<div class="ed-tile-sub">${escapeHtml(tile.sublabel)}</div>` : ""}
            </div>` : ""}
          `;
        } else {
          el.innerHTML = `
            ${tag ? `<span class="ed-tile-tag">${escapeHtml(tag)}</span>` : ""}
            <div class="tile-icon">${renderStudioIcon(tile.icon, tile.action ? tile.action.kind : "zap")}</div>
            <div class="ed-tile-label">${escapeHtml(tile.label || tile.id)}</div>
            ${tile.sublabel ? `<div class="ed-tile-sub">${escapeHtml(tile.sublabel)}</div>` : ""}
          `;
        }

        el.addEventListener("click", (e) => {
          e.stopPropagation();
          if (st.wasDragging) { st.wasDragging = false; return; }
          selectTile(tile.id);
        });
        el.addEventListener("dblclick", (e) => {
          if (tile.action && tile.action.kind === "folder" && tile.action.target) {
            e.stopPropagation();
            deselectTile();
            openFolderInEditor(prof, tile.action.target, tile.label);
          }
        });
        el.addEventListener("dragstart", (e) => {
          st.dragTileId = tile.id;
          st.wasDragging = true;
          e.dataTransfer.effectAllowed = "move";
          e.dataTransfer.setData("text/plain", tile.id);
        });
        el.addEventListener("dragend", () => {
          setTimeout(() => { st.wasDragging = false; }, 60);
        });
        el.addEventListener("dragover", (e) => {
          e.preventDefault();
          el.classList.add("drag-over");
        });
        el.addEventListener("dragleave", () => el.classList.remove("drag-over"));
        el.addEventListener("drop", (e) => {
          e.preventDefault();
          el.classList.remove("drag-over");
          const rawDrag = e.dataTransfer.getData("text/plain") || "";
          const draggedAction = st.dragActionKind || (rawDrag.startsWith("action:") ? rawDrag.slice(7) : "");
          if (draggedAction) {
            st.dragActionKind = "";
            applyActionKindToTile(tile, draggedAction, prof, container);
            selectTile(tile.id);
            return;
          }
          const srcId = st.dragTileId || rawDrag;
          if (!srcId || srcId === tile.id) return;
          const res = moveOrSwapTile(tiles, cols, rows, srcId, tile.col, tile.row);
          if (res.ok) {
            container.obj.tiles = res.tiles;
            st.selectedTileId = srcId;
            commitDeck(true);
            renderEditor();
          }
        });

        canvas.appendChild(el);
      }

      for (let r = 0; r < rows; r++) {
        for (let c = 0; c < cols; c++) {
          if (occupied.has(`${c},${r}`)) continue;
          const slot = document.createElement("div");
          slot.className = "cell-empty";
          slot.style.gridColumn = String(c + 1);
          slot.style.gridRow = String(r + 1);
          slot.textContent = "+";
          slot.addEventListener("click", (e) => {
            e.stopPropagation();
            createTileAtSlot(container, prof, c, r, "hotkey");
          });
          slot.addEventListener("dragover", (e) => {
            e.preventDefault();
            slot.classList.add("drag-over");
          });
          slot.addEventListener("dragleave", () => slot.classList.remove("drag-over"));
          slot.addEventListener("drop", (e) => {
            e.preventDefault();
            slot.classList.remove("drag-over");
            const rawDrag = e.dataTransfer.getData("text/plain") || "";
            const draggedAction = st.dragActionKind || (rawDrag.startsWith("action:") ? rawDrag.slice(7) : "");
            if (draggedAction) {
              st.dragActionKind = "";
              createTileAtSlot(container, prof, c, r, draggedAction);
              return;
            }
            const srcId = st.dragTileId || rawDrag;
            if (!srcId) return;
            const res = moveOrSwapTile(tiles, cols, rows, srcId, c, r);
            if (res.ok) {
              container.obj.tiles = res.tiles;
              st.selectedTileId = srcId;
              commitDeck(true);
              renderEditor();
            }
          });
          canvas.appendChild(slot);
        }
      }
      if (st.railTab === "icons") renderIconRail();
      else renderActionRail();
      if (!$("#elgato-inspector")?.contains(document.activeElement)) {
        renderInspector();
      }
    }

    function openFolderInEditor(prof, folderId, label) {
      prof.folders = prof.folders || {};
      if (!prof.folders[folderId]) {
        prof.folders[folderId] = {
          id: folderId,
          name: label || "Folder",
          grid: { cols: prof.grid.cols, rows: prof.grid.rows },
          tiles: [{
            id: uid("back"),
            col: 0, row: 0, colSpan: 1, rowSpan: 1,
            label: st.lang === "vi" ? "Quay lại" : "Back",
            color: "slate",
            icon: { type: "builtin", value: "back" },
            action: { kind: "back" },
          }],
        };
        commitDeck(true);
      }
      st.folderStack.push(folderId);
      st.selectedTileId = "";
      renderEditor();
      playAnim($("#deck-canvas"), "anim-zoom-in");
    }

    function resolveStudioIconUrl(iconId) {
      if (!iconId) return "";
      if (st.iconDataUrls[iconId]) return st.iconDataUrls[iconId];
      if (!st.iconPending.has(iconId)) {
        st.iconPending.add(iconId);
        sendHost("load_icon", { value: iconId });
      }
      const hostAddr = st.pairing ? st.pairing.address : (st.activeAddress || "");
      return hostAddr ? `http://${hostAddr}/api/icons/${encodeURIComponent(iconId)}` : "";
    }

    function resolvePackIconUrl(packKey) {
      if (!packKey || !packKey.includes("/")) return "";
      if (st.packDataUrls[packKey]) return st.packDataUrls[packKey];
      if (!st.packPending.has(packKey)) {
        st.packPending.add(packKey);
        sendHost("load_pack_icon", { value: packKey });
      }
      const hostAddr = st.pairing ? st.pairing.address : (st.activeAddress || "");
      const [pid, file] = packKey.split("/");
      return hostAddr ? `http://${hostAddr}/api/packs/${encodeURIComponent(pid)}/${encodeURIComponent(file)}` : "";
    }

    function customBgUrl(iconSpec) {
      if (!iconSpec || !iconSpec.value) return "";
      if (iconSpec.type === "custom") return resolveStudioIconUrl(iconSpec.value);
      if (iconSpec.type === "pack") return resolvePackIconUrl(iconSpec.value);
      return "";
    }

    function applyStudioTileStyle(el, style) {
      if (!el || !style) return;
      if (style.labelPos && style.labelPos !== "bottom") el.classList.add("pos-" + style.labelPos);
      if (style.fontSize && style.fontSize !== "md") el.classList.add("fs-" + style.fontSize);
      if (style.glowColor) el.classList.add("glow-" + style.glowColor);
      if (typeof style.overlayOpacity === "number" && style.overlayOpacity > 0) {
        el.style.setProperty("--bg-scrim", (style.overlayOpacity / 100).toFixed(2));
      } else {
        el.style.removeProperty("--bg-scrim");
      }
    }

    function renderStudioIcon(iconSpec, fallback) {
      if (iconSpec && iconSpec.type === "favicon" && iconSpec.value) {
        const src = resolveStudioIconUrl(iconSpec.value);
        if (src) {
          return `<img class="tile-img" src="${src}" alt="">`;
        }
      }
      if (iconSpec && (iconSpec.type === "custom" || iconSpec.type === "pack")) return "";
      return renderDeckIcon(iconSpec, fallback);
    }

    // Optimize large photos client-side into a crisp 512px PNG/WebP before uploading
    function prepareUploadImage(file, onReady) {
      const reader = new FileReader();
      reader.onload = () => {
        const dataUrl = String(reader.result || "");
        if (file.size <= 350 * 1024 || file.type === "image/x-icon") {
          onReady(dataUrl.split(",")[1] || "", file.type || "image/png");
          return;
        }
        const img = new Image();
        img.onload = () => {
          const maxSide = 512;
          const scale = Math.min(1, maxSide / Math.max(img.width, img.height));
          const cw = Math.max(1, Math.round(img.width * scale));
          const ch = Math.max(1, Math.round(img.height * scale));
          const c = document.createElement("canvas");
          c.width = cw; c.height = ch;
          c.getContext("2d").drawImage(img, 0, 0, cw, ch);
          const outMime = file.type === "image/jpeg" ? "image/jpeg" : "image/png";
          const outUrl = c.toDataURL(outMime, 0.9);
          onReady(outUrl.split(",")[1] || "", outMime);
        };
        img.onerror = () => onReady(dataUrl.split(",")[1] || "", file.type || "image/png");
        img.src = dataUrl;
      };
      reader.readAsDataURL(file);
    }

    // --- Authentic Elgato 3-Zone Logic (Right Rail + Zero-Scroll Bottom Inspector) ---
    function createTileAtSlot(container, prof, col, row, kind) {
      const meta = ACTION_INFO_MAP[kind] || ACTION_INFO_MAP.hotkey;
      const want2x1 = kind === "slider" && canPlaceTile(container.obj.tiles || [], container.grid.cols, container.grid.rows, col, row, 2, 1, "");
      const newTile = {
        id: uid("tile"),
        col,
        row,
        colSpan: want2x1 ? 2 : 1,
        rowSpan: 1,
        label: actionName(meta),
        color: meta.color || "slate",
        icon: { type: "builtin", value: meta.icon || "zap" },
        action: kind === "slider" ? { kind: "none" } : defaultActionForKind(kind, prof),
      };
      if (kind === "slider") {
        newTile.slider = { kind: "master_volume", min: 0, max: 100, step: 2 };
      } else if (kind === "mic") {
        newTile.live = { kind: "mic" };
      }
      container.obj.tiles.push(newTile);
      commitDeck(true);
      selectTile(newTile.id);
    }

    function applyActionKindToTile(tile, kind, prof, container) {
      const meta = ACTION_INFO_MAP[kind] || ACTION_INFO_MAP.hotkey;
      if (kind === "slider") {
        tile.slider = { kind: "master_volume", min: 0, max: 100, step: 2 };
        tile.action = { kind: "none" };
        tile.live = null;
        if ((tile.colSpan || 1) === 1 && (tile.rowSpan || 1) === 1 &&
            canPlaceTile(container.obj.tiles, container.grid.cols, container.grid.rows, tile.col, tile.row, 2, 1, tile.id)) {
          tile.colSpan = 2;
        }
      } else {
        tile.slider = null;
        tile.action = defaultActionForKind(kind, prof);
        if (kind === "mic" && !tile.live) tile.live = { kind: "mic" };
      }
      if (!tile.icon || tile.icon.type === "builtin") {
        tile.icon = { type: "builtin", value: meta.icon || "zap" };
      }
      if (!tile.label || Object.values(ACTION_INFO_MAP).some((m) => m.name === tile.label || m.nameEn === tile.label) || tile.label === "Nút mới" || tile.label === "New Key") {
        tile.label = actionName(meta);
      }
      commitDeck(true);
    }

    function switchRailTab(tab) {
      st.railTab = tab;
      $("#rail-tabs")?.querySelectorAll("[data-rtab]").forEach((b) => b.classList.toggle("active", b.dataset.rtab === tab));
      const pAct = $("#rail-pane-actions");
      const pIc = $("#rail-pane-icons");
      if (pAct) pAct.hidden = tab !== "actions";
      if (pIc) pIc.hidden = tab !== "icons";
      if (tab === "icons") renderIconRail();
      else renderActionRail();
    }

    function renderActionRail() {
      const list = $("#rail-action-list");
      if (!list) return;
      const q = (st.railActionQuery || "").trim().toLowerCase();
      const tile = currentTile();
      const activeKind = tile ? (tile.slider && tile.slider.kind ? "slider" : (tile.action && tile.action.kind) || "none") : "";
      const chev = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="6 9 12 15 18 9"/></svg>';

      let html = "";
      for (const grp of ACTION_GROUPS) {
        const items = grp.items.filter((it) =>
          !q ||
          it.name.toLowerCase().includes(q) ||
          (it.nameEn && it.nameEn.toLowerCase().includes(q)) ||
          it.desc.toLowerCase().includes(q) ||
          (it.descEn && it.descEn.toLowerCase().includes(q)) ||
          it.kind.includes(q)
        );
        if (!items.length) continue;
        const collapsed = !q && Boolean(st.collapsedGroups[grp.id]);
        html += `
          <div class="rail-group${collapsed ? " collapsed" : ""}" data-rgrp="${grp.id}">
            <button type="button" class="rail-group-btn" data-rtog="${grp.id}">${chev}<span>${escapeHtml(groupLabel(grp))}</span></button>
            <div class="rail-group-items">
              ${items.map((it) => `
                <button type="button" class="rail-action-item${activeKind === it.kind ? " active" : ""}" draggable="true" data-rkind="${it.kind}" title="${escapeHtml(actionDesc(it))}">
                  <span class="rail-action-ico">${renderSvgMarkup(it.icon)}</span>
                  <span>${escapeHtml(actionName(it))}</span>
                </button>
              `).join("")}
            </div>
          </div>`;
      }
      list.innerHTML = html || `<div style="padding:16px 8px;text-align:center;font-size:12px;color:var(--muted)">${L("Không tìm thấy tính năng", "No actions found")}</div>`;

      list.querySelectorAll("[data-rtog]").forEach((btn) => {
        btn.addEventListener("click", () => {
          const id = btn.dataset.rtog;
          st.collapsedGroups[id] = !st.collapsedGroups[id];
          btn.closest(".rail-group")?.classList.toggle("collapsed", st.collapsedGroups[id]);
        });
      });

      list.querySelectorAll("[data-rkind]").forEach((btn) => {
        const kind = btn.dataset.rkind;
        btn.addEventListener("dragstart", (e) => {
          st.dragActionKind = kind;
          st.dragTileId = "";
          e.dataTransfer.effectAllowed = "copy";
          e.dataTransfer.setData("text/plain", "action:" + kind);
        });
        btn.addEventListener("dragend", () => { st.dragActionKind = ""; });
        btn.addEventListener("click", () => {
          const prof = currentProfile();
          const container = currentContainer();
          if (!prof || !container) return;
          const sel = currentTile();
          if (sel) {
            applyActionKindToTile(sel, kind, prof, container);
            renderEditor();
            renderInspector();
          } else {
            const wantSpan = kind === "slider" ? 2 : 1;
            let pos = findFirstEmptySlot(container.obj.tiles || [], container.grid.cols, container.grid.rows, wantSpan, 1);
            if (!pos && wantSpan === 2) pos = findFirstEmptySlot(container.obj.tiles || [], container.grid.cols, container.grid.rows, 1, 1);
            if (!pos) {
              showToast(L("Trang hiện tại đã hết ô trống — hãy bấm (+ Trang) hoặc kéo đè lên 1 nút có sẵn", "Current page is full — click (+ Page) or drop onto an existing key"));
              return;
            }
            createTileAtSlot(container, prof, pos.col, pos.row, kind);
          }
        });
      });
    }

    function renderIconRail() {
      const catsEl = $("#rail-icon-cats");
      const gridEl = $("#rail-icon-grid");
      if (!catsEl || !gridEl) return;

      catsEl.innerHTML =
        DECK_ICON_CATEGORIES.map((c) => `<button type="button" class="icon-cat-btn${st.iconFilterCat === c.id ? " active" : ""}" data-icat="${c.id}">${escapeHtml(st.lang === "en" && ICON_CAT_EN[c.id] ? ICON_CAT_EN[c.id] : c.label)}</button>`).join("") +
        st.iconPacks.map((pk) => `<button type="button" class="icon-cat-btn${st.iconFilterCat === "pack:" + pk.id ? " active" : ""}" data-icat="pack:${escapeHtml(pk.id)}">${escapeHtml(pk.name)}</button>`).join("");

      catsEl.querySelectorAll("[data-icat]").forEach((btn) => {
        btn.addEventListener("click", () => {
          st.iconFilterCat = btn.dataset.icat;
          renderIconRail();
        });
      });

      const tile = currentTile();
      const curType = (tile && tile.icon && tile.icon.type) || "builtin";
      const curVal = (tile && tile.icon && tile.icon.value) || "";

      if (st.iconFilterCat.startsWith("pack:")) {
        const pkId = st.iconFilterCat.slice(5);
        const pk = st.iconPacks.find((p) => p.id === pkId);
        const q = (st.iconFilterQuery || "").trim().toLowerCase();
        const files = (pk ? pk.icons : []).filter((fn) => !q || fn.toLowerCase().includes(q));
        if (!files.length) {
          gridEl.innerHTML = `<div style="grid-column:1/-1;text-align:center;padding:18px 8px;font-size:12px;color:var(--muted)">${L("Không có ảnh trong gói này", "No images in this pack")}</div>`;
          return;
        }
        gridEl.innerHTML = files.slice(0, 180).map((fn) => {
          const key = `${pkId}/${fn}`;
          return `<button type="button" class="icon-choice${curType === "pack" && curVal === key ? " active" : ""}" data-pk="${escapeHtml(key)}" title="${escapeHtml(fn)}"><img class="pack-thumb" src="${resolvePackIconUrl(key)}" alt=""></button>`;
        }).join("");
        gridEl.querySelectorAll("[data-pk]").forEach((b) => {
          b.addEventListener("click", () => {
            const sel = currentTile();
            if (!sel) { showToast(L("Hãy chọn 1 nút trên bàn phím trước", "Select a key on the deck first")); return; }
            sel.icon = { type: "pack", value: b.dataset.pk };
            commitDeck(true);
            renderEditor();
            renderInspector();
          });
        });
        return;
      }

      const items = filterDeckIcons(st.iconFilterCat, st.iconFilterQuery);
      if (!items.length) {
        gridEl.innerHTML = `<div style="grid-column:1/-1;text-align:center;padding:18px 8px;font-size:12px;color:var(--muted)">${L("Không tìm thấy icon", "No icons found")}</div>`;
        return;
      }
      gridEl.innerHTML = items.map((item) =>
        `<button type="button" class="icon-choice${curType === "builtin" && curVal === item.id ? " active" : ""}" data-ic="${item.id}" title="${escapeHtml(item.label)}">${renderSvgMarkup(item.id)}</button>`
      ).join("");
      gridEl.querySelectorAll("[data-ic]").forEach((b) => {
        b.addEventListener("click", () => {
          const sel = currentTile();
          if (!sel) { showToast(L("Hãy chọn 1 nút trên bàn phím trước", "Select a key on the deck first")); return; }
          sel.icon = { type: "builtin", value: b.dataset.ic };
          commitDeck(true);
          renderEditor();
          renderInspector();
        });
      });
    }

    function selectTile(tileId) {
      if (document.activeElement && $("#elgato-inspector")?.contains(document.activeElement)) {
        document.activeElement.blur();
      }
      const changed = st.selectedTileId !== tileId;
      st.selectedTileId = tileId;
      st.recordingHotkey = false;
      if (changed) sendHost("refresh_pc_lists");
      renderEditor();
      requestAnimationFrame(() => fitEditorSquareGrid());
    }

    function deselectTile() {
      if (document.activeElement && $("#elgato-inspector")?.contains(document.activeElement)) {
        document.activeElement.blur();
      }
      st.selectedTileId = "";
      st.recordingHotkey = false;
      renderEditor();
      requestAnimationFrame(() => fitEditorSquareGrid());
    }

    function renderTileModal() { renderInspector(); }
    function closeTileModal() { deselectTile(); }

    function updateInspectorKeyPreview(tile) {
      const el = $("#insp-key-preview");
      if (!el || !tile) return;
      const isSlider = Boolean(tile.slider && tile.slider.kind);
      const liveKind = !isSlider && tile.live && tile.live.kind;
      const bgUrl = !isSlider ? customBgUrl(tile.icon) : "";
      el.dataset.color = tile.color || "slate";
      el.className = "ed-tile insp-key-box" +
        (liveKind ? " is-live" : "") +
        (bgUrl ? " has-bg-img" + ((!tile.label && !tile.sublabel && !liveKind) || (tile.style && tile.style.labelPos === "hidden" && !liveKind) ? " no-label" : "") : "");
      applyStudioTileStyle(el, tile.style);
      const bgImg = bgUrl ? `<img class="ed-bg-img" src="${bgUrl}" alt="">` : "";
      if (isSlider) {
        el.innerHTML = `<div class="ed-tile-label" style="font-size:10.5px">${escapeHtml(tile.label || tile.slider.kind)}</div><div class="ed-slider-bar"><div class="ed-slider-fill" style="width:65%"></div></div><div class="ed-tile-sub" style="font-size:9px">65%</div>`;
      } else if (liveKind) {
        const info = liveDisplayFor(liveKind);
        el.innerHTML = `${bgImg}${bgUrl ? "" : `<div class="tile-icon">${renderStudioIcon(tile.icon, liveKind)}</div>`}<div class="ed-tile-live" style="font-size:15px">${escapeHtml(info.val || "--")}</div><div class="ed-tile-label" style="font-size:11px">${escapeHtml(tile.label || liveKind.toUpperCase())}</div>`;
      } else if (bgUrl) {
        el.innerHTML = `${bgImg}${(tile.label || tile.sublabel) ? `<div class="tile-bg-overlay">${tile.label ? `<div class="ed-tile-label" style="font-size:11px">${escapeHtml(tile.label)}</div>` : ""}${tile.sublabel ? `<div class="ed-tile-sub" style="font-size:9.5px">${escapeHtml(tile.sublabel)}</div>` : ""}</div>` : ""}`;
      } else {
        el.innerHTML = `<div class="tile-icon">${renderStudioIcon(tile.icon, tile.action ? tile.action.kind : "zap")}</div><div class="ed-tile-label" style="font-size:11px">${escapeHtml(tile.label || "")}</div>${tile.sublabel ? `<div class="ed-tile-sub" style="font-size:9.5px">${escapeHtml(tile.sublabel)}</div>` : ""}`;
      }
    }

    function renderInspector() {
      const emptyEl = $("#insp-empty");
      const activeEl = $("#insp-active");
      const fieldsEl = $("#insp-fields");
      if (!emptyEl || !activeEl || !fieldsEl) return;

      const tile = currentTile();
      const prof = currentProfile();
      const container = currentContainer();
      if (!tile || !prof || !container) {
        emptyEl.hidden = false;
        activeEl.hidden = true;
        return;
      }

      emptyEl.hidden = true;
      activeEl.hidden = false;
      updateInspectorKeyPreview(tile);

      const action = tile.action || (tile.action = { kind: "none" });
      const isSlider = Boolean(tile.slider && tile.slider.kind);
      const effKind = isSlider ? "slider" : (action.kind || "none");
      const info = ACTION_INFO_MAP[effKind] || ACTION_INFO_MAP.none;
      const liveKind = (tile.live && tile.live.kind) || "";
      const styleObj = tile.style || {};
      const toggleObj = tile.toggle || {};
      const hasCustomBg = Boolean(tile.icon && (tile.icon.type === "custom" || tile.icon.type === "pack") && tile.icon.value);

      fieldsEl.innerHTML = `
        <div class="insp-head">
          <div class="insp-head-meta">
            <button type="button" class="insp-kind-btn" id="insp-switch-kind" title="${L("Đổi tính năng ở cột bên phải", "Change action in the right panel")}">
              ${renderSvgMarkup(info.icon)}
              <span class="insp-kind-name">${escapeHtml(actionName(info))}</span>
            </button>
            <span class="insp-kind-desc" title="${escapeHtml(actionDesc(info))}">${escapeHtml(actionDesc(info))}</span>
          </div>
          <div class="inline-row" style="flex-shrink:0">
            ${hasCustomBg ? `<button type="button" class="btn xs" id="insp-clear-bg">${L("Xóa ảnh", "Clear Photo")}</button>` : ""}
            <button type="button" class="btn xs primary" id="insp-test">${L("Chạy thử", "Test")}</button>
            <button type="button" class="btn xs danger" id="insp-del">${L("Xóa nút", "Delete")}</button>
          </div>
        </div>

        <div class="insp-grid-row">
          <div class="field">
            <label>${L("Tên nút", "Title")}</label>
            <input id="ins-label" type="text" maxlength="40" value="${escapeHtml(tile.label || "")}" placeholder="${L("Để trống nếu chỉ hiện ảnh", "Leave empty for photo only")}">
          </div>
          <div class="field">
            <label>${L("Chữ phụ", "Subtitle")}</label>
            <input id="ins-sub" type="text" maxlength="40" value="${escapeHtml(tile.sublabel || "")}" placeholder="${L("Tùy chọn", "Optional")}">
          </div>
          <div class="field">
            <label>${L("Màu phím", "Key Color")}</label>
            <div class="color-dots">
              ${COLORS.map(([name, hex]) => `<button type="button" class="color-dot${(tile.color || "slate") === name ? " active" : ""}" data-col="${name}" style="background:${hex}" title="${name}"></button>`).join("")}
            </div>
          </div>
          <div class="field">
            <label>${L("Cỡ ô", "Size")}</label>
            <select id="ins-span">
              <option value="1x1"${(tile.colSpan || 1) === 1 && (tile.rowSpan || 1) === 1 ? " selected" : ""}>1 × 1</option>
              <option value="2x1"${(tile.colSpan || 1) === 2 && (tile.rowSpan || 1) === 1 ? " selected" : ""}>2 × 1</option>
              <option value="1x2"${(tile.colSpan || 1) === 1 && (tile.rowSpan || 1) === 2 ? " selected" : ""}>1 × 2</option>
              <option value="2x2"${(tile.colSpan || 1) === 2 && (tile.rowSpan || 1) === 2 ? " selected" : ""}>2 × 2</option>
            </select>
          </div>
        </div>

        <div id="ins-action-fields" class="insp-action-row"></div>

        <div class="insp-foot-bar">
          <span>Live:</span>
          <select id="ins-live" title="${L("Tự hiển thị thông số trực tiếp trên mặt nút", "Display live telemetry on this key")}">
            <option value=""${liveKind === "" ? " selected" : ""}>${L("Tắt", "Off")}</option>
            <option value="clock"${liveKind === "clock" ? " selected" : ""}>${L("Đồng hồ", "Clock")}</option>
            <option value="weather"${liveKind === "weather" ? " selected" : ""}>${L("Thời tiết", "Weather")}</option>
            <option value="pomodoro"${liveKind === "pomodoro" ? " selected" : ""}>Pomodoro</option>
            <option value="cpu"${liveKind === "cpu" ? " selected" : ""}>CPU %</option>
            <option value="ram"${liveKind === "ram" ? " selected" : ""}>RAM %</option>
            <option value="gpu"${liveKind === "gpu" ? " selected" : ""}>GPU</option>
            <option value="disk"${liveKind === "disk" ? " selected" : ""}>${L("Ổ C:", "Drive C:")}</option>
            <option value="network"${liveKind === "network" ? " selected" : ""}>${L("Mạng", "Network")}</option>
            <option value="mic"${liveKind === "mic" ? " selected" : ""}>Mic</option>
            <option value="media"${liveKind === "media" ? " selected" : ""}>${L("Nhạc", "Media")}</option>
            <option value="app_audio"${liveKind === "app_audio" ? " selected" : ""}>App Vol</option>
            <option value="obs_stream"${liveKind === "obs_stream" ? " selected" : ""}>OBS Live</option>
            <option value="obs_record"${liveKind === "obs_record" ? " selected" : ""}>OBS Rec</option>
            <option value="obs_scene"${liveKind === "obs_scene" ? " selected" : ""}>OBS Scene</option>
            <option value="ha_entity"${liveKind === "ha_entity" ? " selected" : ""}>Smart Home</option>
          </select>

          <span>${L("Chữ:", "Text:")}</span>
          <select id="ins-st-pos" title="${L("Vị trí nhãn trên nút", "Label alignment")}">
            <option value="bottom"${(styleObj.labelPos || "bottom") === "bottom" ? " selected" : ""}>${L("Dưới", "Bottom")}</option>
            <option value="center"${styleObj.labelPos === "center" ? " selected" : ""}>${L("Giữa", "Center")}</option>
            <option value="top"${styleObj.labelPos === "top" ? " selected" : ""}>${L("Trên", "Top")}</option>
            <option value="hidden"${styleObj.labelPos === "hidden" ? " selected" : ""}>${L("Ẩn", "Hidden")}</option>
          </select>

          <span>${L("Viền:", "Glow:")}</span>
          <select id="ins-st-glow" title="${L("Viền phát sáng (Keycap Glow)", "Keycap border glow")}">
            <option value=""${!styleObj.glowColor ? " selected" : ""}>${L("Thường", "None")}</option>
            <option value="blue"${styleObj.glowColor === "blue" ? " selected" : ""}>${L("Xanh", "Blue")}</option>
            <option value="cyan"${styleObj.glowColor === "cyan" ? " selected" : ""}>${L("Ngọc", "Cyan")}</option>
            <option value="emerald"${styleObj.glowColor === "emerald" ? " selected" : ""}>${L("Lá", "Green")}</option>
            <option value="amber"${styleObj.glowColor === "amber" ? " selected" : ""}>${L("Vàng", "Amber")}</option>
            <option value="rose"${styleObj.glowColor === "rose" ? " selected" : ""}>${L("Đỏ", "Rose")}</option>
            <option value="violet"${styleObj.glowColor === "violet" ? " selected" : ""}>${L("Tím", "Violet")}</option>
          </select>

          <label class="insp-mini-check" title="${L("Bấm 1 lần BẬT, bấm lần nữa TẮT", "Toggle ON/OFF state on each press")}">
            <input id="ins-toggle-en" type="checkbox"${toggleObj.enabled ? " checked" : ""}>
            <span>Toggle</span>
          </label>
          ${toggleObj.enabled ? `<input id="ins-tog-lbl" type="text" maxlength="30" style="width:78px;padding:2px 6px;font-size:11.5px" value="${escapeHtml(toggleObj.labelOn || "")}" placeholder="${L("Chữ khi BẬT", "ON label")}">` : ""}

          <label class="insp-mini-check" style="margin-left:auto" title="${L("Hỏi xác nhận trên điện thoại trước khi chạy", "Ask for confirmation on phone before running")}">
            <input id="ins-confirm" type="checkbox"${action.confirm ? " checked" : ""}>
            <span>${L("Xác nhận", "Confirm")}</span>
          </label>
        </div>
      `;

      // Bind header actions
      $("#insp-switch-kind")?.addEventListener("click", () => {
        switchRailTab("actions");
        $("#rail-action-search")?.focus();
      });
      $("#insp-clear-bg")?.addEventListener("click", () => {
        tile.icon = { type: "builtin", value: info.icon || "zap" };
        commitDeck(true);
        renderEditor();
        renderInspector();
      });
      $("#insp-test").addEventListener("click", () => {
        if (tile.slider && tile.slider.kind) {
          sendHost("slider_test", { key: tile.slider.kind, value: tile.slider.target || "", num: 65 });
          showToast(L("Đã thử thanh kéo ở mức 65%", "Tested slider at 65%"));
        } else if (tile.action) {
          sendHost("test_action", { tileAction: tile.action });
        }
      });
      $("#insp-del").addEventListener("click", () => {
        container.obj.tiles = container.obj.tiles.filter((x) => x.id !== tile.id);
        st.selectedTileId = "";
        commitDeck(true);
        deselectTile();
      });

      // Row 1 bindings
      $("#ins-label").addEventListener("input", (e) => {
        tile.label = e.target.value;
        updateInspectorKeyPreview(tile);
        commitDeck(false);
        renderEditor();
      });
      $("#ins-sub").addEventListener("input", (e) => {
        tile.sublabel = e.target.value;
        updateInspectorKeyPreview(tile);
        commitDeck(false);
        renderEditor();
      });
      fieldsEl.querySelectorAll(".color-dot").forEach((b) => {
        b.addEventListener("click", () => {
          tile.color = b.dataset.col;
          commitDeck(true);
          renderEditor();
          renderInspector();
        });
      });
      $("#ins-span").addEventListener("change", (e) => {
        const [cs, rs] = e.target.value.split("x").map(Number);
        if (!canPlaceTile(container.obj.tiles, container.grid.cols, container.grid.rows, tile.col, tile.row, cs, rs, tile.id)) {
          showToast(L("Không đủ ô trống xung quanh", "Not enough adjacent empty cells"));
          renderInspector();
          return;
        }
        tile.colSpan = cs; tile.rowSpan = rs;
        commitDeck(true);
        renderEditor();
        renderInspector();
      });

      // Footer strip bindings
      const ensureStyle = () => (tile.style || (tile.style = {}));
      $("#ins-live").addEventListener("change", (e) => {
        tile.live = e.target.value ? { kind: e.target.value, target: (tile.live && tile.live.target) || "" } : null;
        commitDeck(true);
        renderEditor();
        renderInspector();
      });
      $("#ins-st-pos").addEventListener("change", (e) => {
        ensureStyle().labelPos = e.target.value;
        updateInspectorKeyPreview(tile);
        commitDeck(true);
        renderEditor();
      });
      $("#ins-st-glow").addEventListener("change", (e) => {
        ensureStyle().glowColor = e.target.value;
        updateInspectorKeyPreview(tile);
        commitDeck(true);
        renderEditor();
      });
      $("#ins-toggle-en").addEventListener("change", (e) => {
        tile.toggle = e.target.checked
          ? { enabled: true, labelOn: (tile.toggle && tile.toggle.labelOn) || ((tile.label || L("Nút", "Key")) + " (ON)"), colorOn: "emerald" }
          : null;
        commitDeck(true);
        renderEditor();
        renderInspector();
      });
      $("#ins-tog-lbl")?.addEventListener("input", (e) => {
        if (tile.toggle) { tile.toggle.labelOn = e.target.value; commitDeck(false); }
      });
      $("#ins-confirm").addEventListener("change", (e) => {
        action.confirm = e.target.checked;
        commitDeck(true);
      });

      renderActionFields($("#ins-action-fields"), tile, prof);
    }

    function importPackFile(file) {
      showToast(L("Đang nhập gói icon…", "Importing icon pack…"));
      const reader = new FileReader();
      reader.onload = () => {
        const dataUrl = String(reader.result || "");
        const b64 = dataUrl.split(",")[1] || "";
        sendHost("import_pack", { name: file.name, value: b64 });
      };
      reader.readAsDataURL(file);
    }

    function defaultActionForKind(kind, prof) {
      switch (kind) {
        case "hotkey": return { kind, combo: "Ctrl+Shift+P" };
        case "macro": return { kind, steps: [{ delayMs: 0, action: { kind: "hotkey", combo: "Ctrl+S" } }] };
        case "text": return { kind, text: "Hello from Bấm Đỡ!", paste: false };
        case "app": return { kind, target: "notepad.exe" };
        case "url": return { kind, target: "https://github.com" };
        case "script": return { kind, shell: "powershell", script: "Write-Output 'Hello'", hidden: true };
        case "media": return { kind, target: "play_pause", volume: 50 };
        case "app_audio": return { kind, appName: (st.audioApps[0] && st.audioApps[0].name) || "Spotify.exe", target: "mute", volume: 60 };
        case "audio_device": return { kind, target: "cycle" };
        case "soundboard": return { kind, target: (st.soundClips[0] && st.soundClips[0].id) || "stop_all", volume: 90 };
        case "obs": return { kind, target: "switch_scene", args: (st.telemetry && st.telemetry.obs && st.telemetry.obs.scenes && st.telemetry.obs.scenes[0]) || "Main" };
        case "ha": return { kind, target: "light.desk", args: "toggle" };
        case "ai_quick": return { kind, text: "Dịch đoạn văn sau sang tiếng Anh tự nhiên:" };
        case "mic": return { kind, target: "toggle" };
        case "system": return { kind, target: "lock" };
        case "minimize_app": return { kind, appName: "" };
        case "maximize_app": return { kind, appName: "", target: "toggle" };
        case "close_app": return { kind, appName: "" };
        case "switch_app": return { kind, target: "last", appName: "", args: "" };
        case "snap_window": return { kind, target: "left" };
        case "pin_window": return { kind, appName: "" };
        case "switch_tab": return { kind, target: "next" };
        case "virtual_desktop": return { kind, target: "right" };
        case "webhook": return { kind, method: "POST", target: "http://127.0.0.1:8123/api/webhook/demo", body: "{}" };
        case "pomodoro": return { kind, target: "toggle" };
        case "weather": return { kind };
        case "folder": return { kind, target: uid("fld") };
        case "page": return { kind, target: "next" };
        case "profile": return { kind, target: (st.deck.profiles[0] && st.deck.profiles[0].id) || prof.id };
        default: return { kind };
      }
    }

    function renderActionFields(host, tile, prof) {
      // Touch Slider fields (horizontal single-row, zero vertical scroll)
      if (tile.slider && tile.slider.kind) {
        const sl = tile.slider;
        host.innerHTML = `
          <div class="field" style="max-width:210px">
            <label>${L("Loại thanh kéo", "Slider Type")}</label>
            <select id="act-sl-kind">
              <option value="master_volume"${sl.kind === "master_volume" ? " selected" : ""}>${L("Âm lượng tổng PC", "PC Master Volume")}</option>
              <option value="app_volume"${sl.kind === "app_volume" ? " selected" : ""}>${L("Âm lượng từng App", "Per-App Volume")}</option>
              <option value="brightness"${sl.kind === "brightness" ? " selected" : ""}>${L("Độ sáng màn hình", "Display Brightness")}</option>
              <option value="obs_volume"${sl.kind === "obs_volume" ? " selected" : ""}>${L("Âm lượng nguồn OBS", "OBS Input Volume")}</option>
            </select>
          </div>
          ${(sl.kind === "app_volume" || sl.kind === "obs_volume") ? `
            <div class="field">
              <label>${sl.kind === "app_volume" ? L("Tên App (VD: Spotify.exe)", "App Name (e.g. Spotify.exe)") : L("Tên nguồn âm OBS", "OBS Audio Source")}</label>
              <input id="act-sl-target" type="text" value="${escapeHtml(sl.target || "")}" placeholder="${sl.kind === "app_volume" ? "Spotify.exe, Discord.exe" : "Mic/Aux"}">
            </div>` : `<div style="font-size:12px;color:var(--muted);padding-bottom:6px">${L("Kéo trực tiếp trên nút này ở điện thoại để điều chỉnh.", "Drag directly on this key on your phone to adjust smoothly.")}</div>`}`;
        $("#act-sl-kind").addEventListener("change", (e) => { sl.kind = e.target.value; commitDeck(true); renderInspector(); });
        $("#act-sl-target")?.addEventListener("input", (e) => { sl.target = e.target.value; commitDeck(false); });
        return;
      }

      const a = tile.action;
      if (!a || a.kind === "none" || a.kind === "back" || a.kind === "weather") {
        host.innerHTML = `<div style="font-size:12px;color:var(--muted);padding-bottom:6px">${L("Tính năng này không cần cấu hình thêm — bạn có thể chọn thêm thông số Live ở dòng bên dưới.", "No extra configuration needed — optionally pick a Live readout below.")}</div>`;
        return;
      }

      if (a.kind === "hotkey") {
        host.innerHTML = `
          <div class="field">
            <label>${L("Tổ hợp phím (hỗ trợ F1–F24)", "Hotkey Combination (supports F1–F24)")}</label>
            <div class="inline-row">
              <input id="act-combo" type="text" value="${escapeHtml(a.combo || "")}" placeholder="${L("Ctrl+Shift+P hoặc F13", "Ctrl+Shift+P or F13")}">
              <button type="button" class="btn sm" id="act-rec">${t("recordHotkey")}</button>
            </div>
          </div>`;
        $("#act-combo").addEventListener("input", (e) => { a.combo = e.target.value; commitDeck(false); });
        const recBtn = $("#act-rec");
        recBtn.addEventListener("click", () => {
          st.recordingHotkey = !st.recordingHotkey;
          recBtn.classList.toggle("recording", st.recordingHotkey);
          recBtn.textContent = st.recordingHotkey ? t("recordingHotkey") : t("recordHotkey");
        });
      } else if (a.kind === "text") {
        host.innerHTML = `
          <div class="field">
            <label>${L("Nội dung văn bản tự gõ / dán", "Text to type or paste")}</label>
            <input id="act-text" type="text" value="${escapeHtml(a.text || "")}" placeholder="${L("Nhập văn bản, email hoặc câu lệnh…", "Enter text, email, or snippet…")}">
          </div>
          <label class="insp-mini-check" style="padding-bottom:7px"><input id="act-paste" type="checkbox"${a.paste ? " checked" : ""}><span>${L("Dán nhanh", "Paste")}</span></label>`;
        $("#act-text").addEventListener("input", (e) => { a.text = e.target.value; commitDeck(false); });
        $("#act-paste").addEventListener("change", (e) => { a.paste = e.target.checked; commitDeck(true); });
      } else if (a.kind === "app") {
        host.innerHTML = `
          <div class="field" style="flex:1.4"><label>${L("Đường dẫn hoặc tên phần mềm", "App path or executable")}</label><input id="act-target" type="text" value="${escapeHtml(a.target || "")}" placeholder="${L("notepad.exe hoặc C:\\Path\\app.exe", "notepad.exe or C:\\Path\\app.exe")}"></div>
          <div class="field"><label>${L("Tham số (Tùy chọn)", "Arguments (Optional)")}</label><input id="act-args" type="text" value="${escapeHtml(a.args || "")}" placeholder="Arguments"></div>`;
        $("#act-target").addEventListener("input", (e) => { a.target = e.target.value; commitDeck(false); });
        $("#act-args").addEventListener("input", (e) => { a.args = e.target.value; commitDeck(false); });
      } else if (a.kind === "url") {
        host.innerHTML = `
          <div class="field">
            <label>${L("Địa chỉ Website", "Website URL")}</label>
            <div class="inline-row">
              <input id="act-url" type="url" value="${escapeHtml(a.target || "")}" placeholder="https://youtube.com">
              <button type="button" class="btn sm" id="act-fav">${t("fetchFavicon")}</button>
            </div>
          </div>`;
        $("#act-url").addEventListener("input", (e) => { a.target = e.target.value; commitDeck(false); });
        $("#act-fav").addEventListener("click", () => {
          if (a.target) sendHost("fetch_favicon", { tileId: tile.id, value: a.target });
        });
      } else if (a.kind === "script") {
        host.innerHTML = `
          <div class="field" style="max-width:130px">
            <label>${L("Trình chạy", "Shell")}</label>
            <select id="act-shell">
              <option value="powershell"${(a.shell || "powershell") === "powershell" ? " selected" : ""}>PowerShell</option>
              <option value="cmd"${a.shell === "cmd" ? " selected" : ""}>CMD</option>
              <option value="python"${a.shell === "python" ? " selected" : ""}>Python</option>
            </select>
          </div>
          <div class="field"><label>${L("Câu lệnh", "Command")}</label><input id="act-script" type="text" style="font-family:Consolas,monospace" value="${escapeHtml(a.script || "")}" placeholder="Write-Output 'Hello'"></div>
          <label class="insp-mini-check" style="padding-bottom:7px"><input id="act-hidden" type="checkbox"${a.hidden !== false ? " checked" : ""}><span>${L("Chạy ngầm", "Hidden")}</span></label>`;
        $("#act-shell").addEventListener("change", (e) => { a.shell = e.target.value; commitDeck(true); });
        $("#act-script").addEventListener("input", (e) => { a.script = e.target.value; commitDeck(false); });
        $("#act-hidden").addEventListener("change", (e) => { a.hidden = e.target.checked; commitDeck(true); });
      } else if (a.kind === "media") {
        host.innerHTML = `
          <div class="field" style="max-width:220px">
            <label>${L("Lệnh Media", "Media Command")}</label>
            <select id="act-media">
              ${[
                ["play_pause", "Play / Pause"],
                ["next", L("Bài tiếp theo", "Next Track")],
                ["previous", L("Bài trước", "Previous Track")],
                ["volume_up", L("Tăng âm lượng", "Volume Up")],
                ["volume_down", L("Giảm âm lượng", "Volume Down")],
                ["mute", L("Tắt / Mở loa", "Mute / Unmute")],
                ["set_volume", L("Đặt âm lượng (%)", "Set Volume (%)")],
              ].map(([v, l]) => `<option value="${v}"${a.target === v ? " selected" : ""}>${l}</option>`).join("")}
            </select>
          </div>
          ${a.target === "set_volume" ? `<div class="field" style="max-width:180px"><label id="act-vol-lbl">${L("Mức", "Level")}: ${a.volume || 50}%</label><input id="act-vol" type="range" min="0" max="100" value="${a.volume || 50}"></div>` : ""}`;
        $("#act-media").addEventListener("change", (e) => { a.target = e.target.value; commitDeck(true); renderInspector(); });
        $("#act-vol")?.addEventListener("input", (e) => {
          a.volume = Number(e.target.value);
          const lbl = $("#act-vol-lbl");
          if (lbl) lbl.textContent = `${L("Mức", "Level")}: ${a.volume}%`;
          commitDeck(false);
        });
      } else if (a.kind === "app_audio") {
        const apps = st.audioApps || [];
        host.innerHTML = `
          <div class="field">
            <label>${L("Ứng dụng (VD: Spotify.exe)", "Application (e.g. Spotify.exe)")}</label>
            <input id="act-appaudio-name" type="text" list="audio-app-list" value="${escapeHtml(a.appName || "")}" placeholder="Spotify.exe, Discord.exe">
            <datalist id="audio-app-list">${apps.map((s) => `<option value="${escapeHtml(s.name)}">`).join("")}</datalist>
          </div>
          <div class="field" style="max-width:170px">
            <label>${L("Thao tác", "Action")}</label>
            <select id="act-appaudio-mode">
              <option value="mute"${(a.target || "mute") === "mute" ? " selected" : ""}>${L("Tắt / Mở tiếng", "Mute / Unmute")}</option>
              <option value="volume_up"${a.target === "volume_up" ? " selected" : ""}>${L("Tăng (+8%)", "Volume Up (+8%)")}</option>
              <option value="volume_down"${a.target === "volume_down" ? " selected" : ""}>${L("Giảm (-8%)", "Volume Down (-8%)")}</option>
              <option value="set_volume"${a.target === "set_volume" ? " selected" : ""}>${L("Đặt mức (%)", "Set Volume (%)")}</option>
            </select>
          </div>
          ${a.target === "set_volume" ? `<div class="field" style="max-width:95px"><label>${L("Mức %", "Level %")}</label><input id="act-appaudio-vol" type="number" min="0" max="100" value="${a.volume ?? 60}"></div>` : ""}`;
        $("#act-appaudio-name").addEventListener("input", (e) => { a.appName = e.target.value; commitDeck(false); });
        $("#act-appaudio-mode").addEventListener("change", (e) => { a.target = e.target.value; commitDeck(true); renderInspector(); });
        $("#act-appaudio-vol")?.addEventListener("input", (e) => { a.volume = Number(e.target.value); commitDeck(false); });
      } else if (a.kind === "audio_device") {
        const devs = st.audioDevices || [];
        host.innerHTML = `
          <div class="field">
            <label>${L("Thiết bị phát âm thanh", "Audio Output Device")}</label>
            <select id="act-adev">
              <option value="cycle"${(!a.target || a.target === "cycle") ? " selected" : ""}>${L("Xoay vòng Loa ↔ Tai nghe", "Cycle Speakers ↔ Headphones")}</option>
              ${devs.map((d) => `<option value="${escapeHtml(d.id)}"${a.target === d.id ? " selected" : ""}>${escapeHtml(d.name)}${d.default ? L(" (Đang dùng)", " (Active)") : ""}</option>`).join("")}
            </select>
          </div>`;
        $("#act-adev").addEventListener("change", (e) => { a.target = e.target.value; commitDeck(true); });
      } else if (a.kind === "soundboard") {
        const clips = st.soundClips || [];
        host.innerHTML = `
          <div class="field">
            <label>${L("File âm thanh (.mp3 / .wav)", "Audio File (.mp3 / .wav)")}</label>
            <div class="inline-row">
              <select id="act-snd-id">
                <option value="stop_all"${a.target === "stop_all" ? " selected" : ""}>${L("Dừng tất cả âm thanh", "Stop all sounds")}</option>
                ${clips.map((c) => `<option value="${escapeHtml(c.id)}"${a.target === c.id ? " selected" : ""}>${escapeHtml(c.name)}</option>`).join("")}
              </select>
              <label class="btn sm primary" style="margin:0">${L("+ Tải file", "+ Upload")}<input id="act-snd-up" type="file" accept=".mp3,.wav" hidden></label>
              <button type="button" class="btn sm" id="act-snd-play">${L("Nghe", "Play")}</button>
            </div>
          </div>
          <div class="field" style="max-width:90px"><label>${L("Âm lượng %", "Volume %")}</label><input id="act-snd-vol" type="number" min="10" max="100" value="${a.volume || 90}"></div>`;
        $("#act-snd-id").addEventListener("change", (e) => { a.target = e.target.value; commitDeck(true); });
        $("#act-snd-vol").addEventListener("input", (e) => { a.volume = Number(e.target.value) || 90; commitDeck(false); });
        $("#act-snd-play").addEventListener("click", () => {
          if (a.target === "stop_all") sendHost("stop_sounds");
          else if (a.target) sendHost("play_sound", { value: a.target, num: a.volume || 90 });
        });
        $("#act-snd-up").addEventListener("change", (e) => {
          const f = e.target.files && e.target.files[0];
          if (!f) return;
          e.target.value = "";
          const reader = new FileReader();
          reader.onload = () => {
            const b64 = String(reader.result || "").split(",")[1] || "";
            sendHost("upload_sound", { tileId: tile.id, name: f.name.replace(/\.[^.]+$/, ""), key: f.name, value: b64 });
          };
          reader.readAsDataURL(f);
        });
      } else if (a.kind === "obs") {
        const scenes = (st.telemetry && st.telemetry.obs && st.telemetry.obs.scenes) || [];
        const needsArgs = ["switch_scene", "toggle_mute", "toggle_source"].includes(a.target);
        host.innerHTML = `
          <div class="field" style="max-width:210px">
            <label>${L("Lệnh OBS Studio", "OBS Command")}</label>
            <select id="act-obs-t">
              ${[
                ["switch_scene", L("Chuyển Scene", "Switch Scene")],
                ["toggle_stream", L("Bật / Dừng Livestream", "Toggle Stream")],
                ["toggle_record", L("Bật / Dừng Ghi hình", "Toggle Record")],
                ["pause_record", L("Tạm dừng Ghi hình", "Pause Record")],
                ["save_replay", L("Lưu Replay Buffer", "Save Replay Buffer")],
                ["toggle_mute", L("Tắt / Mở nguồn âm", "Toggle Input Mute")],
                ["toggle_source", L("Hiện / Ẩn Source", "Toggle Source Visibility")],
              ].map(([v, l]) => `<option value="${v}"${a.target === v ? " selected" : ""}>${l}</option>`).join("")}
            </select>
          </div>
          ${needsArgs ? `
            <div class="field">
              <label>${a.target === "switch_scene" ? L("Tên Scene", "Scene Name") : a.target === "toggle_mute" ? L("Tên nguồn âm", "Input Name") : "Scene|Source"}</label>
              <input id="act-obs-arg" type="text" list="obs-scene-list" value="${escapeHtml(a.args || "")}" placeholder="${a.target === "toggle_source" ? "Main|Webcam" : "Main"}">
              <datalist id="obs-scene-list">${scenes.map((sc) => `<option value="${escapeHtml(sc)}">`).join("")}</datalist>
            </div>` : ""}`;
        $("#act-obs-t").addEventListener("change", (e) => { a.target = e.target.value; commitDeck(true); renderInspector(); });
        $("#act-obs-arg")?.addEventListener("input", (e) => { a.args = e.target.value; commitDeck(false); });
      } else if (a.kind === "ha") {
        host.innerHTML = `
          <div class="field"><label>Entity ID (Home Assistant)</label><input id="act-ha-ent" type="text" value="${escapeHtml(a.target || "")}" placeholder="light.desk, switch.fan"></div>
          <div class="field" style="max-width:150px"><label>${L("Thao tác", "Action")}</label>
            <select id="act-ha-srv">
              <option value="toggle"${(a.args || "toggle") === "toggle" ? " selected" : ""}>${L("Bật / Tắt (Toggle)", "Toggle")}</option>
              <option value="turn_on"${a.args === "turn_on" ? " selected" : ""}>${L("Luôn Bật", "Turn On")}</option>
              <option value="turn_off"${a.args === "turn_off" ? " selected" : ""}>${L("Luôn Tắt", "Turn Off")}</option>
            </select>
          </div>`;
        $("#act-ha-ent").addEventListener("input", (e) => { a.target = e.target.value; commitDeck(false); });
        $("#act-ha-srv").addEventListener("change", (e) => { a.args = e.target.value; commitDeck(true); });
      } else if (a.kind === "ai_quick") {
        host.innerHTML = `
          <div class="field" style="max-width:150px">
            <label>${L("Mẫu nhanh", "Quick Preset")}</label>
            <select id="act-ai-pre">
              <option value="">${L("Tự nhập lệnh…", "Custom prompt…")}</option>
              <option value="Dịch tự nhiên đoạn văn bản sau sang tiếng Việt:">${L("Dịch Anh → Việt", "Translate EN → VI")}</option>
              <option value="Translate the following text into natural English:">${L("Dịch Việt → Anh", "Translate → EN")}</option>
              <option value="${L("Sửa lỗi chính tả, ngữ pháp và viết lại gọn gàng hơn:", "Fix spelling, grammar, and rewrite concisely:")}">${L("Sửa chính tả", "Fix Grammar")}</option>
              <option value="${L("Tóm tắt ngắn gọn các ý chính của đoạn văn sau:", "Summarize the key points concisely:")}">${L("Tóm tắt gọn", "Summarize")}</option>
            </select>
          </div>
          <div class="field"><label>${L("Câu lệnh AI", "AI Prompt")}</label><input id="act-ai-txt" type="text" value="${escapeHtml(a.text || "")}" placeholder="${L("Dịch sang tiếng Anh…", "Translate to English…")}"></div>`;
        $("#act-ai-pre").addEventListener("change", (e) => {
          if (!e.target.value) return;
          a.text = e.target.value;
          $("#act-ai-txt").value = a.text;
          commitDeck(true);
        });
        $("#act-ai-txt").addEventListener("input", (e) => { a.text = e.target.value; commitDeck(false); });
      } else if (a.kind === "mic") {
        host.innerHTML = `
          <div class="field" style="max-width:220px"><label>${L("Chế độ Mic", "Mic Mode")}</label>
            <select id="act-mic">
              <option value="toggle"${(a.target || "toggle") === "toggle" ? " selected" : ""}>${L("Bật / Tắt (Toggle)", "Mute / Unmute (Toggle)")}</option>
              <option value="mute"${a.target === "mute" ? " selected" : ""}>${L("Luôn tắt Mic", "Always Mute")}</option>
              <option value="unmute"${a.target === "unmute" ? " selected" : ""}>${L("Luôn bật Mic", "Always Unmute")}</option>
            </select>
          </div>`;
        $("#act-mic").addEventListener("change", (e) => { a.target = e.target.value; commitDeck(true); });
      } else if (a.kind === "system") {
        host.innerHTML = `
          <div class="field" style="max-width:260px"><label>${L("Thao tác Windows", "Windows Action")}</label>
            <select id="act-sys">
              ${[
                ["lock", L("Khóa máy (Lock)", "Lock PC")],
                ["desktop", L("Hiện Desktop (Win+D)", "Show Desktop (Win+D)")],
                ["screenshot", L("Chụp màn hình (Win+Shift+S)", "Screenshot (Win+Shift+S)")],
                ["sleep", L("Chế độ ngủ (Sleep)", "Sleep")],
                ["shutdown", L("Tắt máy (Shutdown)", "Shutdown")],
              ].map(([v, l]) => `<option value="${v}"${a.target === v ? " selected" : ""}>${l}</option>`).join("")}
            </select>
          </div>`;
        $("#act-sys").addEventListener("change", (e) => {
          a.target = e.target.value;
          if (a.target === "sleep" || a.target === "shutdown") a.confirm = true;
          commitDeck(true);
          renderInspector();
        });
      } else if (a.kind === "minimize_app" || a.kind === "maximize_app" || a.kind === "close_app" || a.kind === "pin_window") {
        const apps = st.runningApps || [];
        host.innerHTML = `
          <div class="field">
            <label>${L("Ứng dụng mục tiêu (để trống = cửa sổ đang mở)", "Target App (blank = active window)")}</label>
            <input id="act-win-app" type="text" list="win-app-list" value="${escapeHtml(a.appName || "")}" placeholder="${L("Mặc định: cửa sổ đang mở · hoặc VD: chrome.exe", "Default: active window · or e.g. chrome.exe")}">
            <datalist id="win-app-list">${apps.map((n) => `<option value="${escapeHtml(n)}">`).join("")}</datalist>
          </div>
          ${a.kind === "maximize_app" ? `
            <div class="field" style="max-width:190px">
              <label>${L("Chế độ", "Mode")}</label>
              <select id="act-win-mode">
                <option value="toggle"${(a.target || "toggle") === "toggle" ? " selected" : ""}>${L("Phóng to / Khôi phục", "Maximize / Restore")}</option>
                <option value="maximize"${a.target === "maximize" ? " selected" : ""}>${L("Luôn phóng to", "Always Maximize")}</option>
              </select>
            </div>` : ""}`;
        $("#act-win-app").addEventListener("input", (e) => { a.appName = e.target.value; commitDeck(false); });
        $("#act-win-mode")?.addEventListener("change", (e) => { a.target = e.target.value; commitDeck(true); });
      } else if (a.kind === "switch_app") {
        const apps = st.runningApps || [];
        const mode = a.target === "focus" ? "focus" : "last";
        host.innerHTML = `
          <div class="field" style="max-width:210px">
            <label>${L("Kiểu chuyển", "Switch Mode")}</label>
            <select id="act-sw-mode">
              <option value="last"${mode === "last" ? " selected" : ""}>${L("App gần nhất (Alt+Tab)", "Previous App (Alt+Tab)")}</option>
              <option value="focus"${mode === "focus" ? " selected" : ""}>${L("Focus / Mở App cụ thể", "Focus / Launch Specific App")}</option>
            </select>
          </div>
          ${mode === "focus" ? `
            <div class="field">
              <label>${L("Tên App (VD: chrome.exe)", "App Name (e.g. chrome.exe)")}</label>
              <input id="act-sw-app" type="text" list="sw-app-list" value="${escapeHtml(a.appName || "")}" placeholder="chrome.exe, Spotify.exe…">
              <datalist id="sw-app-list">${apps.map((n) => `<option value="${escapeHtml(n)}">`).join("")}</datalist>
            </div>
            <div class="field" style="max-width:180px">
              <label>${L("Đường dẫn mở (tùy chọn)", "Launch Path (optional)")}</label>
              <input id="act-sw-path" type="text" value="${escapeHtml(a.args || "")}" placeholder="${L("Nếu chưa mở", "If not running")}">
            </div>` : `<div style="font-size:12px;color:var(--muted);padding-bottom:6px">${L("Bấm 1 chạm để đảo qua lại giữa 2 ứng dụng gần nhất.", "Tap once to toggle between your 2 latest apps.")}</div>`}`;
        $("#act-sw-mode").addEventListener("change", (e) => {
          a.target = e.target.value;
          if (a.target === "focus" && !a.appName) a.appName = (apps[0] || "chrome.exe");
          commitDeck(true);
          renderInspector();
        });
        $("#act-sw-app")?.addEventListener("input", (e) => { a.appName = e.target.value; commitDeck(false); });
        $("#act-sw-path")?.addEventListener("input", (e) => { a.args = e.target.value; commitDeck(false); });
      } else if (a.kind === "snap_window") {
        host.innerHTML = `
          <div class="field" style="max-width:270px">
            <label>${L("Vị trí cửa sổ", "Window Placement")}</label>
            <select id="act-snap">
              <option value="left"${(a.target || "left") === "left" ? " selected" : ""}>${L("Ghim nửa trái (Win+Left)", "Snap Left Half (Win+Left)")}</option>
              <option value="right"${a.target === "right" ? " selected" : ""}>${L("Ghim nửa phải (Win+Right)", "Snap Right Half (Win+Right)")}</option>
              <option value="monitor_left"${a.target === "monitor_left" ? " selected" : ""}>${L("Đẩy sang màn hình trái (Win+Shift+Left)", "Move to Left Monitor (Win+Shift+Left)")}</option>
              <option value="monitor_right"${a.target === "monitor_right" ? " selected" : ""}>${L("Đẩy sang màn hình phải (Win+Shift+Right)", "Move to Right Monitor (Win+Shift+Right)")}</option>
            </select>
          </div>`;
        $("#act-snap").addEventListener("change", (e) => { a.target = e.target.value; commitDeck(true); });
      } else if (a.kind === "switch_tab") {
        host.innerHTML = `
          <div class="field" style="max-width:260px">
            <label>${L("Thao tác Tab", "Tab Action")}</label>
            <select id="act-tab">
              <option value="next"${(a.target || "next") === "next" ? " selected" : ""}>${L("Tab tiếp theo (Ctrl+Tab)", "Next Tab (Ctrl+Tab)")}</option>
              <option value="prev"${a.target === "prev" ? " selected" : ""}>${L("Tab trước (Ctrl+Shift+Tab)", "Previous Tab (Ctrl+Shift+Tab)")}</option>
              <option value="new"${a.target === "new" ? " selected" : ""}>${L("Tab mới (Ctrl+T)", "New Tab (Ctrl+T)")}</option>
              <option value="close"${a.target === "close" ? " selected" : ""}>${L("Đóng Tab (Ctrl+W)", "Close Tab (Ctrl+W)")}</option>
              <option value="reopen"${a.target === "reopen" ? " selected" : ""}>${L("Mở lại Tab vừa đóng (Ctrl+Shift+T)", "Reopen Closed Tab (Ctrl+Shift+T)")}</option>
            </select>
          </div>`;
        $("#act-tab").addEventListener("change", (e) => { a.target = e.target.value; commitDeck(true); });
      } else if (a.kind === "virtual_desktop") {
        host.innerHTML = `
          <div class="field" style="max-width:270px">
            <label>${L("Thao tác Desktop ảo", "Virtual Desktop Action")}</label>
            <select id="act-vdesk">
              <option value="right"${(a.target || "right") === "right" ? " selected" : ""}>${L("Sang Desktop phải (Ctrl+Win+Right)", "Switch Right (Ctrl+Win+Right)")}</option>
              <option value="left"${a.target === "left" ? " selected" : ""}>${L("Sang Desktop trái (Ctrl+Win+Left)", "Switch Left (Ctrl+Win+Left)")}</option>
              <option value="overview"${a.target === "overview" ? " selected" : ""}>${L("Tổng quan cửa sổ (Win+Tab)", "Task View (Win+Tab)")}</option>
              <option value="new"${a.target === "new" ? " selected" : ""}>${L("Tạo Desktop mới (Ctrl+Win+D)", "New Desktop (Ctrl+Win+D)")}</option>
              <option value="close"${a.target === "close" ? " selected" : ""}>${L("Đóng Desktop hiện tại (Ctrl+Win+F4)", "Close Desktop (Ctrl+Win+F4)")}</option>
            </select>
          </div>`;
        $("#act-vdesk").addEventListener("change", (e) => { a.target = e.target.value; commitDeck(true); });
      } else if (a.kind === "webhook") {
        host.innerHTML = `
          <div class="field" style="max-width:96px"><label>Method</label>
            <select id="act-method">${["POST", "GET", "PUT", "PATCH", "DELETE"].map((m) => `<option value="${m}"${(a.method || "POST") === m ? " selected" : ""}>${m}</option>`).join("")}</select>
          </div>
          <div class="field"><label>URL</label><input id="act-wh-url" type="url" value="${escapeHtml(a.target || "")}" placeholder="http://127.0.0.1:8123/api/..."></div>
          <div class="field"><label>JSON Body</label><input id="act-wh-body" type="text" style="font-family:Consolas,monospace" value="${escapeHtml(a.body || "")}" placeholder="{}"></div>`;
        $("#act-method").addEventListener("change", (e) => { a.method = e.target.value; commitDeck(true); });
        $("#act-wh-url").addEventListener("input", (e) => { a.target = e.target.value; commitDeck(false); });
        $("#act-wh-body").addEventListener("input", (e) => { a.body = e.target.value; commitDeck(false); });
      } else if (a.kind === "pomodoro") {
        host.innerHTML = `
          <div class="field" style="max-width:220px"><label>${L("Hành động Pomodoro", "Pomodoro Action")}</label>
            <select id="act-pomo">
              <option value="toggle"${(a.target || "toggle") === "toggle" ? " selected" : ""}>${L("Bắt đầu / Tạm dừng", "Start / Pause")}</option>
              <option value="reset"${a.target === "reset" ? " selected" : ""}>${L("Đặt lại", "Reset")}</option>
              <option value="skip"${a.target === "skip" ? " selected" : ""}>${L("Chuyển pha (Tập trung / Nghỉ)", "Skip Phase (Focus / Break)")}</option>
            </select>
          </div>`;
        $("#act-pomo").addEventListener("change", (e) => { a.target = e.target.value; commitDeck(true); });
      } else if (a.kind === "folder") {
        host.innerHTML = `
          <div class="inline-row">
            <button type="button" class="btn sm primary" id="act-open-folder">${t("openFolder")}</button>
            <span style="font-size:12px;color:var(--muted)">${L("Nhấp đúp vào nút thư mục trên bàn phím cũng mở được bên trong.", "Double-click any folder key on the deck to enter it.")}</span>
          </div>`;
        $("#act-open-folder").addEventListener("click", () => {
          if (!a.target) a.target = uid("fld");
          deselectTile();
          openFolderInEditor(prof, a.target, tile.label);
        });
      } else if (a.kind === "page") {
        host.innerHTML = `
          <div class="field" style="max-width:240px"><label>${L("Trang đích", "Target Page")}</label>
            <select id="act-page">
              <option value="overview"${a.target === "overview" ? " selected" : ""}>${L("Trang 1 · Tổng quan", "Page 1 · Overview")}</option>
              <option value="next"${a.target === "next" ? " selected" : ""}>${L("Trang tiếp theo", "Next Page")}</option>
              <option value="prev"${a.target === "prev" ? " selected" : ""}>${L("Trang trước", "Previous Page")}</option>
              ${prof.pages.map((p) => `<option value="${escapeHtml(p.id)}"${a.target === p.id ? " selected" : ""}>${escapeHtml(p.name)}</option>`).join("")}
            </select>
          </div>`;
        $("#act-page").addEventListener("change", (e) => { a.target = e.target.value; commitDeck(true); });
      } else if (a.kind === "profile") {
        host.innerHTML = `
          <div class="field" style="max-width:240px"><label>${L("Profile đích", "Target Profile")}</label>
            <select id="act-prof">
              ${st.deck.profiles.map((p) => `<option value="${escapeHtml(p.id)}"${a.target === p.id ? " selected" : ""}>${escapeHtml(p.name)}</option>`).join("")}
            </select>
          </div>`;
        $("#act-prof").addEventListener("change", (e) => { a.target = e.target.value; commitDeck(true); });
      } else if (a.kind === "macro") {
        a.steps = a.steps || [];
        const stepSummary = a.steps.map((s, i) => `${i + 1}:${s.action?.combo || s.action?.target || s.action?.kind || ""}`).join(" → ");
        host.innerHTML = `
          <div class="field">
            <label>${L(`Chuỗi Macro (${a.steps.length} bước)`, `Macro Steps (${a.steps.length})`)}: <span style="color:var(--text)">${escapeHtml(stepSummary || L("Chưa có bước", "No steps yet"))}</span></label>
            <div class="inline-row">
              <select id="ms-add-kind" style="max-width:110px">
                <option value="hotkey">${L("Phím tắt", "Hotkey")}</option>
                <option value="text">${L("Gõ chữ", "Text")}</option>
                <option value="app">${L("Mở App", "Open App")}</option>
                <option value="url">${L("Mở Web", "Open URL")}</option>
                <option value="media">Media</option>
              </select>
              <input id="ms-add-val" type="text" placeholder="${L("VD: Ctrl+S hoặc https://…", "e.g. Ctrl+S or https://…")}">
              <input id="ms-add-delay" type="number" min="0" max="10000" step="50" value="150" style="max-width:74px" title="${L("Độ trễ (ms)", "Delay (ms)")}">
              <button type="button" class="btn sm" id="ms-add-btn">${L("+ Thêm", "+ Add")}</button>
              ${a.steps.length ? `<button type="button" class="btn sm danger" id="ms-pop-btn">${L("Bớt", "Pop")}</button>` : ""}
            </div>
          </div>`;
        $("#ms-add-btn").addEventListener("click", () => {
          if (a.steps.length >= 20) return;
          const k = $("#ms-add-kind").value;
          const v = $("#ms-add-val").value.trim();
          const d = Math.max(0, Number($("#ms-add-delay").value) || 0);
          const sa = defaultActionForKind(k, prof);
          if (v) {
            if (k === "hotkey") sa.combo = v;
            else if (k === "text") sa.text = v;
            else sa.target = v;
          }
          a.steps.push({ delayMs: d, action: sa });
          commitDeck(true);
          renderInspector();
        });
        $("#ms-pop-btn")?.addEventListener("click", () => {
          a.steps.pop();
          commitDeck(true);
          renderInspector();
        });
      }
    }

    // --- Interactive Device Preview Modal ---
    function openPreviewModal(initialView) {
      st.previewOpen = true;
      st.previewView = initialView || "deck";
      st.previewPageIndex = st.pageIndex;
      st.previewFolderStack = [...st.folderStack];
      st.previewBoardCtrl = null;
      $("#preview-modal").hidden = false;
      applyPreviewDevice(st.previewDevice);
      renderPreviewContent();
    }

    function closePreviewModal() {
      st.previewOpen = false;
      st.previewBoardCtrl = null;
      $("#preview-modal").hidden = true;
    }

    function applyPreviewDevice(devKey) {
      const preset = DEVICE_PRESETS[devKey] || DEVICE_PRESETS["phone-land"];
      st.previewDevice = devKey;
      const bezel = $("#pv-bezel");
      bezel.style.width = preset.w + "px";
      bezel.style.height = preset.h + "px";
      bezel.classList.toggle("sh-preview-portrait", preset.portrait);
      $("#pv-size-chip").textContent = `${preset.w} × ${preset.h}`;
      $("#pv-device-btns").querySelectorAll("[data-pv-dev]").forEach((b) => {
        b.classList.toggle("active", b.dataset.pvDev === devKey);
      });
    }

    function renderPreviewContent(animCls) {
      const prof = currentProfile();
      if (!prof) return;
      const pages = prof.pages || [];
      st.previewPageIndex = Math.max(0, Math.min(st.previewPageIndex, Math.max(0, pages.length - 1)));
      const curSlot = st.previewView === "board" ? 0 : st.previewPageIndex + 1;

      $("#pv-host-pill").textContent = `● ${st.hostName}`;

      // Top quick page buttons inside Preview toolbar
      const topBtns = $("#pv-page-btns");
      const boardLbl = L("Trang 1 · Tổng quan", "Page 1 · Overview");
      topBtns.innerHTML =
        `<button type="button" class="btn sm${st.previewView === "board" ? " active" : ""}" data-pv-board="1">${boardLbl}</button>` +
        pages.map((pg, i) => `<button type="button" class="btn sm${st.previewView === "deck" && i === st.previewPageIndex ? " active" : ""}" data-pv-pg="${i}">${escapeHtml(pg.name)}</button>`).join("");

      const goPreviewBoard = () => {
        if (st.previewView === "board" && st.previewFolderStack.length === 0) return;
        st.previewView = "board";
        st.previewFolderStack = [];
        st.previewBoardCtrl = null;
        renderPreviewContent("anim-slide-prev");
      };
      const goPreviewPage = (idx) => {
        if (st.previewView === "deck" && idx === st.previewPageIndex && st.previewFolderStack.length === 0) return;
        const cls = idx + 1 > curSlot ? "anim-slide-next" : "anim-slide-prev";
        st.previewView = "deck";
        st.previewPageIndex = idx;
        st.previewFolderStack = [];
        st.previewBoardCtrl = null;
        renderPreviewContent(cls);
      };

      topBtns.querySelector("[data-pv-board]")?.addEventListener("click", goPreviewBoard);
      topBtns.querySelectorAll("[data-pv-pg]").forEach((b) => {
        b.addEventListener("click", () => goPreviewPage(Number(b.dataset.pvPg)));
      });

      // Bottom circular page indicator dots inside phone bezel (mirrors real phone UI)
      const pager = $("#pv-pager");
      pager.innerHTML =
        `<button type="button" class="pv-page-dot${st.previewView === "board" ? " active" : ""}" data-pv-b="1" aria-label="${boardLbl}" title="${boardLbl}"></button>` +
        pages.map((pg, i) => `<button type="button" class="pv-page-dot${st.previewView === "deck" && i === st.previewPageIndex ? " active" : ""}" data-pv-p="${i}" aria-label="${escapeHtml(pg.name)}" title="${escapeHtml(pg.name)}"></button>`).join("");
      pager.querySelector("[data-pv-b]")?.addEventListener("click", goPreviewBoard);
      pager.querySelectorAll("[data-pv-p]").forEach((b) => {
        b.addEventListener("click", () => goPreviewPage(Number(b.dataset.pvP)));
      });

      const screen = $("#pv-screen");
      const crumb = $("#pv-folder-crumb");

      if (st.previewView === "board") {
        crumb.hidden = true;
        if (!st.previewBoardCtrl && typeof StatHopBoard !== "undefined") {
          st.previewBoardCtrl = StatHopBoard.mount(screen, {
            onWeatherRefresh: () => sendHost("board_weather_refresh"),
            onPomodoro: (mode) => sendHost("board_pomodoro", { value: mode }),
            onMicToggle: () => sendHost("board_mic"),
            onMedia: (target) => sendHost("board_media", { value: target }),
          });
        }
        updatePreviewLive();
        if (animCls) playAnim(screen, animCls);
        return;
      }

      // Render interactive Deck Grid inside bezel
      st.previewBoardCtrl = null;
      let gridSpec = prof.grid;
      let tiles = (pages[st.previewPageIndex] && pages[st.previewPageIndex].tiles) || [];
      if (st.previewFolderStack.length > 0 && prof.folders) {
        const fid = st.previewFolderStack[st.previewFolderStack.length - 1];
        if (prof.folders[fid]) {
          gridSpec = prof.folders[fid].grid || prof.grid;
          tiles = prof.folders[fid].tiles || [];
          crumb.hidden = false;
          crumb.textContent = `← ${t("btnBack")} · ${prof.folders[fid].name || fid}`;
        } else {
          crumb.hidden = true;
        }
      } else {
        crumb.hidden = true;
      }

      screen.innerHTML = `<div class="pv-grid-wrap"><div class="pv-grid" id="pv-grid"></div></div>`;
      const grid = $("#pv-grid");
      const pCols = gridSpec.cols || 5;
      const pRows = gridSpec.rows || 3;
      grid.style.setProperty("--cols", String(pCols));
      grid.style.setProperty("--rows", String(pRows));
      fitPreviewSquareGrid(pCols, pRows);
      const pvOccupied = new Set();

      for (const tile of tiles) {
        const cs = tile.colSpan || 1;
        const rs = tile.rowSpan || 1;
        for (let r = tile.row; r < tile.row + rs; r++) {
          for (let c = tile.col; c < tile.col + cs; c++) pvOccupied.add(`${c},${r}`);
        }
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "pv-tile";
        btn.dataset.color = tile.color || "slate";
        btn.style.gridColumn = `${tile.col + 1} / span ${tile.colSpan || 1}`;
        btn.style.gridRow = `${tile.row + 1} / span ${tile.rowSpan || 1}`;
        applyStudioTileStyle(btn, tile.style);
        const isSlider = Boolean(tile.slider && tile.slider.kind);
        const liveKind = !isSlider && tile.live && tile.live.kind;
        if (liveKind) {
          btn.dataset.pvLive = liveKind;
          btn.classList.add("is-live");
        }
        const bgUrl = !isSlider ? customBgUrl(tile.icon) : "";
        if (bgUrl) {
          btn.classList.add("has-bg-img");
          if (!tile.label && !tile.sublabel && !liveKind) btn.classList.add("no-label");
        }
        const bgImg = bgUrl ? `<img class="ed-bg-img" src="${bgUrl}" alt="" draggable="false">` : "";

        if (isSlider) {
          btn.innerHTML = `
            <div class="pv-tile-lbl">${escapeHtml(tile.label || tile.slider.kind)}</div>
            <div class="ed-slider-bar"><div class="ed-slider-fill" style="width:60%"></div></div>
            <div class="pv-tile-sub">${L("Kéo / bấm để chỉnh", "Drag / tap to adjust")}</div>
          `;
        } else if (liveKind) {
          const info = liveDisplayFor(liveKind);
          btn.innerHTML = `
            ${bgImg}
            ${bgUrl ? "" : `<div class="tile-icon">${renderStudioIcon(tile.icon, liveKind)}</div>`}
            <div class="pv-tile-val">${escapeHtml(info.val || "--")}</div>
            <div class="pv-tile-lbl">${escapeHtml(tile.label || liveKind.toUpperCase())}</div>
            <div class="pv-tile-sub">${escapeHtml(info.sub || "")}</div>
          `;
        } else if (bgUrl) {
          btn.innerHTML = `
            ${bgImg}
            ${(tile.label || tile.sublabel) ? `<div class="tile-bg-overlay">
              ${tile.label ? `<div class="pv-tile-lbl">${escapeHtml(tile.label)}</div>` : ""}
              ${tile.sublabel ? `<div class="pv-tile-sub">${escapeHtml(tile.sublabel)}</div>` : ""}
            </div>` : ""}
          `;
        } else {
          btn.innerHTML = `
            <div class="tile-icon">${renderStudioIcon(tile.icon, tile.action ? tile.action.kind : "zap")}</div>
            <div class="pv-tile-lbl">${escapeHtml(tile.label)}</div>
            ${tile.sublabel ? `<div class="pv-tile-sub">${escapeHtml(tile.sublabel)}</div>` : ""}
          `;
        }

        btn.addEventListener("click", () => {
          const act = tile.action || { kind: "none" };
          if (act.kind === "folder" && act.target) {
            st.previewFolderStack.push(act.target);
            renderPreviewContent("anim-zoom-in");
            return;
          }
          if (act.kind === "back") {
            st.previewFolderStack.pop();
            renderPreviewContent("anim-zoom-out");
            return;
          }
          if (act.kind === "page") {
            let cls = "anim-slide-next";
            if (act.target === "overview" || act.target === "board") {
              st.previewView = "board"; st.previewFolderStack = []; st.previewBoardCtrl = null;
              cls = "anim-slide-prev";
            } else {
              const idx = pages.findIndex((p) => p.id === act.target);
              if (idx >= 0) {
                cls = idx > st.previewPageIndex ? "anim-slide-next" : "anim-slide-prev";
                st.previewPageIndex = idx;
              } else if (act.target === "next") {
                st.previewPageIndex = (st.previewPageIndex + 1) % Math.max(1, pages.length);
                cls = "anim-slide-next";
              } else if (act.target === "prev") {
                st.previewPageIndex = (st.previewPageIndex - 1 + pages.length) % Math.max(1, pages.length);
                cls = "anim-slide-prev";
              }
            }
            renderPreviewContent(cls);
            return;
          }
          if (act.kind === "profile" && act.target) {
            st.profileId = act.target;
            st.previewPageIndex = 0;
            st.previewFolderStack = [];
            renderEditor();
            renderPreviewContent();
            return;
          }
          if (act.kind !== "none") {
            btn.classList.add("flash-ok");
            setTimeout(() => btn.classList.remove("flash-ok"), 320);
            sendHost("test_action", { tileAction: act });
          }
        });
        grid.appendChild(btn);
      }
      for (let r = 0; r < pRows; r++) {
        for (let c = 0; c < pCols; c++) {
          if (pvOccupied.has(`${c},${r}`)) continue;
          const empty = document.createElement("div");
          empty.className = "pv-slot-empty";
          empty.style.gridColumn = String(c + 1);
          empty.style.gridRow = String(r + 1);
          grid.appendChild(empty);
        }
      }
      updatePreviewLive();
      if (animCls) playAnim(screen, animCls);
      requestAnimationFrame(() => fitPreviewSquareGrid(pCols, pRows));
    }

    function updatePreviewLive() {
      if (!st.previewOpen) return;
      if (st.previewBoardCtrl) {
        st.previewBoardCtrl.update({ tel: st.telemetry, host: st.hostName, online: true, lang: st.lang, widgets: st.settings ? st.settings.boardWidgets : null });
        return;
      }
      document.querySelectorAll("#pv-grid [data-pv-live]").forEach((el) => {
        const kind = el.dataset.pvLive;
        const info = liveDisplayFor(kind);
        const v = el.querySelector(".pv-tile-val");
        const s = el.querySelector(".pv-tile-sub");
        if (v && info.val) v.textContent = info.val;
        if (s) s.textContent = info.sub || "";
        if (kind === "mic" && st.telemetry && st.telemetry.micOk) {
          el.classList.toggle("live-mic-muted", Boolean(st.telemetry.micMuted));
          el.classList.toggle("live-mic-open", !st.telemetry.micMuted);
        }
      });
    }

    // --- Global Keyboard Handler (Hotkey Recorder + Escape to close modals) ---
    window.addEventListener("keydown", (e) => {
      if (st.recordingHotkey) {
        e.preventDefault();
        e.stopPropagation();
        const combo = formatRecordedHotkey(e);
        if (!combo) return;
        const tile = currentTile();
        if (tile && tile.action && tile.action.kind === "hotkey") {
          tile.action.combo = combo;
          st.recordingHotkey = false;
          commitDeck(true);
          renderTileModal();
        }
        return;
      }
      if (e.ctrlKey && !e.altKey && !e.shiftKey && e.key.toLowerCase() === "b") {
        const tag = (e.target && e.target.tagName) || "";
        if (tag !== "INPUT" && tag !== "TEXTAREA" && tag !== "SELECT") {
          e.preventDefault();
          setSidebarHidden(!st.sidebarHidden);
          return;
        }
      }
      if (e.key === "Escape") {
        if (st.templatesOpen) closeTemplatesModal();
        else if (st.profileModalMode) closeProfileModal();
        else if (st.previewOpen) closePreviewModal();
        else if (st.selectedTileId) deselectTile();
      }
    });

    // --- Devices & Settings ---
    function renderDevices() {
      const netSel = $("#dev-network");
      if (netSel) {
        netSel.innerHTML = st.networks.map((n) =>
          `<option value="${escapeHtml(n.name)}"${n.name === st.activeNetwork ? " selected" : ""}>${escapeHtml(n.name)} (${n.ip}${n.tailnet ? " · Tailscale" : ""})</option>`
        ).join("");
      }

      const qrImg = $("#dev-qr");
      const codeEl = $("#dev-digits");
      const addrEl = $("#dev-address");
      if (st.pairing) {
        qrImg.src = st.pairing.qrDataUrl || "";
        qrImg.hidden = !st.pairing.qrDataUrl;
        codeEl.textContent = st.pairing.digits || "--- ---";
        addrEl.textContent = "http://" + st.pairing.address;
      } else {
        qrImg.hidden = true;
        codeEl.textContent = "--- ---";
        addrEl.textContent = st.activeAddress ? ("http://" + st.activeAddress) : "--";
      }

      const list = $("#dev-list");
      if (!st.devices.length) {
        list.innerHTML = `<p class="desc">${L("Chưa có thiết bị nào được ghép đôi. Quét mã QR hoặc nhập mã 6 số trên điện thoại/tablet cùng mạng Wi-Fi hoặc Tailscale.", "No paired devices yet. Scan the QR code or enter the 6-digit code on a phone/tablet on the same Wi-Fi or Tailscale network.")}</p>`;
        return;
      }
      list.innerHTML = "";
      const profs = (st.deck && st.deck.profiles) || [];
      for (const dev of st.devices) {
        const row = document.createElement("div");
        row.className = "device-row";
        row.innerHTML = `
          <span class="dot${dev.online ? " online" : ""}"></span>
          <div class="device-meta">
            <div class="device-name">${escapeHtml(dev.label)}</div>
            <div class="device-sub">${dev.online ? L("Đang online", "Online") : L("Đã ghi nhớ", "Remembered")} · ${dev.access === "view" ? t("accessView") : t("accessFull")}</div>
          </div>
          <select class="dev-prof" title="Multi-Deck Profile" style="width:auto;max-width:140px;padding:4px 8px;font-size:12px">
            <option value=""${!dev.assignedProfileId ? " selected" : ""}>${L("Theo PC (Tự động)", "Follow PC (Auto)")}</option>
            ${profs.map((p) => `<option value="${escapeHtml(p.id)}"${dev.assignedProfileId === p.id ? " selected" : ""}>${escapeHtml(p.name)}</option>`).join("")}
          </select>
          <select class="dev-acc" style="width:auto;padding:4px 8px;font-size:12px">
            <option value="full"${dev.access === "full" ? " selected" : ""}>${t("accessFull")}</option>
            <option value="view"${dev.access === "view" ? " selected" : ""}>${t("accessView")}</option>
          </select>
          <button type="button" class="btn sm danger dev-rev">${t("revoke")}</button>
        `;
        row.querySelector(".dev-prof").addEventListener("change", (e) => {
          sendHost("set_device_profile", { id: dev.id, key: dev.pubKey || "", value: e.target.value });
        });
        row.querySelector(".dev-acc").addEventListener("change", (e) => {
          sendHost("set_device_access", { id: dev.id, key: dev.pubKey || "", value: e.target.value });
        });
        row.querySelector(".dev-rev").addEventListener("click", () => {
          sendHost("revoke_device", { id: dev.id, key: dev.pubKey || "" });
        });
        list.appendChild(row);
      }
    }

    function renderSettings() {
      if (!st.settings) return;
      const s = st.settings;
      $("#set-lang").value = s.language || "vi";
      $("#set-port").value = s.port || 47880;
      $("#set-startup").checked = Boolean(s.startWithWindows);
      $("#set-tray").checked = Boolean(s.closeToTray);
      $("#set-awake").checked = Boolean(s.keepPhoneAwake);
      $("#set-haptic").checked = Boolean(s.hapticFeedback);
      $("#set-confirm").checked = Boolean(s.confirmDangerous);
      $("#set-pomo-work").value = s.pomodoroWorkMin || 25;
      $("#set-pomo-break").value = s.pomodoroBreakMin || 5;
      $("#set-wx-city").value = s.weatherCity || "Hà Nội";
      $("#set-wx-unit").value = s.weatherUnit || "C";
      $("#set-wx-lat").value = s.weatherLat ?? 21.0285;
      $("#set-wx-lon").value = s.weatherLon ?? 105.8542;

      const bw = s.boardWidgets || { clock: true, weather: true, pomodoro: true, computer: true, media: true, status: true };
      $("#set-w-clock").checked = bw.clock !== false;
      $("#set-w-weather").checked = bw.weather !== false;
      $("#set-w-pomo").checked = bw.pomodoro !== false;
      $("#set-w-pc").checked = bw.computer !== false;
      $("#set-w-media").checked = bw.media !== false;
      $("#set-w-status").checked = bw.status !== false;

      $("#set-obs-en").checked = Boolean(s.obsEnabled);
      $("#set-obs-url").value = s.obsUrl || "ws://127.0.0.1:4455";
      $("#set-obs-pass").value = s.obsPassword || "";
      $("#set-ha-en").checked = Boolean(s.haEnabled);
      $("#set-ha-url").value = s.haUrl || "";
      $("#set-ha-tok").value = s.haToken || "";
      $("#set-ai-prov").value = s.aiProvider || "gemini";
      $("#set-ai-model").value = s.aiModel || "gemini-2.5-flash";
      $("#set-ai-key").value = s.aiKey || "";
      $("#set-ai-url").value = s.aiBaseUrl || "";
      $("#set-upd-repo").value = s.updateRepo || "";
      $("#set-ver-badge").textContent = "v" + (st.appVersion || "2.0.0");
      $("#set-packs-info").textContent = L(
        `Gói icon: ${(st.iconPacks || []).length} · Soundboard: ${(st.soundClips || []).length} clip`,
        `Icon packs: ${(st.iconPacks || []).length} · Soundboard: ${(st.soundClips || []).length} clips`
      );
    }

    // --- Collapsible Left Taskbar (Sidebar) ---
    function setSidebarHidden(hidden) {
      st.sidebarHidden = Boolean(hidden);
      $("#app-layout")?.classList.toggle("sidebar-hidden", st.sidebarHidden);
      try { localStorage.setItem("deckhop_sidebar_hidden", st.sidebarHidden ? "1" : "0"); } catch {}
      requestAnimationFrame(() => fitEditorSquareGrid());
      setTimeout(() => fitEditorSquareGrid(), 200);
    }

    $("#btn-hide-sidebar")?.addEventListener("click", () => setSidebarHidden(true));
    document.querySelectorAll("[data-show-sidebar]").forEach((btn) => {
      btn.addEventListener("click", () => setSidebarHidden(false));
    });
    setSidebarHidden(st.sidebarHidden);

    // --- Event Bindings ---
    document.querySelectorAll(".nav-btn").forEach((b) => {
      b.addEventListener("click", () => switchPage(b.dataset.nav));
    });

    $("#btn-go-wx-settings")?.addEventListener("click", () => switchPage("settings"));
    $("#btn-go-deck-editor")?.addEventListener("click", () => switchPage("deck"));
    $("#btn-preview-board")?.addEventListener("click", () => openPreviewModal("board"));
    $("#btn-open-preview")?.addEventListener("click", () => openPreviewModal("deck"));

    // Elgato Right Rail & Bottom Inspector static bindings
    $("#rail-tabs").querySelectorAll("[data-rtab]").forEach((btn) => {
      btn.addEventListener("click", () => switchRailTab(btn.dataset.rtab));
    });
    $("#rail-action-search").addEventListener("input", (e) => {
      st.railActionQuery = e.target.value;
      renderActionRail();
    });
    $("#rail-icon-search").addEventListener("input", (e) => {
      st.iconFilterQuery = e.target.value;
      renderIconRail();
    });
    const handleBgFilePick = (e) => {
      const file = e.target.files && e.target.files[0];
      if (!file) return;
      e.target.value = "";
      const sel = currentTile();
      if (!sel) { showToast(L("Hãy chọn 1 nút trên bàn phím trước khi tải ảnh nền", "Select a key on the deck before uploading a background photo")); return; }
      prepareUploadImage(file, (b64, mime) => {
        sendHost("upload_icon", { tileId: sel.id, value: b64, key: mime });
      });
    };
    $("#insp-upload-bg").addEventListener("change", handleBgFilePick);
    $("#rail-upload-bg").addEventListener("change", handleBgFilePick);
    $("#rail-import-pack").addEventListener("change", (e) => {
      const f = e.target.files && e.target.files[0];
      if (!f) return;
      e.target.value = "";
      importPackFile(f);
    });
    $("#insp-open-icons").addEventListener("click", () => switchRailTab("icons"));
    $("#insp-key-preview").addEventListener("click", () => switchRailTab("icons"));
    $("#deck-frame-wrap").addEventListener("click", (e) => {
      if (e.target.id === "deck-frame-wrap") deselectTile();
    });
    if (typeof ResizeObserver !== "undefined" && $("#deck-frame-wrap")) {
      new ResizeObserver(() => fitEditorSquareGrid()).observe($("#deck-frame-wrap"));
    }

    // Device Preview Modal chrome controls
    $("#pv-close").addEventListener("click", closePreviewModal);
    $("#preview-modal").addEventListener("click", (e) => {
      if (e.target.id === "preview-modal") closePreviewModal();
    });
    $("#pv-device-btns").querySelectorAll("[data-pv-dev]").forEach((btn) => {
      btn.addEventListener("click", () => {
        applyPreviewDevice(btn.dataset.pvDev);
        if (st.previewView === "deck") {
          setTimeout(() => renderPreviewContent(), 220);
        }
      });
    });

    window.addEventListener("resize", () => {
      fitEditorSquareGrid();
      if (st.previewOpen && st.previewView === "deck") {
        const prof = currentProfile();
        if (prof) fitPreviewSquareGrid(prof.grid.cols || 5, prof.grid.rows || 3);
      }
    });
    $("#pv-folder-crumb").addEventListener("click", () => {
      st.previewFolderStack.pop();
      renderPreviewContent("anim-zoom-out");
    });

    $("#ed-profile").addEventListener("change", (e) => {
      st.profileId = e.target.value;
      st.lastServerActiveProfileId = st.profileId;
      st.pageIndex = 0;
      st.folderStack = [];
      st.selectedTileId = "";
      st.deck.activeProfileId = st.profileId;
      commitDeck(true);
      renderEditor();
    });

    function openProfileModal(mode) {
      const prof = currentProfile();
      if (mode === "rename" && !prof) return;
      st.profileModalMode = mode;
      const input = $("#prof-modal-input");
      $("#prof-modal-title").textContent = mode === "rename" ? L("Đổi tên Profile", "Rename Profile") : L("Tạo Profile mới", "Create New Profile");
      $("#prof-modal-save").textContent = mode === "rename" ? L("Lưu Profile", "Save Profile") : L("Tạo Profile", "Create Profile");
      input.value = mode === "rename" ? (prof.name || "") : `Profile ${(st.deck && st.deck.profiles ? st.deck.profiles.length : 0) + 1}`;
      $("#profile-modal").hidden = false;
      requestAnimationFrame(() => {
        input.focus();
        input.select();
      });
    }

    function closeProfileModal() {
      st.profileModalMode = "";
      $("#profile-modal").hidden = true;
    }

    function openTemplatesModal() {
      st.templatesOpen = true;
      st.selectedTemplates.clear();
      renderTemplatesModal();
      $("#templates-modal").hidden = false;
    }

    function closeTemplatesModal() {
      st.templatesOpen = false;
      st.selectedTemplates.clear();
      $("#templates-modal").hidden = true;
    }

    function renderTemplatesModal() {
      const grid = $("#tpl-grid");
      const summary = $("#tpl-sel-summary");
      const btnBatch = $("#tpl-install-selected");
      if (!grid) return;

      const installedIds = new Set(((st.deck && st.deck.profiles) || []).map((p) => p.id));
      const templates = st.templates || [];
      if (!templates.length) {
        grid.innerHTML = `<div style="font-size:12.5px;color:var(--muted)">${L("Chưa có mẫu công việc.", "No workflow templates available.")}</div>`;
        return;
      }

      grid.innerHTML = templates.map((tpl) => {
        const isSel = st.selectedTemplates.has(tpl.id);
        const isInstalled = installedIds.has("tpl-" + tpl.id);
        const tplName = st.lang === "en" && tpl.nameEn ? tpl.nameEn : tpl.name;
        const tplDesc = st.lang === "en" && tpl.descriptionEn ? tpl.descriptionEn : tpl.description;
        const tplCat = st.lang === "en" && tpl.categoryEn ? tpl.categoryEn : tpl.category;
        const tplHighs = (st.lang === "en" && tpl.highlightsEn && tpl.highlightsEn.length) ? tpl.highlightsEn : (tpl.highlights || []);
        const keysMeta = `${tpl.tileCount} ${L("nút", "keys")}${tpl.pageCount > 1 ? ` (${tpl.pageCount} ${L("trang", "pages")})` : ""}`;
        return `
          <div class="tpl-card${isSel ? " selected" : ""}" data-tpl-card="${escapeHtml(tpl.id)}">
            <div class="tpl-head">
              <div class="tpl-ico">${renderSvgMarkup(tpl.icon || "zap")}</div>
              <div class="tpl-meta">
                <div class="tpl-title">${escapeHtml(tplName)}</div>
                <div class="tpl-proc">${escapeHtml(tpl.appLabel)} · ${keysMeta}</div>
              </div>
              <input type="checkbox" class="tpl-chk" data-tpl-chk="${escapeHtml(tpl.id)}"${isSel ? " checked" : ""} style="width:16px;height:16px;accent-color:var(--accent);cursor:pointer">
            </div>
            <div class="tpl-desc">${escapeHtml(tplDesc)}</div>
            <div class="tpl-chips">
              ${tplHighs.map((h) => `<span class="tpl-chip">${escapeHtml(h)}</span>`).join("")}
            </div>
            <div class="tpl-foot">
              ${isInstalled ? `<span class="tpl-badge-done">${L("Đã có trong Deck", "Added")}</span>` : `<span style="font-size:11px;color:var(--muted)">${escapeHtml(tplCat)}</span>`}
              <button type="button" class="btn xs primary" data-tpl-add="${escapeHtml(tpl.id)}">${isInstalled ? L("+ Thêm bản nữa", "+ Add copy") : L("+ Thêm ngay", "+ Add now")}</button>
            </div>
          </div>`;
      }).join("");

      const updateBatchBtn = () => {
        const n = st.selectedTemplates.size;
        if (btnBatch) {
          btnBatch.disabled = n === 0;
          btnBatch.textContent = n > 0 ? L(`Thêm ${n} mẫu đã chọn`, `Add ${n} selected`) : L("Thêm mẫu đã chọn", "Add Selected");
        }
        if (summary) {
          summary.textContent = n > 0
            ? L(`Đã chọn ${n} bộ phím tắt công việc`, `Selected ${n} workflow templates`)
            : L("Chọn 1 hoặc nhiều mẫu, hoặc bấm Thêm ngay trên từng thẻ", "Select one or more templates, or click Add now on any card");
        }
      };
      updateBatchBtn();

      grid.querySelectorAll("[data-tpl-chk]").forEach((chk) => {
        chk.addEventListener("change", () => {
          const id = chk.dataset.tplChk;
          if (chk.checked) st.selectedTemplates.add(id);
          else st.selectedTemplates.delete(id);
          chk.closest(".tpl-card")?.classList.toggle("selected", chk.checked);
          updateBatchBtn();
        });
      });

      grid.querySelectorAll("[data-tpl-add]").forEach((btn) => {
        btn.addEventListener("click", () => {
          sendHost("install_templates", { values: [btn.dataset.tplAdd] });
          closeTemplatesModal();
        });
      });
    }

    $("#btn-templates")?.addEventListener("click", openTemplatesModal);
    $("#tpl-modal-close")?.addEventListener("click", closeTemplatesModal);
    $("#tpl-modal-cancel")?.addEventListener("click", closeTemplatesModal);
    $("#templates-modal")?.addEventListener("click", (e) => {
      if (e.target.id === "templates-modal") closeTemplatesModal();
    });
    $("#tpl-install-selected")?.addEventListener("click", () => {
      const ids = [...st.selectedTemplates];
      if (!ids.length) return;
      sendHost("install_templates", { values: ids });
      closeTemplatesModal();
    });

    $("#btn-rename-profile").addEventListener("click", () => openProfileModal("rename"));
    $("#btn-add-profile").addEventListener("click", () => openProfileModal("create"));
    $("#prof-modal-close").addEventListener("click", closeProfileModal);
    $("#prof-modal-cancel").addEventListener("click", closeProfileModal);
    $("#profile-modal").addEventListener("click", (e) => {
      if (e.target.id === "profile-modal") closeProfileModal();
    });
    $("#prof-modal-form").addEventListener("submit", (e) => {
      e.preventDefault();
      if (!st.deck) return;
      const name = $("#prof-modal-input").value.trim().slice(0, 40);
      if (!name) {
        showToast(L("Tên Profile không được để trống", "Profile name cannot be empty"));
        return;
      }
      if (st.profileModalMode === "rename") {
        const res = renameProfileInDeck(st.deck, st.profileId, name);
        if (res.ok) {
          commitDeck(true);
          renderEditor();
          if (st.previewOpen) renderPreviewContent();
          showToast(L(`Đã đổi tên Profile thành "${res.name}"`, `Renamed profile to "${res.name}"`));
        }
      } else if (st.profileModalMode === "create") {
        const p = {
          id: uid("prof"),
          name,
          grid: { cols: 5, rows: 3 },
          pages: [{ id: uid("pg"), name: L("Chính", "Main"), tiles: [] }],
        };
        st.deck.profiles.push(p);
        st.profileId = p.id;
        st.lastServerActiveProfileId = p.id;
        st.deck.activeProfileId = p.id;
        st.pageIndex = 0;
        st.folderStack = [];
        st.selectedTileId = "";
        commitDeck(true);
        renderEditor();
        showToast(L(`Đã tạo Profile "${name}"`, `Created profile "${name}"`));
      }
      closeProfileModal();
    });

    $("#btn-del-profile").addEventListener("click", () => {
      if (!st.deck || st.deck.profiles.length <= 1) {
        showToast(L("Cần giữ lại ít nhất 1 Profile", "At least one profile is required"));
        return;
      }
      st.deck.profiles = st.deck.profiles.filter((p) => p.id !== st.profileId);
      st.profileId = st.deck.profiles[0].id;
      st.lastServerActiveProfileId = st.profileId;
      st.deck.activeProfileId = st.profileId;
      st.pageIndex = 0;
      st.folderStack = [];
      st.selectedTileId = "";
      commitDeck(true);
      renderEditor();
    });

    $("#ed-grid-preset").addEventListener("change", (e) => {
      const [cols, rows] = e.target.value.split("x").map(Number);
      const container = currentContainer();
      if (!container) return;
      const fitsAll = (container.obj.tiles || []).every((tile) =>
        tile.col + (tile.colSpan || 1) <= cols && tile.row + (tile.rowSpan || 1) <= rows
      );
      if (!fitsAll) {
        showToast(L("Hãy di chuyển các nút nằm ngoài kích thước lưới mới trước", "Move keys outside the new grid bounds first"));
        renderEditor();
        return;
      }
      container.grid.cols = cols;
      container.grid.rows = rows;
      commitDeck(true);
      renderEditor();
    });

    $("#btn-folder-back").addEventListener("click", () => {
      st.folderStack.pop();
      st.selectedTileId = "";
      renderEditor();
      playAnim($("#deck-canvas"), "anim-zoom-out");
    });

    $("#btn-export").addEventListener("click", () => {
      if (!st.deck) return;
      const blob = new Blob([JSON.stringify(st.deck, null, 2)], { type: "application/json" });
      const a = document.createElement("a");
      a.href = URL.createObjectURL(blob);
      a.download = "bamdo-backup.json";
      a.click();
      URL.revokeObjectURL(a.href);
    });

    $("#input-import").addEventListener("change", (e) => {
      const file = e.target.files && e.target.files[0];
      if (!file) return;
      const reader = new FileReader();
      reader.onload = () => sendHost("import_deck", { value: String(reader.result || "") });
      reader.readAsText(file);
      e.target.value = "";
    });

    $("#btn-reset-deck").addEventListener("click", () => {
      if (confirm(L("Khôi phục bộ Deck mặc định?", "Restore default Deck layout?"))) sendHost("reset_deck");
    });

    $("#dev-access").addEventListener("change", (e) => {
      st.pairAccess = e.target.value;
      sendHost("new_pair", { value: st.pairAccess });
    });

    $("#btn-new-code").addEventListener("click", () => {
      sendHost("new_pair", { value: $("#dev-access").value || "full" });
    });

    $("#dev-network").addEventListener("change", (e) => {
      sendHost("select_network", { value: e.target.value });
    });

    $("#btn-revoke-all").addEventListener("click", () => {
      if (confirm(L("Ngắt kết nối và xóa toàn bộ thiết bị đã ghi nhớ?", "Disconnect and remove all paired devices?"))) sendHost("revoke_all");
    });

    $("#btn-wx-search").addEventListener("click", () => {
      const q = $("#set-wx-search").value.trim();
      if (q.length < 2) { showToast(L("Nhập ít nhất 2 ký tự tên thành phố", "Enter at least 2 characters")); return; }
      sendHost("search_weather_city", { value: q });
    });

    $("#btn-wx-detect").addEventListener("click", () => {
      sendHost("detect_weather_location");
    });

    $("#set-int-tabs")?.querySelectorAll("[data-itab]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const k = btn.dataset.itab;
        $("#set-int-tabs").querySelectorAll("[data-itab]").forEach((x) => x.classList.toggle("active", x === btn));
        ["obs", "ha", "ai"].forEach((id) => {
          const pane = $("#itab-" + id);
          if (pane) pane.hidden = id !== k;
        });
      });
    });

    $("#btn-check-update")?.addEventListener("click", () => {
      $("#set-upd-msg").textContent = L("Đang kiểm tra bản phát hành…", "Checking for releases…");
      sendHost("check_update", { value: $("#set-upd-repo").value.trim() });
    });

    $("#set-import-pack")?.addEventListener("change", (e) => {
      const f = e.target.files && e.target.files[0];
      if (!f) return;
      e.target.value = "";
      importPackFile(f);
    });

    $("#set-lang")?.addEventListener("change", (e) => {
      st.lang = e.target.value === "en" ? "en" : "vi";
      applyI18n();
      if (st.deck) renderEditor();
      renderDevices();
      updateFooterTelemetry();
    });

    $("#btn-save-settings").addEventListener("click", () => {
      sendHost("save_settings", {
        settings: {
          language: $("#set-lang").value,
          preferredNetwork: st.activeNetwork,
          port: Number($("#set-port").value) || 47880,
          startWithWindows: $("#set-startup").checked,
          closeToTray: $("#set-tray").checked,
          keepPhoneAwake: $("#set-awake").checked,
          hapticFeedback: $("#set-haptic").checked,
          confirmDangerous: $("#set-confirm").checked,
          autoSwitchProfile: false,
          autoReturnProfile: false,
          pomodoroWorkMin: Number($("#set-pomo-work").value) || 25,
          pomodoroBreakMin: Number($("#set-pomo-break").value) || 5,
          weatherCity: $("#set-wx-city").value.trim() || "Hà Nội",
          weatherUnit: $("#set-wx-unit").value || "C",
          weatherLat: Number($("#set-wx-lat").value) || 21.0285,
          weatherLon: Number($("#set-wx-lon").value) || 105.8542,
          obsEnabled: $("#set-obs-en").checked,
          obsUrl: $("#set-obs-url").value.trim() || "ws://127.0.0.1:4455",
          obsPassword: $("#set-obs-pass").value,
          haEnabled: $("#set-ha-en").checked,
          haUrl: $("#set-ha-url").value.trim(),
          haToken: $("#set-ha-tok").value.trim(),
          aiProvider: $("#set-ai-prov").value || "gemini",
          aiModel: $("#set-ai-model").value.trim(),
          aiKey: $("#set-ai-key").value.trim(),
          aiBaseUrl: $("#set-ai-url").value.trim(),
          updateRepo: $("#set-upd-repo").value.trim(),
          boardWidgets: {
            clock: $("#set-w-clock").checked,
            weather: $("#set-w-weather").checked,
            pomodoro: $("#set-w-pomo").checked,
            computer: $("#set-w-pc").checked,
            media: $("#set-w-media").checked,
            status: $("#set-w-status").checked,
          },
        },
      });
    });

    setInterval(() => {
      if (st.boardCtrl) st.boardCtrl.update({ tel: st.telemetry, host: st.hostName, online: true, lang: st.lang, widgets: st.settings ? st.settings.boardWidgets : null });
      if (st.previewOpen) updatePreviewLive();
      updateCanvasLiveValues();
    }, 1000);

    if (window.chrome && window.chrome.webview) {
      window.chrome.webview.addEventListener("message", (ev) => {
        const data = typeof ev.data === "string" ? JSON.parse(ev.data) : ev.data;
        if (!data) return;
        if (data.type === "state") {
          if (data.appVersion) st.appVersion = data.appVersion;
          if (data.hostName) st.hostName = data.hostName;
          if (data.deck) {
            const nextServerActive = data.deck.activeProfileId || "";
            st.deck = data.deck;
            if (nextServerActive && nextServerActive !== st.lastServerActiveProfileId) {
              st.lastServerActiveProfileId = nextServerActive;
              st.profileId = nextServerActive;
              st.pageIndex = 0;
              st.folderStack = [];
              st.selectedTileId = "";
            }
          }
          if (data.settings) st.settings = data.settings;
          if (data.telemetry) st.telemetry = data.telemetry;
          st.pairing = data.pairing || null;
          st.networks = data.networks || [];
          st.activeNetwork = data.activeNetwork || "";
          st.activeAddress = data.activeAddress || "";
          st.devices = data.devices || [];
          if (Array.isArray(data.soundClips)) st.soundClips = data.soundClips;
          if (Array.isArray(data.iconPacks)) st.iconPacks = data.iconPacks;
          if (Array.isArray(data.audioApps)) st.audioApps = data.audioApps;
          if (Array.isArray(data.audioDevices)) st.audioDevices = data.audioDevices;
          if (Array.isArray(data.runningApps)) st.runningApps = data.runningApps;
          if (Array.isArray(data.templates)) st.templates = data.templates;
          renderAll();
          if (st.templatesOpen) renderTemplatesModal();
          if (st.selectedTileId && !$("#elgato-inspector")?.contains(document.activeElement)) {
            renderInspector();
          }
        } else if (data.type === "pc_lists") {
          if (Array.isArray(data.soundClips)) st.soundClips = data.soundClips;
          if (Array.isArray(data.iconPacks)) st.iconPacks = data.iconPacks;
          if (Array.isArray(data.audioApps)) st.audioApps = data.audioApps;
          if (Array.isArray(data.audioDevices)) st.audioDevices = data.audioDevices;
          if (Array.isArray(data.runningApps)) st.runningApps = data.runningApps;
          if (st.selectedTileId && !$("#elgato-inspector")?.contains(document.activeElement)) renderInspector();
        } else if (data.type === "sound_saved" && data.clip) {
          if (Array.isArray(data.clips)) st.soundClips = data.clips;
          const tile = currentTile();
          if (tile && tile.id === data.tileId && tile.action && tile.action.kind === "soundboard") {
            tile.action.target = data.clip.id;
            commitDeck(true);
            renderInspector();
          }
        } else if (data.type === "pack_icon_data" && data.key && data.dataUrl) {
          st.packDataUrls[data.key] = data.dataUrl;
          st.packPending.delete(data.key);
          renderEditor();
          if (st.selectedTileId) updateInspectorKeyPreview(currentTile());
          if (st.previewOpen) renderPreviewContent();
        } else if (data.type === "update_result" && data.info) {
          const el = $("#set-upd-msg");
          if (el) el.textContent = data.info.message || "";
        } else if (data.type === "telemetry" && data.telemetry) {
          st.telemetry = data.telemetry;
          updateFooterTelemetry();
        } else if (data.type === "toast") {
          showToast(data.message || "");
        } else if (data.type === "weather_locations" && Array.isArray(data.results)) {
          const box = $("#wx-results");
          box.innerHTML = "";
          if (!data.results.length) {
            box.innerHTML = `<div style="font-size:12px;color:var(--muted)">${L("Không tìm thấy thành phố phù hợp.", "No matching city found.")}</div>`;
          }
          for (const loc of data.results) {
            const btn = document.createElement("button");
            btn.type = "button";
            btn.className = "btn sm";
            btn.style.justifyContent = "flex-start";
            const label = [loc.name, loc.admin, loc.country].filter(Boolean).join(", ");
            btn.textContent = `${label} (${loc.lat.toFixed(2)}, ${loc.lon.toFixed(2)})`;
            btn.addEventListener("click", () => {
              $("#set-wx-city").value = loc.name;
              $("#set-wx-lat").value = loc.lat.toFixed(4);
              $("#set-wx-lon").value = loc.lon.toFixed(4);
              box.innerHTML = "";
              showToast(L(`Đã chọn ${loc.name} — bấm Lưu cài đặt để áp dụng`, `Selected ${loc.name} — click Save Settings to apply`));
            });
            box.appendChild(btn);
          }
        } else if (data.type === "weather_detected" && data.location) {
          const loc = data.location;
          $("#set-wx-city").value = loc.name || "Hà Nội";
          $("#set-wx-lat").value = Number(loc.lat || 21.0285).toFixed(4);
          $("#set-wx-lon").value = Number(loc.lon || 105.8542).toFixed(4);
          $("#wx-results").innerHTML = "";
        } else if (data.type === "icon_data" && data.iconId && data.dataUrl) {
          st.iconDataUrls[data.iconId] = data.dataUrl;
          st.iconPending.delete(data.iconId);
          renderEditor();
          if (st.selectedTileId) updateInspectorKeyPreview(currentTile());
          if (st.previewOpen) renderPreviewContent();
        } else if (data.type === "icon_saved" && data.tileId && data.iconId) {
          if (data.dataUrl) {
            st.iconDataUrls[data.iconId] = data.dataUrl;
            st.iconPending.delete(data.iconId);
          }
          const tile = currentTile();
          if (tile && tile.id === data.tileId) {
            tile.icon = { type: data.iconType || "custom", value: data.iconId };
            commitDeck(true);
            renderInspector();
            renderEditor();
            if (st.previewOpen) renderPreviewContent();
            if ((data.iconType || "custom") === "custom") {
              showToast(L("Đã đặt ảnh nền cho nút", "Key background photo updated"));
            }
          }
        }
      });
    }

    window.addEventListener("error", (e) => {
      sendHost("js_error", { value: `${e.message} (${e.lineno}:${e.colno})` });
    });
    window.addEventListener("unhandledrejection", (e) => {
      sendHost("js_error", { value: String(e.reason || "unhandled rejection") });
    });

    sendHost("ready");
  })();
}
