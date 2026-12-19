"""Ortam tabanlı yapılandırma. Secret içermez; systemd EnvironmentFile'dan okunur."""

from functools import lru_cache

from pydantic import Field
from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    # extra="ignore": ortak /etc/fikrimdir/fikrimdir.env'deki ilgisiz anahtarlar yok sayılır.
    model_config = SettingsConfigDict(env_file=None, extra="ignore", case_sensitive=False)

    environment: str = "development"
    fkmd_rpc_url: str = "http://127.0.0.1:7718"
    fkmd_timeout_s: float = Field(default=10.0, gt=0)
    # Hız sınırı (istemci IP başına, işlem/saniye ve ani yük). Tek süreç içi; nginx limit_req ilk katmandır.
    rate_read_per_s: float = Field(default=10.0, gt=0)
    rate_read_burst: int = Field(default=40, ge=1)
    rate_write_per_s: float = Field(default=0.5, gt=0)
    rate_write_burst: int = Field(default=5, ge=1)
    max_tx_hex_chars: int = 2 * (1 << 20) + 2 * 96 * 1024 + 2 * 128 * 64 + 8192  # zincir MaxTxSize + imzalar, hex


@lru_cache
def get_settings() -> Settings:
    return Settings()
