"""/api/v1 uç noktaları. İnce katman: doğrulama ve iş mantığı `ChainService`'tedir."""

from fastapi import APIRouter, Depends, Path, Query, Request, Response

from app.api.deps import get_anchor_reader, get_chain_service, get_checkpoint_sink, get_proof_service
from app.api.ratelimit import read_limiter, write_limiter
from app.domain.errors import InvalidInputError, NotFoundError
from app.domain.models import Address, Anchor, Block, ChainStatus, Fikir, FikirContent, Mempool, ProofBundle, TxAccepted
from app.infrastructure.atomic_file import FileCheckpointSink
from app.services.anchor_service import AnchorReader
from app.services.chain_service import ChainService
from app.services.proof_service import ProofService

router = APIRouter(prefix="/api/v1")
reads = [Depends(read_limiter)]

# Tarayıcının kendi medya oynatıcısı (doğrudan adres) aynı kaynaktan yükler: media-src/img-src gerekir.
# Başka hiçbir şeye izin verilmez.
_MEDIA_CSP = "default-src 'none'; media-src 'self'; img-src 'self'"


def _audio_type(data: bytes) -> str | None:
    """Ogg (Opus) veya RIFF/WAVE; cüzdan düzeyinde izin verilen iki biçim (zincir biçime bakmaz)."""
    if data[:4] == b"OggS":
        return "audio/ogg"
    if data[:4] == b"RIFF" and data[8:12] == b"WAVE":
        return "audio/wav"
    return None


_IMAGE_TYPES = ((b"\x89PNG\r\n\x1a\n", "image/png"), (b"\xff\xd8\xff", "image/jpeg"))


def _image_type(data: bytes) -> str | None:
    """Görsel alanı: görüntü (WebP/JPEG/PNG/GIF) veya ≈15 sn WebM klip. SVG/HTML gibi betik taşıyanlar sunulmaz."""
    if data[:4] == b"RIFF" and data[8:12] == b"WEBP":
        return "image/webp"
    if data[:6] in (b"GIF87a", b"GIF89a"):
        return "image/gif"
    if data[:4] == b"\x1a\x45\xdf\xa3" and b"webm" in data[:64]:
        return "video/webm"
    return next((mime for magic, mime in _IMAGE_TYPES if data.startswith(magic)), None)


@router.get("/chain/status", response_model=ChainStatus, dependencies=reads)
async def chain_status(svc: ChainService = Depends(get_chain_service)) -> ChainStatus:
    return await svc.status()


@router.get("/blocks", response_model=list[Block], dependencies=reads)
async def recent_blocks(
    limit: int = Query(default=10, ge=1, le=20), svc: ChainService = Depends(get_chain_service)
) -> list[Block]:
    return await svc.recent_blocks(limit)


@router.get("/blocks/{height}", response_model=Block, dependencies=reads)
async def block(height: int = Path(ge=0, le=2**32 - 1), svc: ChainService = Depends(get_chain_service)) -> Block:
    return await svc.block(height)


@router.get("/addresses/{address}", response_model=Address, dependencies=reads)
async def address(address: str = Path(max_length=120), svc: ChainService = Depends(get_chain_service)) -> Address:
    return await svc.address(address)


@router.get("/fikirler/{fikir_id}", response_model=Fikir, dependencies=reads)
async def fikir(fikir_id: str = Path(max_length=64), svc: ChainService = Depends(get_chain_service)) -> Fikir:
    return await svc.fikir(fikir_id)


@router.get("/fikirler/{fikir_id}/content", response_model=FikirContent, dependencies=reads)
async def fikir_content(
    fikir_id: str = Path(max_length=64), svc: ChainService = Depends(get_chain_service)
) -> FikirContent:
    return await svc.fikir_content(fikir_id)


@router.get("/fikirler/{fikir_id}/text", dependencies=reads, response_class=Response)
async def fikir_text(fikir_id: str = Path(max_length=64), svc: ChainService = Depends(get_chain_service)) -> Response:
    """PUBLIC fikrin metni (düz UTF-8). PRIVATE fikrin metni şifrelidir; cüzdanla çözülür."""
    p = await svc.fikir_payload(fikir_id)
    if p.mode != "public":
        raise InvalidInputError("metin şifreli; cüzdanla çözülür")
    return Response(
        p.content, media_type="text/plain; charset=utf-8",
        headers={"X-Content-Type-Options": "nosniff", "Cache-Control": "public, max-age=300",
                 "Content-Security-Policy": "default-src 'none'"},
    )


@router.get("/fikirler/{fikir_id}/image", dependencies=reads, response_class=Response)
async def fikir_image(fikir_id: str = Path(max_length=64), svc: ChainService = Depends(get_chain_service)) -> Response:
    """Yalnızca açık (PUBLIC veya REVEAL edilmiş) fikrin görseli. PRIVATE şifreli bayt sunulmaz."""
    p = await svc.fikir_payload(fikir_id)
    if not p.image_bytes:
        raise NotFoundError("fikirde görsel yok")
    if p.mode != "public":  # PRIVATE (açıklanmış olsa da) medya zincirde şifreli bayttır; cüzdanla çözülür
        raise InvalidInputError("görsel şifreli; cüzdanla çözülür")
    data = await svc.media(fikir_id, "image")
    mime = _image_type(data)
    if mime is None:
        raise NotFoundError("görsel biçimi tanınmıyor")
    return Response(
        data, media_type=mime,
        headers={"X-Content-Type-Options": "nosniff", "Cache-Control": "public, max-age=300",
                 "Content-Security-Policy": _MEDIA_CSP},
    )


@router.get("/fikirler/{fikir_id}/audio", dependencies=reads, response_class=Response)
async def fikir_audio(fikir_id: str = Path(max_length=64), svc: ChainService = Depends(get_chain_service)) -> Response:
    """Yalnızca açık (PUBLIC veya REVEAL edilmiş) fikrin sesi. PRIVATE şifreli bayt sunulmaz."""
    p = await svc.fikir_payload(fikir_id)
    if not p.audio_bytes:
        raise NotFoundError("fikirde ses yok")
    if p.mode != "public":
        raise InvalidInputError("ses şifreli; cüzdanla çözülür")
    data = await svc.media(fikir_id, "audio")
    mime = _audio_type(data)
    if mime is None:
        raise NotFoundError("ses biçimi tanınmıyor")
    return Response(
        data, media_type=mime,
        headers={"X-Content-Type-Options": "nosniff", "Cache-Control": "public, max-age=300",
                 "Content-Security-Policy": _MEDIA_CSP},
    )


@router.get("/fikirler/{fikir_id}/proof", response_model=ProofBundle, dependencies=reads)
async def fikir_proof(
    fikir_id: str = Path(max_length=64),
    height: int | None = Query(default=None, ge=0, le=2**32 - 1, description="kaydın bloğu (varsayılan: güncel sürüm)"),
    svc: ProofService = Depends(get_proof_service),
) -> ProofBundle:
    """Kanıt paketi: fikir kaydının blokta olduğunu ve Bitcoin'e çıpalı bloğa bağlandığını bağımsız doğrulatır."""
    return await svc.bundle(fikir_id, height)


@router.get("/anchors", response_model=list[Anchor], dependencies=reads)
async def anchors(reader: AnchorReader = Depends(get_anchor_reader)) -> list[Anchor]:
    """Bitcoin'e çıpalanmış bloklar (OpenTimestamps), yeniden eskiye."""
    return reader.list()


@router.get("/anchors/checkpoints", dependencies=reads, response_class=Response)
async def anchor_checkpoints(sink: FileCheckpointSink = Depends(get_checkpoint_sink)) -> Response:
    """fkmd kontrol noktası dosyası ("yükseklik kimlik" satırları): yalnız Bitcoin'de onaylı çıpalar. Düğümler çeker."""
    return Response(sink.read(), media_type="text/plain; charset=utf-8", headers={"X-Content-Type-Options": "nosniff"})


@router.get("/anchors/{height}/proof", dependencies=reads, response_class=Response)
async def anchor_proof(
    height: int = Path(ge=0, le=2**32 - 1), reader: AnchorReader = Depends(get_anchor_reader)
) -> Response:
    """`.ots` kanıtı: dosya özeti blok kimliğidir (`ots verify` ile doğrulanır)."""
    return Response(
        reader.proof(height),
        media_type="application/octet-stream",
        headers={
            "Content-Disposition": f'attachment; filename="fikrimdir-{height}.ots"',
            "X-Content-Type-Options": "nosniff",
        },
    )


@router.get("/mempool", response_model=Mempool, dependencies=reads)
async def mempool(svc: ChainService = Depends(get_chain_service)) -> Mempool:
    return await svc.mempool()


@router.post("/transactions", response_model=TxAccepted, status_code=202, dependencies=[Depends(write_limiter)])
async def submit_transaction(request: Request, svc: ChainService = Depends(get_chain_service)) -> TxAccepted:
    """Cüzdanın imzaladığı ham işlemi (ikili gövde) düğüme iletir. Sunucu imza üretmez, anahtar tutmaz."""
    return await svc.submit_tx(await request.body())
