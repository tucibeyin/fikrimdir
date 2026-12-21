#!/usr/bin/env python3
"""docs/*.tr.md belgelerini frontend/ altında statik HTML sayfalarına çevirir.

Kullanım (repo kökünden):  python3 docs/build_site.py
Gereksinim: `pip install markdown`. Çıktı git'e girer; sunucuda derleme yapılmaz.
"""
import html
from html.parser import HTMLParser
import json
import pathlib
import re
import subprocess
import sys
import markdown

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent / "tools"))
import charts  # noqa: E402  (whitepaper grafikleri, elle üretilen SVG)
sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
import chrome  # noqa: E402  (tek üst/alt bilgi tanımı)

ROOT = pathlib.Path(__file__).resolve().parent.parent
SITE = "https://fikrimdir.com"
# (kaynak, çıktı html, ham markdown adı, yedek başlık, yayın tarihi)
PAGES = [
    ("whitepaper.tr.md", "whitepaper.html", "whitepaper.md", "Whitepaper", "2026-12-22"),
    ("whitepaper-telif.tr.md", "whitepaper-telif.html", "whitepaper-telif.md", "telif coin whitepaper", "2026-12-21"),
    ("whitepaper-patent.tr.md", "whitepaper-patent.html", "whitepaper-patent.md", "patent coin whitepaper", "2026-12-21"),
    ("kurucu-fikir.tr.md", "kurucu-fikir.html", "kurucu-fikir.md", "Kurucu fikir", "2026-12-19"),
    ("indir.tr.md", "indir.html", "indir.md", "Madencilik ve indirme", "2026-12-22"),
]


TEMPLATE = """<!DOCTYPE html>
<html lang="tr">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{title} — fikrimdir</title>
<meta name="description" content="{desc}">
<link rel="canonical" href="{url}">
<meta name="robots" content="index, follow, max-snippet:-1, max-image-preview:large">
<meta name="author" content="Fuli">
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
<article>
<p class="sc-tools"><a href="{md_path}" rel="alternate" type="text/markdown">Markdown</a><a href="/llms.txt">LLM özeti</a><button type="button" data-copy-md="{md_path}">Markdown'ı kopyala</button></p>
{body}
</article>
<script src="/assets/js/doc.js"></script>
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


THM_START = re.compile(r"^<p><strong>(Teorem|Tanım|Sonuç|Önerme|Lemma)\b")


class _Top(HTMLParser):
    """Üst düzey HTML öğelerinin (başlangıç, bitiş, etiket, ilk 40 karakter) aralıklarını verir."""

    def __init__(self, src: str):
        super().__init__(convert_charrefs=False)
        self.src, self.depth, self.spans, self._open = src, 0, [], None
        self._lines = [0]
        for ln in src.split("\n")[:-1]:
            self._lines.append(self._lines[-1] + len(ln) + 1)

    def _off(self) -> int:
        line, col = self.getpos()
        return self._lines[line - 1] + col

    def handle_starttag(self, tag, attrs):
        if self.depth == 0:
            self._open = (self._off(), tag)
        self.depth += 1

    def handle_startendtag(self, tag, attrs):
        if self.depth == 0:
            a = self._off()
            self.spans.append((a, a + len(self.get_starttag_text()), tag))

    def handle_endtag(self, tag):
        self.depth -= 1
        if self.depth == 0 and self._open:
            a, t = self._open
            self.spans.append((a, self._off() + len(f"</{tag}>"), t))
            self._open = None


def wrap_theorems(body: str) -> str:
    """Teorem/Tanım/Sonuç ifadelerini (ve ardından gelen formül/tablo/devam paragrafını) .thm kutusuna alır; ispat dışarıda kalır."""
    pr = _Top(body)
    pr.feed(body)
    pr.close()
    els = [(a, b, t, body[a:b]) for a, b, t in pr.spans]
    out, i, last = [], 0, 0
    while i < len(els):
        a, b, t, h = els[i]
        if t == "p" and THM_START.match(h):
            j, prev_math, plain_run = i + 1, False, 0
            while j < len(els):
                _, _, t2, h2 = els[j]
                if t2 == "div" and 'class="math"' in h2[:40]:
                    prev_math, plain_run = True, 0
                elif t2 == "table":
                    prev_math, plain_run = False, 0
                elif t2 == "p" and prev_math and not h2.startswith(("<p><em>", "<p><strong>")) and plain_run == 0:
                    prev_math, plain_run = False, 1
                else:
                    break
                j += 1
            out.append(body[last:a] + '<div class="thm">' + body[a:els[j - 1][1]] + "</div>")
            last = els[j - 1][1]
            i = j
        else:
            i += 1
    return "".join(out) + body[last:]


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
        body = wrap_theorems(charts_in(restore(body, maths, render_math(maths))))
        extra_head = '<link rel="stylesheet" href="assets/katex/katex.min.css">' if maths else ""
        if not m:  # belgede # başlığı yoksa sayfaya h1 ver ve düz metin başlık satırını at
            body = f"<h1>{html.escape(fallback)}</h1>\n" + re.sub(r"^<p>[^<]{1,40}</p>\n", "", body, count=1)
        desc = first_paragraph(text_src)
        url = f"{SITE}/{dst}"
        ld = json.dumps({
            "@context": "https://schema.org", "@type": "TechArticle", "headline": re.sub(r"<[^>]+>", "", html.unescape(title)),
            "inLanguage": "tr", "datePublished": published, "dateModified": published, "url": url,
            "author": {"@type": "Person", "name": "Fuli"}, "publisher": {"@type": "Organization", "name": "fikrimdir", "url": SITE},
            "image": f"{SITE}/og.png", "mainEntityOfPage": url,
            "isPartOf": {"@type": "WebSite", "name": "fikrimdir", "url": SITE},
            "associatedMedia": {"@type": "MediaObject", "contentUrl": f"{SITE}/{md_name}", "encodingFormat": "text/markdown"},
            "breadcrumb": {"@type": "BreadcrumbList", "itemListElement": [
                {"@type": "ListItem", "position": 1, "name": "fikrimdir", "item": SITE + "/"},
                {"@type": "ListItem", "position": 2, "name": re.sub(r"<[^>]+>", "", html.unescape(title)), "item": url}]},
        }, ensure_ascii=False)
        out = TEMPLATE.format(title=title, desc=desc, body=body, extra_head=extra_head, url=url, md_url=f"{SITE}/{md_name}", md_path=f"/{md_name}", site=SITE, ld=ld, header="<!--sc:header--><!--/sc:header-->", footer="<!--sc:footer--><!--/sc:footer-->")
        md_text = re.sub(r"\{\{chart:([a-z0-9-]+)\}\}", lambda m: f"> *{charts.REGISTRY[m.group(1)]()[1]}*", text_src)
        (ROOT / "frontend" / md_name).write_text(md_text, encoding="utf-8")
        (ROOT / "frontend" / dst).write_text(out, encoding="utf-8")
        print(f"{src} -> frontend/{dst}")
        full.append(f"\n\n<!-- {SITE}/{dst} -->\n\n{md_text}")
    (ROOT / "frontend" / "llms-full.txt").write_text(
        "# fikrimdir: tüm belgeler (ham metin)\n" + "".join(full), encoding="utf-8")
    print("-> frontend/llms-full.txt")

    llms = (ROOT / "frontend" / "llms.txt").read_text(encoding="utf-8")
    (ROOT / "frontend" / "index.md").write_text(llms, encoding="utf-8")  # ana sayfanın Markdown sürümü = llms.txt özeti
    (ROOT / "frontend" / "explorer.md").write_text(
        "# fikrimdir zincir gezgini\n\nEtkileşimli gezgin (https://fikrimdir.com/explorer.html) tarayıcıda betikle çalışır: "
        "bloklar, adresler, fikirler ve zincir sayaçları.\n\nBetiksiz, makinelerin okuyacağı canlı özet: "
        "https://fikrimdir.com/zincir (HTML) ve https://fikrimdir.com/zincir.md (Markdown): yükseklik, son 10 blok, "
        "fikir sayısı, Bitcoin çıpaları.\n\nBelgeler ve genel özet: https://fikrimdir.com/llms.txt\n", encoding="utf-8")
    shell = TEMPLATE.format(
        title="fikrimdir zinciri: canlı özet", desc="fikrimdir zincirinin canlı özeti: yükseklik, son bloklar, fikir sayısı ve Bitcoin çıpaları; betiksiz okunur.",
        body="<!--sc:summary-->", extra_head="", url=f"{SITE}/zincir", md_url=f"{SITE}/zincir.md", md_path="/zincir.md", site=SITE,
        ld=json.dumps({"@context": "https://schema.org", "@type": "WebPage", "name": "fikrimdir zinciri: canlı özet", "url": f"{SITE}/zincir",
                       "inLanguage": "tr", "isPartOf": {"@type": "WebSite", "name": "fikrimdir", "url": SITE}}, ensure_ascii=False),
        header="<!--sc:header--><!--/sc:header-->", footer="<!--sc:footer--><!--/sc:footer-->")
    (ROOT / "frontend" / "zincir.shell.html").write_text(shell, encoding="utf-8")
    print("-> frontend/zincir.shell.html (nginx sunmaz; /zincir backend'den)")
    print(f"üst/alt bilgi ve varlık sürümü: {chrome.apply_all()} sayfa güncellendi")


if __name__ == "__main__":
    main()
