#!/usr/bin/env python3
"""fikrimdir-agent: zinciri DIŞARIDAN (genel API) izler, Telegram'a bildirir.

Yalnız standart kütüphane. Ayarlar ortamdan (/etc/fikrimdir-agent/env):
  FKM_TG_BOT_TOKEN, FKM_TG_CHAT_ID  (zorunlu)
  FKM_API       varsayılan https://fikrimdir.com/api/v1
  FKM_POLL_S    varsayılan 60
  FKM_STALL_S   varsayılan 10800 (3 saat: blok gelmezse uyarı)
  FKM_STATE     varsayılan /var/lib/fikrimdir-agent/state.json
  FKM_METRICS_HOST / FKM_METRICS_PORT   varsayılan 127.0.0.1 / 9477 (Prometheus /metrics; yalnız yerel)

Metrikler (/metrics): zincir yüksekliği, fikir/UTXO/mempool/eş sayısı, son blok yaşı, durma bayrağı, olay sayaçları.
Bildirimler: blok durması/düzelmesi, API erişilemezliği, eş yokluğu, zincire giren
transfer, yeni fikir/güncelleme/açma/devir, ilk kez görünen adres.
"""
import json
import os
import sys
import time
import urllib.error
import urllib.parse
import urllib.request

from metrics import Metrics, serve

API = os.environ.get("FKM_API", "https://fikrimdir.com/api/v1").rstrip("/")
TOKEN = os.environ.get("FKM_TG_BOT_TOKEN", "")
CHAT = os.environ.get("FKM_TG_CHAT_ID", "")
POLL = int(os.environ.get("FKM_POLL_S", "60"))
STALL = int(os.environ.get("FKM_STALL_S", "10800"))
STATE = os.environ.get("FKM_STATE", "/var/lib/fikrimdir-agent/state.json")
COIN = 10**8
METRICS_HOST = os.environ.get("FKM_METRICS_HOST", "127.0.0.1")
METRICS_PORT = int(os.environ.get("FKM_METRICS_PORT", "9477"))
KIND = {1: "🆕 yeni fikir", 2: "🔁 fikir devri/devamı", 3: "✏️ fikir güncellendi", 4: "🔓 fikir açıldı"}
KIND_NAME = {1: "new_fikir", 2: "keep", 3: "update", 4: "reveal"}   # metrik etiketi
EVENT_KINDS = [*KIND_NAME.values(), "transfer", "new_address"]
M = Metrics()
CATCHUP_MAX = 500  # bundan fazla geride kalırsak sessizce atla
ID_WINDOW = 64     # reorg tespiti için hatırlanan son blok kimlikleri


def log(msg):
    print(msg, flush=True)


def get(path):
    req = urllib.request.Request(API + path, headers={"User-Agent": "fikrimdir-agent"})
    with urllib.request.urlopen(req, timeout=15) as r:
        return json.load(r)


def send(text):
    url = f"https://api.telegram.org/bot{TOKEN}/sendMessage"
    data = urllib.parse.urlencode({"chat_id": CHAT, "text": text}).encode()
    try:
        with urllib.request.urlopen(urllib.request.Request(url, data=data), timeout=15) as r:
            return r.status == 200
    except Exception as e:  # token sızmasın: yalnız tür
        log(f"telegram gönderilemedi: {type(e).__name__}")
        M.inc("fikrimdir_telegram_send_failures_total")
        return False


def load():
    try:
        with open(STATE) as f:
            return json.load(f)
    except (OSError, ValueError):
        return None


def save(st):
    tmp = STATE + ".new"
    with open(tmp, "w") as f:
        json.dump(st, f)
    os.replace(tmp, STATE)


def short(a):
    return a[:6] + "…" + a[-6:]


def telif(v):
    return f"{v / COIN:,.2f}".replace(",", ".")  # 47.500,00 değil: yalın gösterim


def block_events(b, owners, counts=None):
    """Bloktaki olayları metne çevirir; görülen adresleri owners'a ekler. counts verilirse tür sayacını artırır."""
    lines = []
    count = (lambda kind, n=1: counts.__setitem__(kind, counts.get(kind, 0) + n)) if counts is not None else (lambda *_: None)
    for tx in b["txs"]:
        new_owners, plain = [], []
        for o in tx["outputs"]:
            if o["owner"] not in owners:
                owners.add(o["owner"])
                if not tx["coinbase"]:
                    new_owners.append(o["owner"])
            if tx["coinbase"]:
                continue
            if o["record"] in KIND:
                mode = str(o.get("mode") or "").upper()
                fid = o.get("fikir_id") or ""
                lines.append(f"{KIND[o['record']]} {mode}\n  fikir {fid[:10]}…  sahip {short(o['owner'])}")
                count(KIND_NAME[o["record"]])
            else:
                plain.append(o)
        if plain:
            tot = sum(o["value"] for o in plain)
            lines.append(f"💸 transfer: {telif(tot)} TELIF, {len(plain)} çıktı\n  " +
                         "\n  ".join(f"{telif(o['value'])} → {short(o['owner'])}" for o in plain[:5]))
            count("transfer")
        for a in new_owners:
            lines.append(f"👤 ilk kez görünen adres {short(a)}")
            count("new_address")
    return lines


def describe_metrics():
    for name, kind, text in [
        ("fikrimdir_api_up", "gauge", "Genel API erişilebilir mi (1/0)"),
        ("fikrimdir_chain_height", "gauge", "Zincir yüksekliği"),
        ("fikrimdir_fikir_count", "gauge", "Zincirdeki fikir sayısı"),
        ("fikrimdir_utxo_count", "gauge", "UTXO sayısı"),
        ("fikrimdir_mempool_txs", "gauge", "Mempool'daki işlem sayısı"),
        ("fikrimdir_peers", "gauge", "Genel API'nin düğümünün (nodeDE) eş sayısı"),
        ("fikrimdir_last_block_age_seconds", "gauge", "Son bloğun yaşı (saniye)"),
        ("fikrimdir_chain_stalled", "gauge", "Zincir durma eşiğini aştı mı (1/0)"),
        ("fikrimdir_known_addresses", "gauge", "Görülen farklı adres sayısı"),
        ("fikrimdir_reorgs_total", "counter", "Ajan başladığından beri görülen zincir yeniden düzenlemeleri (reorg)"),
        ("fikrimdir_reorg_last_depth", "gauge", "Son görülen reorg'un derinliği (blok sayısı)"),
        ("fikrimdir_events_total", "counter", "Ajan başladığından beri bloklarda görülen olaylar (tür etiketli)"),
        ("fikrimdir_telegram_send_failures_total", "counter", "Telegram gönderim hataları"),
        ("fikrimdir_agent_last_poll_timestamp_seconds", "gauge", "Ajanın son döngü zamanı (unix)"),
    ]:
        M.describe(name, kind, text)
    M.inc("fikrimdir_reorgs_total", 0)  # 0'dan başlat: increase() ilk reorg'u da görsün
    for kind in EVENT_KINDS:
        M.inc("fikrimdir_events_total", 0, kind=kind)  # 0'dan başlat: increase()/rate() ilk olayı da görsün


def remember(st, b):
    """Bloğun kimliğini hatırlar; yalnız son ID_WINDOW blok tutulur."""
    ids = st.setdefault("ids", {})
    ids[str(b["height"])] = b["id"]
    for k in [k for k in ids if int(k) <= b["height"] - ID_WINDOW]:
        del ids[k]


def block_id(h):
    """Blok kimliği; blok yoksa (zincir kısaldı/sıfırlandı) None."""
    try:
        return get(f"/blocks/{h}")["id"]
    except urllib.error.HTTPError as e:
        if e.code == 404:
            return None
        raise


def seed():
    """Geçmişi sessizce tarar, sahipleri tohumlar, durumu üretir."""
    s = get("/chain/status")
    owners = set()
    for i in range(s["height"] + 1):
        block_events(get(f"/blocks/{i}"), owners)
    st = {"height": s["height"], "last_change": int(time.time()), "owners": sorted(owners),
          "genesis": get("/blocks/0")["id"]}
    for i in range(max(0, s["height"] - ID_WINDOW + 1), s["height"] + 1):
        remember(st, get(f"/blocks/{i}"))
    return st, s, owners


def detect_reorg(st, prev):
    """Daha önce gördüğümüz bloklardan biri değişmişse reorg derinliğini döndürür (0: yok) ve st'yi çatalın altına çeker.

    Yükseklik düşmeden de olabilir (aynı boyda daha ağır dal), bu yüzden yalnız yükseklik karşılaştırması yetmez.
    """
    ids = st.get("ids", {})
    h = prev
    while str(h) in ids and block_id(h) != ids[str(h)]:
        h -= 1
    depth = prev - h
    if depth:
        for k in [k for k in ids if int(k) > h]:
            del ids[k]
        st["height"] = h  # değişen blokların olayları yeni dalda yeniden taranır
    return depth


def tip_time(st, h):
    """Tepe bloğunun zamanı; yükseklik değişince bir kez okunur."""
    if st.get("tip_height") != h:
        st["tip_time"] = get(f"/blocks/{h}")["time"]
        st["tip_height"] = h
    return st["tip_time"]


def publish_status(st, s, now):
    M.set("fikrimdir_api_up", 1)
    M.set("fikrimdir_chain_height", s["height"])
    M.set("fikrimdir_fikir_count", s.get("fikirler", 0))
    M.set("fikrimdir_utxo_count", s.get("utxos", 0))
    M.set("fikrimdir_mempool_txs", s.get("mempool", 0))
    M.set("fikrimdir_peers", s.get("peers", 0))
    M.set("fikrimdir_last_block_age_seconds", max(0, now - tip_time(st, s["height"])))
    M.set("fikrimdir_chain_stalled", 1 if st.get("stalled") else 0)
    M.set("fikrimdir_known_addresses", len(st["owners"]))


def step(st):
    now = int(time.time())
    M.set("fikrimdir_agent_last_poll_timestamp_seconds", now)
    try:
        s = get("/chain/status")
    except Exception as e:
        M.set("fikrimdir_api_up", 0)
        st["fails"] = st.get("fails", 0) + 1
        if st["fails"] >= 3 and not st.get("api_down"):
            if send(f"🔴 fikrimdir API erişilemiyor ({st['fails']} deneme): {type(e).__name__}"):
                st["api_down"] = True
        return
    st["fails"] = 0
    if st.get("api_down") and send("🟢 fikrimdir API tekrar erişilebilir."):
        st["api_down"] = False

    if st.get("genesis") != block_id(0):  # ağ sıfırlandı (yeni genesis): durumu baştan tohumla
        new, s, owners = seed()
        st.clear()
        st.update(new)
        send(f"♻️ Yeni zincir (genesis {st['genesis'][:8]}…). Yükseklik {s['height']}, bilinen adres {len(owners)}; izleme baştan başladı.")
        return
    h = s["height"]
    prev = st["height"]
    depth = detect_reorg(st, prev)
    if depth:
        M.inc("fikrimdir_reorgs_total")
        M.set("fikrimdir_reorg_last_depth", depth)
        send(f"⚠️ Zincir YENİDEN DÜZENLENDİ (reorg): {depth} blok değişti, çatal yüksekliği {prev - depth}, yeni uç {h}.")
        prev = st["height"]
    if h > prev:
        st["last_change"] = now
        if st.get("stalled") and send(f"🟢 Zincir tekrar ilerliyor (yükseklik {h})."):
            st["stalled"] = False
    elif h < prev:
        send(f"⚠️ Zincir yüksekliği GERİ gitti: {prev} → {h} (reorg ya da arşiv sıfırlama).")
        st["height"] = h
        publish_status(st, s, now)
        return
    elif now - st["last_change"] > STALL and not st.get("stalled"):
        mins = (now - st["last_change"]) // 60
        if send(f"🔴 Zincir {mins} dakikadır ilerlemiyor (yükseklik {h}). Madenci (nodeD) kontrol edilmeli."):
            st["stalled"] = True

    # eş yokluğu (5 ardışık ölçüm)
    st["nopeer"] = st.get("nopeer", 0) + 1 if s.get("peers", 1) == 0 else 0
    if st["nopeer"] >= 5 and not st.get("nopeer_sent") and send("🟠 nodeDE hiç eşe bağlı değil (peers=0)."):
        st["nopeer_sent"] = True
    if st["nopeer"] == 0 and st.get("nopeer_sent") and send("🟢 nodeDE eşlere tekrar bağlı."):
        st["nopeer_sent"] = False

    # yeni bloklar
    owners = set(st["owners"])
    seen = prev
    if h - seen > CATCHUP_MAX:
        seen = h  # çok geride: sessiz atla
    while seen < h:
        b = get(f"/blocks/{seen + 1}")
        counts = {}
        lines = block_events(b, owners, counts)
        if lines and not send(f"⛓ blok {b['height']}\n" + "\n".join(lines)):
            break  # gönderilemedi: bu blokta dur, sonraki turda tekrar dene
        seen += 1
        remember(st, b)
        for kind, n in counts.items():
            M.inc("fikrimdir_events_total", n, kind=kind)
        st["owners"] = sorted(owners)
        st["height"] = seen
        save(st)
    st["owners"] = sorted(owners)
    publish_status(st, s, now)


def main():
    if not TOKEN or not CHAT:
        sys.exit("FKM_TG_BOT_TOKEN / FKM_TG_CHAT_ID yok")
    st = load()
    if st is None:  # ilk çalışma: geçmişi sessizce tara, sahipleri tohumla
        st, s, owners = seed()
        save(st)
        send(f"✅ fikrimdir-agent başladı. Yükseklik {s['height']}, bilinen adres {len(owners)}.")
    describe_metrics()
    serve(M, METRICS_HOST, METRICS_PORT)
    log(f"başladı: yükseklik {st['height']}, metrikler {METRICS_HOST}:{METRICS_PORT}")
    while True:
        try:
            step(st)
            save(st)
        except Exception as e:
            log(f"döngü hatası: {type(e).__name__}: {e}")
        time.sleep(POLL)


if __name__ == "__main__":
    main()
