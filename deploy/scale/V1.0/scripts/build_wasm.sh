#!/usr/bin/env bash
# build_wasm.sh — tarayıcı cüzdanını (chain/cmd/fkmwasm) nodeD'de derler, frontend/assets/wallet/ altına indirir.
# YEREL makineden çalışır (Go yalnız nodeD'de kurulu). Varsayılan DRY-RUN. SHA-256 wallet.sha256'ya yazılır.
# wasm_exec.js, derleyen Go sürümünün kendisinden alınır (sürümler birebir eşleşmelidir).
set -euo pipefail
source "$(dirname "$0")/_common.sh"
parse_apply "$@"
ROOT="$(cd "$(dirname "$0")/../../../.." && pwd)"
OUT="$ROOT/frontend/assets/wallet"
REMOTE='export PATH=$PATH:/usr/local/go/bin GOTOOLCHAIN=local; cd ~/chain-dev/chain'

step "chain/ → nodeD:~/chain-dev (testdata hariç)" && {
  find "$ROOT/chain" -name '._*' -delete
  tar --no-xattrs --exclude=testdata -C "$ROOT" -cf - chain | ssh nodeD 'mkdir -p ~/chain-dev && cd ~/chain-dev && tar -xf -'
}
step "nodeD: GOOS=js GOARCH=wasm derle (-trimpath -s -w)" && \
  ssh nodeD "$REMOTE && GOOS=js GOARCH=wasm go build -trimpath -ldflags '-s -w' -o /tmp/fkm.wasm ./cmd/fkmwasm"
step "indir: fkm.wasm ve wasm_exec.js (ssh borusu, scp değil)" && {
  mkdir -p "$OUT"
  ssh nodeD 'cat /tmp/fkm.wasm' > "$OUT/fkm.wasm"
  ssh nodeD 'export PATH=$PATH:/usr/local/go/bin; cat "$(go env GOROOT)/lib/wasm/wasm_exec.js"' > "$OUT/wasm_exec.js"
  [[ -s "$OUT/fkm.wasm" && -s "$OUT/wasm_exec.js" ]] || die "boş dosya indi"
  (cd "$OUT" && shasum -a 256 fkm.wasm | cut -d' ' -f1 > wallet.sha256)
  log "fkm.wasm sha256: $(cat "$OUT/wallet.sha256")"
}
