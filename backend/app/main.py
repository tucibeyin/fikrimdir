"""Uygulama fabrikası. Bağımlılıklar `lifespan` içinde kurulur, testlerde `create_app(gateway=...)` ile değiştirilir."""

import logging
from collections.abc import AsyncIterator
from contextlib import asynccontextmanager

import httpx
from fastapi import FastAPI

from app.api import health, rpc, summary_page
from app.api.errors import register_error_handlers
from app.api.ratelimit import TokenBuckets
from app.api.v1 import routes
from app.config import Settings, get_settings
from app.infrastructure.fkmd_gateway import FkmdGateway
from app.services.ports import ChainGateway


def create_app(settings: Settings | None = None, gateway: ChainGateway | None = None) -> FastAPI:
    settings = settings or get_settings()

    @asynccontextmanager
    async def lifespan(app: FastAPI) -> AsyncIterator[None]:
        client: httpx.AsyncClient | None = None
        if gateway is None:
            client = httpx.AsyncClient(base_url=settings.fkmd_rpc_url, timeout=settings.fkmd_timeout_s)
            app.state.gateway = FkmdGateway(client)
        try:
            yield
        finally:
            if client is not None:
                await client.aclose()

    prod = settings.environment == "production"
    app = FastAPI(
        title="fikrimdir API", version="1.0.0", lifespan=lifespan,
        docs_url=None if prod else "/api/docs", redoc_url=None, openapi_url=None if prod else "/api/openapi.json",
    )
    app.dependency_overrides[get_settings] = lambda: settings
    app.state.read_buckets = TokenBuckets(settings.rate_read_per_s, settings.rate_read_burst)
    app.state.write_buckets = TokenBuckets(settings.rate_write_per_s, settings.rate_write_burst)
    if gateway is not None:
        app.state.gateway = gateway
    register_error_handlers(app)
    app.include_router(health.router)
    app.include_router(routes.router)
    app.include_router(rpc.router)
    app.include_router(summary_page.router)
    return app


logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(name)s %(message)s")
app = create_app()
