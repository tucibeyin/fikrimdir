#!/usr/bin/env bash
# fikrimdir-backup-tier2.sh — nodeDE: yeniden üretilemeyen veri -> node2 (append-only restic, WG)
# tucibeyin olarak çalışır (systemd). Zincir: canlı bbolt dosyası değil, fkmd /snapshot ile alınan tutarlı kopya yedeklenir
# (fikrimdir-chain-snapshot.sh); node102 ayrıca kendi kopyasını bağımsız yedekler (host farklı, etiket chain). Yedeklenenler:
#   anchors  : Bitcoin çıpa kanıtları (.ots), başka yerden üretilemez
#   chain    : zincir veritabanı anlık görüntüsü (nodeDE fkmd), tier-1 ile aynı dosya
#   config   : /etc/fikrimdir (secret'lar dahil; restic şifreler)
# PostgreSQL şu an kullanılmadığı için dump alınmaz; kullanılmaya başlayınca burada pg_dump adımı eklenir.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$HERE/../../scripts/tier2-lib.sh"

mkdir -p /var/lib/fikrimdir/tmp
t2_open; t2_ensure_repo

if [[ -d /var/lib/fikrimdir/anchors ]] && [[ -n "$(ls -A /var/lib/fikrimdir/anchors 2>/dev/null)" ]]; then
  echo "[tier2] anchors"
  restic backup --skip-if-unchanged --tag anchors --host nodeDE /var/lib/fikrimdir/anchors
fi

echo "[tier2] chain"
"$HERE/fikrimdir-chain-snapshot.sh"
restic backup --skip-if-unchanged --tag chain --host nodeDE /var/lib/fikrimdir/backup

echo "[tier2] config"
restic backup --skip-if-unchanged --tag config --host nodeDE /etc/fikrimdir \
  --exclude /etc/fikrimdir/offsite-rest.pass --exclude /etc/fikrimdir/offsite-restic.pass \
  --exclude /etc/fikrimdir/nginx-fikrimdir.com.bak
touch /var/lib/fikrimdir/backup-ok  # izleme: /api/backup yaşını okur (içerik yok)
echo "[tier2] OK $(date -Iseconds)"
