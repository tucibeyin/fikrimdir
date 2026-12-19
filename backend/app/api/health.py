from fastapi import APIRouter, Request, Response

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
