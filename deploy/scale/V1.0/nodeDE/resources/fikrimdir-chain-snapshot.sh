#!/usr/bin/env bash
# fikrimdir-chain-snapshot.sh — nodeDE: yerel fkmd'den tutarlı bir chain.db kopyası (RPC /snapshot, düğüm durmaz) alır.
# Çıktı /var/lib/fikrimdir/backup/chain.db (atomik: önce .new, sonra mv). Bu dizin iki yedek katmanına girer:
#   tier-1: nodeDE-backup (projects.conf fikrimdir satırı) -> node102 HDD /mnt/data/projects/fikrimdir
#   tier-2: fikrimdir-backup-tier2.sh (etiket chain)       -> node2 /project/2g/backups/fikrimdir-restic
set -euo pipefail
D=/var/lib/fikrimdir/backup
install -d -m 750 "$D"
curl -fsS --max-time 120 http://127.0.0.1:7718/snapshot -o "$D/chain.db.new"
[[ -s "$D/chain.db.new" ]] || { echo "[snapshot] boş dosya"; rm -f "$D/chain.db.new"; exit 1; }
mv -f "$D/chain.db.new" "$D/chain.db"
echo "[snapshot] OK $(date -Iseconds) $(stat -c %s "$D/chain.db") bayt"
