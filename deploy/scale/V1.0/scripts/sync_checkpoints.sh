#!/usr/bin/env bash
# sync_checkpoints.sh — nodeDE'deki kontrol noktası dosyasını (Bitcoin'de onaylı çıpalar) diğer fkmd düğümlerine taşır.
# Kaynak: nodeDE:/var/lib/fikrimdir/checkpoints.txt (fikrimdir-anchor işi üretir). Düğümler dosyayı dakikada bir yeniden okur
# (fkmd -checkpoints); bu betik yalnız dosyayı yazar, fkmd'yi yeniden başlatmaz. Çalıştırma: yerelden (ssh ile), dry-run varsayılan.
# Dosya yalnızca "yükseklik kimlik" satırlarıdır; yazılmadan önce biçimi doğrulanır. SCP kullanılmaz (ssh borusu).
set -euo pipefail
source "$(dirname "$0")/_common.sh"
parse_apply "$@"

SRC_NODE=nodeDE
SRC=/var/lib/fikrimdir/checkpoints.txt
declare -A DEST=( [node102]=/etc/fikrimdir/checkpoints.txt [nodeM]=/fikrimdir/config/checkpoints.txt [nodeD]=/project/fikrimdir/config/checkpoints.txt )
SSH=(ssh -o ConnectTimeout=25 -o ServerAliveInterval=10)

body="$("${SSH[@]}" "$SRC_NODE" "cat $SRC" 2>/dev/null)" || die "kaynak dosya okunamadı ($SRC_NODE:$SRC)"
bad="$(printf '%s\n' "$body" | grep -vE '^(#.*|[0-9]+ [0-9a-f]{64})?$' || true)"
[[ -z "$bad" ]] || die "kaynakta geçersiz satır var"
n="$(printf '%s\n' "$body" | grep -cE '^[0-9]+ [0-9a-f]{64}$' || true)"
log "kaynak: $n kontrol noktası"

for node in "${!DEST[@]}"; do
  d="${DEST[$node]}"
  cur="$("${SSH[@]}" "$node" "cat $d 2>/dev/null" || true)"
  if [[ "$cur" == "$body" ]]; then log "$node: güncel"; continue; fi
  if step "$node: $d yazılıyor ($n nokta)"; then
    printf '%s\n' "$body" | "${SSH[@]}" "$node" "sudo tee $d.new >/dev/null && sudo chmod 644 $d.new && sudo mv $d.new $d"
  fi
done
