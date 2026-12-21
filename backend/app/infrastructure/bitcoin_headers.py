"""Bitcoin blok başlığı doğrulayıcısı: bir OTS kanıtlamasındaki merkle kökünü bağımsız genel kaynaklarla karşılaştırır.

Takvim sunucusunun "Bitcoin'e girdi" demesine güvenilmez; kanıtın damgaladığı özet, o yükseklikteki gerçek Bitcoin
bloğunun merkle köküne eşit olmalı ve en az `quorum` BAĞIMSIZ kaynak aynı kökü bildirmelidir. Kaynak ya da uzlaşma
yoksa sonuç False'tur (çıpa `pending` kalır; kontrol noktasına girmez). Tam güven için kendi Bitcoin düğümünüzle
`ots verify` yapın; bu katman tek bir sahte takvim sunucusunu ya da tek bir ele geçirilmiş kaynağı etkisiz kılar.
"""

import asyncio
import logging

import httpx

log = logging.getLogger("fikrimdir.anchor")

# Esplora uyumlu genel API'ler (birbirinden bağımsız işletmeciler)
DEFAULT_SOURCES = ("https://mempool.space/api", "https://blockstream.info/api", "https://mempool.emzy.de/api")


class ExplorerBitcoinVerifier:
    def __init__(
        self, sources: list[str], quorum: int, timeout_s: float, transport: httpx.AsyncBaseTransport | None = None
    ) -> None:
        if quorum < 1 or len(sources) < quorum:
            raise ValueError("kaynak sayısı uzlaşma eşiğinden az")
        self._sources, self._quorum, self._timeout = [s.rstrip("/") for s in sources], quorum, timeout_s
        self._transport = transport

    async def _root(self, client: httpx.AsyncClient, base: str, height: int) -> bytes | None:
        try:
            r = await client.get(f"{base}/block-height/{height}")
            r.raise_for_status()
            block_hash = r.text.strip()
            if len(block_hash) != 64 or any(c not in "0123456789abcdef" for c in block_hash):
                return None
            r = await client.get(f"{base}/block/{block_hash}")
            r.raise_for_status()
            root = bytes.fromhex(r.json()["merkle_root"])
            return root if len(root) == 32 else None
        except (httpx.HTTPError, ValueError, KeyError) as exc:
            log.warning("bitcoin başlık kaynağı %s başarısız: %s", base, exc)
            return None

    async def verify(self, height: int, merkle_root: bytes) -> bool:
        async with httpx.AsyncClient(
            timeout=self._timeout, follow_redirects=False, transport=self._transport
        ) as client:
            roots = await asyncio.gather(*(self._root(client, base, height) for base in self._sources))
        # Gösterim sırası (büyük uçlu) ile OTS'nin iç bayt sırası ters olabilir; iki yönü de kabul etmek güvenlik
        # kaybettirmez (32 baylık bir özeti iki yönde de eşleştirmek hesaplanamaz).
        ok = sum(1 for r in roots if r is not None and merkle_root in (r, r[::-1]))
        return ok >= self._quorum
