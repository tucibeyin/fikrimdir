"""Herkese açık zincir özeti: botlar ve LLM'ler için betiksiz sayfanın verisi (sunum: `app/api/summary_page.py`)."""

from dataclasses import dataclass

from app.domain.models import Anchor, Block, ChainStatus
from app.services.anchor_service import AnchorReader
from app.services.chain_service import ChainService

RECENT = 10
ANCHORS = 6


@dataclass(frozen=True)
class ChainSummary:
    status: ChainStatus
    blocks: list[Block]
    anchors: list[Anchor]
    generated_at: int  # unix saniye


class SummaryService:
    def __init__(self, chain: ChainService, anchors: AnchorReader) -> None:
        self._chain = chain
        self._anchors = anchors

    async def build(self, now: int) -> ChainSummary:
        return ChainSummary(
            status=await self._chain.status(),
            blocks=await self._chain.recent_blocks(RECENT),
            anchors=self._anchors.list()[:ANCHORS],
            generated_at=now,
        )
