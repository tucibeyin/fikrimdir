"""Kanıt paketi kurar: düğümden zincir kanıtı (Merkle yolu + başlıklar) ve çıpa deposundan OpenTimestamps kaydı.
Doğrulama istemcidedir (`fkm verify-proof`, tarayıcı cüzdanı); sunucu yalnızca derler ve tutarlılığı denetler."""

import base64
import hashlib
import json

from app.domain.errors import ChainUnavailableError, InvalidInputError, NotFoundError
from app.domain.models import HEX32, Anchor, ProofAnchor, ProofBundle
from app.services.anchor_service import AnchorReader
from app.services.ports import ChainGateway, RpcRelay

MAX_SPAN = 144  # chain.MaxProofSpan


class ProofService:
    def __init__(self, gateway: ChainGateway, relay: RpcRelay, anchors: AnchorReader) -> None:
        self._gw, self._relay, self._anchors = gateway, relay, anchors

    def _pick_anchor(self, height: int) -> Anchor | None:
        """İşlem bloğundan sonraki çıpa (aralık sınırı içinde): önce Bitcoin'de onaylı olandan en yakını;
        onaylı yoksa bekleyenlerden en yakını (OTS takvimi gecikirse eski bekleyen çıpa yeni onaylının önüne geçmez)."""
        near = [a for a in self._anchors.list() if height <= a.height <= height + MAX_SPAN]
        return min(near, key=lambda a: (a.status != "confirmed", a.height), default=None)

    async def bundle(self, fikir_id: str, height: int | None = None) -> ProofBundle:
        if not HEX32.match(fikir_id):
            raise InvalidInputError("geçersiz fikir kimliği")
        if height is None:
            height = (await self._gw.fikir(fikir_id)).output.fikir.content_height  # güncel sürümün bloğu
        if height < 0:
            raise InvalidInputError("geçersiz yükseklik")
        anchor = self._pick_anchor(height)
        to = anchor.height if anchor else height
        status, body = await self._relay.relay("GET", f"/proof/{fikir_id}?height={height}&to={to}")
        if status == 404:
            raise NotFoundError(_error(body))
        if status != 200:
            raise ChainUnavailableError("zincir düğümü kanıt üretemedi")
        chain = json.loads(body)
        if anchor is None:
            return ProofBundle(chain=chain)
        last = bytes.fromhex(chain["headers"][-1])
        if hashlib.sha256(last).hexdigest() != anchor.block_id:
            raise ChainUnavailableError("çıpa zincirle uyuşmuyor")  # yeniden düzenleme veya bozuk kayıt: paket verilmez
        ots = base64.b64encode(self._anchors.proof(anchor.height)).decode()
        return ProofBundle(chain=chain, anchor=ProofAnchor(
            height=anchor.height, block_id=anchor.block_id, status=anchor.status,
            bitcoin_height=anchor.bitcoin_height, ots=ots))


def _error(body: bytes) -> str:
    try:
        return str(json.loads(body).get("error", "kanıt yok"))
    except ValueError:
        return "kanıt yok"
