#!/usr/bin/env bash
# deploy_miner.sh — nodeD'ye fkmd madencisini kurar (mainnet). YEREL makineden çalışır. Varsayılan DRY-RUN.
# Kullanım: deploy_miner.sh [--apply] fkm1…(ödül adresi) ["madenci mesajı"]
# Ödül adresi başka bir cüzdana aittir; özel anahtar nodeD'de bulunmaz. nodeD port açmaz (yalnız giden bağlantı).
# İkili nodeD'de derlenmiş ~/chain-dev/bin/fkmd (mainnet.go dolu sürüm). Seed'ler: WG üzerinden nodeDE ve node102.
set -euo pipefail
source "$(dirname "$0")/../scripts/_common.sh"
parse_apply "$@"
ARGV=(); for a in "$@"; do [[ "$a" == "--apply" ]] || ARGV+=("$a"); done; set -- "${ARGV[@]:-}"
ADDR=${1:?ödül adresi (fkm1…) gerekli}
MSG=${2:-fikrimdir}
[[ "$ADDR" =~ ^fkm1[a-z0-9]{20,}$ ]] || die "geçersiz adres biçimi"
[[ "$MSG" =~ ^[A-Za-z0-9\ ._-]{0,64}$ ]] || die "mesaj yalnız güvenli karakterler (≤64) içerebilir"
UNIT="$(dirname "$0")/../systemd/fkmd.service"
ARGS="-net mainnet -data /project/fikrimdir/data/chain -mine -miner $ADDR -miner-msg '$MSG' -seeds 10.10.0.21:7717,10.10.0.102:7717"

step "nodeD: dizinler /project/fikrimdir/data (tucibeyin 750)" && \
  ssh nodeD 'sudo mkdir -p /project/fikrimdir/data/chain /etc/fikrimdir && sudo chown -R tucibeyin:tucibeyin /project/fikrimdir && sudo chmod 750 /project/fikrimdir /project/fikrimdir/data'
step "nodeD: fkmd ikilisi /usr/local/bin/fkmd" && \
  ssh nodeD 'sudo install -m 0755 ~/chain-dev/bin/fkmd /usr/local/bin/fkmd'
step "nodeD: /etc/fikrimdir/fkmd.env  FKMD_ARGS=$ARGS" && \
  ssh nodeD "echo \"FKMD_ARGS=$ARGS\" | sudo tee /etc/fikrimdir/fkmd.env >/dev/null && sudo chmod 640 /etc/fikrimdir/fkmd.env && sudo chown root:tucibeyin /etc/fikrimdir/fkmd.env"
step "nodeD: fkmd.service (MemoryMax=1500M, CPUQuota=100%) kur ve başlat" && {
  python3 - "$UNIT" <<'PY' | ssh nodeD 'sudo tee /etc/systemd/system/fkmd.service >/dev/null'
import sys
s = open(sys.argv[1]).read().replace("MemoryMax=400M", "MemoryMax=1500M")
print(s.replace("LimitNOFILE=4096", "LimitNOFILE=4096\nCPUQuota=100%\nNice=10"), end="")
PY
  ssh nodeD 'sudo systemctl daemon-reload && sudo systemctl enable fkmd && sudo systemctl restart fkmd'
}
if (( APPLY )); then sleep 5; ssh nodeD 'systemctl is-active fkmd; curl -s 127.0.0.1:7718/status; echo'; fi
