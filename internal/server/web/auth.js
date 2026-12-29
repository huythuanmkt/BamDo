"use strict";

// Persistent Ed25519 identity + pairing helpers using embedded TweetNaCl.
const DeckAuth = (() => {
  const KEY_STORAGE = "deckhop.identity.v1";
  const TOKEN_STORAGE = "deckhop.session.v1";

  function bytesToB64(bytes) {
    let bin = "";
    for (let i = 0; i < bytes.length; i++) bin += String.fromCharCode(bytes[i]);
    return btoa(bin);
  }

  function b64ToBytes(b64) {
    const bin = atob(b64);
    const out = new Uint8Array(bin.length);
    for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
    return out;
  }

  function getOrCreateIdentity() {
    if (!window.nacl || !window.nacl.sign) return null;
    try {
      const saved = JSON.parse(localStorage.getItem(KEY_STORAGE) || "null");
      if (saved && saved.pub && saved.sec) {
        return {
          pubB64: saved.pub,
          secretKey: b64ToBytes(saved.sec),
        };
      }
      const pair = window.nacl.sign.keyPair();
      const pubB64 = bytesToB64(pair.publicKey);
      const secB64 = bytesToB64(pair.secretKey);
      localStorage.setItem(KEY_STORAGE, JSON.stringify({ pub: pubB64, sec: secB64 }));
      return { pubB64, secretKey: pair.secretKey };
    } catch {
      return null;
    }
  }

  function guessDeviceName() {
    const ua = navigator.userAgent || "";
    if (/iPad/i.test(ua)) return "iPad";
    if (/iPhone/i.test(ua)) return "iPhone";
    if (/Android/i.test(ua)) return /Mobile/i.test(ua) ? "Android Phone" : "Android Tablet";
    return "Browser Deck";
  }

  function getSavedToken() {
    try { return sessionStorage.getItem(TOKEN_STORAGE) || localStorage.getItem(TOKEN_STORAGE) || ""; }
    catch { return ""; }
  }

  function saveToken(token) {
    try {
      if (token) {
        sessionStorage.setItem(TOKEN_STORAGE, token);
        localStorage.setItem(TOKEN_STORAGE, token);
      } else {
        sessionStorage.removeItem(TOKEN_STORAGE);
        localStorage.removeItem(TOKEN_STORAGE);
      }
    } catch {}
  }

  async function pairWithToken(pairToken, deviceName) {
    const id = getOrCreateIdentity();
    const resp = await fetch("/api/pair/token", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        token: pairToken,
        pubKey: id ? id.pubB64 : "",
        deviceName: deviceName || guessDeviceName(),
      }),
    });
    const data = await resp.json().catch(() => ({}));
    if (!resp.ok) throw new Error(data.error || "pair_failed");
    saveToken(data.token);
    return data;
  }

  async function pairWithCode(code, deviceName) {
    const id = getOrCreateIdentity();
    const resp = await fetch("/api/pair/code", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        code,
        pubKey: id ? id.pubB64 : "",
        deviceName: deviceName || guessDeviceName(),
      }),
    });
    const data = await resp.json().catch(() => ({}));
    if (!resp.ok) throw new Error(data.error || "pair_failed");
    saveToken(data.token);
    return data;
  }

  async function reconnectRemembered() {
    const id = getOrCreateIdentity();
    if (!id || !window.nacl) return null;
    const chResp = await fetch("/api/auth/challenge", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ pubKey: id.pubB64 }),
    });
    if (!chResp.ok) return null;
    const { nonce } = await chResp.json();
    const msgBytes = new TextEncoder().encode("DeckHop reconnect v1\n" + nonce);
    const sigBytes = window.nacl.sign.detached(msgBytes, id.secretKey);
    const vResp = await fetch("/api/auth/verify", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        pubKey: id.pubB64,
        nonce,
        signature: bytesToB64(sigBytes),
      }),
    });
    if (!vResp.ok) return null;
    const data = await vResp.json();
    saveToken(data.token);
    return data;
  }

  return {
    getSavedToken,
    saveToken,
    guessDeviceName,
    pairWithToken,
    pairWithCode,
    reconnectRemembered,
  };
})();
