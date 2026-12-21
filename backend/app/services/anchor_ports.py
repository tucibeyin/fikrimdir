"""Çıpa kullanım senaryolarının bağımlı olduğu portlar."""

from dataclasses import dataclass
from typing import Protocol

from app.domain.models import Anchor


@dataclass(frozen=True)
class Upgraded:
    raw: bytes
    bitcoin_height: int | None  # Bitcoin onayı varsa blok yüksekliği
    # Kanıttaki her Bitcoin kanıtlaması: (Bitcoin blok yüksekliği, damgalanan özet = o bloğun merkle kökü).
    # Takvim sunucusunun "onaylandı" demesi yetmez; çiftler bağımsız kaynaklardaki gerçek başlıkla karşılaştırılır.
    attestations: tuple[tuple[int, bytes], ...] = ()


class Timestamper(Protocol):
    async def submit(self, digest: bytes) -> bytes:
        """Özeti takvim sunucularına gönderir; bekleyen (pending) .ots baytlarını döner."""
        ...

    async def upgrade(self, raw: bytes) -> Upgraded:
        """Bekleyen kanıtı Bitcoin onayıyla tamamlamayı dener; olmuyorsa aynı baytları döner."""
        ...


class AnchorStore(Protocol):
    def list(self) -> list[Anchor]: ...
    def get(self, height: int) -> Anchor | None: ...
    def proof(self, height: int) -> bytes | None: ...
    def save(self, anchor: Anchor, proof: bytes) -> None: ...


class CheckpointSink(Protocol):
    def write(self, text: str) -> bool:
        """Kontrol noktası dosyasını atomik yazar; içerik aynıysa dokunmaz. Yazdıysa True."""
        ...

    def read(self) -> str:
        """Mevcut içerik (dosya yoksa boş)."""
        ...


class BitcoinVerifier(Protocol):
    async def verify(self, height: int, merkle_root: bytes) -> bool:
        """Bitcoin'in `height` bloğunun merkle kökü `merkle_root` mu? Bağımsız kaynaklarda uzlaşma yoksa False."""
        ...
