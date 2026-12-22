"""Tüm sayfalar için TEK üst/alt bilgi tanımı ve statik varlık sürümleme (derleme anında).

`apply_all()` frontend/*.html içindeki <!--sc:header-->…<!--/sc:header--> ve <!--sc:footer-->…<!--/sc:footer-->
bloklarını aşağıdaki tanımlarla değiştirir; chrome.css/doc.css/site.css bağlantılarına içerik özetini (?v=) ekler
(Cloudflare 7 gün önbellekler: sürüm olmadan CSS değişikliği görünmez). Yeni sayfa: gövdeye iki işaretçiyi koy.
"""
from __future__ import annotations

import hashlib
import re
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import i18n  # noqa: E402

ROOT = Path(__file__).resolve().parent.parent
FRONT = ROOT / "frontend"

LOGO = ('<a class="sc-logo" href="{home}"><span class="sc-mark"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" '
        'stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9 18h6M10 21h4M12 3a6 6 0 0 0-4 10.5c.8.8 1 1.5 1 2.5h6c0-1 '
        '.2-1.7 1-2.5A6 6 0 0 0 12 3z"/></svg></span><span class="sc-name">fikrim<b>dir</b></span></a>')

# Sayfa anahtarı (dosya adından) -> Markdown kopyası
MD_PAGES = {"index", "explorer", "whitepaper", "whitepaper-telif", "whitepaper-patent", "kurucu-fikir", "indir", "kullanim", "zincir"}
GITHUB = "https://github.com/tucibeyin/fikrimdir"


def _switch(lang: str, page: str) -> str:
    """Dil seçici: betiksiz düz bağlantılar; sayfanın o dilde karşılığı yoksa o dilin ana sayfası."""
    out = []
    for L in i18n.LANGS:
        if page == "zincir":
            href = f"{i18n.prefix(L)}/zincir"
        elif page in ("404",):
            href = i18n.path(L, "index")
        else:
            href = i18n.path(L, page) if i18n.exists(L, page) else i18n.path(L, "index")
        cur = ' aria-current="true"' if L == lang else ""
        out.append(f'<a href="{href}" hreflang="{L}" lang="{L}" title="{i18n.NATIVE[L]}"{cur}>{L.upper()}</a>')
    return '<span class="sc-lang" role="group" aria-label="{}">{}</span>'.format("{LANGARIA}", "".join(out))


def header(lang: str, page: str, S: dict) -> str:
    T, u, base = S[lang], i18n.urls_for(lang), i18n.prefix(lang)
    sw = _switch(lang, page).replace("{LANGARIA}", T["lang.aria"])
    nav = (f'<a href="{u["u.kullanim"]}">{T["nav.guide"]}</a><a href="{u["u.whitepaper"]}">{T["nav.protocol"]}</a>'
           f'<a href="{u["u.whitepaper-telif"]}">telif</a><a href="{u["u.whitepaper-patent"]}">patent</a>'
           f'<a href="{u["u.kurucu-fikir"]}">{T["nav.founder"]}</a><a href="{u["u.indir"]}">{T["nav.download"]}</a>'
           f'<a href="{u["u.wallet"]}">{T["nav.wallet"]}</a>{sw}<a class="sc-cta" href="{u["u.explorer"]}">{T["nav.explore"]}</a>')
    return (f'<!--sc:header--><header class="sc-header"><div class="sc-in">{LOGO.format(home=base + "/")}\n'
            f'<nav class="sc-nav" aria-label="{T["nav.aria"]}">{nav}</nav></div></header><!--/sc:header-->')


def footer(lang: str, page: str, S: dict) -> str:
    T, u, base = S[lang], i18n.urls_for(lang), i18n.prefix(lang)
    md = ""
    if page in MD_PAGES:
        md = f'<a href="{base}/{page}.md" rel="alternate" type="text/markdown">{T["footer.md"]}</a>'
    langs = "".join(f'<a href="{i18n.path(L, page) if page not in ("zincir", "404") and i18n.exists(L, page) else (i18n.prefix(L) + "/zincir" if page == "zincir" else i18n.path(L, "index"))}" '
                    f'hreflang="{L}" lang="{L}">{i18n.NATIVE[L]}</a>' for L in i18n.LANGS)
    nav = (f'<a href="{u["u.explorer"]}">{T["footer.explorer"]}</a><a href="{u["u.whitepaper"]}">{T["nav.protocol"]}</a>'
           f'<a href="{u["u.whitepaper-telif"]}">telif</a><a href="{u["u.whitepaper-patent"]}">patent</a>'
           f'<a href="{u["u.kurucu-fikir"]}">{T["nav.founder"]}</a><a href="{u["u.indir"]}">{T["nav.download"]}</a>'
           f'<a href="{u["u.kullanim"]}">{T["nav.guide"]}</a><a href="{u["u.wallet"]}">{T["nav.wallet"]}</a>{md}<a href="{base}/llms.txt">llms.txt</a>'
           f'<a href="{GITHUB}" rel="noopener">{T["footer.source"]}</a><a href="mailto:iletisim@fikrimdir.com">{T["footer.contact"]}</a>')
    return (f'<!--sc:footer--><footer class="sc-footer"><div class="sc-in">{LOGO.format(home=base + "/")}\n'
            f'<nav class="sc-nav" aria-label="{T["footer.aria"]}">{nav}</nav>\n'
            f'<nav class="sc-langs" aria-label="{T["lang.sitelabel"]}">{langs}</nav>\n'
            f'<p class="sc-note">{T["footer.note"]}</p></div></footer><!--/sc:footer-->')


def _ver(name: str) -> str:
    return hashlib.sha256((FRONT / "assets" / name).read_bytes()).hexdigest()[:10]


def _version_wallet() -> None:
    """fkm.wasm ve wasm_exec.js özetini worker.js'ye, worker.js özetini wallet.js'ye işler (zincirleme sürüm: eski önbellekteki
    wasm yeni arayüzle karışmasın). Sıra: wasm → worker.js → wallet.js (HTML bağlantısı apply_all'da)."""
    wd = FRONT / "assets" / "wallet"
    wk = wd / "worker.js"
    t = wk.read_text(encoding="utf-8")
    for name in ("fkm.wasm", "wasm_exec.js"):
        h = hashlib.sha256((wd / name).read_bytes()).hexdigest()[:10]
        t = re.sub(r'%s\?v=[0-9a-z]+' % re.escape(name), f"{name}?v={h}", t)
    wk.write_text(t, encoding="utf-8")
    wj = wd / "wallet.js"
    t = wj.read_text(encoding="utf-8")
    h = hashlib.sha256(wk.read_bytes()).hexdigest()[:10]
    wj.write_text(re.sub(r'worker\.js\?v=[0-9a-z]+', f"worker.js?v={h}", t), encoding="utf-8")


def apply_all(S: dict) -> int:
    _version_wallet()
    vers = {n: _ver(n) for n in ("chrome.css", "doc.css", "site.css", "js/doc.js", "js/main.js", "js/explorer.js", "js/lang.js",
                                 "wallet/wallet.css", "wallet/wallet.js", "explorer.css")}
    n = 0
    files = sorted(FRONT.glob("*.html")) + sorted(p for L in i18n.LANGS if L != i18n.DEFAULT for p in (FRONT / L).glob("*.html"))
    for p in files:
        lang = p.parent.name if p.parent != FRONT else i18n.DEFAULT
        page = p.name[:-len(".shell.html")] if p.name.endswith(".shell.html") else p.stem
        s = old = p.read_text(encoding="utf-8")
        s = re.sub(r"<!--sc:header-->.*?<!--/sc:header-->", lambda _: header(lang, page, S), s, flags=re.S)
        s = re.sub(r"<!--sc:footer-->.*?<!--/sc:footer-->", lambda _: footer(lang, page, S), s, flags=re.S)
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
