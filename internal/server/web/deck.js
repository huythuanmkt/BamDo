"use strict";

// Pure helper functions exported for Node.js tests as well as browser runtime.
function computeGridView(deckConfig, profileId, pageIndex, folderStack) {
  const profiles = (deckConfig && deckConfig.profiles) || [];
  const profile = profiles.find((p) => p.id === profileId) || profiles[0] || null;
  if (!profile) {
    return { profile: null, cols: 5, rows: 3, tiles: [], pages: [], pageIndex: 0, folderName: "" };
  }
  const pages = profile.pages || [];
  const safePageIdx = Math.max(0, Math.min(pageIndex, Math.max(0, pages.length - 1)));
  if (folderStack && folderStack.length > 0 && profile.folders) {
    const folderId = folderStack[folderStack.length - 1];
    const folder = profile.folders[folderId];
    if (folder) {
      return {
        profile,
        cols: (folder.grid && folder.grid.cols) || profile.grid.cols || 5,
        rows: (folder.grid && folder.grid.rows) || profile.grid.rows || 3,
        tiles: folder.tiles || [],
        pages,
        pageIndex: safePageIdx,
        folderName: folder.name || folderId,
      };
    }
  }
  const page = pages[safePageIdx] || { tiles: [] };
  return {
    profile,
    cols: (profile.grid && profile.grid.cols) || 5,
    rows: (profile.grid && profile.grid.rows) || 3,
    tiles: page.tiles || [],
    pages,
    pageIndex: safePageIdx,
    folderName: "",
  };
}

function formatDurationMMSS(totalSeconds) {
  const s = Math.max(0, Math.floor(Number(totalSeconds) || 0));
  const m = Math.floor(s / 60);
  const r = s % 60;
  return String(m).padStart(2, "0") + ":" + String(r).padStart(2, "0");
}

function formatNetRate(bps) {
  const v = Math.max(0, Number(bps) || 0);
  if (v >= 1024 * 1024) return (v / (1024 * 1024)).toFixed(1) + " MB/s";
  if (v >= 1024) return Math.round(v / 1024) + " KB/s";
  return Math.round(v) + " B/s";
}

function formatUptime(totalSeconds) {
  const s = Math.max(0, Math.floor(Number(totalSeconds) || 0));
  const d = Math.floor(s / 86400);
  const h = Math.floor((s % 86400) / 3600);
  const m = Math.floor((s % 3600) / 60);
  if (d > 0) return `${d}d ${h}h`;
  if (h > 0) return `${h}h ${m}m`;
  return `${m}m`;
}

function emptyCellPositions(cols, rows, tiles) {
  const used = new Set();
  for (const t of tiles || []) {
    const cs = t.colSpan || 1;
    const rs = t.rowSpan || 1;
    for (let r = t.row; r < t.row + rs; r++) {
      for (let c = t.col; c < t.col + cs; c++) {
        used.add(c + "," + r);
      }
    }
  }
  const empties = [];
  for (let r = 0; r < rows; r++) {
    for (let c = 0; c < cols; c++) {
      if (!used.has(c + "," + r)) empties.push({ col: c, row: r });
    }
  }
  return empties;
}

function computeSquareCellSize(stageW, stageH, cols, rows, gap = 10, pad = 28) {
  const safeCols = Math.max(1, Number(cols) || 5);
  const safeRows = Math.max(1, Number(rows) || 3);
  const availW = Math.max(80, (Number(stageW) || 320) - pad);
  const availH = Math.max(80, (Number(stageH) || 240) - pad);
  const byW = (availW - (safeCols - 1) * gap) / safeCols;
  const byH = (availH - (safeRows - 1) * gap) / safeRows;
  return Math.max(44, Math.min(136, Math.floor(Math.min(byW, byH))));
}

function resolveSyncedProfile(currentProfileId, incomingDeck, assignedProfileId) {
  const profiles = (incomingDeck && incomingDeck.profiles) || [];
  if (assignedProfileId && profiles.some((p) => p.id === assignedProfileId)) {
    return { profileId: assignedProfileId, changed: assignedProfileId !== currentProfileId };
  }
  const active = (incomingDeck && incomingDeck.activeProfileId) || (profiles[0] && profiles[0].id) || "";
  if (active && active !== currentProfileId) {
    return { profileId: active, changed: true };
  }
  if (!profiles.some((p) => p.id === currentProfileId)) {
    return { profileId: active, changed: true };
  }
  return { profileId: currentProfileId || active, changed: false };
}

function hapticPatternFor(kind) {
  switch (kind) {
    case "light":  return 22;
    case "double": return [35, 45, 35];
    case "error":  return [45, 35, 45];
    default:       return 30;
  }
}

function computePageDirection(currentSlot, targetSlot) {
  if (targetSlot === currentSlot) return 0;
  return targetSlot > currentSlot ? 1 : -1;
}

if (typeof module !== "undefined" && module.exports) {
  module.exports = { computeGridView, computeSquareCellSize, resolveSyncedProfile, hapticPatternFor, computePageDirection, formatDurationMMSS, formatNetRate, formatUptime, emptyCellPositions };
}

if (typeof window !== "undefined" && typeof document !== "undefined") {
  (() => {
    const $ = (sel) => document.querySelector(sel);

    const I18N = {
      vi: {
        pairTitle: "Kết nối với máy tính",
        pairSub: "Nhập mã 6 số đang hiển thị trên Bấm Đỡ PC",
        codeLabel: "Mã ghép đôi 6 số",
        nameLabel: "Tên thiết bị",
        connectBtn: "Kết nối",
        online: "Đã kết nối",
        reconnecting: "Đang kết nối lại…",
        offline: "Mất kết nối",
        viewOnly: "Chỉ xem",
        back: "Quay lại",
        confirmTitle: "Xác nhận thao tác",
        confirmDesc: "Bạn có chắc muốn chạy nút \"{label}\" trên máy tính?",
        cancel: "Hủy",
        confirm: "Thực hiện",
        micOn: "MIC BẬT",
        micOff: "MIC TẮT",
        noMedia: "Không phát nhạc",
        pomoWork: "Tập trung",
        pomoBreak: "Nghỉ ngắn",
        errInvalidCode: "Mã không đúng. Kiểm tra lại trên PC.",
        errExpired: "Mã đã hết hạn. Hãy tạo mã mới trên PC.",
        errTooMany: "Nhập sai quá 5 lần. Hãy tạo mã mới trên PC.",
        revoked: "Thiết bị đã bị ngắt kết nối từ PC.",
        pomoReset: "Đã đặt lại Pomodoro",
        boardTab: "Trang 1 · Tổng quan",
        wxRefreshing: "Đang cập nhật thời tiết…",
      },
      en: {
        pairTitle: "Connect to your PC",
        pairSub: "Enter the 6-digit code shown on Bấm Đỡ PC",
        codeLabel: "6-digit pairing code",
        nameLabel: "Device name",
        connectBtn: "Connect",
        online: "Connected",
        reconnecting: "Reconnecting…",
        offline: "Offline",
        viewOnly: "View only",
        back: "Back",
        confirmTitle: "Confirm action",
        confirmDesc: "Run \"{label}\" on your computer?",
        cancel: "Cancel",
        confirm: "Run",
        micOn: "MIC ON",
        micOff: "MIC MUTED",
        noMedia: "Nothing playing",
        pomoWork: "Focus",
        pomoBreak: "Break",
        errInvalidCode: "Incorrect code. Check your PC screen.",
        errExpired: "Code expired. Create a new code on PC.",
        errTooMany: "Too many wrong attempts. Create a new code on PC.",
        revoked: "This device was disconnected on the PC.",
        pomoReset: "Pomodoro reset",
        boardTab: "Page 1 · Overview",
        wxRefreshing: "Refreshing weather…",
      },
    };

    const state = {
      lang: "vi",
      token: "",
      host: "Bấm Đỡ PC",
      access: "full",
      settings: { language: "vi", keepPhoneAwake: true, hapticFeedback: true, confirmDangerous: true },
      deck: null,
      telemetry: null,
      viewMode: "board", // "board" = Fixed StatHop Page 1, "deck" = Stream Deck Pages (Page 2+)
      profileId: "",
      assignedProfileId: "", // V2.3 Multi-Deck independent profile for this device
      pageIndex: 0,
      folderStack: [],
      sequence: 0,
      ws: null,
      wsStatus: "offline",
      reconnectTimer: null,
      reconnectDelay: 800,
      pendingConfirm: null,
      tileElements: new Map(),
      toggleStates: {},
      sliderValues: {},
      sliderDragging: false,
      boardCtrl: null,
    };

    const t = (key, vars) => {
      const dict = I18N[state.lang] || I18N.vi;
      let str = dict[key] || I18N.en[key] || key;
      if (vars) {
        for (const [k, v] of Object.entries(vars)) str = str.replace("{" + k + "}", v);
      }
      return str;
    };

    let toastTimer = null;
    function showToast(msg) {
      const el = $("#toast");
      el.textContent = msg;
      el.classList.add("show");
      clearTimeout(toastTimer);
      toastTimer = setTimeout(() => el.classList.remove("show"), 2000);
    }

    // Cross-platform mobile haptics:
    // - Android (Chrome/Edge/Samsung/Firefox): perceptible 22-35ms Vibration API pulses
    // - iPhone (iOS 17.4+ Safari / WKWebView): native Taptic Engine via <input type="checkbox" switch>
    const iosHapticLbl = $("#ios-haptic-lbl");
    const iosHapticSw = $("#ios-haptic-sw");
    if (iosHapticLbl) iosHapticLbl.addEventListener("click", (e) => e.stopPropagation());
    if (iosHapticSw) iosHapticSw.addEventListener("click", (e) => e.stopPropagation());

    function triggerHaptic(kind = "tap") {
      if (state.settings.hapticFeedback === false) return false;
      const pattern = hapticPatternFor(kind);
      if (typeof navigator !== "undefined" && typeof navigator.vibrate === "function") {
        try {
          if (navigator.vibrate(pattern)) return true;
        } catch {}
      }
      if (iosHapticLbl) {
        try {
          iosHapticLbl.click();
          return true;
        } catch {}
      }
      return false;
    }

    function currentSlotIndex() {
      return state.viewMode === "board" ? 0 : state.pageIndex + 1;
    }

    function activeStageEl() {
      return state.viewMode === "board" && state.folderStack.length === 0 ? $("#board-stage") : $("#grid-stage");
    }

    function clearStageTransform(el) {
      if (!el) return;
      el.style.transition = "";
      el.style.transform = "";
      el.style.opacity = "";
    }

    const prefersReducedMotion = () =>
      typeof window.matchMedia === "function" && window.matchMedia("(prefers-reduced-motion: reduce)").matches;

    let navAnimId = 0;
    let navExitTimer = null;
    let navDoneTimer = null;

    // Smooth GPU-composited directional spring transition between Page 1, Page 2+, Folders, and Profiles
    function transitionStage(applyState, opts = {}) {
      const kind = opts.kind || "slide";
      const dir = opts.dir === -1 ? -1 : 1;
      const myId = ++navAnimId;
      clearTimeout(navExitTimer);
      clearTimeout(navDoneTimer);

      const boardEl = $("#board-stage");
      const gridEl = $("#grid-stage");
      if (prefersReducedMotion()) {
        clearStageTransform(boardEl);
        clearStageTransform(gridEl);
        applyState();
        renderDeck();
        return;
      }

      const outEl = activeStageEl();
      const runEnter = () => {
        if (myId !== navAnimId) return;
        clearStageTransform(boardEl);
        clearStageTransform(gridEl);
        applyState();
        renderDeck();

        const inEl = activeStageEl();
        if (!inEl) return;
        inEl.style.transition = "none";
        if (kind === "slide") {
          inEl.style.transform = `translate3d(${dir * 42}px, 0, 0) scale(0.985)`;
        } else if (kind === "zoom-in") {
          inEl.style.transform = "scale(0.93)";
        } else if (kind === "zoom-out") {
          inEl.style.transform = "scale(1.05)";
        } else {
          inEl.style.transform = "translate3d(0, 10px, 0)";
        }
        inEl.style.opacity = "0";
        void inEl.offsetWidth;

        inEl.style.transition = "transform 280ms cubic-bezier(0.22, 1, 0.36, 1), opacity 220ms cubic-bezier(0.22, 1, 0.36, 1)";
        inEl.style.transform = "translate3d(0, 0, 0) scale(1)";
        inEl.style.opacity = "1";

        navDoneTimer = setTimeout(() => {
          if (myId === navAnimId) clearStageTransform(inEl);
        }, 300);
      };

      if (!outEl || opts.skipExit) {
        runEnter();
        return;
      }

      outEl.style.transition = "transform 115ms cubic-bezier(0.4, 0, 1, 1), opacity 105ms ease-out";
      if (kind === "slide") {
        outEl.style.transform = `translate3d(${-dir * 34}px, 0, 0) scale(0.985)`;
      } else if (kind === "zoom-in") {
        outEl.style.transform = "scale(1.04)";
      } else if (kind === "zoom-out") {
        outEl.style.transform = "scale(0.95)";
      } else {
        outEl.style.transform = "translate3d(0, -6px, 0)";
      }
      outEl.style.opacity = "0";
      navExitTimer = setTimeout(runEnter, 110);
    }

    function applyLanguageTexts() {
      $("#pair-heading").textContent = t("pairTitle");
      $("#pair-sub").textContent = t("pairSub");
      $("#lbl-code").textContent = t("codeLabel");
      $("#lbl-name").textContent = t("nameLabel");
      $("#pair-submit").textContent = t("connectBtn");
      $("#modal-title").textContent = t("confirmTitle");
      $("#modal-cancel").textContent = t("cancel");
      $("#modal-confirm").textContent = t("confirm");
      updateStatusPill();
    }

    function updateStatusPill() {
      const dot = $("#conn-dot");
      const label = $("#conn-label");
      dot.className = "dot " + state.wsStatus;
      const suffix = state.access === "view" ? " · " + t("viewOnly") : "";
      label.textContent = (state.wsStatus === "online" ? state.host : t(state.wsStatus)) + suffix;
    }

    function showPairingScreen(errorMsg) {
      $("#deck-shell").hidden = true;
      $("#pair-screen").hidden = false;
      $("#pair-error").textContent = errorMsg || "";
      if (!$("#pair-name").value) $("#pair-name").value = DeckAuth.guessDeviceName();
      applyLanguageTexts();
    }

    function showDeckScreen() {
      $("#pair-screen").hidden = true;
      $("#deck-shell").hidden = false;
      ScreenAwake.setEnabled(state.settings.keepPhoneAwake !== false);
      applyLanguageTexts();
      renderDeck();
    }

    function ensureBoardMounted() {
      if (state.boardCtrl || typeof StatHopBoard === "undefined") return;
      state.boardCtrl = StatHopBoard.mount($("#board-stage"), {
        onWeatherRefresh() {
          triggerHaptic("light");
          sendWS({ type: "weather_refresh" });
          showToast(t("wxRefreshing"));
        },
        onPomodoro(mode) {
          if (state.access === "view") { triggerHaptic("error"); showToast(t("viewOnly")); return; }
          triggerHaptic(mode === "reset" ? "double" : "tap");
          sendWS({ type: "pomodoro", mode });
          if (mode === "reset") showToast(t("pomoReset"));
        },
        onMicToggle() {
          if (state.access === "view") { triggerHaptic("error"); showToast(t("viewOnly")); return; }
          triggerHaptic("tap");
          sendWS({ type: "mic", mode: "toggle" });
        },
        onMedia(target) {
          if (state.access === "view") { triggerHaptic("error"); showToast(t("viewOnly")); return; }
          triggerHaptic("tap");
          sendWS({ type: "media", target });
        },
      });
    }

    function renderDeck() {
      if (!state.deck) return;
      if (!state.profileId) state.profileId = state.deck.activeProfileId || (state.deck.profiles[0] && state.deck.profiles[0].id) || "";
      const view = computeGridView(state.deck, state.profileId, state.pageIndex, state.folderStack);
      state.pageIndex = view.pageIndex;
      ensureBoardMounted();

      const inBoard = state.viewMode === "board" && state.folderStack.length === 0;
      $("#board-stage").hidden = !inBoard;
      $("#grid-stage").hidden = inBoard;

      const crumb = $("#folder-crumb");
      if (!inBoard && view.folderName) {
        crumb.hidden = false;
        crumb.textContent = "← " + t("back") + " · " + view.folderName;
      } else {
        crumb.hidden = true;
      }

      // Render compact circular indicator dots: Page 1 (Overview) + Page 2+ (Deck Controls)
      const pager = $("#pager");
      if (!inBoard && view.folderName) {
        pager.innerHTML = "";
      } else {
        const boardDot = `<button type="button" class="page-dot${inBoard ? " active" : ""}" data-nav-board="1" aria-label="${escapeHtml(t("boardTab"))}" title="${escapeHtml(t("boardTab"))}"></button>`;
        const deckDots = view.pages
          .map((pg, idx) => `<button type="button" class="page-dot${!inBoard && idx === view.pageIndex ? " active" : ""}" data-page="${idx}" aria-label="${escapeHtml(pg.name)}" title="${escapeHtml(pg.name)}"></button>`)
          .join("");
        pager.innerHTML = boardDot + deckDots;
        const bBtn = pager.querySelector("[data-nav-board]");
        if (bBtn) {
          bBtn.addEventListener("click", () => {
            if (inBoard) return;
            triggerHaptic("light");
            const dir = computePageDirection(currentSlotIndex(), 0) || -1;
            transitionStage(() => {
              state.viewMode = "board";
              state.folderStack = [];
            }, { kind: "slide", dir });
          });
        }
        pager.querySelectorAll("[data-page]").forEach((dot) => {
          dot.addEventListener("click", () => {
            const targetIdx = Number(dot.dataset.page);
            const targetSlot = targetIdx + 1;
            if (!inBoard && targetIdx === state.pageIndex) return;
            triggerHaptic("light");
            const dir = computePageDirection(currentSlotIndex(), targetSlot) || 1;
            transitionStage(() => {
              state.viewMode = "deck";
              state.pageIndex = targetIdx;
              state.folderStack = [];
            }, { kind: "slide", dir });
          });
        });
      }

      if (inBoard) {
        updateLiveTiles();
        return;
      }

      const grid = $("#deck-grid");
      grid.style.setProperty("--cols", String(view.cols));
      grid.style.setProperty("--rows", String(view.rows));
      fitSquareGrid(view.cols, view.rows);
      grid.innerHTML = "";
      state.tileElements.clear();

      for (const tile of view.tiles) {
        const isToggle = Boolean(tile.toggle && tile.toggle.enabled);
        const isOn = isToggle && Boolean(state.toggleStates[tile.id]);
        const effLabel = isOn && tile.toggle.labelOn ? tile.toggle.labelOn : tile.label;
        const effSub = isOn && tile.toggle.sublabelOn ? tile.toggle.sublabelOn : tile.sublabel;
        const effColor = isOn && tile.toggle.colorOn ? tile.toggle.colorOn : (tile.color || "slate");
        const effIcon = (isOn && tile.toggle.iconOn && tile.toggle.iconOn.type) ? tile.toggle.iconOn : tile.icon;

        // V2.2 Touch Slider tile (Stream Deck+ style)
        if (tile.slider && tile.slider.kind) {
          const slEl = document.createElement("div");
          const isVert = (tile.rowSpan || 1) > (tile.colSpan || 1);
          slEl.className = "tile tile-slider " + (isVert ? "vertical" : "horizontal");
          slEl.dataset.tileId = tile.id;
          slEl.dataset.color = effColor;
          slEl.style.gridColumn = `${tile.col + 1} / span ${tile.colSpan || 1}`;
          slEl.style.gridRow = `${tile.row + 1} / span ${tile.rowSpan || 1}`;
          applyTileStyle(slEl, tile.style);

          const initVal = readSliderValue(tile.slider);
          slEl.style.setProperty("--slider-pct", initVal + "%");
          slEl.innerHTML = `
            <div class="tile-slider-fill"></div>
            <div class="tile-slider-head">
              <div class="tile-label" style="text-align:left">${escapeHtml(effLabel || tile.slider.kind)}</div>
              <div class="tile-slider-val" data-slider-val>${initVal}%</div>
            </div>
            <div class="tile-slider-track"><div class="tile-slider-track-bar"></div></div>
          `;
          bindTouchSlider(slEl, tile, isVert);
          grid.appendChild(slEl);
          state.tileElements.set(tile.id, { el: slEl, tile });
          continue;
        }

        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "tile";
        btn.dataset.tileId = tile.id;
        btn.dataset.color = effColor;
        btn.style.gridColumn = `${tile.col + 1} / span ${tile.colSpan || 1}`;
        btn.style.gridRow = `${tile.row + 1} / span ${tile.rowSpan || 1}`;
        applyTileStyle(btn, tile.style);

        const isNav = tile.action && ["folder", "back", "page", "profile"].includes(tile.action.kind);
        if (state.access === "view" && !isNav && tile.action && tile.action.kind !== "none") {
          btn.classList.add("disabled-view");
        }

        const liveKind = tile.live && tile.live.kind;
        if (liveKind) btn.classList.add("is-live");

        const bgUrl = bgImageUrlForIcon(effIcon);
        const hasCustomBg = Boolean(bgUrl);
        const bgMarkup = hasCustomBg
          ? `<img class="tile-bg-img" src="${bgUrl}" alt="" draggable="false">`
          : "";
        if (hasCustomBg) {
          btn.classList.add("has-bg-img");
          const hiddenLabel = tile.style && tile.style.labelPos === "hidden";
          if ((!effLabel && !effSub && !liveKind) || (hiddenLabel && !liveKind)) btn.classList.add("no-label");
        }

        const toggleDot = isToggle ? `<span class="tile-toggle-dot${isOn ? " on" : ""}"></span>` : "";

        let inner = "";
        if (liveKind === "cpu" || liveKind === "ram" || liveKind === "gpu" || liveKind === "disk" || liveKind === "app_audio") {
          inner = `
            ${bgMarkup}${toggleDot}
            <div class="tile-live-val" data-live="val">--%</div>
            <div class="tile-label">${escapeHtml(effLabel || liveKind.toUpperCase())}</div>
            <div class="tile-sub" data-live="sub"></div>
            <div class="tile-meter"><div class="tile-meter-fill" data-live="meter"></div></div>
          `;
        } else if (liveKind === "obs_stream" || liveKind === "obs_record" || liveKind === "obs_scene" || liveKind === "ha_entity") {
          inner = `
            ${bgMarkup}${toggleDot}
            ${hasCustomBg ? "" : `<div class="tile-icon">${renderDeckIcon(effIcon, liveKind.startsWith("obs") ? "si-obs" : "si-homeassistant")}</div>`}
            <div class="tile-live-val" data-live="val">--</div>
            <div class="tile-label">${escapeHtml(effLabel || tile.live.target || liveKind)}</div>
            <div class="tile-sub" data-live="sub"></div>
          `;
        } else if (liveKind === "network") {
          inner = `
            ${bgMarkup}${toggleDot}
            <div class="tile-net-lines">
              <div data-live="net-down">↓ --</div>
              <div data-live="net-up" style="opacity:0.78">↑ --</div>
            </div>
            <div class="tile-label">${escapeHtml(effLabel || "Network")}</div>
          `;
        } else if (liveKind === "uptime") {
          inner = `
            ${bgMarkup}${toggleDot}
            <div class="tile-live-val" data-live="uptime">--</div>
            <div class="tile-label">${escapeHtml(effLabel || "Uptime")}</div>
          `;
        } else if (liveKind === "weather") {
          inner = `
            ${bgMarkup}${toggleDot}
            <div class="tile-weather-row">
              <div class="tile-icon" data-live="wx-icon">${renderDeckIcon({ type: "builtin", value: "cloud-sun" }, "cloud-sun")}</div>
              <div class="tile-weather-temp" data-live="wx-temp">--°</div>
            </div>
            <div class="tile-label" data-live="wx-desc">${escapeHtml(effLabel || (state.lang === "vi" ? "Thời tiết" : "Weather"))}</div>
            <div class="tile-sub" data-live="wx-sub"></div>
          `;
        } else if (liveKind === "clock") {
          inner = `
            ${bgMarkup}${toggleDot}
            <div class="tile-live-val clock-big" data-live="clock">--:--</div>
            <div class="tile-sub" data-live="date"></div>
          `;
        } else if (liveKind === "pomodoro") {
          inner = `
            ${bgMarkup}${toggleDot}
            <div class="tile-badge" data-live="pomo-phase">${t("pomoWork")}</div>
            <div class="tile-live-val" data-live="pomo-time">25:00</div>
            <div class="tile-label">${escapeHtml(effLabel || "Pomodoro")}</div>
            <div class="tile-meter"><div class="tile-meter-fill" data-live="meter"></div></div>
          `;
        } else if (liveKind === "media") {
          inner = `
            ${bgMarkup}${toggleDot}
            <div class="tile-badge" data-live="vol">--%</div>
            ${hasCustomBg ? "" : `<div class="tile-icon" data-live="media-icon">${renderDeckIcon(effIcon, "music")}</div>`}
            <div class="tile-live-val media-title" data-live="media-title">${t("noMedia")}</div>
            <div class="tile-sub" data-live="media-artist"></div>
          `;
        } else if (liveKind === "mic") {
          inner = `
            ${bgMarkup}${toggleDot}
            ${hasCustomBg ? "" : `<div class="tile-icon" data-live="mic-icon">${renderDeckIcon(effIcon, "mic")}</div>`}
            <div class="tile-label" data-live="mic-state">${escapeHtml(effLabel || "Mic")}</div>
          `;
        } else if (hasCustomBg) {
          const badge = tile.action && tile.action.kind === "folder" ? '<div class="tile-badge">DIR</div>' :
            tile.action && tile.action.kind === "macro" ? '<div class="tile-badge">MACRO</div>' : "";
          inner = `
            ${bgMarkup}${toggleDot}
            ${badge}
            ${(effLabel || effSub) ? `<div class="tile-text-overlay">
              ${effLabel ? `<div class="tile-label">${escapeHtml(effLabel)}</div>` : ""}
              ${effSub ? `<div class="tile-sub">${escapeHtml(effSub)}</div>` : ""}
            </div>` : ""}
          `;
        } else {
          const badge = tile.action && tile.action.kind === "folder" ? '<div class="tile-badge">DIR</div>' :
            tile.action && tile.action.kind === "macro" ? '<div class="tile-badge">MACRO</div>' : "";
          inner = `
            ${toggleDot}${badge}
            <div class="tile-icon">${renderDeckIcon(effIcon, tile.action ? tile.action.kind : "zap")}</div>
            <div class="tile-label">${escapeHtml(effLabel)}</div>
            ${effSub ? `<div class="tile-sub">${escapeHtml(effSub)}</div>` : ""}
          `;
        }
        btn.innerHTML = inner;

        // Long-press reset for Pomodoro tiles
        let holdTimer = null;
        let longPressed = false;
        btn.addEventListener("pointerdown", () => {
          btn.classList.add("pressed");
          longPressed = false;
          if (liveKind === "pomodoro" && state.access === "full") {
            holdTimer = setTimeout(() => {
              longPressed = true;
              sendWS({ type: "pomodoro", mode: "reset" });
              triggerHaptic("double");
              showToast(t("pomoReset"));
            }, 650);
          }
        });
        const release = () => {
          btn.classList.remove("pressed");
          clearTimeout(holdTimer);
        };
        btn.addEventListener("pointerup", release);
        btn.addEventListener("pointercancel", release);
        btn.addEventListener("pointerleave", release);
        btn.addEventListener("click", () => {
          if (longPressed) return;
          onTilePress(tile, btn);
        });

        grid.appendChild(btn);
        state.tileElements.set(tile.id, { el: btn, tile });
      }

      for (const pos of emptyCellPositions(view.cols, view.rows, view.tiles)) {
        const empty = document.createElement("div");
        empty.className = "tile-slot-empty";
        empty.style.gridColumn = String(pos.col + 1);
        empty.style.gridRow = String(pos.row + 1);
        grid.appendChild(empty);
      }

      updateLiveTiles();
      requestAnimationFrame(() => fitSquareGrid(view.cols, view.rows));
    }

    let lastGridDims = { cols: 5, rows: 3 };
    function fitSquareGrid(cols, rows) {
      lastGridDims = { cols: cols || lastGridDims.cols, rows: rows || lastGridDims.rows };
      const stage = $("#grid-stage");
      const grid = $("#deck-grid");
      if (!stage || !grid || stage.hidden) return;
      const w = stage.clientWidth;
      const h = stage.clientHeight;
      if (w <= 0 || h <= 0) return;
      const gap = Math.min(w, h) < 360 ? 8 : 10;
      const cell = computeSquareCellSize(w, h, lastGridDims.cols, lastGridDims.rows, gap, 28);
      grid.style.setProperty("--gap", gap + "px");
      grid.style.setProperty("--cell", cell + "px");
    }

    if (typeof ResizeObserver !== "undefined") {
      new ResizeObserver(() => fitSquareGrid()).observe($("#grid-stage"));
    }
    window.addEventListener("resize", () => fitSquareGrid());
    window.addEventListener("orientationchange", () => setTimeout(() => fitSquareGrid(), 120));

    function bgImageUrlForIcon(iconSpec) {
      if (!iconSpec || !iconSpec.value) return "";
      if (iconSpec.type === "custom") return `/api/icons/${encodeURIComponent(iconSpec.value)}`;
      if (iconSpec.type === "pack") {
        const parts = iconSpec.value.split("/");
        if (parts.length === 2) return `/api/packs/${encodeURIComponent(parts[0])}/${encodeURIComponent(parts[1])}`;
      }
      return "";
    }

    function applyTileStyle(el, style) {
      if (!style) return;
      if (style.labelPos && style.labelPos !== "bottom") el.classList.add("pos-" + style.labelPos);
      if (style.fontSize && style.fontSize !== "md") el.classList.add("fs-" + style.fontSize);
      if (style.glowColor) el.classList.add("glow-" + style.glowColor);
      if (typeof style.overlayOpacity === "number" && style.overlayOpacity > 0) {
        el.style.setProperty("--bg-scrim", (style.overlayOpacity / 100).toFixed(2));
      }
    }

    function readSliderValue(sl) {
      const tel = state.telemetry;
      if (!sl) return 50;
      const key = sl.kind + ":" + (sl.target || "");
      if (state.sliderDragging && typeof state.sliderValues[key] === "number") return state.sliderValues[key];
      if (tel) {
        if (sl.kind === "master_volume" && tel.audioOk) return tel.volume || 0;
        if (sl.kind === "brightness" && tel.brightnessOk) return tel.brightness || 75;
        if (sl.kind === "app_volume" && Array.isArray(tel.audioApps)) {
          const want = (sl.target || "").toLowerCase().replace(/\.exe$/, "");
          const hit = tel.audioApps.find((a) => (a.name || "").toLowerCase().replace(/\.exe$/, "").includes(want));
          if (hit) return hit.volume;
        }
      }
      return typeof state.sliderValues[key] === "number" ? state.sliderValues[key] : 50;
    }

    function bindTouchSlider(el, tile, isVert) {
      const sl = tile.slider;
      const key = sl.kind + ":" + (sl.target || "");
      let lastSent = 0;
      let lastHapticBucket = -1;

      const calcPct = (ev) => {
        const rect = el.getBoundingClientRect();
        const ratio = isVert
          ? 1 - (ev.clientY - rect.top) / Math.max(1, rect.height)
          : (ev.clientX - rect.left) / Math.max(1, rect.width);
        const step = sl.step || 2;
        const clamped = Math.max(0, Math.min(100, Math.round((ratio * 100) / step) * step));
        return clamped;
      };

      const applyVal = (pct, forceSend) => {
        state.sliderValues[key] = pct;
        el.style.setProperty("--slider-pct", pct + "%");
        const valEl = el.querySelector("[data-slider-val]");
        if (valEl) valEl.textContent = pct + "%";
        const bucket = Math.floor(pct / 10);
        if (bucket !== lastHapticBucket) {
          lastHapticBucket = bucket;
          triggerHaptic("light");
        }
        const now = performance.now();
        if (forceSend || now - lastSent >= 55) {
          lastSent = now;
          if (state.access === "full") {
            sendWS({ type: "slider", kind: sl.kind, target: sl.target || "", value: pct });
          }
        }
      };

      el.addEventListener("pointerdown", (ev) => {
        ev.stopPropagation();
        state.sliderDragging = true;
        try { el.setPointerCapture(ev.pointerId); } catch {}
        applyVal(calcPct(ev), true);
      });
      el.addEventListener("pointermove", (ev) => {
        if (!state.sliderDragging || !el.hasPointerCapture?.(ev.pointerId)) return;
        ev.stopPropagation();
        applyVal(calcPct(ev), false);
      });
      const endDrag = (ev) => {
        if (!state.sliderDragging) return;
        state.sliderDragging = false;
        try { el.releasePointerCapture(ev.pointerId); } catch {}
        applyVal(calcPct(ev), true);
      };
      el.addEventListener("pointerup", endDrag);
      el.addEventListener("pointercancel", () => { state.sliderDragging = false; });
    }

    function updateLiveTiles() {
      if (state.boardCtrl) {
        state.boardCtrl.update({
          tel: state.telemetry,
          host: state.host,
          online: state.wsStatus === "online",
          lang: state.lang,
          widgets: state.settings.boardWidgets || null,
        });
      }
      const tel = state.telemetry;
      const now = new Date();
      const timeStr = now.toLocaleTimeString(state.lang === "vi" ? "vi-VN" : "en-US", {
        hour: "2-digit", minute: "2-digit", hour12: false,
      });
      const dateStr = now.toLocaleDateString(state.lang === "vi" ? "vi-VN" : "en-US", {
        weekday: "short", day: "2-digit", month: "2-digit",
      });

      for (const { el, tile } of state.tileElements.values()) {
        if (tile.slider && tile.slider.kind && !state.sliderDragging) {
          const pct = readSliderValue(tile.slider);
          el.style.setProperty("--slider-pct", pct + "%");
          const vEl = el.querySelector("[data-slider-val]");
          if (vEl) vEl.textContent = pct + "%";
          continue;
        }
        const kind = tile.live && tile.live.kind;
        if (!kind) continue;

        if (kind === "clock") {
          const c = el.querySelector('[data-live="clock"]');
          const d = el.querySelector('[data-live="date"]');
          if (c) c.textContent = timeStr;
          if (d) d.textContent = dateStr;
        }
        if (!tel) continue;

        if (kind === "cpu") {
          const val = tel.cpuOk ? Math.round(tel.cpu) : 0;
          el.querySelector('[data-live="val"]').textContent = tel.cpuOk ? `${val}%` : "--%";
          const fill = el.querySelector('[data-live="meter"]');
          if (fill) {
            fill.style.width = `${Math.min(100, val)}%`;
            fill.style.backgroundColor = val >= 85 ? "#ef4444" : val >= 65 ? "#f59e0b" : "#38bdf8";
          }
        } else if (kind === "ram") {
          const val = Math.round(tel.ramPercent || 0);
          el.querySelector('[data-live="val"]').textContent = tel.ramTotalGb ? `${val}%` : "--%";
          const sub = el.querySelector('[data-live="sub"]');
          if (sub && tel.ramTotalGb) sub.textContent = `${tel.ramUsedGb}/${tel.ramTotalGb} GB`;
          const fill = el.querySelector('[data-live="meter"]');
          if (fill) {
            fill.style.width = `${Math.min(100, val)}%`;
            fill.style.backgroundColor = val >= 88 ? "#ef4444" : val >= 72 ? "#f59e0b" : "#34d399";
          }
        } else if (kind === "gpu") {
          const g = tel.gpu || {};
          const val = g.ok ? Math.round(g.usage || 0) : 0;
          el.querySelector('[data-live="val"]').textContent = g.ok ? `${val}%` : "--%";
          const sub = el.querySelector('[data-live="sub"]');
          if (sub) {
            const parts = [];
            if (g.tempOk) parts.push(`${g.tempC}°C`);
            if (g.vramTotalGb) parts.push(`${g.vramUsedGb}/${g.vramTotalGb}G`);
            sub.textContent = parts.join(" · ");
          }
          const fill = el.querySelector('[data-live="meter"]');
          if (fill) {
            fill.style.width = `${Math.min(100, val)}%`;
            fill.style.backgroundColor = val >= 88 ? "#ef4444" : val >= 70 ? "#f59e0b" : "#818cf8";
          }
        } else if (kind === "disk") {
          const val = tel.diskOk ? Math.round(tel.diskPercent || 0) : 0;
          el.querySelector('[data-live="val"]').textContent = tel.diskOk ? `${val}%` : "--%";
          const sub = el.querySelector('[data-live="sub"]');
          if (sub && tel.diskOk) sub.textContent = state.lang === "vi" ? `Trống ${tel.diskFreeGb} GB` : `${tel.diskFreeGb} GB free`;
          const fill = el.querySelector('[data-live="meter"]');
          if (fill) {
            fill.style.width = `${Math.min(100, val)}%`;
            fill.style.backgroundColor = val >= 90 ? "#ef4444" : val >= 78 ? "#f59e0b" : "#2dd4bf";
          }
        } else if (kind === "network") {
          const dEl = el.querySelector('[data-live="net-down"]');
          const uEl = el.querySelector('[data-live="net-up"]');
          if (dEl) dEl.textContent = "↓ " + (tel.netOk ? formatNetRate(tel.netDownBps) : "--");
          if (uEl) uEl.textContent = "↑ " + (tel.netOk ? formatNetRate(tel.netUpBps) : "--");
        } else if (kind === "uptime") {
          const uEl = el.querySelector('[data-live="uptime"]');
          if (uEl) uEl.textContent = tel.uptimeSec ? formatUptime(tel.uptimeSec) : "--";
        } else if (kind === "weather") {
          const w = tel.weather || {};
          const iconEl = el.querySelector('[data-live="wx-icon"]');
          const tempEl = el.querySelector('[data-live="wx-temp"]');
          const descEl = el.querySelector('[data-live="wx-desc"]');
          const subEl = el.querySelector('[data-live="wx-sub"]');
          if (iconEl && w.icon) iconEl.innerHTML = renderDeckIcon({ type: "builtin", value: w.icon }, "cloud-sun");
          if (tempEl) tempEl.textContent = w.ok ? `${Math.round(w.temp)}°${w.unit || "C"}` : "--°";
          if (descEl) {
            const desc = state.lang === "vi" ? (w.descVi || "") : (w.descEn || "");
            descEl.textContent = w.ok ? `${desc}${w.city ? " · " + w.city : ""}` : (w.city || tile.label || (state.lang === "vi" ? "Thời tiết" : "Weather"));
          }
          if (subEl) {
            subEl.textContent = w.ok ? `${Math.round(w.low)}°–${Math.round(w.high)}° · ${w.humidity}%` : (state.lang === "vi" ? "Chạm để cập nhật" : "Tap to refresh");
          }
        } else if (kind === "mic") {
          el.classList.toggle("live-mic-muted", Boolean(tel.micOk && tel.micMuted));
          el.classList.toggle("live-mic-open", Boolean(tel.micOk && !tel.micMuted));
          const iconEl = el.querySelector('[data-live="mic-icon"]');
          const stateEl = el.querySelector('[data-live="mic-state"]');
          if (iconEl) iconEl.innerHTML = renderDeckIcon({ type: "builtin", value: tel.micMuted ? "mic-off" : "mic" }, "mic");
          if (stateEl) stateEl.textContent = tel.micOk ? (tel.micMuted ? t("micOff") : t("micOn")) : (tile.label || "Mic");
        } else if (kind === "media") {
          const titleEl = el.querySelector('[data-live="media-title"]');
          const artistEl = el.querySelector('[data-live="media-artist"]');
          const iconEl = el.querySelector('[data-live="media-icon"]');
          const volEl = el.querySelector('[data-live="vol"]');
          const m = tel.media || {};
          if (titleEl) titleEl.textContent = m.title || t("noMedia");
          if (artistEl) artistEl.textContent = m.artist || "";
          if (iconEl) iconEl.innerHTML = renderDeckIcon({ type: "builtin", value: m.playback === "playing" ? "pause" : "play" }, "music");
          if (volEl) volEl.textContent = tel.audioOk ? (tel.audioMuted ? "MUTE" : `${tel.volume}%`) : "";
        } else if (kind === "pomodoro") {
          const p = tel.pomodoro || {};
          el.classList.toggle("live-pomo-running", Boolean(p.running));
          const phaseEl = el.querySelector('[data-live="pomo-phase"]');
          const timeEl = el.querySelector('[data-live="pomo-time"]');
          const fill = el.querySelector('[data-live="meter"]');
          if (phaseEl) phaseEl.textContent = p.phase === "break" ? t("pomoBreak") : t("pomoWork");
          if (timeEl) timeEl.textContent = formatDurationMMSS(p.remainingSec);
          if (fill && p.totalSec > 0) {
            const pct = Math.max(0, Math.min(100, (1 - p.remainingSec / p.totalSec) * 100));
            fill.style.width = `${pct}%`;
            fill.style.backgroundColor = p.phase === "break" ? "#34d399" : "#fbbf24";
          }
        } else if (kind === "obs_stream") {
          const o = tel.obs || {};
          el.classList.toggle("live-obs-on", Boolean(o.connected && o.streaming));
          const v = el.querySelector('[data-live="val"]');
          const s = el.querySelector('[data-live="sub"]');
          const disc = state.lang === "vi" ? "Chưa kết nối" : "Disconnected";
          if (v) v.textContent = o.connected ? (o.streaming ? "LIVE" : "OFF") : "OBS--";
          if (s) s.textContent = o.connected ? (o.streaming ? (o.streamTime || "Streaming") : (o.scene || "Ready")) : disc;
        } else if (kind === "obs_record") {
          const o = tel.obs || {};
          el.classList.toggle("live-obs-on", Boolean(o.connected && o.recording));
          const v = el.querySelector('[data-live="val"]');
          const s = el.querySelector('[data-live="sub"]');
          const disc = state.lang === "vi" ? "Chưa kết nối" : "Disconnected";
          const ready = state.lang === "vi" ? "Sẵn sàng" : "Ready";
          if (v) v.textContent = o.connected ? (o.recordPaused ? "PAUSE" : (o.recording ? "REC" : "IDLE")) : "OBS--";
          if (s) s.textContent = o.connected ? (o.recording ? (o.recordTime || "Recording") : ready) : disc;
        } else if (kind === "obs_scene") {
          const o = tel.obs || {};
          const want = (tile.live && tile.live.target) || (tile.action && tile.action.args) || "";
          const active = Boolean(o.connected && want && o.scene === want);
          el.classList.toggle("live-active-on", active);
          const v = el.querySelector('[data-live="val"]');
          const s = el.querySelector('[data-live="sub"]');
          if (v) v.textContent = o.connected ? (active ? "ACTIVE" : (o.scene || "--")) : "OBS--";
          if (s) s.textContent = o.connected ? (want || o.scene || "") : (state.lang === "vi" ? "Chưa kết nối" : "Disconnected");
        } else if (kind === "ha_entity") {
          const eid = (tile.live && tile.live.target) || (tile.action && tile.action.target) || "";
          const ent = tel.haStates && eid ? tel.haStates[eid] : null;
          const isOn = Boolean(ent && ent.state === "on");
          el.classList.toggle("live-active-on", isOn);
          const v = el.querySelector('[data-live="val"]');
          const s = el.querySelector('[data-live="sub"]');
          const onTxt = state.lang === "vi" ? "BẬT" : "ON";
          const offTxt = state.lang === "vi" ? "TẮT" : "OFF";
          if (v) v.textContent = ent ? (ent.state === "on" ? onTxt : ent.state === "off" ? offTxt : ent.state) : "--";
          if (s) s.textContent = ent && ent.name ? ent.name : eid;
        } else if (kind === "app_audio") {
          const appName = ((tile.live && tile.live.target) || (tile.action && tile.action.appName) || "").toLowerCase().replace(/\.exe$/, "");
          const hit = Array.isArray(tel.audioApps)
            ? tel.audioApps.find((a) => (a.name || "").toLowerCase().replace(/\.exe$/, "").includes(appName))
            : null;
          const v = el.querySelector('[data-live="val"]');
          const s = el.querySelector('[data-live="sub"]');
          const fill = el.querySelector('[data-live="meter"]');
          if (v) v.textContent = hit ? (hit.muted ? "MUTE" : `${hit.volume}%`) : "--%";
          if (s) s.textContent = hit ? hit.name : (appName || "App");
          if (fill) {
            fill.style.width = `${hit && !hit.muted ? hit.volume : 0}%`;
            fill.style.backgroundColor = hit && hit.muted ? "#ef4444" : "#38bdf8";
          }
        }
      }
    }

    function flashTile(tileId, ok) {
      const item = state.tileElements.get(tileId);
      if (!item) return;
      const cls = ok ? "flash-ok" : "flash-err";
      item.el.classList.remove("flash-ok", "flash-err");
      void item.el.offsetWidth;
      item.el.classList.add(cls);
      setTimeout(() => item.el.classList.remove(cls), 340);
    }

    function onTilePress(tile, btn) {
      triggerHaptic("tap");
      const action = tile.action || { kind: "none" };
      if (action.kind === "none") return;

      // Client-side navigation actions work even in view-only mode.
      if (action.kind === "folder") {
        transitionStage(() => {
          state.folderStack.push(action.target);
        }, { kind: "zoom-in" });
        return;
      }
      if (action.kind === "back") {
        transitionStage(() => {
          state.folderStack.pop();
        }, { kind: "zoom-out" });
        return;
      }
      if (action.kind === "page") {
        const view = computeGridView(state.deck, state.profileId, state.pageIndex, []);
        const curSlot = currentSlotIndex();
        if (action.target === "overview" || action.target === "board") {
          transitionStage(() => {
            state.folderStack = [];
            state.viewMode = "board";
          }, { kind: "slide", dir: computePageDirection(curSlot, 0) || -1 });
          return;
        }
        let nextIdx = state.pageIndex;
        let dir = 1;
        if (action.target === "next") {
          nextIdx = (state.pageIndex + 1) % Math.max(1, view.pages.length);
          dir = 1;
        } else if (action.target === "prev") {
          nextIdx = (state.pageIndex - 1 + view.pages.length) % Math.max(1, view.pages.length);
          dir = -1;
        } else {
          const idx = view.pages.findIndex((p) => p.id === action.target);
          if (idx >= 0) {
            nextIdx = idx;
            dir = computePageDirection(curSlot, idx + 1) || 1;
          }
        }
        transitionStage(() => {
          state.folderStack = [];
          state.viewMode = "deck";
          state.pageIndex = nextIdx;
        }, { kind: "slide", dir });
        return;
      }
      if (action.kind === "profile") {
        sendWS({ type: "profile", profileId: action.target });
        transitionStage(() => {
          state.viewMode = "deck";
          state.profileId = action.target;
          state.pageIndex = 0;
          state.folderStack = [];
        }, { kind: "fade" });
        return;
      }

      if (state.access === "view") {
        flashTile(tile.id, false);
        showToast(t("viewOnly"));
        return;
      }

      if (action.confirm && state.settings.confirmDangerous !== false) {
        state.pendingConfirm = tile;
        $("#modal-desc").textContent = t("confirmDesc", { label: tile.label || tile.id });
        $("#confirm-modal").hidden = false;
        return;
      }

      triggerTile(tile, false);
    }

    async function triggerTile(tile, confirmed) {
      const seq = ++state.sequence;
      const payload = {
        type: "trigger",
        profileId: state.profileId,
        tileId: tile.id,
        sequence: seq,
        confirmed: Boolean(confirmed),
      };
      if (sendWS(payload)) return;

      // HTTP fallback while WebSocket is reconnecting
      try {
        const resp = await fetch("/api/trigger", {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
            "Authorization": "Bearer " + state.token,
          },
          body: JSON.stringify(payload),
        });
        if (resp.status === 401) {
          await handleUnauthorized();
          return;
        }
        const res = await resp.json();
        flashTile(tile.id, Boolean(res.ok));
        if (!res.ok && res.message) showToast(res.message);
      } catch {
        flashTile(tile.id, false);
        showToast(t("offline"));
      }
    }

    function sendWS(obj) {
      if (state.ws && state.ws.readyState === WebSocket.OPEN) {
        state.ws.send(JSON.stringify(obj));
        return true;
      }
      return false;
    }

    function connectWS() {
      if (!state.token) return;
      clearTimeout(state.reconnectTimer);
      if (state.ws) {
        try { state.ws.close(); } catch {}
      }
      const proto = location.protocol === "https:" ? "wss:" : "ws:";
      state.wsStatus = "reconnecting";
      updateStatusPill();

      const ws = new WebSocket(`${proto}//${location.host}/api/ws`);
      state.ws = ws;

      ws.addEventListener("open", () => {
        ws.send(JSON.stringify({ type: "auth", token: state.token }));
      });

      ws.addEventListener("message", (ev) => {
        let msg;
        try { msg = JSON.parse(ev.data); } catch { return; }
        switch (msg.type) {
          case "hello":
            state.wsStatus = "online";
            state.reconnectDelay = 800;
            state.host = msg.host || state.host;
            state.access = msg.access || "full";
            state.assignedProfileId = msg.assignedProfileId || "";
            if (msg.toggleStates) state.toggleStates = msg.toggleStates;
            if (msg.settings) {
              state.settings = msg.settings;
              state.lang = msg.settings.language || state.lang;
            }
            if (msg.deck) {
              state.deck = msg.deck;
              state.profileId = resolveSyncedProfile("", msg.deck, state.assignedProfileId).profileId;
            }
            if (msg.telemetry) state.telemetry = msg.telemetry;
            showDeckScreen();
            break;
          case "deck": {
            const sync = resolveSyncedProfile(state.profileId, msg.deck, state.assignedProfileId);
            if (sync.changed) {
              const activeProf = (msg.deck.profiles || []).find((p) => p.id === sync.profileId);
              if (activeProf && activeProf.name) {
                showToast(activeProf.name);
              }
              transitionStage(() => {
                state.deck = msg.deck;
                state.profileId = sync.profileId;
                state.pageIndex = 0;
                state.folderStack = [];
              }, { kind: "fade" });
            } else {
              state.deck = msg.deck;
              renderDeck();
            }
            break;
          }
          case "assigned_profile": {
            state.assignedProfileId = msg.profileId || "";
            if (state.deck) {
              const sync = resolveSyncedProfile(state.profileId, state.deck, state.assignedProfileId);
              if (sync.changed) {
                const activeProf = (state.deck.profiles || []).find((p) => p.id === sync.profileId);
                if (activeProf && activeProf.name) showToast(activeProf.name);
                transitionStage(() => {
                  state.profileId = sync.profileId;
                  state.pageIndex = 0;
                  state.folderStack = [];
                }, { kind: "fade" });
              }
            }
            break;
          }
          case "toggle_states":
            state.toggleStates = msg.toggleStates || {};
            renderDeck();
            break;
          case "telemetry":
            state.telemetry = msg.telemetry;
            updateLiveTiles();
            break;
          case "settings":
            state.settings = msg.settings || state.settings;
            state.lang = state.settings.language || state.lang;
            ScreenAwake.setEnabled(state.settings.keepPhoneAwake !== false);
            applyLanguageTexts();
            updateLiveTiles();
            break;
          case "access":
            state.access = msg.access || "full";
            updateStatusPill();
            renderDeck();
            break;
          case "action_result":
            flashTile(msg.tileId, Boolean(msg.result && msg.result.ok));
            if (msg.result && !msg.result.ok && msg.result.message) {
              showToast(msg.result.message);
            }
            break;
          case "revoked":
            DeckAuth.saveToken("");
            state.token = "";
            ws.close();
            if (msg.reason === "revoked_by_pc" || msg.reason === "revoked_all") {
              showPairingScreen(t("revoked"));
            } else {
              void handleUnauthorized();
            }
            break;
        }
      });

      ws.addEventListener("close", () => {
        if (state.ws !== ws) return;
        state.ws = null;
        if (!state.token) return;
        state.wsStatus = "reconnecting";
        updateStatusPill();
        state.reconnectTimer = setTimeout(() => {
          state.reconnectDelay = Math.min(6000, Math.round(state.reconnectDelay * 1.5));
          connectWS();
        }, state.reconnectDelay);
      });
    }

    async function handleUnauthorized() {
      const resumed = await DeckAuth.reconnectRemembered().catch(() => null);
      if (resumed && resumed.token) {
        state.token = resumed.token;
        state.deck = resumed.deck || state.deck;
        connectWS();
      } else {
        DeckAuth.saveToken("");
        state.token = "";
        showPairingScreen("");
      }
    }

    // Interactive finger-following horizontal swipe across Page 1 (Overview) <-> Page 2+ (Deck)
    let swipeStartX = 0;
    let swipeStartY = 0;
    let swipeStartTime = 0;
    let swipeAxis = ""; // "" | "x" | "y"
    const deckShell = $("#deck-shell");

    function springBackStage() {
      const el = activeStageEl();
      if (!el) return;
      el.style.transition = "transform 260ms cubic-bezier(0.22, 1, 0.36, 1), opacity 200ms ease";
      el.style.transform = "translate3d(0, 0, 0)";
      el.style.opacity = "1";
      const myId = ++navAnimId;
      clearTimeout(navDoneTimer);
      navDoneTimer = setTimeout(() => {
        if (myId === navAnimId) clearStageTransform(el);
      }, 270);
    }

    deckShell.addEventListener("touchstart", (e) => {
      if (e.touches.length !== 1) return;
      swipeStartX = e.touches[0].clientX;
      swipeStartY = e.touches[0].clientY;
      swipeStartTime = performance.now();
      swipeAxis = "";
    }, { passive: true });

    deckShell.addEventListener("touchmove", (e) => {
      if (state.sliderDragging || e.touches.length !== 1 || state.folderStack.length > 0 || !state.deck || prefersReducedMotion()) return;
      const dx = e.touches[0].clientX - swipeStartX;
      const dy = e.touches[0].clientY - swipeStartY;
      if (!swipeAxis) {
        if (Math.abs(dx) > 10 && Math.abs(dx) > Math.abs(dy) * 1.15) {
          swipeAxis = "x";
          document.querySelectorAll(".tile.pressed").forEach((b) => b.classList.remove("pressed"));
        } else if (Math.abs(dy) > 10) {
          swipeAxis = "y";
        }
      }
      if (swipeAxis !== "x") return;
      const el = activeStageEl();
      if (!el) return;
      navAnimId++;
      clearTimeout(navExitTimer);
      clearTimeout(navDoneTimer);
      const offset = Math.max(-110, Math.min(110, dx * 0.45));
      el.style.transition = "none";
      el.style.transform = `translate3d(${offset}px, 0, 0)`;
      el.style.opacity = String(Math.max(0.62, 1 - Math.abs(offset) / 260));
    }, { passive: true });

    deckShell.addEventListener("touchend", (e) => {
      if (state.sliderDragging || e.changedTouches.length !== 1 || state.folderStack.length > 0 || !state.deck) return;
      const dx = e.changedTouches[0].clientX - swipeStartX;
      const dy = e.changedTouches[0].clientY - swipeStartY;
      const dt = Math.max(1, performance.now() - swipeStartTime);
      const wasHorizontal = swipeAxis === "x" || (Math.abs(dx) > 52 && Math.abs(dx) > Math.abs(dy) * 1.4);
      swipeAxis = "";

      const view = computeGridView(state.deck, state.profileId, state.pageIndex, []);
      const total = 1 + view.pages.length; // index 0 = Board, 1..N = Deck pages
      const triggered = wasHorizontal && total > 1 && (Math.abs(dx) > 52 || (Math.abs(dx) > 28 && dt < 220));

      if (triggered) {
        const dir = dx < 0 ? 1 : -1;
        const cur = currentSlotIndex();
        const next = dir > 0 ? (cur + 1) % total : (cur - 1 + total) % total;
        triggerHaptic("light");
        transitionStage(() => {
          if (next === 0) {
            state.viewMode = "board";
          } else {
            state.viewMode = "deck";
            state.pageIndex = next - 1;
          }
        }, { kind: "slide", dir });
      } else if (wasHorizontal) {
        springBackStage();
      }
    }, { passive: true });

    deckShell.addEventListener("touchcancel", () => {
      if (swipeAxis === "x") springBackStage();
      swipeAxis = "";
    }, { passive: true });

    // Topbar & modal events
    $("#folder-crumb").addEventListener("click", () => {
      triggerHaptic("light");
      transitionStage(() => {
        state.folderStack.pop();
      }, { kind: "zoom-out" });
    });

    $("#modal-cancel").addEventListener("click", () => {
      triggerHaptic("light");
      state.pendingConfirm = null;
      $("#confirm-modal").hidden = true;
    });

    $("#modal-confirm").addEventListener("click", () => {
      triggerHaptic("double");
      const tile = state.pendingConfirm;
      state.pendingConfirm = null;
      $("#confirm-modal").hidden = true;
      if (tile) void triggerTile(tile, true);
    });

    $("#pair-form").addEventListener("submit", async (e) => {
      e.preventDefault();
      const code = $("#pair-code").value.trim();
      const name = $("#pair-name").value.trim();
      $("#pair-error").textContent = "";
      try {
        const res = await DeckAuth.pairWithCode(code, name);
        state.token = res.token;
        state.deck = res.deck;
        state.host = res.host || state.host;
        state.access = res.access || "full";
        connectWS();
      } catch (err) {
        const map = {
          invalid_code: t("errInvalidCode"),
          code_expired: t("errExpired"),
          too_many_tries: t("errTooMany"),
        };
        $("#pair-error").textContent = map[err.message] || err.message;
      }
    });

    setInterval(updateLiveTiles, 1000);

    // Boot sequence: URL ?pair= token -> saved session -> Ed25519 silent reconnect -> manual code
    async function boot() {
      try {
        const info = await fetch("/api/info").then((r) => r.json());
        if (info.host) state.host = info.host;
        if (info.settings && info.settings.language) state.lang = info.settings.language;
      } catch {}
      applyLanguageTexts();

      const params = new URLSearchParams(location.search);
      const pairToken = params.get("pair");
      if (pairToken) {
        history.replaceState(null, "", "/");
        try {
          const res = await DeckAuth.pairWithToken(pairToken, DeckAuth.guessDeviceName());
          state.token = res.token;
          state.deck = res.deck;
          state.host = res.host || state.host;
          state.access = res.access || "full";
          connectWS();
          return;
        } catch (err) {
          showPairingScreen(err.message === "code_expired" ? t("errExpired") : t("errInvalidCode"));
          return;
        }
      }

      const saved = DeckAuth.getSavedToken();
      if (saved) {
        state.token = saved;
        connectWS();
        return;
      }

      const resumed = await DeckAuth.reconnectRemembered().catch(() => null);
      if (resumed && resumed.token) {
        state.token = resumed.token;
        state.deck = resumed.deck;
        state.host = resumed.host || state.host;
        state.access = resumed.access || "full";
        connectWS();
        return;
      }

      showPairingScreen("");
    }

    void boot();
  })();
}
