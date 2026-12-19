"""/api/rpc: fkmd'nin ham RPC biçimi, yalnız tarayıcı cüzdanı (`wallet.Client`, Base=/api/rpc) için.
Herkese açık uygulama arayüzü `/api/v1`'dir; burası kararlılık sözü vermez."""

from fastapi import APIRouter, Depends, Path, Request, Response

from app.api.ratelimit import read_limiter, write_limiter
from app.config import Settings, get_settings
from app.services.rpc_relay import WalletRpc

router = APIRouter(prefix="/api/rpc")


def get_wallet_rpc(request: Request, settings: Settings = Depends(get_settings)) -> WalletRpc:
    return WalletRpc(request.app.state.gateway, settings.max_tx_bytes)


def _json(res: tuple[int, bytes]) -> Response:
    return Response(res[1], status_code=res[0], media_type="application/json", headers={"Cache-Control": "no-store"})


@router.get("/status", dependencies=[Depends(read_limiter)])
async def status(rpc: WalletRpc = Depends(get_wallet_rpc)) -> Response:
    return _json(await rpc.status())


@router.get("/owner/{key}", dependencies=[Depends(read_limiter)])
async def owner(key: str = Path(max_length=120), rpc: WalletRpc = Depends(get_wallet_rpc)) -> Response:
    return _json(await rpc.owner(key))


@router.get("/fikir/{fikir_id}", dependencies=[Depends(read_limiter)])
async def fikir(fikir_id: str = Path(max_length=64), rpc: WalletRpc = Depends(get_wallet_rpc)) -> Response:
    return _json(await rpc.fikir(fikir_id))


@router.get("/content/{fikir_id}", dependencies=[Depends(read_limiter)])
async def content(fikir_id: str = Path(max_length=64), rpc: WalletRpc = Depends(get_wallet_rpc)) -> Response:
    return _json(await rpc.content(fikir_id))


@router.get("/media/{fikir_id}/{kind}", dependencies=[Depends(read_limiter)])
async def media(
    fikir_id: str = Path(max_length=64), kind: str = Path(max_length=8), rpc: WalletRpc = Depends(get_wallet_rpc)
) -> Response:
    """Ham ortam baytları (PRIVATE'ta şifreli); cüzdan kendi anahtarıyla çözer."""
    status, body = await rpc.media(fikir_id, kind)
    return Response(body, status_code=status, media_type="application/octet-stream",
                    headers={"Cache-Control": "no-store", "X-Content-Type-Options": "nosniff"})


@router.post("/tx", dependencies=[Depends(write_limiter)])
async def submit(request: Request, rpc: WalletRpc = Depends(get_wallet_rpc)) -> Response:
    return _json(await rpc.submit(await request.body()))
