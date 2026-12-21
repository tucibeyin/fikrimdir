"""Sunucu tarafında üretilen zincir özeti (/zincir): betik çalıştırmayan tarayıcılar, arama botları ve LLM'ler için.

HTML, `build_site.py`nin ürettiği `zincir.shell.html` kabuğuna (ortak üst/alt bilgi) gömülür; `Accept: text/markdown`
isteğine Markdown döner. Veri herkese açık ve zaten /api/v1'den okunabilir olandır, ek bir bilgi sızdırmaz."""

import html
import time
from datetime import UTC, datetime
from pathlib import Path

from fastapi import APIRouter, Depends, Request, Response

from app.api.deps import get_anchor_reader, get_chain_service
from app.api.ratelimit import read_limiter
from app.config import Settings, get_settings
from app.domain.models import Anchor
from app.services.anchor_service import AnchorReader
from app.services.chain_service import ChainService
from app.services.summary_service import ChainSummary, SummaryService

router = APIRouter()
PLACEHOLDER = "<!--sc:summary-->"
UNIT = 10**8


def _coin(v: int) -> str:
    """Türkçe gösterim: bin ayracı nokta, ondalık virgül (47.500,00)."""
    return f"{v / UNIT:,.2f}".replace(",", "x").replace(".", ",").replace("x", ".")


def _tarih(ts: int) -> str:
    return datetime.fromtimestamp(ts, UTC).strftime("%Y-%m-%d %H:%M UTC")


def _kisa(h: str) -> str:
    return f"{h[:12]}…{h[-6:]}"


def _durum(a: Anchor) -> str:
    return "onaylı" if a.status == "confirmed" else "bekliyor"


def render_markdown(s: ChainSummary) -> str:
    st = s.status
    lines = [
        "# fikrimdir zinciri: canlı özet", "",
        f"Güncelleme: {_tarih(s.generated_at)}. Ağ: fikir (mainnet). "
        "Coin: telif (TELIF), ikinci coin: patent (PATENT).", "",
        f"- Zincir yüksekliği: **{st.height}**",
        f"- Uç blok kimliği: `{st.tip}`",
        f"- Zincirdeki fikir sayısı: **{st.fikirler}**",
        f"- Harcanmamış çıktı (UTXO): {st.utxos}",
        f"- Bellek havuzu: {st.mempool} işlem; bağlı eş: {st.peers}",
        f"- Sonraki blok ödülü: {_coin(st.subsidy)} TELIF + {_coin(st.patent_subsidy)} PATENT", "",
        "## Son bloklar", "", "| Yükseklik | Blok kimliği | Zaman | İşlem | Boyut (bayt) |", "|---|---|---|---|---|",
    ]
    lines += [f"| {b.height} | `{b.id}` | {_tarih(b.time)} | {len(b.txs)} | {b.size} |" for b in s.blocks]
    lines += ["", "## Bitcoin çıpaları (OpenTimestamps)", ""]
    if s.anchors:
        lines += ["| Blok | Durum | Bitcoin yüksekliği |", "|---|---|---|"]
        lines += [f"| {a.height} | {_durum(a)} | {a.bitcoin_height or '-'} |" for a in s.anchors]
    else:
        lines.append("Henüz çıpa yok (ilk çıpa blok 36'da atılır).")
    lines += ["", "Gezgin: https://fikrimdir.com/explorer.html · Belgeler: https://fikrimdir.com/llms.txt", ""]
    return "\n".join(lines)


def render_html_body(s: ChainSummary) -> str:
    st, e = s.status, html.escape
    rows = "".join(
        f"<tr><td>{b.height}</td><td><code>{e(_kisa(b.id))}</code></td><td>{_tarih(b.time)}</td>"
        f"<td>{len(b.txs)}</td><td>{b.size}</td></tr>" for b in s.blocks)
    if s.anchors:
        arows = "".join(
            f"<tr><td>{a.height}</td><td>{_durum(a)}</td><td>{a.bitcoin_height or '-'}</td></tr>" for a in s.anchors)
        anchors = (
            "<table><thead><tr><th>Blok</th><th>Durum</th><th>Bitcoin yüksekliği</th></tr></thead>"
            f"<tbody>{arows}</tbody></table>")
    else:
        anchors = "<p>Henüz çıpa yok (ilk çıpa blok 36'da atılır).</p>"
    return (
        "<h1>fikrimdir zinciri: canlı özet</h1>"
        f"<p>Güncelleme: <time datetime=\"{datetime.fromtimestamp(s.generated_at, UTC).isoformat()}\">"
        f"{_tarih(s.generated_at)}</time>. "
        "Ağ: fikir (mainnet). Coin: telif (TELIF), ikinci coin: patent (PATENT). "
        "Bu sayfa betiksiz okunabilir özettir; etkileşimli sürüm <a href=\"/explorer.html\">zincir gezgini</a>dir.</p>"
        "<ul>"
        f"<li>Zincir yüksekliği: <strong>{st.height}</strong></li>"
        f"<li>Uç blok kimliği: <code>{e(st.tip)}</code></li>"
        f"<li>Zincirdeki fikir sayısı: <strong>{st.fikirler}</strong></li>"
        f"<li>Harcanmamış çıktı (UTXO): {st.utxos}</li>"
        f"<li>Bellek havuzu: {st.mempool} işlem; bağlı eş: {st.peers}</li>"
        f"<li>Sonraki blok ödülü: {_coin(st.subsidy)} TELIF + {_coin(st.patent_subsidy)} PATENT</li></ul>"
        "<h2>Son bloklar</h2>"
        "<table><thead><tr><th>Yükseklik</th><th>Blok kimliği</th><th>Zaman</th><th>İşlem</th>"
        "<th>Boyut (bayt)</th></tr></thead>"
        f"<tbody>{rows}</tbody></table>"
        f"<h2>Bitcoin çıpaları (OpenTimestamps)</h2>{anchors}"
    )


def _shell(path: str) -> str:
    try:
        return Path(path).read_text(encoding="utf-8")
    except OSError:
        return (
            '<!DOCTYPE html><html lang="tr"><head><meta charset="UTF-8"><title>fikrimdir zinciri</title></head>'
            f"<body><main>{PLACEHOLDER}</main></body></html>")


@router.get("/zincir", include_in_schema=False, dependencies=[Depends(read_limiter)])
async def chain_summary(
    request: Request,
    chain: ChainService = Depends(get_chain_service),
    reader: AnchorReader = Depends(get_anchor_reader),
    settings: Settings = Depends(get_settings),
) -> Response:
    summary = await SummaryService(chain, reader).build(int(time.time()))
    headers = {"Cache-Control": "public, max-age=30", "Vary": "Accept", "X-Content-Type-Options": "nosniff"}
    if "text/markdown" in request.headers.get("accept", ""):
        return Response(render_markdown(summary), media_type="text/markdown; charset=utf-8", headers=headers)
    page = _shell(settings.site_shell_path).replace(PLACEHOLDER, render_html_body(summary))
    return Response(page, media_type="text/html; charset=utf-8", headers=headers)
