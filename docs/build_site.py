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
import markdown.extensions.toc

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent / "tools"))
import charts  # noqa: E402  (whitepaper grafikleri, elle üretilen SVG)
sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
import chrome  # noqa: E402  (tek üst/alt bilgi tanımı)
import i18n  # noqa: E402  (çok dilli altyapı)

ROOT = pathlib.Path(__file__).resolve().parent.parent
SITE = i18n.SITE
# belge adı -> yayın tarihi
PUB = {"whitepaper": "2026-12-22", "whitepaper-telif": "2026-12-21", "whitepaper-patent": "2026-12-21",
       "kurucu-fikir": "2026-12-19", "indir": "2026-12-22", "howto": "2026-12-22"}
SITEMAP = {  # sayfa -> (son değişiklik, sıklık, öncelik)
    "index": ("2026-12-22", "weekly", "1.0"), "explorer": ("2026-12-20", "hourly", "0.6"), "zincir": ("2026-12-22", "hourly", "0.6"),
    "whitepaper": ("2026-12-22", "monthly", "0.7"), "whitepaper-telif": ("2026-12-21", "monthly", "0.7"),
    "whitepaper-patent": ("2026-12-21", "monthly", "0.7"), "indir": ("2026-12-22", "monthly", "0.8"), "howto": ("2026-12-22", "monthly", "0.8"),
    "kurucu-fikir": ("2026-12-20", "monthly", "0.7"),
}


TEMPLATE = """<!DOCTYPE html>
<html lang="{lang}" dir="{dir}">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{title} — fikrimdir</title>
<meta name="description" content="{desc}">
<link rel="canonical" href="{url}">
{hreflang}
<meta name="robots" content="index, follow, max-snippet:-1, max-image-preview:large">
<meta name="author" content="Fuli">
<link rel="alternate" type="text/markdown" href="{md_url}">
<link rel="icon" type="image/svg+xml" href="/favicon.svg">
<meta property="og:type" content="article">
<meta property="og:site_name" content="fikrimdir">
<meta property="og:title" content="{title}">
<meta property="og:description" content="{desc}">
<meta property="og:url" content="{url}">
{og_locales}
<meta property="og:image" content="{site}/og.png">
<meta name="twitter:card" content="summary_large_image">
<script type="application/ld+json">{ld}</script>
<link rel="stylesheet" href="/assets/chrome.css">
<link rel="stylesheet" href="/assets/doc.css">
{extra_head}
</head>
<body>
{header}
<main class="doc">
<article>
<p class="sc-tools"><a href="{md_path}" rel="alternate" type="text/markdown">{t_md}</a><a href="{base}/llms.txt">{t_llm}</a><button type="button" data-copy-md="{md_path}">{t_copy}</button></p>
{notice}
{body}
</article>
{i18n_json}
<script src="/assets/js/doc.js"></script>
<script src="/assets/js/lang.js"></script>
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


def protect(text: str, lang: str = "tr"):
    """Kod bloklarını saklar; $…$ / $$…$$ ifadelerini yer tutucuyla değiştirir. (metin, formüller, kodlar)"""
    codes: list[str] = []

    def keep(m):
        codes.append(m.group(0))
        return f"@@CODE{len(codes) - 1}@@"

    text = CODE_RE.sub(keep, text)
    maths: list[dict] = []

    def take(m):
        if m.group(1) is not None:
            maths.append({"tex": i18n.localize_math(m.group(1).strip(), lang), "display": True})
        else:
            maths.append({"tex": i18n.localize_math(m.group(2), lang), "display": False})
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


THM_START = re.compile(r"^<p><strong>(?:(?:Teorem|Tanım|Sonuç|Önerme|Lemma|Theorem|Definition|Corollary|Proposition|Satz|Definition|Korollar|Folgerung|Lemma|Теорема|Определение|Следствие|Утверждение|Лемма|مبرهنة|تعريف|نتيجة|قضية|لمّة)\b|定理|定义|推论|命题|引理)")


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




def ctx_for(lang: str, page: str, S: dict) -> dict:
    ctx = dict(S[lang])
    ctx.update(i18n.urls_for(lang))
    ctx.update({"lang": lang, "dir": i18n.direction(lang), "base": i18n.prefix(lang), "site": SITE,
                "canonical": SITE + i18n.path(lang, page), "hreflang": i18n.hreflang_block(page),
                "og_locales": i18n.og_locales(lang, page, S), "i18n_json": i18n.js_json(S[lang])})
    return ctx


def relink(body: str, lang: str) -> str:
    """Belge içi sayfa bağlantılarını o dildeki (yoksa yedek dildeki) adrese çevirir."""
    return re.sub(r'href="/?(whitepaper-telif|whitepaper-patent|whitepaper|kurucu-fikir|indir|howto)\.html(#[^"]*)?"',
                  lambda m: f'href="{i18n.resolve(lang, m.group(1))[1]}{m.group(2) or ""}"', body)


def out_dir(lang: str) -> pathlib.Path:
    d = ROOT / "frontend" / (lang if lang != i18n.DEFAULT else "")
    d.mkdir(parents=True, exist_ok=True)
    return d


def build_doc(lang: str, name: str, S: dict) -> str:
    T = S[lang]
    text = (ROOT / "docs" / f"{name}.{lang}.md").read_text(encoding="utf-8")
    m = re.match(r"#\s+(.+)", text)
    title = html.escape(m.group(1)) if m else html.escape(T["nav.founder"])  # başlıksız belge: yalnız kurucu fikir
    text_src = text
    charts.set_lang(lang)
    text = re.sub(r"\{\{chart:([a-z0-9-]+)\}\}", r"@@CHART:\1@@", text)
    text, maths = protect(text, lang)
    cfg = {} if lang == i18n.DEFAULT else {"toc": {"slugify": markdown.extensions.toc.slugify_unicode}}
    body = markdown.markdown(text, extensions=["tables", "fenced_code", "toc"], extension_configs=cfg)
    body = relink(wrap_theorems(charts_in(restore(body, maths, render_math(maths)))), lang)
    if not m:  # belgede # başlığı yoksa sayfaya h1 ver ve düz metin başlık satırını at
        body = f"<h1>{title}</h1>\n" + re.sub(r"^<p>[^<]{1,40}</p>\n", "", body, count=1)
    extra_head = '<link rel="stylesheet" href="/assets/katex/katex.min.css">' if maths else ""
    desc = first_paragraph(text_src)
    url = SITE + i18n.path(lang, name)
    md_name = f"{name}.md"
    md_url = f"{SITE}{i18n.prefix(lang)}/{md_name}"
    plain_title = re.sub(r"<[^>]+>", "", html.unescape(title))
    ld = json.dumps({
        "@context": "https://schema.org", "@type": "TechArticle", "headline": plain_title,
        "inLanguage": lang, "datePublished": PUB[name], "dateModified": PUB[name], "url": url,
        "author": {"@type": "Person", "name": "Fuli"}, "publisher": {"@type": "Organization", "name": "fikrimdir", "url": SITE},
        "image": f"{SITE}/og.png", "mainEntityOfPage": url,
        "isPartOf": {"@type": "WebSite", "name": "fikrimdir", "url": SITE},
        "associatedMedia": {"@type": "MediaObject", "contentUrl": md_url, "encodingFormat": "text/markdown"},
        "breadcrumb": {"@type": "BreadcrumbList", "itemListElement": [
            {"@type": "ListItem", "position": 1, "name": "fikrimdir", "item": SITE + i18n.path(lang, "index")},
            {"@type": "ListItem", "position": 2, "name": plain_title, "item": url}]},
    }, ensure_ascii=False)
    notice = ""
    if lang != i18n.DEFAULT:
        notice = f'<p class="doc-notice">{T["doc.notice"]} <a href="{i18n.path(i18n.DEFAULT, name)}" hreflang="tr" lang="tr">{T["doc.notice_link"]}</a></p>'
    out = TEMPLATE.format(
        lang=lang, dir=i18n.direction(lang), title=title, desc=desc, body=body, extra_head=extra_head, url=url, md_url=md_url,
        md_path=f"{i18n.prefix(lang)}/{md_name}", base=i18n.prefix(lang), site=SITE, ld=ld, notice=notice,
        hreflang=i18n.hreflang_block(name), og_locales=i18n.og_locales(lang, name, S), i18n_json=i18n.js_json(T),
        t_md=T["doc.md"], t_llm=T["doc.llm"], t_copy=T["doc.copy"],
        header="<!--sc:header--><!--/sc:header-->", footer="<!--sc:footer--><!--/sc:footer-->")
    d = out_dir(lang)
    md_text = re.sub(r"\{\{chart:([a-z0-9-]+)\}\}", lambda mm: f"> *{charts.REGISTRY[mm.group(1)]()[1]}*", text_src)
    (d / md_name).write_text(md_text, encoding="utf-8")
    (d / f"{name}.html").write_text(out, encoding="utf-8")
    print(f"{name}.{lang}.md -> {d.relative_to(ROOT)}/{name}.html")
    return f"\n\n<!-- {url} -->\n\n{md_text}"


def app_page(lang: str, page: str, S: dict) -> None:
    ctx = ctx_for(lang, page, S)
    T = S[lang]
    if page == "index":
        faq = [{"@type": "Question", "name": i18n.strip_tags(i18n.render(T[f"idx.faq.{i}.q"], ctx)),
                "acceptedAnswer": {"@type": "Answer", "text": i18n.strip_tags(i18n.render(T[f"idx.faq.{i}.a"], ctx))}} for i in range(1, 6)]
        ctx["ld_faq"] = json.dumps({"@context": "https://schema.org", "@type": "FAQPage", "mainEntity": faq}, ensure_ascii=False)
        ctx["ld_site"] = json.dumps({
            "@context": "https://schema.org", "@type": "WebSite", "name": "fikrimdir", "url": SITE + i18n.path(lang, "index"),
            "inLanguage": lang, "description": T["idx.site_desc"],
            "publisher": {"@type": "Organization", "name": "fikrimdir", "url": SITE + "/", "logo": SITE + "/favicon.svg",
                          "email": "iletisim@fikrimdir.com", "founder": {"@type": "Person", "name": "Fuli"},
                          "contactPoint": {"@type": "ContactPoint", "contactType": "customer support", "email": "iletisim@fikrimdir.com",
                                           "availableLanguage": [L for L in S]}}}, ensure_ascii=False)
    tmpl = (ROOT / "docs" / "pages" / f"{page}.tmpl.html").read_text(encoding="utf-8")
    out = i18n.render(tmpl, ctx, f"{page}.{lang}")
    (out_dir(lang) / f"{page}.html").write_text(out, encoding="utf-8")
    print(f"pages/{page}.tmpl.html [{lang}] -> {page}.html")


def page_404(S: dict) -> None:
    ctx = ctx_for(i18n.DEFAULT, "index", S)
    rows = []
    for L in S:
        if L == i18n.DEFAULT:
            continue
        c = dict(S[L]); c.update(i18n.urls_for(L)); c["base"] = i18n.prefix(L)
        rows.append(f'<p lang="{L}" dir="{i18n.direction(L)}"><strong>{S[L]["e404.title"]}.</strong> {i18n.render(S[L]["e404.p"], c)}</p>')
    ctx["e404_all"] = "".join(rows)
    ctx["hreflang"] = ""
    tmpl = (ROOT / "docs" / "pages" / "404.tmpl.html").read_text(encoding="utf-8")
    (ROOT / "frontend" / "404.html").write_text(i18n.render(tmpl, ctx, "404"), encoding="utf-8")


def sitemap(S: dict) -> None:
    ent = []
    pages = ["index", "explorer", "zincir", "whitepaper", "whitepaper-telif", "whitepaper-patent", "indir", "howto", "kurucu-fikir"]
    for page in pages:
        langs = [L for L in S if page in ("zincir",) or i18n.exists(L, page)]
        alts = "".join(f'\n    <xhtml:link rel="alternate" hreflang="{L}" href="{SITE}{i18n.prefix(L)}/zincir"/>' if page == "zincir" else
                       f'\n    <xhtml:link rel="alternate" hreflang="{L}" href="{SITE}{i18n.path(L, page)}"/>' for L in langs)
        alts += f'\n    <xhtml:link rel="alternate" hreflang="x-default" href="{SITE}{"/zincir" if page == "zincir" else i18n.path(i18n.DEFAULT, page)}"/>'
        lastmod, freq, prio = SITEMAP[page]
        for L in langs:
            loc = f"{SITE}{i18n.prefix(L)}/zincir" if page == "zincir" else SITE + i18n.path(L, page)
            ent.append(f"  <url>\n    <loc>{loc}</loc>\n    <lastmod>{lastmod}</lastmod>\n    <changefreq>{freq}</changefreq>\n"
                       f"    <priority>{prio}</priority>{alts}\n  </url>")
    for f, d in (("llms.txt", "2026-12-22"), ("llms-full.txt", "2026-12-22")):
        ent.append(f"  <url>\n    <loc>{SITE}/{f}</loc>\n    <lastmod>{d}</lastmod>\n    <priority>0.3</priority>\n  </url>")
    (ROOT / "frontend" / "sitemap.xml").write_text(
        '<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" '
        'xmlns:xhtml="http://www.w3.org/1999/xhtml">\n' + "\n".join(ent) + "\n</urlset>\n", encoding="utf-8")
    print("-> frontend/sitemap.xml")


def main() -> None:
    S = i18n.load_all()
    page_404(S)
    for lang in S:
        T = S[lang]
        full: list[str] = []
        for name in i18n.DOC_PAGES:
            if i18n.doc_exists(lang, name):
                full.append(build_doc(lang, name, S))
        for page in i18n.APP_PAGES:
            app_page(lang, page, S)
        d = out_dir(lang)
        (d / "llms-full.txt").write_text("# " + T["llms.full_title"] + "\n" + "".join(full), encoding="utf-8")
        llms = ROOT / "docs" / "llms" / f"{lang}.txt"
        if llms.exists():
            lt = i18n.render(llms.read_text(encoding="utf-8"), ctx_for(lang, "index", S), f"llms.{lang}")
            (d / "llms.txt").write_text(lt, encoding="utf-8")
            (d / "index.md").write_text(lt, encoding="utf-8")  # ana sayfanın Markdown sürümü = llms.txt özeti
        else:
            print(f"UYARI: docs/llms/{lang}.txt yok")
        (d / "explorer.md").write_text(T["exp.md"].replace("{site}", SITE).replace("{base}", i18n.prefix(lang)), encoding="utf-8")
        z = TEMPLATE.format(
            lang=lang, dir=i18n.direction(lang), title=T["zn.title"], desc=T["zn.desc"], body="<!--sc:summary-->", extra_head="",
            url=f"{SITE}{i18n.prefix(lang)}/zincir", md_url=f"{SITE}{i18n.prefix(lang)}/zincir.md", md_path=f"{i18n.prefix(lang)}/zincir.md",
            base=i18n.prefix(lang), site=SITE, notice="", hreflang="", og_locales=f'<meta property="og:locale" content="{T["_meta.og"]}">',
            i18n_json=i18n.js_json(T), t_md=T["doc.md"], t_llm=T["doc.llm"], t_copy=T["doc.copy"],
            ld=json.dumps({"@context": "https://schema.org", "@type": "WebPage", "name": T["zn.title"], "url": f"{SITE}{i18n.prefix(lang)}/zincir",
                           "inLanguage": lang, "isPartOf": {"@type": "WebSite", "name": "fikrimdir", "url": SITE}}, ensure_ascii=False),
            header="<!--sc:header--><!--/sc:header-->", footer="<!--sc:footer--><!--/sc:footer-->")
        (d / "zincir.shell.html").write_text(z, encoding="utf-8")
    sitemap(S)
    print(f"üst/alt bilgi ve varlık sürümü: {chrome.apply_all(S)} sayfa güncellendi")


if __name__ == "__main__":
    main()
