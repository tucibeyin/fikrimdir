#!/usr/bin/env bash
# fikrimdir-backup-tier2.sh — nodeDE: PG + ledger + yapılandırma -> node2 (append-only restic)
# tucibeyin olarak çalışır (systemd). Görseller node102'den yedeklenir (node102/resources/).
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$HERE/../../scripts/tier2-lib.sh"
set -a; source /etc/fikrimdir/fikrimdir.env; set +a

STAGE=/var/lib/fikrimdir/staging; mkdir -p "$STAGE" /var/lib/fikrimdir/tmp
cleanup() { t2_close; rm -f "${STAGE:?}/fikrimdir.dump"; }
trap cleanup EXIT
t2_open; t2_ensure_repo

echo "[tier2] pg_dump"
PGPASSWORD="$DB_PASSWORD" pg_dump -h 127.0.0.1 -U fikrimdir -Fc fikrimdir > "$STAGE/fikrimdir.dump"
restic backup --tag pg --host nodeDE "$STAGE/fikrimdir.dump"

if [[ -d /var/lib/fikrimdir/ledger ]] && [[ -n "$(ls -A /var/lib/fikrimdir/ledger 2>/dev/null)" ]]; then
  echo "[tier2] ledger"
  restic backup --tag ledger --host nodeDE /var/lib/fikrimdir/ledger
fi

echo "[tier2] config (secret'lar dahil; restic şifreler)"
restic backup --tag config --host nodeDE /etc/fikrimdir \
  --exclude /etc/fikrimdir/offsite-rest.pass --exclude /etc/fikrimdir/offsite-restic.pass
echo "[tier2] OK $(date -Iseconds)"
