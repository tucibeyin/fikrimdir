"""Kullanım senaryoları. Girdi doğrulaması burada, taşıma ayrıntısı (HTTP, JSON) gateway'dedir."""

from app.domain.errors import InvalidInputError, NotFoundError
from app.domain.models import (
    ADDRESS,
    HEX32,
    Address,
    Block,
    ChainStatus,
    Fikir,
    FikirContent,
    FikirPayload,
    Mempool,
    TxAccepted,
)
from app.services.ports import ChainGateway

MAX_RECENT_BLOCKS = 20


class ChainService:
    def __init__(self, gateway: ChainGateway, max_tx_bytes: int) -> None:
        self._gw = gateway
        self._max_tx = max_tx_bytes

    async def status(self) -> ChainStatus:
        return await self._gw.status()

    async def address(self, address: str) -> Address:
        if not ADDRESS.match(address):
            raise InvalidInputError("geçersiz adres")
        return await self._gw.address(address)

    async def block(self, height: int) -> Block:
        if height < 0:
            raise InvalidInputError("geçersiz yükseklik")
        return await self._gw.block(height)

    async def recent_blocks(self, limit: int) -> list[Block]:
        """En yeni `limit` blok (yeniden eskiye). Üst sınır `MAX_RECENT_BLOCKS`."""
        limit = max(1, min(limit, MAX_RECENT_BLOCKS))
        top = (await self._gw.status()).height
        blocks: list[Block] = []
        for h in range(top, max(top - limit, -1), -1):
            try:
                blocks.append(await self._gw.block(h))
            except NotFoundError:  # tam bu sırada uç yeniden düzenlendi (reorg): kısalan uçtaki blok atlanır
                continue
        return blocks

    async def fikir(self, fikir_id: str) -> Fikir:
        return await self._gw.fikir(self._fikir_id(fikir_id))

    async def fikir_content(self, fikir_id: str) -> FikirContent:
        p = await self._gw.fikir_payload(self._fikir_id(fikir_id))
        return FikirContent(
            mode=p.mode, revealed=p.revealed, wrapped_key=p.wrapped_key, content_hash=p.content_hash,
            note=p.note.hex(), content=p.content.hex(), has_image=p.image_bytes > 0, image_bytes=p.image_bytes,
            has_audio=p.audio_bytes > 0, audio_bytes=p.audio_bytes, refs=p.refs,
        )

    async def fikir_payload(self, fikir_id: str) -> FikirPayload:
        return await self._gw.fikir_payload(self._fikir_id(fikir_id))

    async def media(self, fikir_id: str, kind: str) -> bytes:
        return await self._gw.media(self._fikir_id(fikir_id), kind)

    async def submit_tx(self, raw: bytes) -> TxAccepted:
        if not raw or len(raw) > self._max_tx:
            raise InvalidInputError("işlem boş veya izin verilen boyutu aşıyor")
        return await self._gw.submit_tx(raw)

    async def mempool(self) -> Mempool:
        return await self._gw.mempool()

    @staticmethod
    def _fikir_id(value: str) -> str:
        if not HEX32.match(value):
            raise InvalidInputError("geçersiz fikir kimliği (64 hex)")
        return value
