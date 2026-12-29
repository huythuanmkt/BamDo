"use strict";

// Shared StatHop-style Fixed Page 1 Overview Board renderer (used by both Phone PWA and PC Studio).
const StatHopBoard = (() => {
  const RING_C = 2 * Math.PI * 26; // ~163.36 for r=26

  function ringSVG(valId, ringId) {
    return `
      <div class="sh-ring">
        <svg viewBox="0 0 64 64" aria-hidden="true">
          <circle class="track" cx="32" cy="32" r="26"></circle>
          <circle class="fill" data-b="${ringId}" cx="32" cy="32" r="26"
            stroke-dasharray="${RING_C.toFixed(2)}" stroke-dashoffset="${RING_C.toFixed(2)}"
            transform="rotate(-90 32 32)"></circle>
        </svg>
        <span class="sh-ring-val sh-mono" data-b="${valId}">--</span>
      </div>`;
  }

  function svgBtn(name) {
    const path = (typeof DECK_ICONS !== "undefined" && DECK_ICONS[name]) || "";
    return `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${path}</svg>`;
  }

  function mount(container, handlers = {}) {
    container.innerHTML = `
      <div class="sh-board">
        <!-- Left Column: Clock · Weather · Pomodoro -->
        <div class="sh-col sh-col-left">
          <section class="sh-card sh-clock">
            <div class="sh-between">
              <span class="sh-muted" data-b="tz">Hà Nội · GMT+7</span>
              <span class="sh-chip" data-b="period">Sáng</span>
            </div>
            <div class="sh-clock-main sh-mono">
              <span class="sh-clock-hm" data-b="hm">--:--</span>
              <span class="sh-clock-sec" data-b="sec">:00</span>
            </div>
            <div class="sh-between">
              <div>
                <div class="sh-weekday" data-b="weekday">--</div>
                <div class="sh-date" data-b="date">--</div>
              </div>
              <svg class="sh-cal-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <rect width="18" height="18" x="3" y="4" rx="2"/><line x1="16" x2="16" y1="2" y2="6"/><line x1="8" x2="8" y1="2" y2="6"/><line x1="3" x2="21" y1="10" y2="10"/>
              </svg>
            </div>
            <div>
              <div class="sh-between sh-muted">
                <span data-b="day-lbl">Tiến độ ngày</span>
                <span class="sh-mono" data-b="day-pct">0%</span>
              </div>
              <div class="sh-bar"><div class="sh-bar-fill" data-b="day-bar"></div></div>
            </div>
          </section>

          <section class="sh-card sh-weather" data-b="wx-card" title="Chạm để cập nhật thời tiết">
            <div class="sh-between">
              <div class="sh-row">
                <div class="sh-wx-icon" data-b="wx-icon">${svgBtn("cloud-sun")}</div>
                <span class="sh-wx-temp sh-mono" data-b="wx-temp">--°</span>
              </div>
              <div class="sh-wx-right">
                <div class="sh-wx-cond" data-b="wx-cond">--</div>
                <div class="sh-wx-hl sh-mono" data-b="wx-hl">H--° · L--°</div>
              </div>
            </div>
            <div class="sh-wx-foot">
              <span><span data-b="hum-lbl">Ẩm</span> <b class="sh-mono" data-b="wx-hum">--%</b></span>
              <span><span data-b="wind-lbl">Gió</span> <b class="sh-mono" data-b="wx-wind">-- km/h</b></span>
              <span>UV <b class="sh-mono" data-b="wx-uv">--</b></span>
            </div>
          </section>

          <section class="sh-card sh-pomodoro">
            <div class="sh-between">
              <span class="sh-muted">Pomodoro</span>
              <div class="sh-pomo-dots">
                <span class="sh-dot" data-b="pd0"></span>
                <span class="sh-dot" data-b="pd1"></span>
                <span class="sh-dot" data-b="pd2"></span>
                <span class="sh-dot" data-b="pd3"></span>
                <span class="sh-muted sh-mono" style="margin-left:4px" data-b="pomo-count">0/4</span>
              </div>
            </div>
            <div class="sh-between">
              <div>
                <div class="sh-pomo-time sh-mono" data-b="pomo-time">25:00</div>
                <div class="sh-muted" data-b="pomo-sub">Tập trung · còn lại</div>
              </div>
              <button type="button" class="sh-pomo-btn" data-b="pomo-btn" aria-label="Start/Pause Pomodoro">
                ${svgBtn("play")}
              </button>
            </div>
          </section>
        </div>

        <!-- Right Column: Computer (CPU/RAM/GPU/Temp/Disk/Internet) · Media Play -->
        <div class="sh-col sh-col-right">
          <section class="sh-card sh-computer">
            <div class="sh-between">
              <div class="sh-row" style="min-width:0">
                <span class="sh-chip sh-chip-blue">${svgBtn("monitor").replace('<svg ', '<svg width="13" height="13" ')} Computer</span>
                <span class="sh-muted" style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap" data-b="host">Bấm Đỡ PC · Windows</span>
              </div>
              <div class="sh-row" style="gap:5px;flex-shrink:0">
                <span class="sh-dot ok" data-b="host-dot"></span>
                <span class="sh-muted" data-b="host-status">Online</span>
              </div>
            </div>

            <div class="sh-gauges">
              <div class="sh-gauge sh-gauge-cpu">
                ${ringSVG("cpu-val", "cpu-ring")}
                <span class="sh-gauge-name">CPU</span>
                <span class="sh-gauge-sub sh-mono" data-b="cpu-sub">--</span>
              </div>
              <div class="sh-gauge sh-gauge-ram">
                ${ringSVG("ram-val", "ram-ring")}
                <span class="sh-gauge-name">RAM</span>
                <span class="sh-gauge-sub sh-mono" data-b="ram-sub">--</span>
              </div>
              <div class="sh-gauge sh-gauge-gpu">
                ${ringSVG("gpu-val", "gpu-ring")}
                <span class="sh-gauge-name">GPU</span>
                <span class="sh-gauge-sub sh-mono" data-b="gpu-sub">--</span>
              </div>
              <div class="sh-gauge sh-gauge-temp">
                ${ringSVG("g4-val", "g4-ring")}
                <span class="sh-gauge-name" data-b="g4-name">Nhiệt độ</span>
                <span class="sh-gauge-sub sh-mono" data-b="g4-sub">--</span>
              </div>
            </div>

            <div class="sh-pc-details">
              <div class="sh-pc-col">
                <div class="sh-between sh-muted">
                  <span>Ổ đĩa C:</span>
                  <span class="sh-mono" data-b="disk-sub">--</span>
                </div>
                <div class="sh-bar"><div class="sh-bar-fill" data-b="disk-bar"></div></div>
              </div>

              <div class="sh-pc-col">
                <span class="sh-muted">Internet</span>
                <span class="sh-net-down sh-mono" data-b="net-down">↓ --</span>
                <span class="sh-net-up sh-mono" data-b="net-up">↑ --</span>
              </div>

              <div class="sh-pc-col">
                <div class="sh-between sh-muted">
                  <span>Uptime</span>
                  <span class="sh-mono" data-b="uptime">--</span>
                </div>
                <button type="button" class="sh-mic-pill" data-b="mic-btn">
                  <span class="sh-dot ok" data-b="mic-dot"></span>
                  <span data-b="mic-lbl">Mic Bật</span>
                </button>
              </div>
            </div>
          </section>

          <section class="sh-card sh-media">
            <div class="sh-between">
              <div class="sh-row">
                <span class="sh-chip">${svgBtn("music").replace('<svg ', '<svg width="13" height="13" ')} Media Play</span>
                <span class="sh-chip sh-mono" data-b="vol-chip">--%</span>
              </div>
              <div class="sh-row" style="gap:5px">
                <span class="sh-dot" data-b="media-dot"></span>
                <span class="sh-muted" data-b="media-status">--</span>
              </div>
            </div>

            <div class="sh-media-body">
              <div class="sh-media-info">
                <div class="sh-media-title" data-b="media-title">Chưa phát nhạc</div>
                <div class="sh-media-artist" data-b="media-artist">Mở Spotify, YouTube hoặc trình phát nhạc trên PC</div>
              </div>
              <div class="sh-media-controls">
                <button type="button" class="sh-mbtn" data-media="previous" aria-label="Previous">${svgBtn("prev")}</button>
                <button type="button" class="sh-mbtn primary" data-media="play_pause" data-b="play-btn" aria-label="Play/Pause">${svgBtn("play")}</button>
                <button type="button" class="sh-mbtn" data-media="next" aria-label="Next">${svgBtn("next")}</button>
              </div>
            </div>

            <div class="sh-media-vol">
              <button type="button" class="sh-mbtn" style="width:28px;height:28px;border-radius:8px" data-media="volume_down" aria-label="Vol Down">${svgBtn("volume-down")}</button>
              <div class="sh-vol-bar"><div class="sh-vol-bar-fill" data-b="vol-bar"></div></div>
              <button type="button" class="sh-mbtn" style="width:28px;height:28px;border-radius:8px" data-media="volume_up" aria-label="Vol Up">${svgBtn("volume-up")}</button>
              <button type="button" class="sh-mbtn" style="width:28px;height:28px;border-radius:8px" data-media="mute" aria-label="Mute">${svgBtn("volume-mute")}</button>
            </div>
          </section>

          <section class="sh-status-strip" data-b="status-strip">
            <span class="sh-chip" data-b="st-app" hidden></span>
            <span class="sh-chip" data-b="st-dev" hidden></span>
            <span class="sh-chip" data-b="st-obs" hidden></span>
          </section>
        </div>
      </div>
    `;

    // Wire interactive callbacks
    const q = (k) => container.querySelector(`[data-b="${k}"]`);

    const wxCard = q("wx-card");
    if (wxCard && handlers.onWeatherRefresh) {
      wxCard.addEventListener("click", () => handlers.onWeatherRefresh());
    }

    const pomoBtn = q("pomo-btn");
    if (pomoBtn && handlers.onPomodoro) {
      let holdTimer = null;
      let longPressed = false;
      pomoBtn.addEventListener("pointerdown", () => {
        longPressed = false;
        holdTimer = setTimeout(() => {
          longPressed = true;
          handlers.onPomodoro("reset");
        }, 650);
      });
      const clearHold = () => clearTimeout(holdTimer);
      pomoBtn.addEventListener("pointerup", clearHold);
      pomoBtn.addEventListener("pointerleave", clearHold);
      pomoBtn.addEventListener("pointercancel", clearHold);
      pomoBtn.addEventListener("click", () => {
        if (!longPressed) handlers.onPomodoro("toggle");
      });
    }

    const micBtn = q("mic-btn");
    if (micBtn && handlers.onMicToggle) {
      micBtn.addEventListener("click", () => handlers.onMicToggle());
    }

    container.querySelectorAll("[data-media]").forEach((btn) => {
      btn.addEventListener("click", () => {
        if (handlers.onMedia) handlers.onMedia(btn.dataset.media);
      });
    });

    return {
      update(ctx) {
        updateDOM(container, ctx);
      },
    };
  }

  function setRing(el, pct) {
    if (!el) return;
    const clamped = Math.max(0, Math.min(100, Number(pct) || 0));
    el.setAttribute("stroke-dashoffset", (RING_C * (1 - clamped / 100)).toFixed(2));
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
    if (d > 0) return `${d}d ${String(h).padStart(2, "0")}h`;
    if (h > 0) return `${h}h ${String(m).padStart(2, "0")}m`;
    return `${m}m`;
  }

  function fmtMMSS(sec) {
    const s = Math.max(0, Math.floor(Number(sec) || 0));
    return String(Math.floor(s / 60)).padStart(2, "0") + ":" + String(s % 60).padStart(2, "0");
  }

  function updateDOM(container, { tel, host, online = true, lang = "vi", widgets = null }) {
    const q = (k) => container.querySelector(`[data-b="${k}"]`);
    const isVi = lang !== "en";
    const now = new Date();

    // Apply V2.3 Page 1 Widget visibility
    const wCfg = widgets || { clock: true, weather: true, pomodoro: true, computer: true, media: true, status: true };
    const setVis = (sel, show) => {
      const el = container.querySelector(sel);
      if (el) el.hidden = !show;
    };
    setVis(".sh-clock", wCfg.clock !== false);
    setVis(".sh-weather", wCfg.weather !== false);
    setVis(".sh-pomodoro", wCfg.pomodoro !== false);
    setVis(".sh-computer", wCfg.computer !== false);
    setVis(".sh-media", wCfg.media !== false);

    const leftOn = wCfg.clock !== false || wCfg.weather !== false || wCfg.pomodoro !== false;
    const rightOn = wCfg.computer !== false || wCfg.media !== false || wCfg.status !== false;
    setVis(".sh-col-left", leftOn);
    setVis(".sh-col-right", rightOn);
    const boardEl = container.querySelector(".sh-board");
    if (boardEl) boardEl.classList.toggle("single-col", !leftOn || !rightOn);

    // 1. Clock & Day progress
    const hh = String(now.getHours()).padStart(2, "0");
    const mm = String(now.getMinutes()).padStart(2, "0");
    const ss = String(now.getSeconds()).padStart(2, "0");
    const gmtOffset = -now.getTimezoneOffset() / 60;
    const gmtStr = `GMT${gmtOffset >= 0 ? "+" : ""}${gmtOffset}`;
    const city = (tel && tel.weather && tel.weather.city) || "Hà Nội";
    q("tz").textContent = `${city} · ${gmtStr}`;

    const hr = now.getHours();
    const period = isVi
      ? (hr < 12 ? "Sáng" : hr < 18 ? "Chiều" : "Tối")
      : (hr < 12 ? "Morning" : hr < 18 ? "Afternoon" : "Evening");
    q("period").textContent = period;
    q("hm").textContent = `${hh}:${mm}`;
    q("sec").textContent = `:${ss}`;
    q("weekday").textContent = now.toLocaleDateString(isVi ? "vi-VN" : "en-US", { weekday: "long" });
    q("date").textContent = now.toLocaleDateString(isVi ? "vi-VN" : "en-US", { day: "2-digit", month: "short", year: "numeric" });

    const dayPct = Math.round(((now.getHours() * 3600 + now.getMinutes() * 60 + now.getSeconds()) / 86400) * 100);
    q("day-lbl").textContent = isVi ? "Tiến độ ngày" : "Day progress";
    q("day-pct").textContent = `${dayPct}%`;
    q("day-bar").style.width = `${dayPct}%`;

    // Host header
    q("host").textContent = `${host || "Bấm Đỡ PC"} · Windows`;
    q("host-dot").className = "sh-dot " + (online ? "ok" : "err");
    q("host-status").textContent = online ? "Online" : "Offline";

    if (!tel) return;

    // 2. Weather
    const w = tel.weather || {};
    q("wx-icon").innerHTML = svgBtn(w.icon || "cloud-sun");
    q("wx-temp").textContent = w.ok ? `${Math.round(w.temp)}°` : "--°";
    q("wx-cond").textContent = w.ok ? (isVi ? w.descVi : w.descEn) : (w.city || (isVi ? "Đang tải…" : "Loading…"));
    q("wx-hl").textContent = w.ok ? `H${Math.round(w.high)}° · L${Math.round(w.low)}°` : (isVi ? "Chạm để làm mới" : "Tap to refresh");
    q("hum-lbl").textContent = isVi ? "Ẩm" : "Hum.";
    q("wind-lbl").textContent = isVi ? "Gió" : "Wind";
    q("wx-hum").textContent = w.ok ? `${w.humidity}%` : "--%";
    q("wx-wind").textContent = w.ok ? `${Math.round(w.windKmh || 0)} km/h` : "--";
    q("wx-uv").textContent = w.ok ? String(w.uv ?? 0) : "--";

    // 3. Pomodoro
    const p = tel.pomodoro || {};
    const sessions = Math.min(4, p.sessions || 0);
    for (let i = 0; i < 4; i++) {
      const dot = q("pd" + i);
      if (dot) dot.className = "sh-dot" + (i < sessions ? " blue" : "");
    }
    q("pomo-count").textContent = `${sessions}/4`;
    q("pomo-time").textContent = fmtMMSS(p.remainingSec);
    q("pomo-sub").textContent = p.phase === "break"
      ? (isVi ? "Nghỉ ngắn · còn lại" : "Break · remaining")
      : (isVi ? "Tập trung · còn lại" : "Focus · remaining");
    const pomoBtn = q("pomo-btn");
    pomoBtn.classList.toggle("running", Boolean(p.running));
    pomoBtn.innerHTML = svgBtn(p.running ? "pause" : "play");

    // 4. Computer Gauges (CPU · RAM · GPU · Temp or Disk)
    const cpu = tel.cpuOk ? Math.round(tel.cpu) : 0;
    q("cpu-val").textContent = tel.cpuOk ? `${cpu}%` : "--";
    setRing(q("cpu-ring"), tel.cpuOk ? cpu : 0);
    q("cpu-sub").textContent = tel.cpuCores ? `${tel.cpuCores} threads` : "Windows";

    const ram = tel.ramTotalGb ? Math.round(tel.ramPercent) : 0;
    q("ram-val").textContent = tel.ramTotalGb ? `${ram}%` : "--";
    setRing(q("ram-ring"), ram);
    q("ram-sub").textContent = tel.ramTotalGb ? `${tel.ramUsedGb}/${tel.ramTotalGb}G` : "--";

    const g = tel.gpu || {};
    const gpuPct = g.ok ? Math.round(g.usage || 0) : 0;
    q("gpu-val").textContent = g.ok ? `${gpuPct}%` : "--";
    setRing(q("gpu-ring"), g.ok ? gpuPct : 0);
    q("gpu-sub").textContent = g.vramTotalGb ? `${g.vramUsedGb}/${g.vramTotalGb}G` : (g.ok ? "3D Engine" : "--");

    if (g.tempOk && g.tempC > 0) {
      q("g4-name").textContent = isVi ? "Nhiệt độ" : "Temperature";
      q("g4-val").textContent = `${g.tempC}°`;
      setRing(q("g4-ring"), Math.min(100, (g.tempC / 95) * 100));
      q("g4-sub").textContent = "GPU core";
    } else {
      const dp = tel.diskOk ? Math.round(tel.diskPercent) : 0;
      q("g4-name").textContent = isVi ? "Ổ đĩa C:" : "Drive C:";
      q("g4-val").textContent = tel.diskOk ? `${dp}%` : "--";
      setRing(q("g4-ring"), dp);
      q("g4-sub").textContent = tel.diskOk ? `${tel.diskFreeGb}G free` : "--";
    }

    // PC bottom strip: Disk · Internet · Uptime & Mic
    q("disk-sub").textContent = tel.diskOk ? `${Math.round(tel.diskUsedGb)}/${Math.round(tel.diskTotalGb)}G` : "--";
    q("disk-bar").style.width = `${tel.diskOk ? Math.min(100, tel.diskPercent) : 0}%`;
    q("net-down").textContent = "↓ " + (tel.netOk ? fmtRate(tel.netDownBps) : "0 B/s");
    q("net-up").textContent = "↑ " + (tel.netOk ? fmtRate(tel.netUpBps) : "0 B/s");
    q("uptime").textContent = tel.uptimeSec ? fmtUptime(tel.uptimeSec) : "--";

    const micBtn = q("mic-btn");
    const micDot = q("mic-dot");
    const micLbl = q("mic-lbl");
    micBtn.classList.toggle("muted", Boolean(tel.micOk && tel.micMuted));
    micDot.className = "sh-dot " + (tel.micOk ? (tel.micMuted ? "err" : "ok") : "");
    micLbl.textContent = tel.micOk
      ? (tel.micMuted ? (isVi ? "Mic Tắt" : "Mic Muted") : (isVi ? "Mic Bật" : "Mic On"))
      : "Mic --";

    // 5. Media Play card
    const m = tel.media || {};
    const playing = m.playback === "playing";
    const paused = m.playback === "paused";
    q("media-title").textContent = m.title || (isVi ? "Chưa phát nhạc" : "Nothing playing");
    q("media-artist").textContent = m.artist || (m.title ? "" : (isVi ? "Mở Spotify, YouTube hoặc trình phát nhạc trên PC" : "Open Spotify, YouTube or a media player on PC"));
    q("media-dot").className = "sh-dot " + (playing ? "ok" : paused ? "warn" : "");
    q("media-status").textContent = playing ? (isVi ? "Đang phát" : "Playing") : paused ? (isVi ? "Tạm dừng" : "Paused") : (isVi ? "Chờ phát" : "Idle");
    q("play-btn").innerHTML = svgBtn(playing ? "pause" : "play");
    q("vol-chip").textContent = tel.audioOk ? (tel.audioMuted ? "MUTE" : `${tel.volume}%`) : "--%";
    q("vol-bar").style.width = `${tel.audioOk && !tel.audioMuted ? tel.volume : 0}%`;

    // 6. V2 Quick Status Strip (Active App · Output Audio Device · Live OBS)
    const strip = q("status-strip");
    if (strip) {
      const appChip = q("st-app");
      const devChip = q("st-dev");
      const obsChip = q("st-obs");
      let anyChip = false;
      if (appChip) {
        appChip.hidden = !tel.activeApp;
        if (tel.activeApp) {
          appChip.innerHTML = `${svgBtn("monitor").replace('<svg ', '<svg width="12" height="12" ')}<span></span>`;
          appChip.querySelector("span").textContent = tel.activeApp;
          anyChip = true;
        }
      }
      if (devChip) {
        devChip.hidden = !tel.audioDevice;
        if (tel.audioDevice) {
          const shortDev = tel.audioDevice.length > 26 ? tel.audioDevice.slice(0, 26) + "…" : tel.audioDevice;
          devChip.innerHTML = `${svgBtn("volume-up").replace('<svg ', '<svg width="12" height="12" ')}<span></span>`;
          devChip.querySelector("span").textContent = shortDev;
          anyChip = true;
        }
      }
      if (obsChip) {
        const obs = tel.obs || {};
        obsChip.hidden = !obs.connected;
        obsChip.className = "sh-chip";
        if (obs.connected) {
          anyChip = true;
          if (obs.streaming) {
            obsChip.classList.add("sh-chip-live");
            obsChip.textContent = `● LIVE ${obs.streamTime || ""}`.trim();
          } else if (obs.recording) {
            obsChip.classList.add("sh-chip-rec");
            obsChip.textContent = `● REC ${obs.recordTime || ""}`.trim();
          } else {
            obsChip.classList.add("sh-chip-blue");
            obsChip.textContent = `OBS · ${obs.scene || "Connected"}`;
          }
        }
      }
      strip.hidden = wCfg.status === false || !anyChip;
    }
  }

  return { mount };
})();

if (typeof window !== "undefined") {
  window.StatHopBoard = StatHopBoard;
}
