#!/usr/bin/env python3
"""docs/*.tr.md belgelerini frontend/ altında statik HTML sayfalarına çevirir.

Kullanım (repo kökünden):  python3 docs/build_site.py
Gereksinim: `pip install markdown`. Çıktı git'e girer; sunucuda derleme yapılmaz.
"""
import html
import json
import pathlib
import re
import markdown

ROOT = pathlib.Path(__file__).resolve().parent.parent
SITE = "https://fikrimdir.com"
# (kaynak, çıktı html, ham markdown adı, yedek başlık, yayın tarihi)
PAGES = [
    ("whitepaper.tr.md", "whitepaper.html", "whitepaper.md", "Whitepaper", "2026-12-19"),
    ("kurucu-fikir.tr.md", "kurucu-fikir.html", "kurucu-fikir.md", "Kurucu fikir", "2026-12-19"),
]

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
<link rel="stylesheet" href="assets/doc.css">
</head>
<body>
<header class="top"><a href="/">fikrim<b>dir</b></a>
<nav><a href="whitepaper.html">Whitepaper</a><a href="kurucu-fikir.html">Kurucu fikir</a><a href="explorer.html">Gezgin</a><a href="wallet.html">Cüzdan</a></nav></header>
<main class="doc">
{body}
</main>
<footer class="foot">&copy; 2026 fikrimdir</footer>
</body>
</html>
"""


def first_paragraph(text: str) -> str:
    for block in text.split("\n\n"):
        b = block.strip()
        if len(b) > 60 and not b.startswith(("#", "---", "|", "**Fully")):
            plain = re.sub(r"[*_`]", "", b).replace("\n", " ")
            if len(plain) > 158:
                plain = plain[:158].rsplit(" ", 1)[0] + "…"
            return html.escape(plain)
    return ""


def main() -> None:
    for src, dst, md_name, fallback, published in PAGES:
        text = (ROOT / "docs" / src).read_text(encoding="utf-8")
        m = re.match(r"#\s+(.+)", text)
        title = html.escape(m.group(1)) if m else fallback
        body = markdown.markdown(text, extensions=["tables", "fenced_code", "toc"])
        if not m:  # belgede # başlığı yoksa sayfaya h1 ver ve düz metin başlık satırını at
            body = f"<h1>{html.escape(fallback)}</h1>\n" + re.sub(r"^<p>[^<]{1,40}</p>\n", "", body, count=1)
        desc = first_paragraph(text)
        url = f"{SITE}/{dst}"
        ld = json.dumps({
            "@context": "https://schema.org", "@type": "TechArticle", "headline": re.sub(r"<[^>]+>", "", html.unescape(title)),
            "inLanguage": "tr", "datePublished": published, "dateModified": published, "url": url,
            "author": {"@type": "Person", "name": "Fully"}, "publisher": {"@type": "Organization", "name": "fikrimdir", "url": SITE},
            "image": f"{SITE}/og.png",
        }, ensure_ascii=False)
        out = TEMPLATE.format(title=title, desc=desc, body=body, url=url, md_url=f"{SITE}/{md_name}", site=SITE, ld=ld)
        (ROOT / "frontend" / md_name).write_text(text, encoding="utf-8")
        (ROOT / "frontend" / dst).write_text(out, encoding="utf-8")
        print(f"{src} -> frontend/{dst}")


if __name__ == "__main__":
    main()
