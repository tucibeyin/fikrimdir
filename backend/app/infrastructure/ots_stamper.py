"""OpenTimestamps takvim istemcisi (opentimestamps kütüphanesi, eşzamanlı; thread'de çalışır)."""

import asyncio
import logging
from collections.abc import Iterator
from urllib.parse import urlparse

from opentimestamps.calendar import CommitmentNotFoundError, RemoteCalendar
from opentimestamps.core.notary import BitcoinBlockHeaderAttestation, PendingAttestation
from opentimestamps.core.op import OpSHA256
from opentimestamps.core.serialize import BytesDeserializationContext, BytesSerializationContext
from opentimestamps.core.timestamp import DetachedTimestampFile, Timestamp

from app.services.anchor_ports import Upgraded

log = logging.getLogger("fikrimdir.anchor")


def _walk(ts: Timestamp) -> Iterator[Timestamp]:
    yield ts
    for child in list(ts.ops.values()):
        yield from _walk(child)


def _dump(f: DetachedTimestampFile) -> bytes:
    ctx = BytesSerializationContext()
    f.serialize(ctx)
    return ctx.getbytes()


class OtsStamper:
    def __init__(self, calendars: list[str], timeout_s: float) -> None:
        self._calendars = calendars
        # Yanıttaki bekleyen URI'ler yalnızca yapılandırılmış takvim sunucularına gider (SSRF).
        self._allowed = {urlparse(c).netloc for c in calendars}
        self._timeout = timeout_s

    async def submit(self, digest: bytes) -> bytes:
        return await asyncio.to_thread(self._submit, digest)

    async def upgrade(self, raw: bytes) -> Upgraded:
        return await asyncio.to_thread(self._upgrade, raw)

    def _submit(self, digest: bytes) -> bytes:
        f = DetachedTimestampFile(OpSHA256(), Timestamp(digest))
        ok = 0
        for url in self._calendars:
            try:
                f.timestamp.merge(RemoteCalendar(url).submit(digest, timeout=self._timeout))
                ok += 1
            except Exception as exc:  # noqa: BLE001 - tek takvim hatası diğerini engellemez
                log.warning("takvim %s başarısız: %s", url, exc)
        if ok == 0:
            raise RuntimeError("hiçbir takvim sunucusu özeti kabul etmedi")
        return _dump(f)

    def _upgrade(self, raw: bytes) -> Upgraded:
        f = DetachedTimestampFile.deserialize(BytesDeserializationContext(raw))
        for sub in list(_walk(f.timestamp)):
            for att in list(sub.attestations):
                if not isinstance(att, PendingAttestation) or urlparse(att.uri).netloc not in self._allowed:
                    continue
                try:
                    sub.merge(RemoteCalendar(att.uri).get_timestamp(sub.msg, timeout=self._timeout))
                except CommitmentNotFoundError:
                    pass  # henüz Bitcoin'e girmedi
                except Exception as exc:  # noqa: BLE001
                    log.warning("yükseltme %s başarısız: %s", att.uri, exc)
        atts = tuple(
            sorted(
                (a.height, bytes(msg))
                for msg, a in f.timestamp.all_attestations()
                if isinstance(a, BitcoinBlockHeaderAttestation)
            )
        )
        return Upgraded(raw=_dump(f), bitcoin_height=atts[0][0] if atts else None, attestations=atts)
