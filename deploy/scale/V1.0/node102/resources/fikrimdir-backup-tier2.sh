#!/usr/bin/env bash
# fikrimdir-backup-tier2.sh — node102: görseller + tanık verisi -> node2 (append-only restic)
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$HERE/../../scripts/tier2-lib.sh"
mkdir -p /var/lib/fikrimdir/tmp
trap t2_close EXIT
t2_open; t2_ensure_repo
restic backup --tag media --host node102 /mnt/data/media/fikrimdir
if [[ -d /mnt/data/fikrimdir-witness ]]; then restic backup --tag witness --host node102 /mnt/data/fikrimdir-witness; fi
echo "[tier2] OK $(date -Iseconds)"
