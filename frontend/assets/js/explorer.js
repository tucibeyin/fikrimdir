"use strict";
const $ = (id) => document.getElementById(id);
const fikir = (v) => (v / 1e8).toLocaleString("tr-TR", { maximumFractionDigits: 8 });
const el = (tag, text, cls) => { const e = document.createElement(tag); if (text !== undefined) e.textContent = text; if (cls) e.className = cls; return e; };
async function api(path) {
  const r = await fetch("/api/v1" + path, { headers: { Accept: "application/json" } });
  const j = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(j.error || "istek başarısız (" + r.status + ")");
  return j;
}
// Onay = uç yüksekliği − blok yüksekliği + 1. Küçük bir ağda saldırı maliyeti düşüktür; eşikler bu yüzden yüksektir.
// Bitcoin'e çıpalı (blok ≤ son onaylı çıpa) kayıtların geçmişi ayrıca korunur.
let tip = 0, lastAnchor = 0;
function confText(h) {
  const n = tip - h + 1; if (n < 1) return "—";
  const level = n < 6 ? "bekleniyor" : n < 100 ? "yeterli (küçük tutar)" : "yüksek güvence";
  return n + " onay · " + (h <= lastAnchor ? "Bitcoin çıpalı" : level);
}
function card(value, label) { const c = el("div", undefined, "card"); c.append(el("b", value), el("span", label)); return c; }

async function loadStatus() {
  const s = await api("/chain/status");
  tip = s.height;
  try { const a = await api("/anchors"); lastAnchor = Math.max(0, ...a.filter((x) => x.status === "confirmed").map((x) => x.height)); } catch (_) { /* çıpa bilgisi yoksa yalnız onay sayısı gösterilir */ }
  const box = $("status"); box.replaceChildren(
    card(s.height.toLocaleString("tr-TR"), "yükseklik"), card(s.fikirler.toLocaleString("tr-TR"), "fikir"),
    card(String(s.mempool), "bekleyen işlem"), card(String(s.peers), "eş"),
    card(fikir(s.subsidy) + " TELIF", "sonraki blok ödülü"));
}
async function loadBlocks() {
  const list = await api("/blocks?limit=10");
  const body = $("blocks"); body.replaceChildren();
  for (const b of list) {
    const tr = el("tr");
    tr.append(el("td", String(b.height)), el("td", confText(b.height), "mut"), el("td", new Date(b.time * 1000).toISOString().replace("T", " ").slice(0, 19)),
      el("td", String(b.txs.length)), el("td", (b.size / 1024).toFixed(1) + " KiB"), el("td", b.id.slice(0, 20) + "…", "mono"));
    body.append(tr);
  }
}
$("addr-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const out = $("addr-out"); out.replaceChildren();
  try {
    const a = await api("/addresses/" + encodeURIComponent($("addr").value.trim()));
    out.append(card(fikir(a.balance) + " TELIF", "bakiye"), card(fikir(a.balance_patent || 0) + " PATENT", "patent bakiyesi"));
    const t = el("table"); t.style.marginTop = "10px";
    const head = el("tr"); ["Çıktı", "Değer", "Fikir", "Sayaç"].forEach((h) => head.append(el("th", h))); t.append(head);
    for (const o of a.outputs) {
      const tr = el("tr");
      tr.append(el("td", o.tx.slice(0, 12) + "…:" + o.idx, "mono"), el("td", fikir(o.value)));
      const td = el("td");
      if (o.fikir) { td.append(el("span", o.fikir.mode === "private" ? "PRIVATE" : "PUBLIC", "tag"), document.createTextNode(" "), el("span", o.fikir.id.slice(0, 16) + "…", "mono")); }
      tr.append(td, el("td", o.fikir ? String(o.fikir.counter) : "")); t.append(tr);
    }
    out.append(t);
  } catch (err) { out.append(el("div", err.message, "err")); }
});
// Fikir sorgula: kimlikle fikrin güncel durumu, zincir sayacı ve (PUBLIC ise) metni. Metin yalnız textContent ile yazılır.
$("fikir-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const out = $("fikir-out"); out.replaceChildren();
  const id = $("fikir-id").value.trim().toLowerCase();
  if (!/^[0-9a-f]{64}$/.test(id)) { out.append(el("div", "fikir kimliği 64 haneli hex olmalı", "err")); return; }
  try {
    const [f, c] = await Promise.all([api("/fikirler/" + id), api("/fikirler/" + id + "/content")]);
    const i = f.output.fikir;
    out.append(el("div", undefined, "grid"));
    out.firstChild.append(card(String(i.counter), "zincir sayacı"), card(i.mode === "private" ? (c.revealed ? "PRIVATE (açıklandı)" : "PRIVATE") : "PUBLIC", "mod"),
      card(i.fikir_class === 1 ? "buluş" : "eser", i.fikir_class === 1 ? "tür (süre işareti: blok " + i.expires + ")" : "tür"), card(String(i.content_height), "içerik bloğu"), card(confText(i.content_height), "güvence"), card(f.owner.slice(0, 16) + "…", "güncel sahip (açık anahtar)"));
    const meta = el("div", undefined, "mut"); meta.style.marginTop = "8px";
    meta.textContent = "ses: " + (c.has_audio ? "var" : "yok") + " · görsel: " + (c.has_image ? "var" : "yok") + " · başvuru: " + c.refs.length;
    out.append(meta);
    if (i.mode === "public") {
      const r = await fetch("/api/v1/fikirler/" + id + "/text");
      if (r.ok) out.append(el("pre", await r.text(), "txt"));
      const links = el("div"); links.style.marginTop = "8px";
      if (c.has_audio) { const a = el("a", "sesi dinle"); a.href = "/api/v1/fikirler/" + id + "/audio"; a.target = "_blank"; a.rel = "noopener"; links.append(a, document.createTextNode("  ")); }
      if (c.has_image) { const a = el("a", "görseli aç"); a.href = "/api/v1/fikirler/" + id + "/image"; a.target = "_blank"; a.rel = "noopener"; links.append(a); }
      out.append(links);
    } else {
      out.append(el("div", c.revealed ? "Bu PRIVATE fikir açıklandı; metni cüzdanla okunur (fkm show)." : "PRIVATE fikir: içerik yalnızca sahibinin anahtarıyla okunur.", "mut"));
    }
  } catch (err) { out.append(el("div", err.message, "err")); }
});
async function refresh() { try { await loadStatus(); await loadBlocks(); } catch (e) { $("status").replaceChildren(el("div", e.message, "err")); } }
refresh(); setInterval(refresh, 30000);
