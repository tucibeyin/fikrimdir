"""Çok dilli site altyapısı (derleme anında): sözlükler, adres kuralları, şablon motoru.

Kaynak dil Türkçedir (`docs/i18n/tr.json`); diğer dillerin anahtar kümesi birebir aynı olmak ZORUNDADIR (derleme hata verir).
Kısa metinler `docs/i18n/<dil>.json` (düz anahtar → değer; değerde HTML olabilir), uzun belgeler dil başına ayrı Markdown
(`docs/<ad>.<dil>.md`). Türkçe kökte (`/`), diğer diller `/<dil>/` altında yayınlanır. Eksik belge çevirisi için bağlantılar
önce İngilizceye, sonra Türkçeye düşer; o dilde sayfa üretilmez (hreflang yalnız var olanlara verilir).

Özel adlar: yalnız "fikrimdir", "telif" ve "patent" (ve TELIF/PATENT simgeleri) hiçbir dilde çevrilmez; programatik adlar da aynı kalır.
"""
from __future__ import annotations

import html
import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
DOCS_DIR = ROOT / "docs"
SITE = "https://fikrimdir.com"
LANGS = ["tr", "en", "de", "ru", "ar", "zh"]
DEFAULT = "tr"
NATIVE = {"tr": "Türkçe", "en": "English", "de": "Deutsch", "ru": "Русский", "ar": "العربية", "zh": "中文"}
RTL = {"ar"}
DOC_PAGES = ["whitepaper", "whitepaper-telif", "whitepaper-patent", "kurucu-fikir", "indir", "howto"]
APP_PAGES = ["index", "explorer", "wallet"]  # şablondan üretilen sayfalar (her dilde var)
ALL_PAGES = APP_PAGES + DOC_PAGES


def prefix(lang: str) -> str:
    return "" if lang == DEFAULT else "/" + lang


def direction(lang: str) -> str:
    return "rtl" if lang in RTL else "ltr"


def load(lang: str) -> dict[str, str]:
    return json.loads((DOCS_DIR / "i18n" / f"{lang}.json").read_text(encoding="utf-8"))


def load_all() -> dict[str, dict[str, str]]:
    """Tüm sözlükleri yükler ve Türkçeyle anahtar kümesi eşit mi diye denetler."""
    S = {lang: load(lang) for lang in LANGS if (DOCS_DIR / "i18n" / f"{lang}.json").exists()}
    ref = set(S[DEFAULT])
    for lang, d in S.items():
        miss, extra = ref - set(d), set(d) - ref
        if miss or extra:
            raise SystemExit(f"i18n/{lang}.json anahtarları tr.json ile uyuşmuyor. Eksik: {sorted(miss)[:12]} Fazla: {sorted(extra)[:12]}")
    return S


def doc_exists(lang: str, name: str) -> bool:
    return (DOCS_DIR / f"{name}.{lang}.md").exists()


def exists(lang: str, page: str) -> bool:
    return True if page in APP_PAGES else doc_exists(lang, page)


def path(lang: str, page: str) -> str:
    """Sayfanın o dildeki adresi (varlığına bakmaz)."""
    if page == "index":
        return (prefix(lang) or "") + "/"
    return f"{prefix(lang)}/{page}.html"


def resolve(lang: str, page: str) -> tuple[str, str]:
    """(gerçek dil, adres): sayfa o dilde yoksa İngilizceye, sonra Türkçeye düşer."""
    for cand in (lang, "en", DEFAULT):
        if exists(cand, page):
            return cand, path(cand, page)
    return DEFAULT, path(DEFAULT, page)


def urls_for(lang: str) -> dict[str, str]:
    u = {f"u.{p}": resolve(lang, p)[1] for p in ALL_PAGES}
    u["u.home"] = u["u.index"]
    return u


def alternates(page: str) -> list[tuple[str, str]]:
    """Sayfanın var olan dil karşılıkları: [(dil, mutlak adres)]."""
    return [(L, SITE + path(L, page)) for L in LANGS if exists(L, page)]


def hreflang_block(page: str) -> str:
    alts = alternates(page)
    out = [f'    <link rel="alternate" hreflang="{L}" href="{u}">' for L, u in alts]
    if exists(DEFAULT, page):
        out.append(f'    <link rel="alternate" hreflang="x-default" href="{SITE + path(DEFAULT, page)}">')
    return "\n".join(out)


def og_locales(lang: str, page: str, S: dict) -> str:
    out = [f'    <meta property="og:locale" content="{S[lang]["_meta.og"]}">']
    out += [f'    <meta property="og:locale:alternate" content="{S[L]["_meta.og"]}">' for L, _ in alternates(page) if L != lang and L in S]
    return "\n".join(out)


def js_json(strings: dict[str, str]) -> str:
    """Betiklerin kullandığı `js.*` metinleri: çalıştırılmayan JSON bloğu (CSP `script-src 'self'` ile uyumlu)."""
    sub = {k[3:]: v for k, v in strings.items() if k.startswith("js.")}
    blob = json.dumps(sub, ensure_ascii=False).replace("<", "\\u003c")
    return f'<script type="application/json" id="i18n">{blob}</script>'


_KEY = re.compile(r"\{\{([A-Za-z0-9_.\-]+)\}\}")


def render(tmpl: str, ctx: dict[str, str], where: str = "") -> str:
    """{{anahtar}} yer tutucularını (değerlerin içindekiler dahil) doldurur; bilinmeyen anahtar hatadır."""
    for _ in range(6):
        miss: list[str] = []

        def sub(m: re.Match) -> str:
            k = m.group(1)
            if k in ctx:
                return ctx[k]
            miss.append(k)
            return m.group(0)

        new = _KEY.sub(sub, tmpl)
        if miss:
            raise SystemExit(f"{where}: sözlükte olmayan anahtarlar: {sorted(set(miss))}")
        if new == tmpl:
            return new
        tmpl = new
    return tmpl


def strip_tags(s: str) -> str:
    return html.unescape(re.sub(r"<[^>]+>", "", s)).strip()


# --- formüller: çeviri dosyaları formülü Türkçe belgedeki gibi yazar; \text{…} etiketleri ve ondalık ayraç derlemede yerelleşir ---
MATH_TOKENS = {
    "tuz": "salt", "metin": "text", "kuyruk": "tail", "Ödül": "Reward", "Uygula": "Apply", "hedef": "target", "buluş": "invention",
    "ücret": "fee", "sıra": "order", "sn": "s", "işlem\\_kimliği": "tx\\_id", "şimdi": "now", "çıktı": "output", "yakala": "catch",
    "tane": "units", "sahip": "owner", "milyar": "bn", "girdi": "input", "genesis hedefini aşamaz": "cannot exceed the genesis target",
    "blok": "block", "başlık": "header", "Kilit": "Lock", "çıktı noktası": "output point", "yıl": "yr", "yakılan": "burned",
    "taahhüt": "commitment", "sn (4 saat)": "s (4 h)", "sayaç": "counter", "sarılı anahtar": "wrapped key",
    "sahibin gizli X25519 anahtarı": "owner's secret X25519 key", "mod": "mode", "kilit": "lock", "kayıt": "record", "işlem": "tx",
    "ise": "if", "çıktı\\_sırası": "output\\_index", "girdi\\_sırası": "input\\_index", "etiket": "tag", "değer": "value",
    "deneme/sn": "tries/s", "buluş/gün": "inventions/day", "buluş/blok": "inventions/block",
    "blok başına sıfır-kâr koşulu": "per-block zero-profit condition", "bekleme": "wait", "bayt": "B", "ağ": "net",
    "açıklandı": "revealed", "aralık": "interval", "Çöz": "Open", "Avantaj": "Advantage", "Gama": "Gamma",
}
_MT = re.compile(r"\\(text|mathrm)\{([^{}]*)\}")


def localize_math(tex: str, lang: str) -> str:
    """Türkçe formül etiketlerini İngilizce simgelere çevirir (KaTeX yazı tipi her dili desteklemez); en/ar için ondalık nokta."""
    if lang == DEFAULT:
        return tex
    tex = _MT.sub(lambda m: "\\" + m.group(1) + "{" + MATH_TOKENS.get(m.group(2), m.group(2)) + "}", tex)
    if lang in ("en", "ar", "zh"):
        tex = tex.replace("{,}", ".")
    return tex
