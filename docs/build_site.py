#!/usr/bin/env python3
"""docs/*.tr.md belgelerini frontend/ altında statik HTML sayfalarına çevirir.

Kullanım (repo kökünden):  python3 docs/build_site.py
Gereksinim: `pip install markdown`. Çıktı git'e girer; sunucuda derleme yapılmaz.
"""
import html
import pathlib
import re
import markdown

ROOT = pathlib.Path(__file__).resolve().parent.parent
PAGES = [
    ("whitepaper.tr.md", "whitepaper.html", "Whitepaper"),
    ("kurucu-fikir.tr.md", "kurucu-fikir.html", "Kurucu fikir"),
]

TEMPLATE = """<!DOCTYPE html>
<html lang="tr">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{title} — fikrimdir</title>
<meta name="description" content="{desc}">
<link rel="icon" type="image/svg+xml" href="favicon.svg">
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
        if b and not b.startswith(("#", "---", "|", "**Fully")):
            return html.escape(re.sub(r"[*_`]", "", b)[:200])
    return ""


def main() -> None:
    for src, dst, fallback in PAGES:
        text = (ROOT / "docs" / src).read_text(encoding="utf-8")
        m = re.match(r"#\s+(.+)", text)
        title = html.escape(m.group(1)) if m else fallback
        body = markdown.markdown(text, extensions=["tables", "fenced_code", "toc"])
        out = TEMPLATE.format(title=title, desc=first_paragraph(text), body=body)
        (ROOT / "frontend" / dst).write_text(out, encoding="utf-8")
        print(f"{src} -> frontend/{dst}")


if __name__ == "__main__":
    main()
