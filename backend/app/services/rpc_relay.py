"""Tarayıcı cüzdanı için sıkı izin listeli RPC geçidi. Yalnız cüzdanın kullandığı beş uç, girdiler doğrulanır."""

from app.domain.errors import InvalidInputError
from app.domain.models import ADDRESS, HEX32
from app.services.chain_service import _HEX
from app.services.ports import RpcRelay


class WalletRpc:
    def __init__(self, relay: RpcRelay, max_tx_hex_chars: int) -> None:
        self._relay = relay
        self._max_tx_hex = max_tx_hex_chars

    async def status(self) -> tuple[int, bytes]:
        return await self._relay.relay("GET", "/status")

    async def owner(self, key: str) -> tuple[int, bytes]:
        if not ADDRESS.match(key):
            raise InvalidInputError("geçersiz adres")
        return await self._relay.relay("GET", f"/owner/{key}")

    async def idea(self, idea_id: str) -> tuple[int, bytes]:
        if not HEX32.match(idea_id):
            raise InvalidInputError("geçersiz fikir kimliği")
        return await self._relay.relay("GET", f"/idea/{idea_id}")

    async def content(self, idea_id: str) -> tuple[int, bytes]:
        if not HEX32.match(idea_id):
            raise InvalidInputError("geçersiz fikir kimliği")
        return await self._relay.relay("GET", f"/content/{idea_id}")

    async def submit(self, raw: bytes) -> tuple[int, bytes]:
        text = raw.decode("ascii", "ignore").strip().lower()
        if not text or len(text) > self._max_tx_hex or not _HEX.match(text):
            raise InvalidInputError("işlem geçersiz hex")
        return await self._relay.relay("POST", "/tx", text.encode())
