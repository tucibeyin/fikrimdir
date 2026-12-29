"""Sunucu tarafında üretilen zincir özeti (/zincir): betik çalıştırmayan tarayıcılar, arama botları ve LLM'ler için.

HTML, `build_site.py`nin ürettiği `zincir.shell.html` kabuğuna (ortak üst/alt bilgi) gömülür; `Accept: text/markdown`
isteğine Markdown döner. Veri herkese açık ve zaten /api/v1'den okunabilir olandır, ek bir bilgi sızdırmaz."""

import html
import time
from datetime import UTC, datetime
from pathlib import Path as FsPath

from fastapi import APIRouter, Depends, Path, Request, Response

from app.api.deps import get_anchor_reader, get_chain_service
from app.api.ratelimit import read_limiter
from app.api.summary_i18n import NUMFMT, STR
from app.config import Settings, get_settings
from app.domain.models import Anchor
from app.services.anchor_service import AnchorReader
from app.services.chain_service import ChainService
from app.services.summary_service import ChainSummary, SummaryService

router = APIRouter()
PLACEHOLDER = "<!--sc:summary-->"
UNIT = 10**8


def _coin(v: int, lang: str = "tr") -> str:
    """Dile göre gösterim (tr: 47.500,00; en: 47,500.00; ru: 47 500,00)."""
    th, dec = NUMFMT[lang]
    return f"{v / UNIT:,.2f}".replace(",", "\x00").replace(".", dec).replace("\x00", th)


def _tarih(ts: int) -> str:
    return datetime.fromtimestamp(ts, UTC).strftime("%Y-%m-%d %H:%M UTC")


def _kisa(h: str) -> str:
    return f"{h[:12]}…{h[-6:]}"


def _base(lang: str) -> str:
    return "" if lang == "tr" else f"/{lang}"


def _durum(a: Anchor, t: dict[str, str]) -> str:
    return t["confirmed"] if a.status == "confirmed" else t["pending"]


def render_markdown(s: ChainSummary, lang: str = "tr") -> str:
    st, t, b = s.status, STR[lang], _base(lang)
    lines = [
        f"# {t['title']}", "",
        f"{t['updated']}: {_tarih(s.generated_at)}. {t['intro']}", "",
        f"- {t['height']}: **{st.height}**",
        f"- {t['tip']}: `{st.tip}`",
        f"- {t['ideas']}: **{st.fikirler}**",
        f"- {t['utxo']}: {st.utxos}",
        "- " + t["pool"].format(m=st.mempool, p=st.peers),
        f"- {t['reward']}: {_coin(st.subsidy, lang)} TELIF + {_coin(st.patent_subsidy, lang)} PATENT", "",
        f"## {t['blocks']}", "",
        f"| {t['h_height']} | {t['h_id']} | {t['h_time']} | {t['h_txs']} | {t['h_size']} |", "|---|---|---|---|---|",
    ]
    lines += [f"| {x.height} | `{x.id}` | {_tarih(x.time)} | {len(x.txs)} | {x.size} |" for x in s.blocks]
    lines += ["", f"## {t['anchors']}", ""]
    if s.anchors:
        lines += [f"| {t['h_block']} | {t['h_status']} | {t['h_btc']} |", "|---|---|---|"]
        lines += [f"| {a.height} | {_durum(a, t)} | {a.bitcoin_height or '-'} |" for a in s.anchors]
    else:
        lines.append(t["none"])
    site = "https://fikrimdir.com"
    foot = t["foot"].format(explorer=f"{site}{b}/explorer.html", llms=f"{site}{b}/llms.txt")
    lines += ["", foot, ""]
    return "\n".join(lines)


def render_html_body(s: ChainSummary, lang: str = "tr") -> str:
    st, e, t, b = s.status, html.escape, STR[lang], _base(lang)
    rows = "".join(
        f"<tr><td>{x.height}</td><td><code>{e(_kisa(x.id))}</code></td><td>{_tarih(x.time)}</td>"
        f"<td>{len(x.txs)}</td><td>{x.size}</td></tr>" for x in s.blocks)
    if s.anchors:
        arows = "".join(
            f"<tr><td>{a.height}</td><td>{_durum(a, t)}</td><td>{a.bitcoin_height or '-'}</td></tr>" for a in s.anchors)
        anchors = (
            f"<table><thead><tr><th>{t['h_block']}</th><th>{t['h_status']}</th><th>{t['h_btc']}</th></tr></thead>"
            f"<tbody>{arows}</tbody></table>")
    else:
        anchors = f"<p>{t['none']}</p>"
    return (
        f"<h1>{t['title']}</h1>"
        f"<p>{t['updated']}: <time datetime=\"{datetime.fromtimestamp(s.generated_at, UTC).isoformat()}\">"
        f"{_tarih(s.generated_at)}</time>. {t['intro']} "
        + t["intro_html"].format(explorer=f"{b}/explorer.html") + "</p>"
        "<ul>"
        f"<li>{t['height']}: <strong>{st.height}</strong></li>"
        f"<li>{t['tip']}: <code>{e(st.tip)}</code></li>"
        f"<li>{t['ideas']}: <strong>{st.fikirler}</strong></li>"
        f"<li>{t['utxo']}: {st.utxos}</li>"
        f"<li>{t['pool'].format(m=st.mempool, p=st.peers)}</li>"
        f"<li>{t['reward']}: {_coin(st.subsidy, lang)} TELIF + {_coin(st.patent_subsidy, lang)} PATENT</li></ul>"
        f"<h2>{t['blocks']}</h2>"
        f"<table><thead><tr><th>{t['h_height']}</th><th>{t['h_id']}</th><th>{t['h_time']}</th><th>{t['h_txs']}</th>"
        f"<th>{t['h_size']}</th></tr></thead>"
        f"<tbody>{rows}</tbody></table>"
        f"<h2>{t['anchors']}</h2>{anchors}"
    )


def _shell(path: str, lang: str = "tr") -> str:
    p = FsPath(path) if lang == "tr" else FsPath(path).parent / lang / FsPath(path).name
    try:
        return p.read_text(encoding="utf-8")
    except OSError:
        return (
            f'<!DOCTYPE html><html lang="{lang}"><head><meta charset="UTF-8"><title>fikrimdir</title></head>'
            f"<body><main>{PLACEHOLDER}</main></body></html>")


async def _serve(
    request: Request, lang: str, chain: ChainService, reader: AnchorReader, settings: Settings,
) -> Response:
    summary = await SummaryService(chain, reader).build(int(time.time()))
    headers = {"Cache-Control": "public, max-age=30", "Vary": "Accept", "X-Content-Type-Options": "nosniff"}
    if "text/markdown" in request.headers.get("accept", ""):
        return Response(render_markdown(summary, lang), media_type="text/markdown; charset=utf-8", headers=headers)
    page = _shell(settings.site_shell_path, lang).replace(PLACEHOLDER, render_html_body(summary, lang))
    return Response(page, media_type="text/html; charset=utf-8", headers=headers)


@router.get("/zincir", include_in_schema=False, dependencies=[Depends(read_limiter)])
async def chain_summary(
    request: Request,
    chain: ChainService = Depends(get_chain_service),
    reader: AnchorReader = Depends(get_anchor_reader),
    settings: Settings = Depends(get_settings),
) -> Response:
    return await _serve(request, "tr", chain, reader, settings)


@router.get("/{lang}/zincir", include_in_schema=False, dependencies=[Depends(read_limiter)])
async def chain_summary_lang(
    request: Request,
    lang: str = Path(pattern="^(en|de|ru|ar|zh)$"),
    chain: ChainService = Depends(get_chain_service),
    reader: AnchorReader = Depends(get_anchor_reader),
    settings: Settings = Depends(get_settings),
) -> Response:
    return await _serve(request, lang, chain, reader, settings)
