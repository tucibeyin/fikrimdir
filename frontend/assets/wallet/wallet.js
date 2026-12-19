"use strict";
// fikrimdir tarayıcı cüzdanı. Anahtarlar ve imza Go/WASM'da (worker.js); bu dosya yalnızca arayüzdür.
// Kurtarma ifadesi sunucuya gitmez; parolayla şifrelenmiş hali yalnız bu tarayıcının localStorage'ındadır.
const $ = (id) => document.getElementById(id);
const KS = "fkm.keystore.v1";
const worker = new Worker("assets/wallet/worker.js");
const pending = new Map();
let seq = 0;
worker.onmessage = (ev) => {
  const p = pending.get(ev.data.id); if (!p) return; pending.delete(ev.data.id);
  ev.data.error ? p.reject(new Error(ev.data.error)) : p.resolve(ev.data.ok);
};
const wasm = (fn, ...args) => new Promise((resolve, reject) => {
  const id = ++seq; pending.set(id, { resolve, reject }); worker.postMessage({ id, fn, args });
});
const el = (tag, text, cls) => { const e = document.createElement(tag); if (text !== undefined) e.textContent = text; if (cls) e.className = cls; return e; };
const say = (id, msg, bad) => { const e = $(id); e.textContent = msg; e.className = bad ? "err" : "okmsg"; };
async function run(btn, msgId, f) {
  btn.disabled = true; say(msgId, "çalışıyor…", false);
  try { await f(); } catch (e) { say(msgId, e.message, true); } finally { btn.disabled = false; }
}
const opts = (extra) => JSON.stringify(Object.assign({ key: 0, private: $("m-private").checked, note: $("m-note").value, text: $("m-text").value, fee: $("m-fee").value, refs: ($("m-refs").value.match(/[0-9a-f]{64}/g) || []) }, extra));
async function imageBytes() {
  const f = $("m-image").files[0];
  if (f && f.size > 12 * 1024 * 1024 - 64) throw new Error("görsel/klip 12 MiB'den büyük");
  return f ? new Uint8Array(await f.arrayBuffer()) : undefined;
}
async function audioBytes() {
  const f = $("m-audio").files[0]; if (!f) return undefined;
  if (f.size > 1024 * 1024 - 64) throw new Error("ses 1 MiB'den büyük (şifreli hali dahil biraz daha küçük olmalı)");
  return new Uint8Array(await f.arrayBuffer());
}
const rpcBase = () => location.origin + "/api/rpc";

function showMain(addrs) {
  $("start").classList.add("hide"); $("main").classList.remove("hide");
  $("addr").textContent = addrs[0]; $("addr-list").textContent = addrs.slice(0, 5).join("\n");
  refresh();
}
async function refresh() {
  try {
    const b = await wasm("balance");
    $("balance").textContent = b.balance + " HAYAL";
    const rows = $("coins"); rows.replaceChildren();
    for (const c of b.coins) {
      const tr = el("tr"); tr.append(el("td", c.value), el("td", c.mode ? (c.mode + (c.revealed ? " (açıldı)" : "")) : "—"),
        el("td", c.fikir_id || "", "mono"), el("td", c.fikir_id ? String(c.counter || 0) : ""), el("td", c.coinbase ? "ödül" : ""));
      if (c.fikir_id) tr.onclick = () => { $("i-id").value = c.fikir_id; };
      rows.append(tr);
    }
    say("main-msg", "", false);
  } catch (e) { say("main-msg", e.message, true); }
}
async function open(mnemonic) { const addrs = await wasm("open", mnemonic, rpcBase()); showMain(addrs); }

// --- başlangıç
if (localStorage.getItem(KS)) $("unlock-box").classList.remove("hide"); else $("new-box").classList.remove("hide");
$("btn-new").onclick = (ev) => run(ev.target, "start-msg", async () => {
  const pass = $("pass-new").value; if (pass.length < 8) throw new Error("parola en az 8 karakter");
  const m = await wasm("newMnemonic"); $("mn-show").textContent = m; $("mn-box").classList.remove("hide");
  localStorage.setItem(KS, await wasm("seal", m, pass)); say("start-msg", "cüzdan oluşturuldu: kelimeleri ŞİMDİ kâğıda yazın", false);
  $("btn-continue").onclick = () => { $("mn-show").textContent = ""; open(m); };
});
$("btn-restore").onclick = (ev) => run(ev.target, "start-msg", async () => {
  const pass = $("pass-new").value; if (pass.length < 8) throw new Error("parola en az 8 karakter");
  const m = await wasm("normalizeMnemonic", $("mn-in").value); $("mn-in").value = "";
  localStorage.setItem(KS, await wasm("seal", m, pass)); await open(m);
});
$("btn-unlock").onclick = (ev) => run(ev.target, "start-msg", async () => {
  const m = await wasm("unseal", localStorage.getItem(KS), $("pass-unlock").value); $("pass-unlock").value = ""; await open(m);
});
$("btn-forget").onclick = () => {
  if (confirm("Bu tarayıcıdaki şifreli cüzdan silinsin mi? Kurtarma ifadeniz yoksa fikirlerinize erişemezsiniz.")) { localStorage.removeItem(KS); location.reload(); }
};
$("btn-lock").onclick = async () => { await wasm("close"); location.reload(); };

// --- işlemler
$("btn-refresh").onclick = refresh;
$("btn-mint").onclick = (ev) => run(ev.target, "mint-msg", async () => {
  const r = await wasm("mint", opts(), await imageBytes(), await audioBytes());
  say("mint-msg", "gönderildi · fikir kimliği: " + r.fikir_id + " · işlem: " + r.txid, false); $("i-id").value = r.fikir_id; refresh();
});
$("btn-update").onclick = (ev) => run(ev.target, "mint-msg", async () => {
  const r = await wasm("update", $("i-id").value.trim(), opts(), await imageBytes(), await audioBytes()); say("mint-msg", "güncelleme gönderildi: " + r.txid, false); refresh();
});
$("btn-show").onclick = (ev) => run(ev.target, "fikir-msg", async () => {
  const s = await wasm("show", $("i-id").value.trim());
  $("show-refs").textContent = (s.refs && s.refs.length) ? "başvurular: " + s.refs.join(" → ") : "";
  $("show-out").textContent = (s.note ? "[not] " + s.note + "\n" : "") + s.text;
  const img = $("show-img"), vid = $("show-video"); img.classList.add("hide"); vid.classList.add("hide"); vid.removeAttribute("src");
  if (s.image_b64 && s.image_mime === "video/webm") { // klip otomatik çalmaz; kullanıcı "çal" der
    const bin = Uint8Array.from(atob(s.image_b64), (c) => c.charCodeAt(0));
    vid.src = URL.createObjectURL(new Blob([bin], { type: "video/webm" })); vid.classList.remove("hide");
  } else if (s.image_b64 && s.image_mime) { img.src = "data:" + s.image_mime + ";base64," + s.image_b64; img.onload = () => img.classList.remove("hide"); }
  const au = $("show-audio"); au.classList.add("hide"); au.removeAttribute("src");
  if (s.audio_b64) { // otomatik çalmaz: kullanıcı "çal" der
    const bin = Uint8Array.from(atob(s.audio_b64), (c) => c.charCodeAt(0));
    au.src = URL.createObjectURL(new Blob([bin], { type: s.audio_mime || "audio/ogg" })); au.classList.remove("hide");
  }
  say("fikir-msg", s.mode + (s.revealed ? " · açıldı" : ""), false);
});
$("btn-reveal").onclick = (ev) => run(ev.target, "fikir-msg", async () => {
  if (!confirm("Açıkla işlemi geri alınamaz: fikir herkese okunur olur. Devam?")) return;
  const r = await wasm("reveal", $("i-id").value.trim(), $("i-fee").value); say("fikir-msg", "gönderildi: " + r.txid, false); refresh();
});
$("btn-transfer").onclick = (ev) => run(ev.target, "fikir-msg", async () => {
  const r = await wasm("transfer", $("i-id").value.trim(), $("i-to").value.trim(), $("i-fee").value); say("fikir-msg", "gönderildi: " + r.txid, false); refresh();
});
$("btn-pay").onclick = (ev) => run(ev.target, "pay-msg", async () => {
  const r = await wasm("pay", $("p-to").value.trim(), $("p-amount").value.trim(), $("p-fee").value); say("pay-msg", "gönderildi: " + r.txid, false); refresh();
});
$("btn-bid").onclick = (ev) => run(ev.target, "swap-msg", async () => {
  const b = await wasm("swapBid", $("s-id").value.trim(), $("s-price").value.trim(), 0); $("s-out").value = JSON.stringify(b); say("swap-msg", "teklif hazır: satıcıya gönderin", false);
});
$("btn-accept").onclick = (ev) => run(ev.target, "swap-msg", async () => {
  const t = await wasm("swapAccept", $("s-in").value); $("s-out").value = t; say("swap-msg", "işlem hazır: alıcıya geri verin", false);
});
$("btn-finish").onclick = (ev) => run(ev.target, "swap-msg", async () => {
  const r = await wasm("swapFinish", $("s-in").value, $("s-bid").value); say("swap-msg", "gönderildi: " + r.txid, false); refresh();
});
const verify = async (json) => { const r = await wasm("verifyBundle", json); $("pr-out").textContent = r.summary; return r; };
$("btn-proof").onclick = (ev) => run(ev.target, "pr-msg", async () => {
  const id = $("i-id").value.trim(); if (!/^[0-9a-f]{64}$/.test(id)) throw new Error("önce geçerli bir fikir kimliği girin");
  const h = $("pr-height").value.trim();
  const r = await fetch("/api/v1/fikirler/" + id + "/proof" + (h ? "?height=" + encodeURIComponent(h) : ""));
  const body = await r.text(); if (!r.ok) throw new Error((JSON.parse(body).error) || "paket alınamadı");
  $("pr-json").value = body; await verify(body);
  const a = el("a"); a.href = URL.createObjectURL(new Blob([body], { type: "application/json" })); a.download = "fikir-" + id.slice(0, 12) + ".proof.json"; a.click();
  say("pr-msg", "paket indirildi ve bu sayfada doğrulandı", false);
});
$("btn-verify").onclick = (ev) => run(ev.target, "pr-msg", async () => { await verify($("pr-json").value); say("pr-msg", "doğrulandı", false); });
fetch("assets/wallet/wallet.sha256").then((r) => r.text()).then((t) => { $("wasm-hash").textContent = t.trim(); }).catch(() => {});
