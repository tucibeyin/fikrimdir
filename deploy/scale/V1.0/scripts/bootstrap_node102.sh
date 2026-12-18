#!/usr/bin/env bash
# bootstrap_node102.sh — node102 üzerinde fikrimdir bileşenleri (node102'de çalıştırılır)
# Kullanım: sudo bash bootstrap_node102.sh [--apply]
# Ön koşullar: /var/www/fikrimdir.com repo klonu (deploy key ile), nodeDE'den blob_token aktarımı (sync_secrets.sh),
#              WG peer'i (wg_mesh_sync.sh). Servisleri BAŞLATMAZ (kod hazır olunca).
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"; source "$HERE/_common.sh"; parse_apply "$@"; need_root
N1="${V1}/node102"
[[ -d "$N1" ]] || die "repo yok: $N1 — önce: git clone git@github.com:tucibeyin/fikrimdir.git ${REPO_DIR} (tucibeyin, deploy key)"
[[ -d /mnt/data/media/fikrimdir ]] || die "/mnt/data/media/fikrimdir yok"

if step "dizinler: ${ETC_DIR}, ${STATE_DIR}/tmp, /mnt/data/fikrimdir-witness; media sahipliği ${OS_USER}:2gai (setgid)"; then
  install -d -o "$OS_USER" -g "$OS_USER" -m 700 "$ETC_DIR"
  install -d -o "$OS_USER" -g "$OS_USER" -m 750 "$STATE_DIR" "$STATE_DIR/tmp"
  install -d -o "$OS_USER" -g "$OS_USER" -m 750 /mnt/data/fikrimdir-witness
  chown -R "$OS_USER:2gai" /mnt/data/media/fikrimdir; chmod 2775 /mnt/data/media/fikrimdir
fi
if step "witness imza anahtarı (yoksa) + blob.env/witness.env"; then
  if [[ ! -f "$ETC_DIR/witness_ed25519" ]]; then
    openssl genpkey -algorithm ed25519 -out "$ETC_DIR/witness_ed25519"
    openssl pkey -in "$ETC_DIR/witness_ed25519" -pubout -out "$ETC_DIR/witness_ed25519.pub"
    chown "$OS_USER:$OS_USER" "$ETC_DIR"/witness_ed25519*; chmod 600 "$ETC_DIR/witness_ed25519"
  fi
  [[ -f "$ETC_DIR/blob_token" ]] || die "blob_token yok — scripts/sync_secrets.sh --apply çalıştır"
  printf 'BLOB_TOKEN=%s\n' "$(cat "$ETC_DIR/blob_token")" | install -m 600 -o "$OS_USER" -g "$OS_USER" /dev/stdin "$ETC_DIR/blob.env"
  printf 'WITNESS_KEY_PATH=%s\nLEDGER_EXPORT_URL=http://%s:%s\n' "$ETC_DIR/witness_ed25519" "$NODEDE_WG" "$LEDGER_EXPORT_PORT" \
    | install -m 600 -o "$OS_USER" -g "$OS_USER" /dev/stdin "$ETC_DIR/witness.env"
fi
if step "systemd unit'leri kurulur (enable EDİLMEZ)"; then
  install -m 644 "$N1"/systemd/*.service "$N1"/systemd/*.timer /etc/systemd/system/
  systemctl daemon-reload
  log "witness pubkey (genesis'e ve dokümana işlenecek):"; cat "$ETC_DIR/witness_ed25519.pub"
fi
