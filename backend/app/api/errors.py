"""Alan hatalarını HTTP yanıtlarına eşler. İç ayrıntı (yığın, URL) istemciye sızmaz."""

import logging

from fastapi import FastAPI, Request
from fastapi.responses import JSONResponse

from app.domain.errors import ChainUnavailableError, InvalidInputError, NotFoundError, TransactionRejectedError

log = logging.getLogger("fikrimdir.api")

_STATUS: dict[type[Exception], int] = {
    InvalidInputError: 400,
    NotFoundError: 404,
    TransactionRejectedError: 422,
    ChainUnavailableError: 503,
}


def register_error_handlers(app: FastAPI) -> None:
    for exc_type, code in _STATUS.items():
        app.add_exception_handler(exc_type, _make_handler(code))


def _make_handler(code: int):
    async def handler(request: Request, exc: Exception) -> JSONResponse:
        if code >= 500:
            log.warning("%s %s -> %s: %s", request.method, request.url.path, code, exc)
        return JSONResponse(status_code=code, content={"error": str(exc)})

    return handler
