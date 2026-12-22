"""fkmd RPC (127.0.0.1:7718) istemcisi. Ham JSON'u alan modellerine çevirir (anti-corruption katmanı)."""

from typing import Any

import httpx

from app.domain.errors import ChainUnavailableError, InvalidInputError, NotFoundError, TransactionRejectedError
from app.domain.models import Address, Block, ChainStatus, Fikir, FikirInfo, FikirPayload, Mempool, Output, TxAccepted

_MODES = {0: "public", 1: "private"}


def _info(d: dict[str, Any]) -> FikirInfo:
    return FikirInfo(
        id=d["id"], mode=_MODES[d["mode"]], revealed=d["revealed"], counter=d.get("counter", 0),
        fikir_class=d.get("class", 0), expires=d.get("expires", 0),
        content_hash=d["content_hash"], content_tx=d["content_tx"], content_out=d["content_out"],
        content_height=d["content_height"],
        wrapped_key=d["wrapped"],
    )


def _output(d: dict[str, Any]) -> Output:
    return Output(
        tx=d["tx"], idx=d["idx"], value=d["value"], asset=d.get("asset", 0), born=d["born"], coinbase=d["coinbase"],
        fikir=_info(d["fikir"]) if d.get("fikir") else None,
    )


# 13 MiB'a varan işlemlerin düğüme aktarımı (nginx 60 sn bekler); okuma uçları varsayılan kısa süreyi korur.
WRITE_TIMEOUT_S = 45.0


class FkmdGateway:
    def __init__(self, client: httpx.AsyncClient) -> None:
        self._c = client

    async def _request(self, method: str, path: str, **kw: Any) -> Any:
        try:
            r = await self._c.request(method, path, **kw)
        except httpx.HTTPError as exc:
            raise ChainUnavailableError("zincir düğümüne ulaşılamıyor") from exc
        if r.status_code == 404:
            raise NotFoundError(self._message(r))
        if r.status_code == 400:
            raise InvalidInputError(self._message(r))
        if r.status_code == 422:
            raise TransactionRejectedError(self._message(r))
        if r.status_code >= 400:
            raise ChainUnavailableError(f"düğüm hatası ({r.status_code})")
        try:
            return r.json()
        except ValueError as exc:
            raise ChainUnavailableError("düğüm geçersiz yanıt verdi") from exc

    @staticmethod
    def _message(r: httpx.Response) -> str:
        try:
            return str(r.json().get("error", "hata"))
        except ValueError:
            return "hata"

    async def status(self) -> ChainStatus:
        return ChainStatus(**await self._request("GET", "/status"))

    async def address(self, address: str) -> Address:
        d = await self._request("GET", f"/owner/{address}")
        outputs = [_output(o) for o in d["outputs"]]
        return Address(balance=d["balance"], balance_patent=d.get("balance_patent", 0), outputs=outputs)

    async def block(self, height: int) -> Block:
        d = await self._request("GET", f"/block/{height}")
        for tx in d["txs"]:
            for o in tx["outputs"]:
                if "mode" in o:
                    o["mode"] = _MODES[o["mode"]]
        return Block(**d)

    async def fikir(self, fikir_id: str) -> Fikir:
        d = await self._request("GET", f"/fikir/{fikir_id}")
        return Fikir(owner=d["owner"], output=_output(d))

    async def fikir_payload(self, fikir_id: str) -> FikirPayload:
        d = await self._request("GET", f"/content/{fikir_id}")
        return FikirPayload(
            mode=_MODES[d["mode"]], revealed=d["revealed"], wrapped_key=d["wrapped"], content_hash=d["content_hash"],
            note=bytes.fromhex(d["note"]), content=bytes.fromhex(d["content"]),
            image_bytes=d["image_bytes"], audio_bytes=d["audio_bytes"], refs=d["refs"],
        )

    async def media(self, fikir_id: str, kind: str) -> bytes:
        try:
            r = await self._c.get(f"/media/{fikir_id}/{kind}")
        except httpx.HTTPError as exc:
            raise ChainUnavailableError("zincir düğümüne ulaşılamıyor") from exc
        if r.status_code == 404:
            raise NotFoundError(self._message(r))
        if r.status_code != 200:
            raise ChainUnavailableError(f"düğüm hatası ({r.status_code})")
        return r.content

    async def submit_tx(self, raw: bytes) -> TxAccepted:
        hdr = {"Content-Type": "application/octet-stream"}
        d = await self._request("POST", "/tx", content=raw, headers=hdr, timeout=WRITE_TIMEOUT_S)
        return TxAccepted(txid=d["txid"])

    async def mempool(self) -> Mempool:
        return Mempool(**await self._request("GET", "/mempool"))

    async def relay(self, method: str, path: str, body: bytes | None = None) -> tuple[int, bytes]:
        """Yanıtı olduğu gibi (durum + gövde) döndürür; cüzdan istemcisi ham RPC biçimini bekler."""
        try:
            headers = {"Content-Type": "application/octet-stream"} if body else None
            timeout = WRITE_TIMEOUT_S if body else httpx.USE_CLIENT_DEFAULT
            r = await self._c.request(method, path, content=body, headers=headers, timeout=timeout)
        except httpx.HTTPError as exc:
            raise ChainUnavailableError("zincir düğümüne ulaşılamıyor") from exc
        return (r.status_code if r.status_code < 500 else 503), r.content
