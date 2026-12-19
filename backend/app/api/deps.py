from fastapi import Depends, Request

from app.config import Settings, get_settings
from app.infrastructure.anchor_store import FileAnchorStore
from app.services.anchor_service import AnchorReader
from app.services.chain_service import ChainService


def get_anchor_reader(settings: Settings = Depends(get_settings)) -> AnchorReader:
    return AnchorReader(FileAnchorStore(settings.anchor_dir))


def get_chain_service(request: Request, settings: Settings = Depends(get_settings)) -> ChainService:
    return ChainService(request.app.state.gateway, settings.max_tx_hex_chars)
