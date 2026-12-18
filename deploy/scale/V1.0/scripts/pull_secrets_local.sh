#!/usr/bin/env bash
# pull_secrets_local.sh — node'lardaki fikrimdir secret'larını YEREL secrets.env'e yedekler (YERELDEN çalışır)
# Kullanım: bash pull_secrets_local.sh [--apply]
# Dry-run: yalnızca hangi anahtarların uzakta VAR olduğunu söyler, değer okumaz.
# --apply: değerleri ssh ile okur, secrets.env'e yazar (mod 600). Değerler ASLA ekrana yazılmaz.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"; source "$HERE/_common.sh"; parse_apply "$@"
LOCAL="$(cd "$HERE/.." && pwd)/secrets.env"
[[ -f "$LOCAL" ]] || { cp "$(dirname "$LOCAL")/secrets.env.template" "$LOCAL"; chmod 600 "$LOCAL"; }
git -C "$HERE/.." check-ignore -q "$LOCAL" || die "secrets.env .gitignore'da DEĞİL; durduruldu"

# harita: yerel_anahtar | host | uzak_dosya | mod (raw: tek satır metin, b64: dosya içeriği base64)
MAP=(
  "nodede_db_password|nodeDE|/etc/fikrimdir/db.pass|raw"
  "nodede_redis_password|nodeDE|/etc/fikrimdir/redis.pass|raw"
  "nodede_secret_key|nodeDE|/etc/fikrimdir/secret_key|raw"
  "nodede_blob_token|nodeDE|/etc/fikrimdir/blob_token|raw"
  "nodede_offsite_rest_password|nodeDE|/etc/fikrimdir/offsite-rest.pass|raw"
  "nodede_offsite_restic_password|nodeDE|/etc/fikrimdir/offsite-restic.pass|raw"
  "nodede_ledger_key_b64|nodeDE|/etc/fikrimdir/ledger_ed25519|b64"
  "nodede_ledger_pub|nodeDE|/etc/fikrimdir/ledger_ed25519.pub|b64"
  "node102_witness_key_b64|node102|/etc/fikrimdir/witness_ed25519|b64"
  "node102_witness_pub|node102|/etc/fikrimdir/witness_ed25519.pub|b64"
)
TMP="$(mktemp)"; trap 'rm -f "${TMP:?}"' EXIT; chmod 600 "$TMP"
for row in "${MAP[@]}"; do
  IFS='|' read -r key host path mode <<<"$row"
  if ! ssh -o BatchMode=yes "$host" "sudo test -f $path" 2>/dev/null; then log "yok (atlandı): $key  [$host:$path]"; continue; fi
  if step "oku: $key  [$host:$path]"; then
    if [[ "$mode" == b64 ]]; then val="$(ssh -o BatchMode=yes "$host" "sudo base64 -w0 $path")"
    else val="$(ssh -o BatchMode=yes "$host" "sudo cat $path" | tr -d '\n')"; fi
    printf '%s=%s\n' "$key" "$val" >> "$TMP"
  fi
done
# WG public key'ler (gizli değil)
if step "oku: nodede_wg_pubkey, node102_wg_pubkey"; then
  printf 'nodede_wg_pubkey=%s\n'  "$(ssh -o BatchMode=yes nodeDE  'sudo wg show wg0 public-key')" >> "$TMP"
  printf 'node102_wg_pubkey=%s\n' "$(ssh -o BatchMode=yes node102 'sudo wg show wg0 public-key')" >> "$TMP"
fi
if (( APPLY )) && [[ -s "$TMP" ]]; then
  python3 - "$LOCAL" "$TMP" <<'PY'
import sys, re
local, tmp = sys.argv[1], sys.argv[2]
new = dict(l.rstrip("\n").split("=", 1) for l in open(tmp) if "=" in l)
out, seen = [], set()
for line in open(local):
    m = re.match(r"^([a-z0-9_]+)=", line)
    if m and m.group(1) in new:
        k = m.group(1); comment = ""
        if "#" in line.split("=", 1)[1] and k.endswith("password"): pass
        out.append(f"{k}={new[k]}\n"); seen.add(k)
    else:
        out.append(line)
for k, v in new.items():
    if k not in seen: out.append(f"{k}={v}\n")
open(local, "w").write("".join(out))
print(f"[fikrimdir] {len(new)} anahtar yazıldı -> {local} (değerler gösterilmedi)")
PY
  chmod 600 "$LOCAL"
fi
