#!/usr/bin/env bash
# tier2-lib.sh — node2'ye append-only restic için ortak yardımcılar (source edilir)
# B': node2'deki rest-server WG IP'sinde dinler (10.10.0.2:8200); WG şifreler, ufw yalnız izinli peer'e açar.
set -euo pipefail
NODE2_REST="${NODE2_REST:-http://10.10.0.2:8200/}"

t2_open() {
  export RESTIC_REPOSITORY="rest:${NODE2_REST}"
  export RESTIC_PASSWORD_FILE="/etc/fikrimdir/offsite-restic.pass"
  export RESTIC_REST_USERNAME="fikrimdir"
  RESTIC_REST_PASSWORD="$(cat /etc/fikrimdir/offsite-rest.pass)"; export RESTIC_REST_PASSWORD
  export RESTIC_CACHE_DIR="/var/lib/fikrimdir/tmp/restic-cache"
}
t2_close() { :; }   # tünel yok; arayüz uyumu için bırakıldı
t2_ensure_repo() { restic cat config >/dev/null 2>&1 || { echo "[tier2] repo init"; restic init >/dev/null; }; }
