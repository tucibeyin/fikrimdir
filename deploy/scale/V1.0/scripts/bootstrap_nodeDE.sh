#!/usr/bin/env bash
# bootstrap_nodeDE.sh — nodeDE üzerinde fikrimdir bileşenleri (nodeDE'de çalıştırılır)
# Kullanım: sudo bash bootstrap_nodeDE.sh [--apply]
# Yapar: dizinler, secret üretimi, PG rolü+db (fikrimdir), redis-fikrimdir, systemd unit kurulumu.
# Yapmaz: uygulama servislerini başlatmak (kod hazır olunca), nginx /api, ufw Cloudflare kısıtı.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"; source "$HERE/_common.sh"; parse_apply "$@"; need_root
ND="${V1}/nodeDE"
for b in psql redis-server openssl python3; do command -v "$b" >/dev/null || die "$b yok"; done
[[ -d "$ND" ]] || die "repo yok: $ND (önce git pull)"

if step "dizinler: ${ETC_DIR} (700), ${STATE_DIR}/{ledger,staging,tmp}, webroot sahipliği ${OS_USER}"; then
  install -d -o "$OS_USER" -g "$OS_USER" -m 700 "$ETC_DIR"
  install -d -o "$OS_USER" -g "$OS_USER" -m 750 "$STATE_DIR" "$STATE_DIR/ledger" "$STATE_DIR/staging" "$STATE_DIR/tmp"
  chown -R "$OS_USER:2gai" "$REPO_DIR"; chmod -R g+rwX "$REPO_DIR"   # 2gai grup erişimini korur
fi

if step "secret'lar (yoksa üretilir): db.pass, redis.pass, secret_key, blob_token, ledger_ed25519, fikrimdir.env"; then
  mk() { [[ -f "$ETC_DIR/$1" ]] || gen_secret | install -m 600 -o "$OS_USER" -g "$OS_USER" /dev/stdin "$ETC_DIR/$1"; }
  mk db.pass; mk redis.pass; mk secret_key; mk blob_token
  if [[ ! -f "$ETC_DIR/ledger_ed25519" ]]; then
    openssl genpkey -algorithm ed25519 -out "$ETC_DIR/ledger_ed25519"
    openssl pkey -in "$ETC_DIR/ledger_ed25519" -pubout -out "$ETC_DIR/ledger_ed25519.pub"
    chown "$OS_USER:$OS_USER" "$ETC_DIR"/ledger_ed25519*; chmod 600 "$ETC_DIR/ledger_ed25519"; chmod 644 "$ETC_DIR/ledger_ed25519.pub"
  fi
  if [[ ! -f "$ETC_DIR/fikrimdir.env" ]]; then
    sed -e "s|__DB_PASSWORD__|$(cat "$ETC_DIR/db.pass")|g" \
        -e "s|__REDIS_PASSWORD__|$(cat "$ETC_DIR/redis.pass")|g" \
        -e "s|__SECRET_KEY__|$(cat "$ETC_DIR/secret_key")|g" \
        -e "s|__BLOB_TOKEN__|$(cat "$ETC_DIR/blob_token")|g" \
        "$ND/resources/fikrimdir.env.template" | install -m 600 -o "$OS_USER" -g "$OS_USER" /dev/stdin "$ETC_DIR/fikrimdir.env"
  fi
fi

if step "PostgreSQL: rol 'fikrimdir' + veritabanı 'fikrimdir' (yoksa)"; then
  pw="$(cat "$ETC_DIR/db.pass")"
  if ! sudo -u postgres psql -Atc "select 1 from pg_roles where rolname='fikrimdir'" | grep -q 1; then
    sudo -u postgres psql -v ON_ERROR_STOP=1 <<SQL
CREATE ROLE fikrimdir LOGIN PASSWORD '${pw}' NOSUPERUSER NOCREATEDB NOCREATEROLE;
SQL
  fi
  if ! sudo -u postgres psql -Atc "select 1 from pg_database where datname='fikrimdir'" | grep -q 1; then
    sudo -u postgres psql -v ON_ERROR_STOP=1 <<SQL
CREATE DATABASE fikrimdir OWNER fikrimdir;
REVOKE ALL ON DATABASE fikrimdir FROM PUBLIC;
GRANT CONNECT ON DATABASE fikrimdir TO fikrimdir;
SQL
  fi
  PGPASSWORD="$pw" psql -h 127.0.0.1 -U fikrimdir -d fikrimdir -Atc "select current_user, current_database()"
fi

if step "redis-fikrimdir: conf + ACL (default kapalı, kullanıcı fikrimdir) + unit"; then
  install -m 600 -o "$OS_USER" -g "$OS_USER" "$ND/resources/redis-fikrimdir.conf" "$ETC_DIR/redis.conf"
  h="$(printf %s "$(cat "$ETC_DIR/redis.pass")" | sha256sum | cut -d' ' -f1)"
  printf 'user default off\nuser fikrimdir on #%s ~* &* +@all -flushall -flushdb -debug -config -shutdown\n' "$h" \
    | install -m 600 -o "$OS_USER" -g "$OS_USER" /dev/stdin "$ETC_DIR/redis.acl"
fi

if step "systemd unit'leri kurulur (yalnızca redis-fikrimdir başlatılır)"; then
  install -m 644 "$ND"/systemd/*.service /etc/systemd/system/
  systemctl daemon-reload
  systemctl enable --now redis-fikrimdir.service
  sleep 1
  sudo -u "$OS_USER" env REDISCLI_AUTH="$(cat "$ETC_DIR/redis.pass")" \
    redis-cli -s /run/redis-fikrimdir/redis.sock --user fikrimdir ping
  log "fikrimdir-api/worker/ledger kuruldu ama ENABLE EDİLMEDİ (uygulama kodu hazır olunca)."
fi
log "Bitti. ${APPLY} (1=uygulandı, 0=dry-run)."
