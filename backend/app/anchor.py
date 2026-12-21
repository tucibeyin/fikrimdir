"""Çıpa işi giriş noktası: `python -m app.anchor` (systemd timer saatlik çalıştırır)."""

import asyncio
import logging

import httpx

from app.config import get_settings
from app.infrastructure.anchor_store import FileAnchorStore
from app.infrastructure.atomic_file import FileCheckpointSink
from app.infrastructure.bitcoin_headers import ExplorerBitcoinVerifier
from app.infrastructure.fkmd_gateway import FkmdGateway
from app.infrastructure.ots_stamper import OtsStamper
from app.services.anchor_service import AnchorJob


async def main() -> None:
    s = get_settings()
    async with httpx.AsyncClient(base_url=s.fkmd_rpc_url, timeout=s.fkmd_timeout_s) as client:
        job = AnchorJob(
            FkmdGateway(client),
            OtsStamper([c.strip() for c in s.ots_calendars.split(",") if c.strip()], s.ots_timeout_s),
            FileAnchorStore(s.anchor_dir),
            s.anchor_interval,
            s.anchor_depth,
            FileCheckpointSink(s.checkpoint_file) if s.checkpoint_file else None,
            s.checkpoint_depth,
            ExplorerBitcoinVerifier(
                [u.strip() for u in s.btc_header_sources.split(",") if u.strip()], s.btc_header_quorum, s.ots_timeout_s
            ),
        )
        await job.run_once()


if __name__ == "__main__":
    logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(name)s %(message)s")
    asyncio.run(main())
