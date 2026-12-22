"use strict";
// Metinler sayfaya gömülü sözlükten gelir (docs/i18n/<dil>.json, js.* anahtarları); {0} yer tutucuları sırayla doldurulur.
const T = (() => { try { return JSON.parse(document.getElementById("i18n").textContent); } catch (_) { return {}; } })();
const msg = (k, ...a) => String(T[k] === undefined ? k : T[k]).replace(/\{(\d+)\}/g, (_, i) => (a[+i] === undefined ? "" : a[+i]));
const LOC = T.locale || "tr-TR";
const $ = (id) => document.getElementById(id);
const fikir = (v) => (v / 1e8).toLocaleString(LOC, { maximumFractionDigits: 8 });
const el = (tag, text, cls) => { const e = document.createElement(tag); if (text !== undefined) e.textContent = text; if (cls) e.className = cls; return e; };
async function api(path) {
  const r = await fetch("/api/v1" + path, { headers: { Accept: "application/json" } });
  const j = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(j.error || msg("exp.reqfail", r.status));
  return j;
}
// Onay = uç yüksekliği − blok yüksekliği + 1. Küçük bir ağda saldırı maliyeti düşüktür; eşikler bu yüzden yüksektir.
// Bitcoin'e çıpalı (blok ≤ son onaylı çıpa) kayıtların geçmişi ayrıca korunur.
let tip = 0, lastAnchor = 0;
function confText(h) {
  const n = tip - h + 1; if (n < 1) return "—";
  const level = n < 6 ? msg("exp.waiting") : n < 100 ? msg("exp.enough") : msg("exp.high");
  return (h <= lastAnchor ? msg("exp.anchored") : level) + " · " + msg("exp.confs", n);
}
function card(value, label) { const c = el("div", undefined, "card"); c.append(el("b", value), el("span", label)); return c; }

function monoCard(value, label) { const c = card(value, label); c.firstChild.classList.add("hexval"); c.title = value; return c; }
function rewardCard(a, b, label) {
  const c = el("div", undefined, "card");
  const v = el("b", undefined, "reward");
  v.append(el("span", a, "rv"), el("span", "+", "rp"), el("span", b, "rv"));
  c.append(v, el("span", label));
  return c;
}
async function loadStatus() {
  const s = await api("/chain/status");
  tip = s.height;
  try { const a = await api("/anchors"); lastAnchor = Math.max(0, ...a.filter((x) => x.status === "confirmed").map((x) => x.height)); } catch (_) { /* çıpa bilgisi yoksa yalnız onay sayısı gösterilir */ }
  const box = $("status"); box.replaceChildren(
    card(s.height.toLocaleString(LOC), msg("exp.c.height")), card(s.fikirler.toLocaleString(LOC), msg("exp.c.ideas")),
    card(String(s.mempool), msg("exp.c.mempool")), card(String(s.peers), msg("exp.c.peers")),
    rewardCard(fikir(s.subsidy) + " TELIF", fikir(s.patent_subsidy || 0) + " PATENT", msg("exp.c.reward")));
}
async function loadBlocks() {
  const list = await api("/blocks?limit=10");
  const body = $("blocks"); body.replaceChildren();
  for (const b of list) {
    const tr = el("tr");
    tr.append(el("td", String(b.height)), el("td", confText(b.height), "mut"), el("td", new Date(b.time * 1000).toISOString().replace("T", " ").slice(0, 19)),
      el("td", String(b.txs.length)), el("td", (b.size / 1024).toLocaleString(LOC, { minimumFractionDigits: 1, maximumFractionDigits: 1 }) + " KiB"), el("td", b.id.slice(0, 20) + "…", "mono"));
    body.append(tr);
  }
}
$("addr-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const out = $("addr-out"); out.replaceChildren();
  try {
    const a = await api("/addresses/" + encodeURIComponent($("addr").value.trim()));
    out.append(card(fikir(a.balance) + " TELIF", msg("exp.c.balance")), card(fikir(a.balance_patent || 0) + " PATENT", msg("exp.c.pbalance")));
    const t = el("table"); t.style.marginTop = "10px";
    const head = el("tr"); ["exp.th.output", "exp.th.value", "exp.th.idea", "exp.th.counter"].forEach((h) => head.append(el("th", msg(h)))); t.append(head);
    for (const o of a.outputs) {
      const tr = el("tr");
      tr.append(el("td", o.tx.slice(0, 12) + "…:" + o.idx, "mono"), el("td", fikir(o.value) + " " + (o.asset === 1 ? "PATENT" : "TELIF")));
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
  if (!/^[0-9a-f]{64}$/.test(id)) { out.append(el("div", msg("exp.badid"), "err")); return; }
  try {
    const [f, c] = await Promise.all([api("/fikirler/" + id), api("/fikirler/" + id + "/content")]);
    const i = f.output.fikir;
    out.append(el("div", undefined, "grid"));
    out.firstChild.append(card(String(i.counter), msg("exp.counter")), card(i.mode === "private" ? (c.revealed ? "PRIVATE " + msg("exp.revealed") : "PRIVATE") : "PUBLIC", msg("exp.mode")),
      card(i.fikir_class === 1 ? msg("exp.kind.inv") : msg("exp.kind.work"), i.fikir_class === 1 ? msg("exp.kind.term", i.expires) : msg("exp.kind")), card(String(i.content_height), msg("exp.cblock")), card(confText(i.content_height), msg("exp.assurance")), monoCard(f.owner, msg("exp.owner")));
    const meta = el("div", undefined, "mut mt12");
    meta.textContent = msg("exp.meta", c.has_audio ? msg("exp.yes") : msg("exp.no"), c.has_image ? msg("exp.yes") : msg("exp.no"), c.refs.length);
    out.append(meta);
    if (i.mode === "public") {
      const r = await fetch("/api/v1/fikirler/" + id + "/text");
      if (r.ok) out.append(el("pre", await r.text(), "txt"));
      const base = "/api/v1/fikirler/" + id;
      if (c.has_image) {
        const ir = await fetch(base + "/image");
        if (ir.ok) {
          const blob = await ir.blob(), url = URL.createObjectURL(blob);
          const m = el(blob.type.startsWith("video/") ? "video" : "img", undefined, "media");
          if (m.tagName === "VIDEO") { m.controls = true; m.preload = "metadata"; } else { m.alt = ""; }
          m.src = url; out.append(m);
        }
      }
      if (c.has_audio) { const au = el("audio", undefined, "media"); au.controls = true; au.preload = "none"; au.src = base + "/audio"; out.append(au); }
    } else {
      out.append(el("div", c.revealed ? msg("exp.priv_rev") : msg("exp.priv"), "mut"));
    }
  } catch (err) { out.append(el("div", err.message, "err")); }
});
async function refresh() { try { await loadStatus(); await loadBlocks(); } catch (e) { $("status").replaceChildren(el("div", e.message, "err")); } }
refresh(); setInterval(refresh, 30000);
