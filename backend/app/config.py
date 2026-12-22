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
    # Bitcoin çıpası (OpenTimestamps): her `anchor_interval` blokta bir, tip en az `anchor_depth` blok ilerideyken
    # Tier-2 yedek betiği başarıyla bitince bu dosyaya dokunur; yaşı /api/backup ile izlenir (içerik yok, yalnız zaman)
    backup_ok_file: str = "/var/lib/fikrimdir/backup-ok"
    anchor_dir: str = "/var/lib/fikrimdir/anchors"
    anchor_interval: int = Field(default=36, ge=1)
    anchor_depth: int = Field(default=6, ge=0)
    # Bitcoin'de onaylı çıpalardan fkmd kontrol noktası dosyası üretilir (boş: üretilmez); uçtan en az bu kadar geride
    checkpoint_file: str = "/var/lib/fikrimdir/checkpoints.txt"
    checkpoint_depth: int = Field(default=100, ge=6)
    # Bitcoin başlık doğrulaması (bağımsız Esplora kaynakları, virgülle); en az `btc_header_quorum` kaynak uzlaşmalıdır
    btc_header_sources: str = "https://mempool.space/api,https://blockstream.info/api,https://mempool.emzy.de/api"
    btc_header_quorum: int = Field(default=2, ge=1)
    ots_calendars: str = "https://alice.btc.calendar.opentimestamps.org,https://bob.btc.calendar.opentimestamps.org"
    ots_timeout_s: float = Field(default=20.0, gt=0)
    # /zincir sayfası kabuğu (docs/build_site.py üretir; ortak üst/alt bilgi). Yoksa sade bir kabuk kullanılır.
    site_shell_path: str = "/var/www/fikrimdir.com/frontend/zincir.shell.html"
    max_tx_bytes: int = (12 << 20) + (1 << 20) + 96 * 1024 + 128 * 64 + 8192  # zincir MaxTxSize + imzalar (ikili)


@lru_cache
def get_settings() -> Settings:
    return Settings()
