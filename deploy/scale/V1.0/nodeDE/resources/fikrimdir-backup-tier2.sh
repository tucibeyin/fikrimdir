#!/usr/bin/env bash
# fikrimdir-backup-tier2.sh — nodeDE: yeniden üretilemeyen veri -> node2 (append-only restic, WG)
# tucibeyin olarak çalışır (systemd). Zincir verisi YEDEKLENMEZ: ağın her düğümünde kopyası vardır ve bbolt dosyasının
# canlı kopyası tutarsız olabilir; node102 zincir veritabanını kendi timer'ıyla (fkmd /snapshot) yedekler. Yedeklenenler:
#   anchors  : Bitcoin çıpa kanıtları (.ots), başka yerden üretilemez
#   config   : /etc/fikrimdir (secret'lar dahil; restic şifreler)
# PostgreSQL şu an kullanılmadığı için dump alınmaz; kullanılmaya başlayınca burada pg_dump adımı eklenir.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$HERE/../../scripts/tier2-lib.sh"

mkdir -p /var/lib/fikrimdir/tmp
t2_open; t2_ensure_repo

if [[ -d /var/lib/fikrimdir/anchors ]] && [[ -n "$(ls -A /var/lib/fikrimdir/anchors 2>/dev/null)" ]]; then
  echo "[tier2] anchors"
  restic backup --tag anchors --host nodeDE /var/lib/fikrimdir/anchors
fi

echo "[tier2] config"
restic backup --tag config --host nodeDE /etc/fikrimdir \
  --exclude /etc/fikrimdir/offsite-rest.pass --exclude /etc/fikrimdir/offsite-restic.pass \
  --exclude /etc/fikrimdir/nginx-fikrimdir.com.bak
echo "[tier2] OK $(date -Iseconds)"
