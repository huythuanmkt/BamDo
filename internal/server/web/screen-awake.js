"use strict";

// Keeps the phone or tablet screen awake while DeckHop is visible.
const ScreenAwake = (() => {
  let lock = null;
  let wanted = true;

  async function acquire() {
    if (!wanted || document.hidden || !("wakeLock" in navigator)) return;
    try {
      lock = await navigator.wakeLock.request("screen");
      lock.addEventListener("release", () => { lock = null; });
    } catch {}
  }

  function setEnabled(enabled) {
    wanted = Boolean(enabled);
    if (wanted) {
      void acquire();
    } else if (lock) {
      lock.release().catch(() => {});
      lock = null;
    }
  }

  document.addEventListener("visibilitychange", () => {
    if (!document.hidden && wanted) void acquire();
  });

  return { setEnabled, acquire };
})();
