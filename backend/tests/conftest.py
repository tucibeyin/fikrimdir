import pytest
from httpx import ASGITransport, AsyncClient

from app.config import Settings
from app.domain.errors import NotFoundError, TransactionRejectedError
from app.domain.models import (
    Address,
    Block,
    ChainStatus,
    Fikir,
    FikirInfo,
    FikirPayload,
    Mempool,
    Output,
    TxAccepted,
    TxSummary,
)

H = "ab" * 32
OWNER = "cd" * 32
ADDR = "fkm1" + "q" * 40
WEBP = b"RIFF\x04\x00\x00\x00WEBPVP8 "


def info(mode: str = "public") -> FikirInfo:
    return FikirInfo(id=H, mode=mode, revealed=False, content_hash=H, content_tx=H, content_out=0, content_height=3,
                    wrapped_key="00" * 104)


class FakeGateway:
    """Zincir düğümü yerine geçen sahte; testlerde ağ kullanılmaz."""

    def __init__(self) -> None:
        self.available = True
        self.payload = FikirPayload(mode="public", revealed=False, wrapped_key="00", content_hash=H,
                                   note=b"not", content=b"icerik")
        self.image, self.audio = WEBP, b""
        self.submitted: list[bytes] = []
        self.relayed: list[tuple[str, str, bytes | None]] = []

    async def status(self) -> ChainStatus:
        from app.domain.errors import ChainUnavailableError

        if not self.available:
            raise ChainUnavailableError("kapalı")
        return ChainStatus(
            height=5, tip=H, fikirler=1, utxos=2, mempool=0, peers=2, mining=False, subsidy=5_000_000_000,
        )

    async def block(self, height: int) -> Block:
        if height > 5:
            raise NotFoundError("blok yok")
        tx = TxSummary(txid=H, coinbase=True, size=120, inputs=0, outputs=[])
        return Block(height=height, id=H, prev=H, merkle=H, time=1_700_000_000 + height, bits=1, size=200, txs=[tx])

    async def address(self, address: str) -> Address:
        return Address(balance=7, outputs=[Output(tx=H, idx=0, value=7, born=1, coinbase=True, fikir=info())])

    async def fikir(self, fikir_id: str) -> Fikir:
        if fikir_id != H:
            raise NotFoundError("fikir yok")
        return Fikir(owner=OWNER, output=Output(tx=H, idx=1, value=0, born=3, coinbase=False, fikir=info()))

    async def fikir_payload(self, fikir_id: str) -> FikirPayload:
        if fikir_id != H:
            raise NotFoundError("fikir yok")
        return self.payload.model_copy(update={"image_bytes": len(self.image), "audio_bytes": len(self.audio)})

    async def media(self, fikir_id: str, kind: str) -> bytes:
        if fikir_id != H:
            raise NotFoundError("fikir yok")
        return self.image if kind == "image" else self.audio

    async def submit_tx(self, raw: bytes) -> TxAccepted:
        if raw == b"dead":
            raise TransactionRejectedError("girdi harcanmış")
        self.submitted.append(raw)
        return TxAccepted(txid=H)

    async def mempool(self) -> Mempool:
        return Mempool(count=1, txs=[H])

    async def relay(self, method: str, path: str, body: bytes | None = None) -> tuple[int, bytes]:
        self.relayed.append((method, path, body))
        if path == "/tx" and body == b"dead":
            return 422, b'{"error":"girdi harcanmis"}'
        return 200, b'{"ok":true}'


@pytest.fixture
def gateway() -> FakeGateway:
    return FakeGateway()


@pytest.fixture
def make_client(gateway):
    from app.main import create_app

    def _make(**overrides) -> AsyncClient:
        app = create_app(Settings(**{"environment": "test", **overrides}), gateway=gateway)
        return AsyncClient(transport=ASGITransport(app=app), base_url="http://test")

    return _make


@pytest.fixture
def client(make_client) -> AsyncClient:
    return make_client()
