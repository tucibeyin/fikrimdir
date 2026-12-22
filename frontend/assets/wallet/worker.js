"use strict";
// Cüzdan işçisi: Go/WASM burada çalışır (anahtarlar ve ağır PoW arayüzü kilitlemez). Mesaj: {id, fn, args} → {id, ok|error}.
importScripts("wasm_exec.js?v=0c949f4996");
const ready = (async () => {
  const go = new Go();
  const { instance } = await WebAssembly.instantiateStreaming(fetch("fkm.wasm?v=6927da2dec"), go.importObject);
  go.run(instance); // fkm nesnesini kurar, sonsuza dek bekler
})();

self.onmessage = async (ev) => {
  const { id, fn, args } = ev.data;
  try {
    await ready;
    if (typeof self.fkm[fn] !== "function") throw new Error("bilinmeyen işlev");
    const res = JSON.parse(await self.fkm[fn](...args));
    self.postMessage(res.error ? { id, error: res.error } : { id, ok: res.ok });
  } catch (e) {
    self.postMessage({ id, error: String(e && e.message || e) });
  }
};
