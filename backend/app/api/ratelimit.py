"""İstemci IP başına belirteç kovası. Tek süreç içidir (servis tek worker çalışır); ilk katman nginx limit_req'dir."""

import time
from collections import OrderedDict
from dataclasses import dataclass

from fastapi import Depends, HTTPException, Request

from app.config import Settings, get_settings


@dataclass
class _Bucket:
    tokens: float
    stamp: float


class TokenBuckets:
    def __init__(self, rate_per_s: float, burst: int, max_keys: int = 10_000) -> None:
        self._rate, self._burst, self._max = rate_per_s, float(burst), max_keys
        self._b: OrderedDict[str, _Bucket] = OrderedDict()

    def allow(self, key: str, now: float | None = None) -> bool:
        now = time.monotonic() if now is None else now
        b = self._b.get(key)
        if b is None:
            b = _Bucket(self._burst, now)
            self._b[key] = b
            if len(self._b) > self._max:  # en eski anahtarı at (bellek sınırı)
                self._b.popitem(last=False)
        else:
            self._b.move_to_end(key)
        b.tokens = min(self._burst, b.tokens + (now - b.stamp) * self._rate)
        b.stamp = now
        if b.tokens >= 1.0:
            b.tokens -= 1.0
            return True
        return False


def _client_key(request: Request) -> str:
    return request.client.host if request.client else "unknown"


def _enforce(buckets: TokenBuckets, request: Request) -> None:
    if not buckets.allow(_client_key(request)):
        raise HTTPException(status_code=429, detail="çok fazla istek", headers={"Retry-After": "2"})


def read_limiter(request: Request, settings: Settings = Depends(get_settings)) -> None:
    _enforce(request.app.state.read_buckets, request)


def write_limiter(request: Request, settings: Settings = Depends(get_settings)) -> None:
    _enforce(request.app.state.write_buckets, request)
