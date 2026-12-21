#!/usr/bin/env python3
"""docs/*.tr.md belgelerini frontend/ altında statik HTML sayfalarına çevirir.

Kullanım (repo kökünden):  python3 docs/build_site.py
Gereksinim: `pip install markdown`. Çıktı git'e girer; sunucuda derleme yapılmaz.
"""
import html
import json
import pathlib
import re
import subprocess
import sys
import markdown

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent / "tools"))
import charts  # noqa: E402  (whitepaper grafikleri, elle üretilen SVG)

ROOT = pathlib.Path(__file__).resolve().parent.parent
SITE = "https://fikrimdir.com"
# (kaynak, çıktı html, ham markdown adı, yedek başlık, yayın tarihi)
PAGES = [
    ("whitepaper.tr.md", "whitepaper.html", "whitepaper.md", "Whitepaper", "2026-12-19"),
    ("whitepaper-telif.tr.md", "whitepaper-telif.html", "whitepaper-telif.md", "telif coin whitepaper", "2026-12-21"),
    ("whitepaper-patent.tr.md", "whitepaper-patent.html", "whitepaper-patent.md", "patent coin whitepaper", "2026-12-21"),
    ("kurucu-fikir.tr.md", "kurucu-fikir.html", "kurucu-fikir.md", "Kurucu fikir", "2026-12-19"),
]

HEADER = '''<!--sc:header--><header class="sc-header"><div class="sc-in"><a class="sc-logo" href="/"><span class="sc-mark">&#128161;</span><span>fikrim<b>dir</b></span></a>
<nav class="sc-nav" aria-label="Ana gezinme"><a href="/">Ana sayfa</a><a href="/whitepaper.html">Protokol</a><a href="/whitepaper-telif.html">telif</a><a href="/whitepaper-patent.html">patent</a><a href="/kurucu-fikir.html">Kurucu fikir</a><a href="/explorer.html">Gezgin</a><a href="/wallet.html">Cüzdan</a></nav></div></header><!--/sc:header-->'''
FOOTER = '''<!--sc:footer--><footer class="sc-footer"><div class="sc-in"><a class="sc-logo" href="/"><span class="sc-mark">&#128161;</span><span>fikrim<b>dir</b></span></a>
<nav class="sc-nav" aria-label="Alt gezinme"><a href="/">Ana sayfa</a><a href="/whitepaper.html">Protokol</a><a href="/whitepaper-telif.html">telif</a><a href="/whitepaper-patent.html">patent</a><a href="/kurucu-fikir.html">Kurucu fikir</a><a href="/explorer.html">Gezgin</a><a href="/wallet.html">Cüzdan</a><a href="/llms.txt">llms.txt</a></nav>
<p class="sc-note">&copy; 2026 fikrimdir &middot; Kayıtlı sahiplik ve zaman kaydı; yasal telif ya da patent tescili değildir, yatırım tavsiyesi değildir.</p></div></footer><!--/sc:footer-->'''

TEMPLATE = """<!DOCTYPE html>
<html lang="tr">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{title} — fikrimdir</title>
<meta name="description" content="{desc}">
<link rel="canonical" href="{url}">
<link rel="alternate" type="text/markdown" href="{md_url}">
<link rel="icon" type="image/svg+xml" href="favicon.svg">
<meta property="og:type" content="article">
<meta property="og:site_name" content="fikrimdir">
<meta property="og:title" content="{title}">
<meta property="og:description" content="{desc}">
<meta property="og:url" content="{url}">
<meta property="og:locale" content="tr_TR">
<meta property="og:image" content="{site}/og.png">
<meta name="twitter:card" content="summary_large_image">
<script type="application/ld+json">{ld}</script>
<link rel="stylesheet" href="/assets/chrome.css">
<link rel="stylesheet" href="assets/doc.css">
{extra_head}
</head>
<body>
{header}
<main class="doc">
{body}
</main>
{footer}
</body>
</html>
"""


def first_paragraph(text: str) -> str:
    for block in text.split("\n\n"):
        b = block.strip()
        if len(b) > 60 and not b.startswith(("#", "---", "|", "**Fuli")):
            plain = re.sub(r"[*_`]", "", b).replace("\n", " ")
            if len(plain) > 158:
                plain = plain[:158].rsplit(" ", 1)[0] + "…"
            return html.escape(plain)
    return ""


MATH_RE = re.compile(r"\$\$(.+?)\$\$|(?<![\\$])\$(?![\s$])([^$\n]+?)(?<![\s\\])\$(?!\d)", re.S)
CODE_RE = re.compile(r"(```.*?```|`[^`\n]+`)", re.S)


def render_math(items: list[dict]) -> list[str]:
    if not items:
        return []
    r = subprocess.run(["node", str(ROOT / "docs" / "tools" / "render.js")], input=json.dumps(items), text=True,
                       capture_output=True, cwd=ROOT / "docs" / "tools")
    if r.returncode != 0:
        raise SystemExit("KaTeX hatası (docs/tools'ta `npm install` yaptınız mı?):\n" + r.stderr)
    return json.loads(r.stdout)


def protect(text: str):
    """Kod bloklarını saklar; $…$ / $$…$$ ifadelerini yer tutucuyla değiştirir. (metin, formüller, kodlar)"""
    codes: list[str] = []

    def keep(m):
        codes.append(m.group(0))
        return f"@@CODE{len(codes) - 1}@@"

    text = CODE_RE.sub(keep, text)
    maths: list[dict] = []

    def take(m):
        if m.group(1) is not None:
            maths.append({"tex": m.group(1).strip(), "display": True})
        else:
            maths.append({"tex": m.group(2), "display": False})
        return f"@@MATH{len(maths) - 1}@@"

    text = MATH_RE.sub(take, text)
    for i, c in enumerate(codes):
        text = text.replace(f"@@CODE{i}@@", c)
    return text, maths


def restore(body: str, maths: list[dict], rendered: list[str]) -> str:
    for i, (m, h) in enumerate(zip(maths, rendered)):
        if m["display"]:
            body = body.replace(f"<p>@@MATH{i}@@</p>", f'<div class="math">{h}</div>').replace(f"@@MATH{i}@@", f'<div class="math">{h}</div>')
        else:
            body = body.replace(f"@@MATH{i}@@", h)
    return body


def charts_in(body: str) -> str:
    def sub(m):
        svg, cap = charts.REGISTRY[m.group(1)]()
        return f'<figure class="chart">{svg}<figcaption>{html.escape(cap)}</figcaption></figure>'
    return re.sub(r"<p>@@CHART:([a-z0-9-]+)@@</p>", sub, body)


def main() -> None:
    full: list[str] = []
    for src, dst, md_name, fallback, published in PAGES:
        text = (ROOT / "docs" / src).read_text(encoding="utf-8")
        m = re.match(r"#\s+(.+)", text)
        title = html.escape(m.group(1)) if m else fallback
        text_src = text
        text = re.sub(r"\{\{chart:([a-z0-9-]+)\}\}", r"@@CHART:\1@@", text)
        text, maths = protect(text)
        body = markdown.markdown(text, extensions=["tables", "fenced_code", "toc"])
        body = charts_in(restore(body, maths, render_math(maths)))
        extra_head = '<link rel="stylesheet" href="assets/katex/katex.min.css">' if maths else ""
        if not m:  # belgede # başlığı yoksa sayfaya h1 ver ve düz metin başlık satırını at
            body = f"<h1>{html.escape(fallback)}</h1>\n" + re.sub(r"^<p>[^<]{1,40}</p>\n", "", body, count=1)
        desc = first_paragraph(text_src)
        url = f"{SITE}/{dst}"
        ld = json.dumps({
            "@context": "https://schema.org", "@type": "TechArticle", "headline": re.sub(r"<[^>]+>", "", html.unescape(title)),
            "inLanguage": "tr", "datePublished": published, "dateModified": published, "url": url,
            "author": {"@type": "Person", "name": "Fuli"}, "publisher": {"@type": "Organization", "name": "fikrimdir", "url": SITE},
            "image": f"{SITE}/og.png",
        }, ensure_ascii=False)
        out = TEMPLATE.format(title=title, desc=desc, body=body, extra_head=extra_head, url=url, md_url=f"{SITE}/{md_name}", site=SITE, ld=ld, header=HEADER, footer=FOOTER)
        (ROOT / "frontend" / md_name).write_text(text_src, encoding="utf-8")
        (ROOT / "frontend" / dst).write_text(out, encoding="utf-8")
        print(f"{src} -> frontend/{dst}")
        full.append(f"\n\n<!-- {SITE}/{dst} -->\n\n{text_src}")
    (ROOT / "frontend" / "llms-full.txt").write_text(
        "# fikrimdir: tüm belgeler (ham metin)\n" + "".join(full), encoding="utf-8")
    print("-> frontend/llms-full.txt")


if __name__ == "__main__":
    main()
