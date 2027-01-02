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
STALL_WARN = int(os.environ.get("FKM_STALL_WARN_S", "3600"))      # erken uyarı: 60 dk blok yok
MEMPOOL_WAIT = int(os.environ.get("FKM_MEMPOOL_WAIT_S", "2700"))  # işlem 45 dk mempool'da bekledi
ANCHOR_WAIT = int(os.environ.get("FKM_ANCHOR_WAIT_S", "86400"))   # Bitcoin çıpası 24 saattir onaylanmadı
SITE = os.environ.get("FKM_SITE", "https://fikrimdir.com/").rstrip("/") + "/"
BACKUP_WAIT = int(os.environ.get("FKM_BACKUP_WAIT_S", "129600"))  # tier-2 yedek günlük (03:20 UTC); 36 saat geçerse uyar
CERT_WARN_DAYS = int(os.environ.get("FKM_CERT_WARN_DAYS", "14"))  # Let's Encrypt 30 günde yeniler; 14 günün altı yenileme başarısızdır
FREE_EXTRA_WARN = int(os.environ.get("FKM_FREE_EXTRA_WARN", "1"))  # ücretsiz işlem hashcash'i bu kadar bit yükselince uyar
MINER_WINDOW = int(os.environ.get("FKM_MINER_WINDOW", "60"))       # madenci dağılımı penceresi (blok sayısı)
MINER_WARN_PCT = int(os.environ.get("FKM_MINER_WARN_PCT", "75"))   # tek madenci payı bu yüzdeye çıkınca Telegram uyarısı
MINER_CLEAR_PCT = int(os.environ.get("FKM_MINER_CLEAR_PCT", str(max(50, MINER_WARN_PCT - 10))))  # bu yüzdenin altında düzeldi
SLOW_EVERY = int(os.environ.get("FKM_SLOW_S", "300"))             # çıpa ve site denetimi sıklığı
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


def site_ok():
    try:
        req = urllib.request.Request(SITE, headers={"User-Agent": "fikrimdir-agent"})
        with urllib.request.urlopen(req, timeout=15) as r:
            return r.status == 200
    except Exception:
        return False


def cert_days(host, port, now):
    """host:port TLS sertifikasının bitişine kalan gün (doğrulamalı bağlantı; hata: None)."""
    import socket, ssl
    try:
        ctx = ssl.create_default_context()
        with socket.create_connection((host, port), timeout=15) as sock:
            with ctx.wrap_socket(sock, server_hostname=host) as t:
                return int((ssl.cert_time_to_seconds(t.getpeercert()["notAfter"]) - now) // 86400)
    except Exception:
        return None


def backup_age():
    """nodeDE tier-2 yedeğinin yaşı (sn); henüz hiç yedek işareti yoksa ya da erişilemezse None."""
    try:
        req = urllib.request.Request(API.rsplit("/v1", 1)[0] + "/backup", headers={"User-Agent": "fikrimdir-agent"})
        with urllib.request.urlopen(req, timeout=15) as r:
            v = json.load(r).get("tier2_age_seconds")
        return v if isinstance(v, int) else None
    except Exception:
        return None


def oldest_pending_anchor(anchors, now):
    """Onay bekleyen en eski çıpanın yaşı (sn); bekleyen yoksa 0."""
    ages = [now - a["created_at"] for a in anchors if a.get("status") == "pending" and a.get("created_at")]
    return max(ages, default=0)


def alarm(st, key, active, down, up):
    """Tek seferlik bildirim: durum başlayınca down, düzelince up gönderir (gönderilemezse tekrar dener)."""
    if active and not st.get(key):
        if send(down):
            st[key] = True
    elif not active and st.get(key):
        if send(up):
            st[key] = False


def health(st, s, now, extra=None):
    """Zincir ve site sağlığı için erken uyarılar. extra: {"anchor_age": sn, "site_ok": bool} (yavaş denetimler)."""
    h = s["height"]
    idle = now - st["last_change"]
    alarm(st, "stall_warn", idle > STALL_WARN and idle <= STALL,
          f"🟠 Blok {idle // 60} dakikadır gelmedi (yükseklik {h}); hedef 10 dk. Madencileri (node5, node6) kontrol edin.",
          f"🟢 Bloklar yeniden geliyor (yükseklik {h}).")
    low = s.get("peers", 99) <= 1
    st["peers_low_n"] = st.get("peers_low_n", 0) + 1 if low else 0
    alarm(st, "peers_low", st["peers_low_n"] >= 10, f"🟡 nodeDE yalnız {s.get('peers', 0)} eşe bağlı (en az 2 beklenir).", "🟢 nodeDE eş sayısı normale döndü.")
    if s.get("mempool", 0) > 0:
        st.setdefault("mempool_since", now)
    else:
        st.pop("mempool_since", None)
    waited = now - st["mempool_since"] if "mempool_since" in st else 0
    alarm(st, "mempool_stuck", waited > MEMPOOL_WAIT, f"🟠 {s.get('mempool', 0)} işlem {waited // 60} dakikadır mempool'da, bloğa girmiyor.", "🟢 Bekleyen işlemler bloğa girdi.")
    M.set("fikrimdir_mempool_oldest_seconds", waited)
    fx = s.get("free_bits_extra", 0)
    M.set("fikrimdir_free_bits_extra", fx)
    alarm(st, "free_busy", fx >= FREE_EXTRA_WARN,
          f"🟡 Ücretsiz işlem yoğunluğu yüksek: hashcash +{fx} bit istiyor (olası spam ya da yoğun kullanım). Blok 300 sonrası uyarlanabilir kural.",
          "🟢 Ücretsiz işlem yoğunluğu normale döndü.")
    check_miners(st)
    if extra:
        age = extra["anchor_age"]
        M.set("fikrimdir_anchor_pending_age_seconds", age)
        alarm(st, "anchor_stuck", age > ANCHOR_WAIT, f"🟠 Bitcoin çıpası {age // 3600} saattir onay bekliyor.", "🟢 Bekleyen Bitcoin çıpası onaylandı.")
        st["site_fails"] = 0 if extra["site_ok"] else st.get("site_fails", 0) + 1
        M.set("fikrimdir_site_up", 1 if extra["site_ok"] else 0)
        ba = extra.get("backup_age")
        if ba is not None:
            M.set("fikrimdir_backup_age_seconds", ba)
        alarm(st, "backup_stale", ba is not None and ba > BACKUP_WAIT, f"🟠 Tier-2 yedek {(ba or 0) // 3600} saattir alınmadı (nodeDE → node2, günlük beklenir).", "🟢 Tier-2 yedek yeniden alındı.")
        for key, name, g in (("site_cert", "ön yüz (fikrimdir.com)", extra.get("site_cert_days")), ("mail_cert", "posta (mail.fikrimdir.com)", extra.get("mail_cert_days"))):
            if g is not None:
                M.set("fikrimdir_site_cert_days" if key == "site_cert" else "fikrimdir_mail_cert_days", g)
            alarm(st, key, g is not None and g < CERT_WARN_DAYS, f"🟠 {name} sertifikası {g} gün sonra bitiyor, otomatik yenileme çalışmamış olabilir.", f"🟢 {name} sertifikası yenilendi.")
        alarm(st, "site_down", st["site_fails"] >= 2, f"🔴 {SITE} açılmıyor (ön yüz ya da Cloudflare).", f"🟢 {SITE} tekrar açılıyor.")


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
    """Tutar, Türkçe biçimde: 47.500,00 (binlik nokta, ondalık virgül)."""
    return f"{v / COIN:,.2f}".replace(",", "_").replace(".", ",").replace("_", ".")


ASSET_NAME = {0: "TELIF", 1: "PATENT"}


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
            tot = {}
            for o in plain:  # varlık başına ayrı toplam (TELIF ve PATENT karışmaz)
                name = ASSET_NAME.get(o.get("asset", 0), "?")
                tot[name] = tot.get(name, 0) + o["value"]
            total = " + ".join(f"{telif(v)} {k}" for k, v in sorted(tot.items()))
            lines.append(f"💸 transfer: {total}, {len(plain)} çıktı\n  " +
                         "\n  ".join(f"{telif(o['value'])} {ASSET_NAME.get(o.get('asset', 0), '?')} → {short(o['owner'])}" for o in plain[:5]))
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
        ("fikrimdir_top_miner_share", "gauge", "Son penceredeki (varsayılan 60 blok) en büyük tek madenci payı (0-1)"),
        ("fikrimdir_distinct_miners", "gauge", "Son penceredeki (varsayılan 60 blok) benzersiz madenci sayısı"),
        ("fikrimdir_mempool_oldest_seconds", "gauge", "Mempool'da en uzun bekleyen işlemin süresi (sn)"),
        ("fikrimdir_anchor_pending_age_seconds", "gauge", "Onay bekleyen en eski Bitcoin çıpasının yaşı (sn)"),
        ("fikrimdir_backup_age_seconds", "gauge", "Son başarılı tier-2 yedeğin yaşı (sn)"),
        ("fikrimdir_free_bits_extra", "gauge", "Ücretsiz işlemlerden istenen ek hashcash biti (uyarlanabilir kural)"),
        ("fikrimdir_site_cert_days", "gauge", "Ön yüz TLS sertifikasının bitişine kalan gün"),
        ("fikrimdir_mail_cert_days", "gauge", "Posta (mail.fikrimdir.com) TLS sertifikasının bitişine kalan gün"),
        ("fikrimdir_site_up", "gauge", "Ön yüz (ana sayfa) açılıyor mu (1/0)"),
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


def block_miner(b):
    """Bloğun coinbase ödül sahibi (yoksa None)."""
    for tx in b.get("txs") or []:
        if tx.get("coinbase") and tx.get("outputs"):
            return tx["outputs"][0].get("owner")
    return None


def miner_stats(st):
    """Son MINER_WINDOW bloktaki madenci dağılımı: (top_owner, top_count, total, distinct)."""
    miners = st.get("miners") or {}
    if not miners:
        return None, 0, 0, 0
    counts = {}
    for owner in miners.values():
        counts[owner] = counts.get(owner, 0) + 1
    top_owner, top_count = max(counts.items(), key=lambda kv: (kv[1], kv[0]))
    return top_owner, top_count, len(miners), len(counts)


def check_miners(st):
    """Madenci yoğunlaşması metriklerini yayınlar; tam pencere dolunca histerezisli Telegram uyarısı üretir."""
    top_owner, top_count, total, distinct = miner_stats(st)
    if total == 0:
        return
    share = top_count / total
    pct = round(share * 100)
    M.set("fikrimdir_top_miner_share", round(share, 4))
    M.set("fikrimdir_distinct_miners", distinct)
    if total < MINER_WINDOW:
        return
    if not st.get("miner_concentrated") and pct >= MINER_WARN_PCT:
        if send(f"🟡 Madenci yoğunlaşması: son {total} bloğun {top_count} tanesi (%{pct}) tek adresten ({short(top_owner)}). Toplam {distinct} farklı madenci."):
            st["miner_concentrated"] = True
    elif st.get("miner_concentrated") and pct < MINER_CLEAR_PCT:
        if send(f"🟢 Madenci dağılımı dengelendi: son {total} blokta en yüksek pay %{pct} ({distinct} farklı madenci)."):
            st["miner_concentrated"] = False


def remember(st, b):
    """Bloğun kimliğini ve madencisini hatırlar; yalnız son pencere tutulur."""
    ids = st.setdefault("ids", {})
    ids[str(b["height"])] = b["id"]
    for k in [k for k in ids if int(k) <= b["height"] - ID_WINDOW]:
        del ids[k]
    m = block_miner(b)
    if m:
        miners = st.setdefault("miners", {})
        miners[str(b["height"])] = m
        for k in [k for k in miners if int(k) <= b["height"] - MINER_WINDOW]:
            del miners[k]


def block_id(h):
    """Blok kimliği; blok yoksa (zincir kısaldı/sıfırlandı) None."""
    try:
        return get(f"/blocks/{h}")["id"]
    except urllib.error.HTTPError as e:
        if e.code == 404:
            return None
        raise


def genesis_id():
    """Genesis kimliği. Düğüm genesis gövdesini sunmayabilir (404); o zaman 1. bloğun `prev` alanı."""
    gid = block_id(0)
    if gid is None:
        gid = get("/blocks/1")["prev"]
    return gid


def seed():
    """Geçmişi sessizce tarar, sahipleri tohumlar, durumu üretir."""
    s = get("/chain/status")
    owners = set()
    for i in range(1, s["height"] + 1):  # genesis gövdesi sunulmayabilir; olay içermez
        block_events(get(f"/blocks/{i}"), owners)
    st = {"height": s["height"], "last_change": int(time.time()), "owners": sorted(owners),
          "genesis": genesis_id()}
    for i in range(max(1, s["height"] - ID_WINDOW + 1), s["height"] + 1):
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
        miners = st.get("miners") or {}
        for k in [k for k in miners if int(k) > h]:
            del miners[k]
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

    if st.get("genesis") != genesis_id():  # ağ sıfırlandı (yeni genesis): durumu baştan tohumla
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
        if send(f"🔴 Zincir {mins} dakikadır ilerlemiyor (yükseklik {h}). Madenciler (node5, node6) kontrol edilmeli."):
            st["stalled"] = True

    # eş yokluğu (5 ardışık ölçüm)
    st["nopeer"] = st.get("nopeer", 0) + 1 if s.get("peers", 1) == 0 else 0
    if st["nopeer"] >= 5 and not st.get("nopeer_sent") and send("🟠 nodeDE hiç eşe bağlı değil (peers=0)."):
        st["nopeer_sent"] = True
    if st["nopeer"] == 0 and st.get("nopeer_sent") and send("🟢 nodeDE eşlere tekrar bağlı."):
        st["nopeer_sent"] = False

    # erken uyarılar (blok gecikmesi, az eş, bekleyen işlem; çıpa ve site 5 dakikada bir)
    extra = None
    if now - st.get("slow_at", 0) >= SLOW_EVERY:
        st["slow_at"] = now
        try:
            extra = {"anchor_age": oldest_pending_anchor(get("/anchors"), now), "site_ok": site_ok(),
                     "backup_age": backup_age(), "site_cert_days": cert_days("fikrimdir.com", 443, now), "mail_cert_days": cert_days("mail.fikrimdir.com", 993, now)}
        except Exception as e:
            log(f"yavaş denetim atlandı: {type(e).__name__}")
    health(st, s, now, extra)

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
    check_miners(st)
    publish_status(st, s, now)


def backfill_miners(st):
    """Eski state.json'dan yükseltmede son MINER_WINDOW bloğun madencilerini bir kez doldurur."""
    h = st.get("height", 0)
    if h <= 0 or "miners" in st:
        return
    st["miners"] = {}
    for i in range(max(1, h - MINER_WINDOW + 1), h + 1):
        try:
            m = block_miner(get(f"/blocks/{i}"))
            if m:
                st["miners"][str(i)] = m
        except Exception:
            break


def main():
    if not TOKEN or not CHAT:
        sys.exit("FKM_TG_BOT_TOKEN / FKM_TG_CHAT_ID yok")
    st = load()
    if st is None:  # ilk çalışma: geçmişi sessizce tara, sahipleri tohumla
        st, s, owners = seed()
        save(st)
        send(f"✅ fikrimdir-agent başladı. Yükseklik {s['height']}, bilinen adres {len(owners)}.")
    elif "miners" not in st:
        backfill_miners(st)
        save(st)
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
