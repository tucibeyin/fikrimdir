"""Tarayıcı cüzdanı için sıkı izin listeli RPC geçidi. Yalnız cüzdanın kullandığı beş uç, girdiler doğrulanır."""

from app.domain.errors import InvalidInputError
from app.domain.models import ADDRESS, HEX32
from app.services.ports import RpcRelay


class WalletRpc:
    def __init__(self, relay: RpcRelay, max_tx_bytes: int) -> None:
        self._relay = relay
        self._max_tx = max_tx_bytes

    async def status(self) -> tuple[int, bytes]:
        return await self._relay.relay("GET", "/status")

    async def owner(self, key: str) -> tuple[int, bytes]:
        if not ADDRESS.match(key):
            raise InvalidInputError("geçersiz adres")
        return await self._relay.relay("GET", f"/owner/{key}")

    async def fikir(self, fikir_id: str) -> tuple[int, bytes]:
        if not HEX32.match(fikir_id):
            raise InvalidInputError("geçersiz fikir kimliği")
        return await self._relay.relay("GET", f"/fikir/{fikir_id}")

    async def content(self, fikir_id: str) -> tuple[int, bytes]:
        if not HEX32.match(fikir_id):
            raise InvalidInputError("geçersiz fikir kimliği")
        return await self._relay.relay("GET", f"/content/{fikir_id}")

    async def media(self, fikir_id: str, kind: str) -> tuple[int, bytes]:
        if not HEX32.match(fikir_id) or kind not in ("image", "audio"):
            raise InvalidInputError("geçersiz medya isteği")
        return await self._relay.relay("GET", f"/media/{fikir_id}/{kind}")

    async def submit(self, raw: bytes) -> tuple[int, bytes]:
        if not raw or len(raw) > self._max_tx:
            raise InvalidInputError("işlem boş veya izin verilen boyutu aşıyor")
        return await self._relay.relay("POST", "/tx", raw)
