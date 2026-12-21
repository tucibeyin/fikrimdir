"""Çıpa işi (yazma) ve okuma senaryoları."""

import asyncio
import logging
import time

from app.domain.errors import NotFoundError
from app.domain.models import Anchor
from app.services.anchor_ports import AnchorStore, CheckpointSink, Timestamper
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
        self,
        gateway: ChainGateway,
        stamper: Timestamper,
        store: AnchorStore,
        interval: int,
        depth: int,
        checkpoints: CheckpointSink | None = None,
        checkpoint_depth: int = 100,
    ) -> None:
        self._gw, self._stamper, self._store = gateway, stamper, store
        self._interval, self._depth = interval, depth
        self._ckpts, self._ckpt_depth = checkpoints, checkpoint_depth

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
        if self._ckpts is not None:
            await self._write_checkpoints(tip, self._ckpts)

    async def _write_checkpoints(self, tip: int, sink: CheckpointSink) -> None:
        """Bitcoin'de ONAYLANMIŞ çıpaları fkmd kontrol noktası dosyası olarak yazar (`fkmd -checkpoints`).

        Güvenlik: çıpa damgalandıktan sonra o blok reorg ile değişmiş olabilir; bu yüzden yalnız (a) Bitcoin'de onaylı,
        (b) uçtan en az `checkpoint_depth` blok geride ve (c) şu anki en iyi zincirdeki blokla AYNI kimliğe sahip
        çıpalar yazılır. Dosya atomik değiştirilir, yalnız büyür (yeni onaylar eklenir).
        """
        lines = []
        for anchor in sorted(self._store.list(), key=lambda a: a.height):
            if anchor.status != "confirmed" or anchor.height > tip - self._ckpt_depth:
                continue
            if (await self._gw.block(anchor.height)).id != anchor.block_id:
                log.warning("çıpa %d zincirdeki blokla uyuşmuyor, kontrol noktasına alınmadı", anchor.height)
                continue
            lines.append(f"{anchor.height} {anchor.block_id}")
        text = "# fikrimdir kontrol noktaları: Bitcoin'de onaylı çıpalar (otomatik üretilir)\n" + "".join(
            line + "\n" for line in lines
        )
        if await asyncio.to_thread(sink.write, text):
            log.info("kontrol noktası dosyası güncellendi: %d nokta", len(lines))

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
