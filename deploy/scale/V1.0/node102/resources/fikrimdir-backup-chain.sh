#!/usr/bin/env bash
# fikrimdir-backup-chain.sh — node102: zincir veritabanı -> node2 (append-only restic, WG)
# fkmd RPC /snapshot (yalnızca yerel) bbolt'tan tutarlı bir kopya verir; düğüm durdurulmaz. Kopya geçici dizine yazılır,
# restic yedekler, kopya silinir. tucibeyin olarak çalışır (systemd).
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$HERE/../../scripts/tier2-lib.sh"

STAGE=/mnt/data/fikrimdir/backup-stage
mkdir -p "$STAGE" /var/lib/fikrimdir/tmp
trap 'rm -f "$STAGE/chain.db"' EXIT
t2_open; t2_ensure_repo

echo "[chain] snapshot"
curl -sf --max-time 1800 http://127.0.0.1:7718/snapshot -o "$STAGE/chain.db"
[[ -s "$STAGE/chain.db" ]] || { echo "[chain] boş snapshot" >&2; exit 1; }
echo "[chain] restic ($(stat -c %s "$STAGE/chain.db") bayt)"
restic backup --tag chain --host node102 "$STAGE/chain.db"
echo "[chain] OK $(date -Iseconds)"
