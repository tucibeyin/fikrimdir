"""API'nin dış sözleşmesi olan değişmez veri modelleri."""

import re
from typing import Annotated, Literal

from pydantic import BaseModel, ConfigDict, StringConstraints

HEX32 = re.compile(r"^[0-9a-f]{64}$")
ADDRESS = re.compile(r"^(fkm1[02-9ac-hj-np-z]{20,100}|[0-9a-f]{64})$")  # bech32m (b,i,o,1 hariç) veya ham 32 bayt hex

Hex32 = Annotated[str, StringConstraints(pattern=HEX32.pattern)]


class _Frozen(BaseModel):
    model_config = ConfigDict(frozen=True)


class ChainStatus(_Frozen):
    height: int
    tip: Hex32
    fikirler: int
    utxos: int
    mempool: int
    peers: int
    mining: bool
    subsidy: int  # sonraki bloğun ödülü, tane (10^-8 TELIF)
    patent_subsidy: int = 0  # sonraki bloğun patent ödülü, tane (10^-8 PATENT)
    free_bits_extra: int = 0  # ücretsiz işlemden istenen ek hashcash biti (uyarlanabilir kural)


class FikirInfo(_Frozen):
    id: Hex32
    mode: Literal["public", "private"]
    revealed: bool
    counter: int = 0  # zincir sayacı: fikir her işlemde yer aldığında +1
    fikir_class: int = 0  # 0 eser, 1 buluş (patent harcı yakıldı)
    expires: int = 0  # buluşta süre işareti yüksekliği (yasal süre değildir); 0: yok
    content_hash: Hex32
    content_tx: Hex32
    content_out: int
    content_height: int
    wrapped_key: str  # hex; yalnızca PRIVATE ve sahibi için anlamlı


class Output(_Frozen):
    tx: Hex32
    idx: int
    value: int
    asset: int = 0  # 0 telif, 1 patent
    born: int
    coinbase: bool
    fikir: FikirInfo | None = None


class Address(_Frozen):
    balance: int  # telif
    balance_patent: int = 0
    outputs: list[Output]


class Fikir(_Frozen):
    owner: Hex32
    output: Output  # fikri taşıyan güncel çıktı


class FikirContent(_Frozen):
    mode: Literal["public", "private"]
    revealed: bool
    wrapped_key: str  # hex
    content_hash: Hex32
    note: str  # hex
    content: str  # hex (PRIVATE ve açılmamışsa şifreli)
    has_image: bool
    image_bytes: int
    has_audio: bool = False
    audio_bytes: int = 0
    refs: list[str] = []  # başvurulan fikir kimlikleri (film/dizi/derleme/atıf)


class TxOutput(_Frozen):
    value: int
    asset: int = 0
    owner: Hex32
    record: int  # 0 yok, 1 NEW, 2 KEEP, 3 UPDATE, 4 REVEAL
    fikir_id: Hex32 | None = None
    mode: Literal["public", "private"] | None = None


class TxSummary(_Frozen):
    txid: Hex32
    coinbase: bool
    size: int
    inputs: int
    outputs: list[TxOutput]


class Block(_Frozen):
    height: int
    id: Hex32
    prev: Hex32
    merkle: Hex32
    time: int
    bits: int
    size: int
    txs: list[TxSummary]


class Anchor(_Frozen):
    """Bir bloğun Bitcoin'e çıpalanması (OpenTimestamps). `bitcoin_height` onaylanınca dolar."""

    height: int
    block_id: Hex32
    status: Literal["pending", "confirmed"]
    created_at: int  # unix saniye
    bitcoin_height: int | None = None


class Mempool(_Frozen):
    count: int
    txs: list[Hex32]


class TxAccepted(_Frozen):
    txid: Hex32


class FikirPayload(_Frozen):
    """Zincirden okunan ham fikir içeriği (servis içi; API görünümü `FikirContent`)."""

    mode: Literal["public", "private"]
    revealed: bool
    wrapped_key: str
    content_hash: Hex32
    note: bytes
    content: bytes
    image_bytes: int = 0
    audio_bytes: int = 0
    refs: list[str] = []


class ProofAnchor(_Frozen):
    height: int
    block_id: Hex32
    status: Literal["pending", "confirmed"]
    bitcoin_height: int | None = None
    ots: str  # .ots dosyası, base64


class ProofBundle(_Frozen):
    """Kanıt paketi (`fkm-bundle-1`, spec §6.9): zincir kanıtı + Bitcoin zaman kaydı (`fkm verify-proof`)."""

    format: Literal["fkm-bundle-1"] = "fkm-bundle-1"
    chain: dict
    anchor: ProofAnchor | None = None
