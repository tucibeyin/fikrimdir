#!/usr/bin/env python3
"""IndexNow: sitemap.xml'deki adresleri Bing, Yandex ve diğer katılımcı arama motorlarına bildirir (içerik değişince çalıştırılır).
Anahtar herkese açık bir dosyadır (frontend/<anahtar>.txt); gizli değildir, yalnız alan adı sahipliğini kanıtlar."""
import json
import re
import sys
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SITE = "https://fikrimdir.com"


def main() -> int:
    keys = [p for p in (ROOT / "frontend").glob("*.txt") if re.fullmatch(r"[0-9a-f]{32}", p.stem)]
    if len(keys) != 1:
        print("tek IndexNow anahtar dosyası bekleniyor", file=sys.stderr)
        return 1
    key = keys[0].stem
    urls = re.findall(r"<loc>([^<]+)</loc>", (ROOT / "frontend" / "sitemap.xml").read_text(encoding="utf-8"))
    body = json.dumps({"host": "fikrimdir.com", "key": key, "keyLocation": f"{SITE}/{key}.txt", "urlList": urls}).encode()
    req = urllib.request.Request("https://api.indexnow.org/indexnow", data=body, method="POST",
                                 headers={"Content-Type": "application/json; charset=utf-8"})
    with urllib.request.urlopen(req, timeout=30) as r:  # noqa: S310 (sabit https adresi)
        print(f"IndexNow: HTTP {r.status}, {len(urls)} adres")
    return 0


if __name__ == "__main__":
    sys.exit(main())
