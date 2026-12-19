#!/usr/bin/env bash
# setup_api_nodeDE.sh — nodeDE'de FastAPI API'yi (fikrimdir-api) ve nginx /api bloğunu kurar. YEREL makineden çalışır.
# Varsayılan DRY-RUN; değişiklik için --apply. Önkoşul: değişiklikler GitHub'a push'lanmış olmalı.
# İdempotent: tekrar çalıştırmak güvenlidir. Başka projelerin dosyalarına dokunmaz (yalnızca fikrimdir'e ait).
# Sıra (kesinti en aza iner): git pull + nginx (frontend kökü) aynı oturumda → venv → env → unit → servis → sağlık.
set -euo pipefail
source "$(dirname "$0")/_common.sh"
parse_apply "$@"
N=nodeDE
WEB=/var/www/fikrimdir.com
D=$WEB/deploy/scale/V1.0

probe() { ssh "$N" 'timeout 5 bash -c "</dev/tcp/10.10.0.99/3100"' 2>/dev/null && echo ok || echo FAIL; }
log "önce nodeMonitor probu: $(probe)"
[[ -z "$(git -C "$(dirname "$0")" status --porcelain -- ../../../../backend ../../../../frontend ..)" ]] || die "commit edilmemiş değişiklik var; önce commit ve push"

step "$N: git pull --ff-only (2gai anahtarı) ve nginx: kök frontend/, /api/ bloğu (yedek /etc/fikrimdir/nginx-fikrimdir.com.bak)" && ssh "$N" "
  set -e
  sudo cp -n /etc/nginx/sites-available/fikrimdir.com /etc/fikrimdir/nginx-fikrimdir.com.bak
  sudo -u 2gai git -c safe.directory=$WEB -C $WEB pull --ff-only
  sudo install -m 644 $D/nginx-fikrimdir.conf /etc/nginx/sites-available/fikrimdir.com
  if sudo nginx -t; then sudo systemctl reload nginx; else sudo cp /etc/fikrimdir/nginx-fikrimdir.com.bak /etc/nginx/sites-available/fikrimdir.com; echo 'nginx testi başarısız, geri alındı'; exit 1; fi"
step "$N: venv ve bağımlılıklar ($WEB/venv)" && ssh "$N" "cd $WEB && { [ -d venv ] || python3 -m venv venv; } && venv/bin/pip install -q -r backend/requirements.txt"
step "$N: /etc/fikrimdir/fikrimdir.env: FKMD_RPC_URL ve hız sınırı anahtarları (yoksa eklenir, secret'lara dokunulmaz)" && ssh "$N" '
  for kv in FKMD_RPC_URL=http://127.0.0.1:7718 RATE_READ_PER_S=10 RATE_READ_BURST=40 RATE_WRITE_PER_S=0.5 RATE_WRITE_BURST=5; do
    k=${kv%%=*}; grep -q "^$k=" /etc/fikrimdir/fikrimdir.env || echo "$kv" >> /etc/fikrimdir/fikrimdir.env
  done'
step "$N: fikrimdir-restart (repodaki sürüm) ve fikrimdir-api.service ve çıpa timer'ını kur; eski worker/ledger unit'leri kaldır" && ssh "$N" "
  sudo install -m 755 $WEB/deploy/scale/V1.0/fikrimdir-restart.sh /usr/local/sbin/fikrimdir-restart
  sudo install -m 644 $D/nodeDE/systemd/fikrimdir-api.service /etc/systemd/system/fikrimdir-api.service
  sudo rm -f /etc/systemd/system/fikrimdir-worker.service /etc/systemd/system/fikrimdir-ledger.service
  sudo install -m 644 $D/nodeDE/systemd/fikrimdir-anchor.service $D/nodeDE/systemd/fikrimdir-anchor.timer /etc/systemd/system/
  install -d -m 750 /var/lib/fikrimdir/anchors
  sudo systemctl daemon-reload && sudo systemctl enable fikrimdir-api && sudo systemctl restart fikrimdir-api
  sudo systemctl enable --now fikrimdir-anchor.timer"
if (( APPLY )); then
  sleep 3
  ssh "$N" 'systemctl is-active fikrimdir-api; curl -fsS http://127.0.0.1:8210/api/health; echo; curl -fsS http://127.0.0.1:8210/api/v1/chain/status; echo'
  log "genel erişim: $(curl -s -o /dev/null -w '%{http_code}' https://fikrimdir.com/) (/) ve $(curl -s -o /dev/null -w '%{http_code}' https://fikrimdir.com/api/v1/chain/status) (/api/v1/chain/status)"
  log "sonra nodeMonitor probu: $(probe)"
fi
