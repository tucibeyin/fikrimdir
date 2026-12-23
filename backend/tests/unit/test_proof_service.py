import base64
import hashlib
import json

import pytest
from opentimestamps.core.notary import PendingAttestation
from opentimestamps.core.op import OpSHA256
from opentimestamps.core.serialize import BytesSerializationContext
from opentimestamps.core.timestamp import DetachedTimestampFile, Timestamp

from app.domain.errors import ChainUnavailableError, InvalidInputError, NotFoundError
from app.domain.models import Anchor
from app.services.anchor_service import AnchorReader
from app.services.proof_service import ProofService
from tests.conftest import FakeGateway, H

HEADER = bytes(92)
HEADER_ID = hashlib.sha256(HEADER).hexdigest()


def ots_for(digest_hex: str) -> bytes:
    ts = Timestamp(bytes.fromhex(digest_hex))
    ts.attestations.add(PendingAttestation("https://alice.btc.calendar.opentimestamps.org"))
    f = DetachedTimestampFile(OpSHA256(), ts)
    ctx = BytesSerializationContext()
    f.serialize(ctx)
    return ctx.getbytes()


class Store:
    def __init__(self, anchors: list[Anchor], ots: bytes) -> None:
        self._a, self._ots = anchors, ots

    def list(self): return self._a
    def get(self, h): return next((a for a in self._a if a.height == h), None)
    def proof(self, h): return self._ots


class Relay(FakeGateway):
    def __init__(self, status=200, headers=None) -> None:
        super().__init__()
        self.status = status
        self.headers = [HEADER.hex()] if headers is None else headers

    async def relay(self, method, path, body=None):
        self.relayed.append((method, path, body))
        if self.status != 200:
            return self.status, b'{"error":"blokta yok"}'
        return 200, json.dumps({"format": "fkm-proof-1", "headers": self.headers}).encode()


def svc(relay, anchors, ots=b""):
    return ProofService(relay, relay, AnchorReader(Store(anchors, ots)))


def anchor(height=144, status="confirmed", block_id=HEADER_ID):
    return Anchor(height=height, block_id=block_id, status=status, created_at=1, bitcoin_height=900000)


def test_ots_baslik_bicimi_go_dogrulayicisiyla_ayni():
    """chain.OTSDigest şu düzene güvenir: sihirli bayt + 0x01 (sürüm) + 0x08 (SHA-256) + 32 bayt özet."""
    raw = ots_for(HEADER_ID)
    magic = b"\x00OpenTimestamps\x00\x00Proof\x00\xbf\x89\xe2\xe8\x84\xe8\x92\x94"
    assert raw.startswith(magic) and raw[len(magic):len(magic) + 2] == b"\x01\x08"
    assert raw[len(magic) + 2:len(magic) + 34].hex() == HEADER_ID


async def test_cipali_paket():
    relay = Relay()
    b = await svc(relay, [anchor(), anchor(288)], ots_for(HEADER_ID)).bundle(H, 100)
    assert relay.relayed[-1][1] == f"/proof/{H}?height=100&to=144"
    assert b.anchor and b.anchor.height == 144 and b.anchor.status == "confirmed"
    assert base64.b64decode(b.anchor.ots) == ots_for(HEADER_ID)


async def test_cipa_yoksa_paket_cipasiz():
    relay = Relay()
    b = await svc(relay, [anchor(1000)], b"").bundle(H, 100)  # 1000 > 100+144: erişim dışı
    assert b.anchor is None and relay.relayed[-1][1] == f"/proof/{H}?height=100&to=100"


async def test_varsayilan_yukseklik_guncel_surum():
    relay = Relay()
    await svc(relay, [], b"").bundle(H)
    assert relay.relayed[-1][1] == f"/proof/{H}?height=3&to=3"  # FakeGateway fikri blok 3'te


async def test_cipa_zincirle_uyusmazsa_paket_verilmez():
    with pytest.raises(ChainUnavailableError):
        await svc(Relay(), [anchor(block_id="ab" * 32)], b"").bundle(H, 100)


async def test_hatalar():
    with pytest.raises(InvalidInputError):
        await svc(Relay(), []).bundle("zz")
    with pytest.raises(NotFoundError):
        await svc(Relay(status=404), []).bundle(H, 5)
    with pytest.raises(ChainUnavailableError):
        await svc(Relay(status=500), []).bundle(H, 5)


async def test_onayli_cipa_bekleyenden_once_secilir():
    relay = Relay()
    b = await svc(relay, [anchor(36, status="pending"), anchor(72)], ots_for(HEADER_ID)).bundle(H, 30)
    assert b.anchor and b.anchor.height == 72 and b.anchor.status == "confirmed"
    only_pending = svc(Relay(), [anchor(36, status="pending"), anchor(72, status="pending")], ots_for(HEADER_ID))
    assert (await only_pending.bundle(H, 30)).anchor.height == 36  # onaylı yoksa en yakın bekleyen
