"""Tüm sayfalar için TEK üst/alt bilgi tanımı ve statik varlık sürümleme (derleme anında).

`apply_all()` frontend/*.html içindeki <!--sc:header-->…<!--/sc:header--> ve <!--sc:footer-->…<!--/sc:footer-->
bloklarını aşağıdaki tanımlarla değiştirir; chrome.css/doc.css/site.css bağlantılarına içerik özetini (?v=) ekler
(Cloudflare 7 gün önbellekler: sürüm olmadan CSS değişikliği görünmez). Yeni sayfa: gövdeye iki işaretçiyi koy.
"""
from __future__ import annotations

import hashlib
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
FRONT = ROOT / "frontend"

HEADER = '''<!--sc:header--><header class="sc-header"><div class="sc-in"><a class="sc-logo" href="/"><span class="sc-mark">&#128161;</span><span>fikrim<b>dir</b></span></a>
<nav class="sc-nav" aria-label="Ana gezinme"><a href="/">Ana sayfa</a><a href="/whitepaper.html">Protokol</a><a href="/whitepaper-telif.html">telif</a><a href="/whitepaper-patent.html">patent</a><a href="/kurucu-fikir.html">Kurucu fikir</a><a href="/explorer.html">Gezgin</a><a href="/wallet.html">Cüzdan</a></nav></div></header><!--/sc:header-->'''
FOOTER = '''<!--sc:footer--><footer class="sc-footer"><div class="sc-in"><a class="sc-logo" href="/"><span class="sc-mark">&#128161;</span><span>fikrim<b>dir</b></span></a>
<nav class="sc-nav" aria-label="Alt gezinme"><a href="/">Ana sayfa</a><a href="/whitepaper.html">Protokol</a><a href="/whitepaper-telif.html">telif</a><a href="/whitepaper-patent.html">patent</a><a href="/kurucu-fikir.html">Kurucu fikir</a><a href="/explorer.html">Gezgin</a><a href="/wallet.html">Cüzdan</a><a href="/llms.txt">llms.txt</a></nav>
<p class="sc-note">&copy; 2026 fikrimdir &middot; Kayıtlı sahiplik ve zaman kaydı; yasal telif ya da patent tescili değildir, yatırım tavsiyesi değildir.</p></div></footer><!--/sc:footer-->'''


def _ver(name: str) -> str:
    return hashlib.sha256((FRONT / "assets" / name).read_bytes()).hexdigest()[:10]


def apply_all() -> int:
    vers = {n: _ver(n) for n in ("chrome.css", "doc.css", "site.css")}
    n = 0
    for p in sorted(FRONT.glob("*.html")):
        s = old = p.read_text(encoding="utf-8")
        s = re.sub(r"<!--sc:header-->.*?<!--/sc:header-->", lambda _: HEADER, s, flags=re.S)
        s = re.sub(r"<!--sc:footer-->.*?<!--/sc:footer-->", lambda _: FOOTER, s, flags=re.S)
        for name, v in vers.items():
            s = re.sub(r'(href="(?:/)?assets/%s)(?:\?v=[0-9a-f]+)?"' % re.escape(name),
                       lambda m: f'{m.group(1)}?v={v}"', s)
        if s != old:
            p.write_text(s, encoding="utf-8")
            n += 1
    return n
