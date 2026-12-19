"""Çıpa işi (yazma) ve okuma senaryoları."""

import logging
import time

from app.domain.errors import NotFoundError
from app.domain.models import Anchor
from app.services.anchor_ports import AnchorStore, Timestamper
from app.services.ports import ChainGateway

log = logging.getLogger("fikrimdir.anchor")


class AnchorReader:
    """API tarafı: yalnızca okur."""

    def __init__(self, store: AnchorStore) -> None:
        self._store = store

    def list(self) -> list[Anchor]:
        return sorted(self._store.list(), key=lambda a: a.height, reverse=True)

    def proof(self, height: int) -> bytes:
        data = self._store.proof(height)
        if data is None:
            raise NotFoundError("bu yükseklik için çıpa yok")
        return data


class AnchorJob:
    """Zamanlayıcıdan çalışan iş: yeni çıpaları damgalar, bekleyenleri yükseltir. Tekrar çalıştırmak güvenlidir."""

    def __init__(
        self, gateway: ChainGateway, stamper: Timestamper, store: AnchorStore, interval: int, depth: int
    ) -> None:
        self._gw, self._stamper, self._store = gateway, stamper, store
        self._interval, self._depth = interval, depth

    async def run_once(self, now: int | None = None) -> None:
        now = int(time.time()) if now is None else now
        tip = (await self._gw.status()).height
        last = tip - self._depth  # reorg'a karşı: yalnızca yeterince derin bloklar
        for height in range(self._interval, last + 1, self._interval):
            if self._store.get(height) is None:
                await self._stamp(height, now)
        for anchor in self._store.list():
            if anchor.status == "pending":
                await self._upgrade(anchor)

    async def _stamp(self, height: int, now: int) -> None:
        block = await self._gw.block(height)
        proof = await self._stamper.submit(bytes.fromhex(block.id))
        self._store.save(Anchor(height=height, block_id=block.id, status="pending", created_at=now), proof)
        log.info("çıpa damgalandı: yükseklik %d", height)

    async def _upgrade(self, anchor: Anchor) -> None:
        raw = self._store.proof(anchor.height)
        if raw is None:
            return
        up = await self._stamper.upgrade(raw)
        if up.bitcoin_height is not None:
            done = anchor.model_copy(update={"status": "confirmed", "bitcoin_height": up.bitcoin_height})
            self._store.save(done, up.raw)
            log.info("çıpa Bitcoin'de onaylandı: yükseklik %d -> btc %d", anchor.height, up.bitcoin_height)
        elif up.raw != raw:
            self._store.save(anchor, up.raw)
