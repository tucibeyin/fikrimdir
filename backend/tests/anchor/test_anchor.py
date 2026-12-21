import httpx
import pytest
from opentimestamps.calendar import CommitmentNotFoundError
from opentimestamps.core.notary import BitcoinBlockHeaderAttestation
from opentimestamps.core.serialize import BytesDeserializationContext
from opentimestamps.core.timestamp import DetachedTimestampFile, Timestamp

from app.domain.errors import NotFoundError
from app.domain.models import Anchor, Block
from app.infrastructure import ots_stamper
from app.infrastructure.anchor_store import FileAnchorStore
from app.infrastructure.atomic_file import FileCheckpointSink
from app.infrastructure.bitcoin_headers import ExplorerBitcoinVerifier
from app.infrastructure.ots_stamper import OtsStamper
from app.services.anchor_ports import Upgraded
from app.services.anchor_service import AnchorJob, AnchorReader
from tests.conftest import FakeGateway

CAL = "https://alice.btc.calendar.opentimestamps.org"


class FakeStamper:
    def __init__(self):
        self.submitted: list[bytes] = []
        self.confirm_at: int | None = None

    async def submit(self, digest: bytes) -> bytes:
        self.submitted.append(digest)
        return b"pending:" + digest[:2]

    async def upgrade(self, raw: bytes) -> Upgraded:
        return Upgraded(raw=b"confirmed", bitcoin_height=self.confirm_at) if self.confirm_at else Upgraded(raw, None)


class TallGateway(FakeGateway):
    def __init__(self, height: int) -> None:
        super().__init__()
        self.height = height

    async def status(self):
        return (await super().status()).model_copy(update={"height": self.height})

    async def block(self, height: int):
        h = f"{height:064x}"
        return Block(height=height, id=h, prev=h, merkle=h, time=1, bits=1, size=1, txs=[])


async def test_job_stamps_only_deep_multiples_once(tmp_path):
    store, st = FileAnchorStore(str(tmp_path)), FakeStamper()
    job = AnchorJob(TallGateway(300), st, store, interval=144, depth=6)
    await job.run_once(now=1)
    assert sorted(a.height for a in store.list()) == [144, 288]
    await job.run_once(now=2)
    assert len(st.submitted) == 2  # tekrar damgalamaz


async def test_job_waits_for_depth(tmp_path):
    store, st = FileAnchorStore(str(tmp_path)), FakeStamper()
    await AnchorJob(TallGateway(147), st, store, 144, 6).run_once()
    assert store.list() == []  # 144 henüz 6 blok derin değil


async def test_job_upgrades_pending_to_confirmed(tmp_path):
    store, st = FileAnchorStore(str(tmp_path)), FakeStamper()
    job = AnchorJob(TallGateway(200), st, store, 144, 6)
    await job.run_once()
    assert store.get(144).status == "pending"
    st.confirm_at = 900_000
    await job.run_once()
    a = store.get(144)
    assert a.status == "confirmed" and a.bitcoin_height == 900_000 and store.proof(144) == b"confirmed"


def test_store_roundtrip_and_reader(tmp_path):
    store = FileAnchorStore(str(tmp_path / "yeni"))
    assert store.list() == [] and store.get(1) is None and store.proof(1) is None
    for h in (144, 288):
        store.save(Anchor(height=h, block_id="ab" * 32, status="pending", created_at=1), b"x%d" % h)
    r = AnchorReader(store)
    assert [a.height for a in r.list()] == [288, 144] and r.proof(144) == b"x144"
    with pytest.raises(NotFoundError):
        r.proof(5)


async def test_api_anchor_endpoints(make_client, tmp_path, monkeypatch):
    monkeypatch.setenv("ANCHOR_DIR", str(tmp_path))
    store = FileAnchorStore(str(tmp_path))
    store.save(Anchor(height=144, block_id="ab" * 32, status="confirmed", created_at=1, bitcoin_height=5), b"OTS")
    c = make_client(anchor_dir=str(tmp_path))
    assert (await c.get("/api/v1/anchors")).json()[0]["bitcoin_height"] == 5
    r = await c.get("/api/v1/anchors/144/proof")
    assert r.content == b"OTS" and "fikrimdir-144.ots" in r.headers["content-disposition"]
    assert (await c.get("/api/v1/anchors/7/proof")).status_code == 404


class FakeCalendar:
    """Ağ yok: submit bekleyen, get_timestamp Bitcoin onaylı bir zaman damgası döner."""

    urls: list[str] = []
    confirmed = True

    def __init__(self, url, **_):
        self.url = url
        FakeCalendar.urls.append(url)

    def submit(self, digest, timeout=None):
        from opentimestamps.core.notary import PendingAttestation

        ts = Timestamp(digest)
        ts.attestations.add(PendingAttestation(self.url))
        return ts

    def get_timestamp(self, commitment, timeout=None):
        if not FakeCalendar.confirmed:
            raise CommitmentNotFoundError("yok")
        ts = Timestamp(commitment)
        ts.attestations.add(BitcoinBlockHeaderAttestation(812_345))
        return ts


async def test_ots_stamper_submit_then_upgrade(monkeypatch):
    monkeypatch.setattr(ots_stamper, "RemoteCalendar", FakeCalendar)
    s = OtsStamper([CAL], 5)
    digest = bytes.fromhex("ab" * 32)
    raw = await s.submit(digest)
    assert DetachedTimestampFile.deserialize(BytesDeserializationContext(raw)).file_digest == digest
    FakeCalendar.confirmed = False
    assert (await s.upgrade(raw)).bitcoin_height is None
    FakeCalendar.confirmed = True
    assert (await s.upgrade(raw)).bitcoin_height == 812_345


async def test_ots_stamper_ignores_foreign_pending_uri(monkeypatch):
    monkeypatch.setattr(ots_stamper, "RemoteCalendar", FakeCalendar)
    FakeCalendar.urls.clear()
    raw = await OtsStamper(["https://evil.example"], 5).submit(b"\x01" * 32)  # kendi listesi: izinli
    await OtsStamper([CAL], 5).upgrade(raw)  # pending URI izinli listede değil
    assert FakeCalendar.urls == ["https://evil.example"]  # upgrade istek atmadı


async def test_ots_stamper_all_calendars_fail(monkeypatch):
    class Boom:
        def __init__(self, *a, **k): ...
        def submit(self, *a, **k):
            raise OSError("ağ yok")

    monkeypatch.setattr(ots_stamper, "RemoteCalendar", Boom)
    with pytest.raises(RuntimeError):
        await OtsStamper([CAL], 1).submit(b"\x02" * 32)


async def test_checkpoints_only_confirmed_deep_and_matching(tmp_path):
    store, st = FileAnchorStore(str(tmp_path / "a")), FakeStamper()
    ck = tmp_path / "ck" / "checkpoints.txt"
    gw = TallGateway(400)
    job = AnchorJob(gw, st, store, 144, 6, FileCheckpointSink(str(ck)), 100)
    await job.run_once()
    assert ck.read_text().startswith("# fikrimdir") and len(ck.read_text().splitlines()) == 1
    st.confirm_at = 900_000  # 144 ve 288 onaylanır
    await job.run_once()
    lines = [x for x in ck.read_text().splitlines() if not x.startswith("#")]
    assert lines == [f"144 {144:064x}", f"288 {288:064x}"]
    # yazılmış satırlar düşmez (dosya yalnız büyür): uyuşmazlık ve uca yakınlık yalnız YENİ noktaları engeller
    store.save(store.get(288).model_copy(update={"block_id": "ee" * 32}), b"x")
    gw.height = 300
    await job.run_once()
    lines = [x for x in ck.read_text().splitlines() if not x.startswith("#")]
    assert lines == [f"144 {144:064x}", f"288 {288:064x}"]


async def test_new_mismatching_or_shallow_anchor_not_added(tmp_path):
    store, st = FileAnchorStore(str(tmp_path / "a")), FakeStamper()
    ck = tmp_path / "ck.txt"
    job = AnchorJob(TallGateway(300), st, store, 144, 6, FileCheckpointSink(str(ck)), 100)
    await job.run_once()
    st.confirm_at = 900_000
    store.save(store.get(144).model_copy(update={"block_id": "ee" * 32, "status": "confirmed"}), b"x")
    await job.run_once()
    lines = [x for x in ck.read_text().splitlines() if not x.startswith("#")]
    assert lines == []  # 144 zincirdeki blokla uyuşmuyor; 288 uca fazla yakın (300-100 < 288)


ROOT = bytes(range(32))


class FakeVerifier:
    def __init__(self, ok: bool) -> None:
        self.ok, self.calls = ok, []

    async def verify(self, height: int, merkle_root: bytes) -> bool:
        self.calls.append((height, merkle_root))
        return self.ok


class AttStamper(FakeStamper):
    async def upgrade(self, raw: bytes) -> Upgraded:
        if not self.confirm_at:
            return Upgraded(raw, None)
        return Upgraded(raw=b"confirmed", bitcoin_height=self.confirm_at, attestations=((self.confirm_at, ROOT),))


async def test_unverified_attestation_stays_pending(tmp_path):
    store, st, v = FileAnchorStore(str(tmp_path)), AttStamper(), FakeVerifier(False)
    job = AnchorJob(TallGateway(200), st, store, 144, 6, verifier=v)
    await job.run_once()
    st.confirm_at = 900_000  # takvim "onaylandı" der ama Bitcoin başlığı uyuşmaz
    await job.run_once()
    assert store.get(144).status == "pending" and v.calls == [(900_000, ROOT)]
    v.ok = True
    await job.run_once()
    assert store.get(144).status == "confirmed" and store.get(144).bitcoin_height == 900_000


async def test_checkpoint_file_only_grows(tmp_path):
    store, st = FileAnchorStore(str(tmp_path / "a")), FakeStamper()
    ck = tmp_path / "ck.txt"
    gw = TallGateway(400)
    job = AnchorJob(gw, st, store, 144, 6, FileCheckpointSink(str(ck)), 100)
    await job.run_once()
    st.confirm_at = 900_000
    await job.run_once()
    before = [x for x in ck.read_text().splitlines() if not x.startswith("#")]
    assert len(before) == 2
    for a in store.list():  # çıpalardan biri kaybolur/bozulur: yazılmış satır düşmez
        (tmp_path / "a" / f"{a.height}.json").unlink()
    await job.run_once()
    assert [x for x in ck.read_text().splitlines() if not x.startswith("#")][:2] == before


def _explorer(roots: dict[str, str]) -> httpx.MockTransport:
    def handler(req: httpx.Request) -> httpx.Response:
        host = req.url.host
        if req.url.path.startswith("/api/block-height/"):
            return httpx.Response(200, text=f"{len(host):02x}" * 32)
        if host in roots and req.url.path == f"/api/block/{len(host):02x}" + f"{len(host):02x}" * 31:
            return httpx.Response(200, json={"merkle_root": roots[host]})
        return httpx.Response(404)

    return httpx.MockTransport(handler)


async def test_explorer_verifier_quorum_and_byte_order():
    good = ROOT.hex()
    srcs = ["https://a.example/api", "https://b.example/api"]
    v = ExplorerBitcoinVerifier(srcs, 2, 5, _explorer({"a.example": good, "b.example": good}))
    assert await v.verify(7, ROOT) and await v.verify(7, ROOT[::-1])  # iki bayt sırası da eşleşir
    assert not await v.verify(7, bytes(32))
    # bir kaynak uyuşmazsa ya da yoksa uzlaşma olmaz
    v = ExplorerBitcoinVerifier(srcs, 2, 5, _explorer({"a.example": good, "b.example": "00" * 32}))
    assert not await v.verify(7, ROOT)
    v = ExplorerBitcoinVerifier(srcs, 2, 5, _explorer({"a.example": good}))
    assert not await v.verify(7, ROOT)
    with pytest.raises(ValueError):
        ExplorerBitcoinVerifier(srcs[:1], 2, 5)
