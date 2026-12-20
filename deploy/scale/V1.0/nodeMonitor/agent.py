#!/usr/bin/env python3
"""fikrimdir-agent: zinciri DIŞARIDAN (genel API) izler, Telegram'a bildirir.

Yalnız standart kütüphane. Ayarlar ortamdan (/etc/fikrimdir-agent/env):
  FKM_TG_BOT_TOKEN, FKM_TG_CHAT_ID  (zorunlu)
  FKM_API       varsayılan https://fikrimdir.com/api/v1
  FKM_POLL_S    varsayılan 60
  FKM_STALL_S   varsayılan 10800 (3 saat: blok gelmezse uyarı)
  FKM_STATE     varsayılan /var/lib/fikrimdir-agent/state.json

Bildirimler: blok durması/düzelmesi, API erişilemezliği, eş yokluğu, zincire giren
transfer, yeni fikir/güncelleme/açma/devir, ilk kez görünen adres.
"""
import json
import os
import sys
import time
import urllib.parse
import urllib.request

API = os.environ.get("FKM_API", "https://fikrimdir.com/api/v1").rstrip("/")
TOKEN = os.environ.get("FKM_TG_BOT_TOKEN", "")
CHAT = os.environ.get("FKM_TG_CHAT_ID", "")
POLL = int(os.environ.get("FKM_POLL_S", "60"))
STALL = int(os.environ.get("FKM_STALL_S", "10800"))
STATE = os.environ.get("FKM_STATE", "/var/lib/fikrimdir-agent/state.json")
COIN = 10**8
KIND = {1: "🆕 yeni fikir", 2: "🔁 fikir devri/devamı", 3: "✏️ fikir güncellendi", 4: "🔓 fikir açıldı"}
CATCHUP_MAX = 500  # bundan fazla geride kalırsak sessizce atla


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


def hayal(v):
    return f"{v / COIN:,.2f}".replace(",", ".")  # 47.500,00 değil: yalın gösterim


def block_events(b, owners):
    """Bloktaki olayları metne çevirir; görülen adresleri owners'a ekler."""
    lines = []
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
            else:
                plain.append(o)
        if plain:
            tot = sum(o["value"] for o in plain)
            lines.append(f"💸 transfer: {hayal(tot)} HAYAL, {len(plain)} çıktı\n  " +
                         "\n  ".join(f"{hayal(o['value'])} → {short(o['owner'])}" for o in plain[:5]))
        for a in new_owners:
            lines.append(f"👤 ilk kez görünen adres {short(a)}")
    return lines


def step(st):
    now = int(time.time())
    try:
        s = get("/chain/status")
    except Exception as e:
        st["fails"] = st.get("fails", 0) + 1
        if st["fails"] >= 3 and not st.get("api_down"):
            if send(f"🔴 fikrimdir API erişilemiyor ({st['fails']} deneme): {type(e).__name__}"):
                st["api_down"] = True
        return
    st["fails"] = 0
    if st.get("api_down") and send("🟢 fikrimdir API tekrar erişilebilir."):
        st["api_down"] = False

    h = s["height"]
    prev = st["height"]
    if h > prev:
        st["last_change"] = now
        if st.get("stalled") and send(f"🟢 Zincir tekrar ilerliyor (yükseklik {h})."):
            st["stalled"] = False
    elif h < prev:
        send(f"⚠️ Zincir yüksekliği GERİ gitti: {prev} → {h} (reorg ya da arşiv sıfırlama).")
        st["height"] = h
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
        lines = block_events(b, owners)
        if lines and not send(f"⛓ blok {b['height']}\n" + "\n".join(lines)):
            break  # gönderilemedi: bu blokta dur, sonraki turda tekrar dene
        seen += 1
        st["owners"] = sorted(owners)
        st["height"] = seen
        save(st)
    st["owners"] = sorted(owners)


def main():
    if not TOKEN or not CHAT:
        sys.exit("FKM_TG_BOT_TOKEN / FKM_TG_CHAT_ID yok")
    st = load()
    if st is None:  # ilk çalışma: geçmişi sessizce tara, sahipleri tohumla
        s = get("/chain/status")
        owners = set()
        for i in range(s["height"] + 1):
            block_events(get(f"/blocks/{i}"), owners)
        st = {"height": s["height"], "last_change": int(time.time()), "owners": sorted(owners)}
        save(st)
        send(f"✅ fikrimdir-agent başladı. Yükseklik {s['height']}, bilinen adres {len(owners)}.")
    log(f"başladı: yükseklik {st['height']}")
    while True:
        try:
            step(st)
            save(st)
        except Exception as e:
            log(f"döngü hatası: {type(e).__name__}: {e}")
        time.sleep(POLL)


if __name__ == "__main__":
    main()
