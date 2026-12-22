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

HEADER = '''<!--sc:header--><header class="sc-header"><div class="sc-in"><a class="sc-logo" href="/"><span class="sc-mark"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9 18h6M10 21h4M12 3a6 6 0 0 0-4 10.5c.8.8 1 1.5 1 2.5h6c0-1 .2-1.7 1-2.5A6 6 0 0 0 12 3z"/></svg></span><span class="sc-name">fikrim<b>dir</b></span></a>
<nav class="sc-nav" aria-label="Ana gezinme"><a href="/">Ana sayfa</a><a href="/whitepaper.html">Protokol</a><a href="/whitepaper-telif.html">telif</a><a href="/whitepaper-patent.html">patent</a><a href="/kurucu-fikir.html">Kurucu fikir</a><a href="/indir.html">İndir</a><a href="/wallet.html">Cüzdan</a><a class="sc-cta" href="/explorer.html">Zinciri Keşfet</a></nav></div></header><!--/sc:header-->'''
FOOTER = '''<!--sc:footer--><footer class="sc-footer"><div class="sc-in"><a class="sc-logo" href="/"><span class="sc-mark"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9 18h6M10 21h4M12 3a6 6 0 0 0-4 10.5c.8.8 1 1.5 1 2.5h6c0-1 .2-1.7 1-2.5A6 6 0 0 0 12 3z"/></svg></span><span class="sc-name">fikrim<b>dir</b></span></a>
<nav class="sc-nav" aria-label="Alt gezinme"><a href="/explorer.html">Gezgin</a><a href="/whitepaper.html">Protokol</a><a href="/whitepaper-telif.html">telif</a><a href="/whitepaper-patent.html">patent</a><a href="/kurucu-fikir.html">Kurucu fikir</a><a href="/indir.html">İndir</a><a href="/wallet.html">Cüzdan</a>{MD}<a href="/llms.txt">llms.txt</a><a href="https://github.com/tucibeyin/fikrimdir" rel="noopener">Kaynak</a><a href="mailto:iletisim@fikrimdir.com">İletişim</a></nav>
<p class="sc-note">&copy; 2026 fikrimdir &middot; Kayıtlı sahiplik ve zaman kaydı; yasal telif ya da patent tescili değildir, yatırım tavsiyesi değildir.</p></div></footer><!--/sc:footer-->'''


MD_OF = {
    "index.html": "/index.md", "explorer.html": "/explorer.md", "whitepaper.html": "/whitepaper.md",
    "whitepaper-telif.html": "/whitepaper-telif.md", "whitepaper-patent.html": "/whitepaper-patent.md",
    "kurucu-fikir.html": "/kurucu-fikir.md", "indir.html": "/indir.md", "zincir.shell.html": "/zincir.md",
}


def _footer_for(name: str) -> str:
    md = MD_OF.get(name)
    link = f'<a href="{md}" rel="alternate" type="text/markdown">Markdown</a>' if md else ""
    return FOOTER.replace("{MD}", link)


def _ver(name: str) -> str:
    return hashlib.sha256((FRONT / "assets" / name).read_bytes()).hexdigest()[:10]


def apply_all() -> int:
    vers = {n: _ver(n) for n in ("chrome.css", "doc.css", "site.css", "js/doc.js", "js/main.js", "js/explorer.js", "wallet/wallet.css", "wallet/wallet.js", "explorer.css")}
    n = 0
    for p in sorted(FRONT.glob("*.html")):
        s = old = p.read_text(encoding="utf-8")
        s = re.sub(r"<!--sc:header-->.*?<!--/sc:header-->", lambda _: HEADER, s, flags=re.S)
        s = re.sub(r"<!--sc:footer-->.*?<!--/sc:footer-->", lambda _, f=_footer_for(p.name): f, s, flags=re.S)
        pre = '<link rel="preload" href="/assets/fonts/inter-latin.woff2" as="font" type="font/woff2" crossorigin>'
        if 'inter-latin.woff2" as="font"' not in s:
            s = re.sub(r'(<link rel="stylesheet" href="/assets/chrome\.css)', pre + r"\n\1", s, count=1)
        for name, v in vers.items():
            s = re.sub(r'((?:href|src)="(?:/)?assets/%s)(?:\?v=[0-9a-f]+)?"' % re.escape(name),
                       lambda m: f'{m.group(1)}?v={v}"', s)
        if s != old:
            p.write_text(s, encoding="utf-8")
            n += 1
    return n
