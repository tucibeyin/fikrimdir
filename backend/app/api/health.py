import os
import time

from fastapi import APIRouter, Depends, Request, Response

from app.api.ratelimit import read_limiter
from app.config import Settings, get_settings
from app.domain.errors import ChainUnavailableError

router = APIRouter(prefix="/api", tags=["health"])


@router.get("/health")
async def health() -> dict[str, str]:
    """Canlılık: süreç ayakta mı (dağıtım sağlık kontrolü bunu kullanır; fkmd'ye bağlı değildir)."""
    return {"status": "ok"}


@router.get("/ready")
async def ready(request: Request, response: Response) -> dict[str, str]:
    """Hazırlık: zincir düğümü yanıt veriyor mu."""
    try:
        await request.app.state.gateway.status()
    except ChainUnavailableError:
        response.status_code = 503
        return {"status": "chain-unavailable"}
    return {"status": "ready"}


@router.get("/backup", dependencies=[Depends(read_limiter)])
async def backup(settings: Settings = Depends(get_settings)) -> dict[str, int | None]:
    """Tier-2 yedeğinin yaşı (sn); henüz hiç başarılı yedek yoksa null. İzleme ajanı bunu okur."""
    try:
        return {"tier2_age_seconds": max(0, int(time.time() - os.stat(settings.backup_ok_file).st_mtime))}
    except OSError:
        return {"tier2_age_seconds": None}
