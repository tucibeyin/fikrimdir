#!/usr/bin/env bash
# push_secrets_local.sh — YEREL secrets.env'deki değerleri node'lara /etc/fikrimdir/ altına BORUYLA yazar (YERELDEN çalışır)
# Kural: uzakta dosya VARSA dokunulmaz (üzerine yazılmaz). Değerler ekrana yazılmaz, argv'ye girmez.
# Sıra: gen_secrets_local.sh -> push_secrets_local.sh -> bootstrap_nodeDE.sh (mevcut dosyaları kullanır)
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"; source "$HERE/_common.sh"; parse_apply "$@"
LOCAL="$(cd "$HERE/.." && pwd)/secrets.env"
[[ -f "$LOCAL" ]] || die "secrets.env yok"
git -C "$HERE/.." check-ignore -q "$LOCAL" || die "secrets.env .gitignore'da DEĞİL"
get() { grep -E "^$1=" "$LOCAL" | head -1 | cut -d= -f2-; }
# anahtar | host | uzak dosya | mod | uzak mod
MAP=(
 "nodede_db_password|nodeDE|db.pass|raw|600" "nodede_redis_password|nodeDE|redis.pass|raw|600"
 "nodede_secret_key|nodeDE|secret_key|raw|600" "nodede_blob_token|nodeDE|blob_token|raw|600"
 "nodede_offsite_rest_password|nodeDE|offsite-rest.pass|raw|600" "nodede_offsite_restic_password|nodeDE|offsite-restic.pass|raw|600"
 "nodede_ledger_key_b64|nodeDE|ledger_ed25519|b64|600" "nodede_ledger_pub|nodeDE|ledger_ed25519.pub|b64|644"
 "nodede_blob_token|node102|blob_token|raw|600" "nodede_offsite_rest_password|node102|offsite-rest.pass|raw|600"
 "nodede_offsite_restic_password|node102|offsite-restic.pass|raw|600"
 "node102_witness_key_b64|node102|witness_ed25519|b64|600" "node102_witness_pub|node102|witness_ed25519.pub|b64|644"
)
for row in "${MAP[@]}"; do
  IFS='|' read -r key host file mode rmode <<<"$row"
  [[ -n "$(get "$key")" ]] || { log "yerelde boş (atlandı): $key"; continue; }
  if ssh -o BatchMode=yes "$host" "sudo test -e /etc/fikrimdir/$file" 2>/dev/null; then log "uzakta var, dokunulmadı: $host:$file"; continue; fi
  if step "yaz: $key -> $host:/etc/fikrimdir/$file ($rmode)"; then
    ssh -o BatchMode=yes "$host" 'sudo install -d -o tucibeyin -g tucibeyin -m 700 /etc/fikrimdir'
    if [[ "$mode" == b64 ]]; then get "$key" | base64 -d; else printf '%s\n' "$(get "$key")"; fi \
      | ssh -o BatchMode=yes "$host" "sudo install -m $rmode -o tucibeyin -g tucibeyin /dev/stdin /etc/fikrimdir/$file"
  fi
done
