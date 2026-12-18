#!/usr/bin/env bash
# sync_secrets.sh — secret'ları node'lar arasında BORUYLA taşır (YERELDEN çalışır; değerler ekrana yazılmaz, diske inmez)
# Taşınanlar: blob_token (nodeDE->node102), offsite-rest.pass + offsite-restic.pass (nodeDE->node102),
#             restic.pass (nodeDE->node2, bakım için). Yoksa nodeDE'de üretilir.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"; source "$HERE/_common.sh"; parse_apply "$@"

if step "nodeDE: offsite-rest.pass ve offsite-restic.pass (yoksa) üret"; then
  ssh -o BatchMode=yes nodeDE sudo bash -s <<'REMOTE'
set -euo pipefail
for f in offsite-rest.pass offsite-restic.pass; do
  [[ -f /etc/fikrimdir/$f ]] || openssl rand -hex 24 | install -m 600 -o tucibeyin -g tucibeyin /dev/stdin /etc/fikrimdir/$f
done
REMOTE
fi
pipe() { # pipe <kaynak-dosya> <hedef-host> <hedef-yol> <hedef-sahip>
  ssh -o BatchMode=yes nodeDE "sudo cat /etc/fikrimdir/$1" | ssh -o BatchMode=yes "$2" "sudo install -m 600 -o $4 -g $4 /dev/stdin $3"
}
if step "boru: blob_token, offsite-rest.pass, offsite-restic.pass -> node102:/etc/fikrimdir/"; then
  pipe blob_token node102 /etc/fikrimdir/blob_token tucibeyin
  pipe offsite-rest.pass node102 /etc/fikrimdir/offsite-rest.pass tucibeyin
  pipe offsite-restic.pass node102 /etc/fikrimdir/offsite-restic.pass tucibeyin
fi
if step "boru: offsite-restic.pass -> node2:/etc/fikrimdir-offsite/restic.pass (bakım anahtarı)"; then
  ssh -o BatchMode=yes node2 'sudo install -d -o tucibeyin -g tucibeyin -m 700 /etc/fikrimdir-offsite'
  pipe offsite-restic.pass node2 /etc/fikrimdir-offsite/restic.pass tucibeyin
fi
log "Tamam. Restic parolasının bir kopyasını parola yöneticinize ALIN: ssh nodeDE 'sudo cat /etc/fikrimdir/offsite-restic.pass'"
