#!/usr/bin/env bash
# gen_secrets_local.sh — secrets.env içindeki BOŞ secret'ları YERELDE üretir (hiçbir node'a dokunmaz)
# Kullanım: bash gen_secrets_local.sh [--apply]
# Mevcut dolu değerler asla değiştirilmez. Değerler ekrana yazılmaz. Sonra: push_secrets_local.sh ile node'lara gönderilir.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"; source "$HERE/_common.sh"; parse_apply "$@"
LOCAL="$(cd "$HERE/.." && pwd)/secrets.env"
[[ -f "$LOCAL" ]] || { cp "$(dirname "$LOCAL")/secrets.env.template" "$LOCAL"; chmod 600 "$LOCAL"; }
git -C "$HERE/.." check-ignore -q "$LOCAL" || die "secrets.env .gitignore'da DEĞİL; durduruldu"
get() { grep -E "^$1=" "$LOCAL" | head -1 | cut -d= -f2-; }
set_kv() { # set_kv anahtar değer  (değer komut satırında görünmesin diye stdin'den python ile yazılır)
  printf '%s' "$2" | python3 -I -c '
import sys,re
k=sys.argv[1]; v=sys.stdin.read(); p=sys.argv[2]
s=open(p).read(); pat=re.compile(r"^"+re.escape(k)+r"=.*$",re.M)
s=pat.sub(lambda m:k+"="+v,s) if pat.search(s) else s.rstrip("\n")+"\n"+k+"="+v+"\n"
open(p,"w").write(s)' "$1" "$LOCAL"
}
for k in nodede_db_password nodede_redis_password nodede_secret_key nodede_blob_token nodede_offsite_rest_password nodede_offsite_restic_password; do
  if [[ -z "$(get $k)" ]] && step "üret: $k"; then set_kv "$k" "$(gen_secret)"; fi
done
genkey() { # genkey <prefix>  -> prefix_key_b64 / prefix_pub (PEM'ler base64 tek satır)
  local p="$1" kk="$2" pk="$3" d; d="$(mktemp -d)"
  openssl genpkey -algorithm ed25519 -out "$d/k" 2>/dev/null; openssl pkey -in "$d/k" -pubout -out "$d/p" 2>/dev/null
  set_kv "$kk" "$(base64 < "$d/k" | tr -d '\n')"; set_kv "$pk" "$(base64 < "$d/p" | tr -d '\n')"
  rm -rf "${d:?}"
}
if [[ -z "$(get nodede_ledger_key_b64)" ]] && step "üret: ledger Ed25519 anahtar çifti"; then genkey x nodede_ledger_key_b64 nodede_ledger_pub; fi
if [[ -z "$(get node102_witness_key_b64)" ]] && step "üret: witness Ed25519 anahtar çifti"; then genkey x node102_witness_key_b64 node102_witness_pub; fi
chmod 600 "$LOCAL"; log "Tamam (WG pubkey'leri node'lardan pull_secrets_local.sh ile gelir)."
