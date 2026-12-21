from fastapi import Depends, Request

from app.config import Settings, get_settings
from app.infrastructure.anchor_store import FileAnchorStore
from app.infrastructure.atomic_file import FileCheckpointSink
from app.services.anchor_service import AnchorReader
from app.services.chain_service import ChainService
from app.services.proof_service import ProofService


def get_anchor_reader(settings: Settings = Depends(get_settings)) -> AnchorReader:
    return AnchorReader(FileAnchorStore(settings.anchor_dir))


def get_checkpoint_sink(settings: Settings = Depends(get_settings)) -> FileCheckpointSink:
    return FileCheckpointSink(settings.checkpoint_file)


def get_chain_service(request: Request, settings: Settings = Depends(get_settings)) -> ChainService:
    return ChainService(request.app.state.gateway, settings.max_tx_bytes)


def get_proof_service(
    request: Request, reader: AnchorReader = Depends(get_anchor_reader)
) -> ProofService:
    return ProofService(request.app.state.gateway, request.app.state.gateway, reader)
