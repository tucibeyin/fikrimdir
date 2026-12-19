#!/usr/bin/env bash
# setup_node2_offsite.sh — node2'de fikrimdir append-only offsite deposu, B' (YERELDEN çalışır)
# Kullanım: bash setup_node2_offsite.sh [--apply]
# node2 = teqlif PROD. Yalnızca EKLEMELİ: yeni dizin, htpasswd, yeni servis. SSH anahtarı EKLENMEZ.
# Sıra: bootstrap_nodeDE.sh -> wg_mesh_sync.sh (node2 ufw kuralları orada) -> sync_secrets.sh -> bu script.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"; source "$HERE/_common.sh"; parse_apply "$@"
ROOT="$(cd "$HERE/.." && pwd)"
# node2'de repo klonu yok (prod node, deploy key yok): unit'ler COMMIT EDİLMİŞ halleriyle stdin ile kurulur
[[ -z "$(git -C "$ROOT" status --porcelain -- node2/systemd)" ]] || die "node2/systemd commit edilmemiş; önce commit/push edin"

HASH=""
if (( APPLY )); then
  # restic-rest-server 0.13 apr1 özetini kabul etmez ("Invalid htpasswd entry"); {SHA} kabul eder. Parola 192 bit rastgele,
  # bu yüzden tuzsuz SHA1 yeterlidir ve özet WG üzerinden taşınır.
  SUM="$(ssh -o BatchMode=yes nodeDE 'printf %s "$(sudo cat /etc/fikrimdir/offsite-rest.pass)" | openssl dgst -sha1 -binary | base64')"
  [[ ${#SUM} -eq 28 ]] || die "htpasswd özeti üretilemedi (önce sync_secrets.sh)"
  HASH="{SHA}$SUM"
fi
if step "node2: restic-rest-server (yoksa apt), repo dizini 700, htpasswd (kullanıcı fikrimdir, yalnız özet)"; then
  # %q: özet uzak kabukta yorumlanmasın diye kaçırılır
  ssh -o BatchMode=yes node2 "sudo bash -s -- $(printf '%q' "$HASH")" <<'REMOTE'
set -euo pipefail
command -v restic-rest-server >/dev/null || { apt-get update -qq && apt-get install -y -qq restic-rest-server; }
install -d -o tucibeyin -g tucibeyin -m 700 /project/2g/backups/fikrimdir-restic /etc/fikrimdir-offsite
printf 'fikrimdir:%s\n' "$1" | install -m 600 -o tucibeyin -g tucibeyin /dev/stdin /etc/fikrimdir-offsite/htpasswd
REMOTE
fi
if step "node2: unit'ler (rest servisi başlar; bakım timer'ı ilk yedekten SONRA etkinleştirilir)"; then
  for u in fikrimdir-offsite-rest.service fikrimdir-offsite-maint.service fikrimdir-offsite-maint.timer; do
    ssh -o BatchMode=yes node2 "sudo install -m 644 /dev/stdin /etc/systemd/system/$u" < "$ROOT/node2/systemd/$u"
  done
  ssh -o BatchMode=yes node2 'sudo systemctl daemon-reload && sudo systemctl enable fikrimdir-offsite-rest.service && sudo systemctl restart fikrimdir-offsite-rest.service && systemctl is-active fikrimdir-offsite-rest.service'
  log "İlk başarılı yedekten sonra: ssh node2 'sudo systemctl enable --now fikrimdir-offsite-maint.timer'"
fi
if step "doğrulama: nodeDE ve node102'den WG üzerinden 10.10.0.2:8200 (kimlik doğrulamasız 401 beklenir)"; then
  for h in nodeDE node102; do printf '%s -> ' "$h"; ssh -o BatchMode=yes "$h" "curl -s -o /dev/null -w '%{http_code}\n' --max-time 5 http://10.10.0.2:8200/" || true; done
fi
