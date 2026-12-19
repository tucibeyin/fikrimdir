from fastapi import Depends, Request

from app.config import Settings, get_settings
from app.services.chain_service import ChainService


def get_chain_service(request: Request, settings: Settings = Depends(get_settings)) -> ChainService:
    return ChainService(request.app.state.gateway, settings.max_tx_hex_chars)
