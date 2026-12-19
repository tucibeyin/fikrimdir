#!/usr/bin/env bash
# deploy_miner.sh — nodeL'ye fkmd madencisini kurar (mainnet). YEREL makineden çalışır. Varsayılan DRY-RUN.
# Kullanım: deploy_miner.sh [--apply] fkm1…(ödül adresi) ["madenci mesajı"]
# Ödül adresi başka bir cüzdana aittir; özel anahtar nodeL'de bulunmaz. nodeL port açmaz (yalnız giden bağlantı).
# İkili nodeL'de derlenmiş ~/chain-dev/bin/fkmd (mainnet.go dolu sürüm). Seed'ler: WG üzerinden nodeDE ve node102.
set -euo pipefail
source "$(dirname "$0")/_common.sh"
parse_apply "$@"
ARGV=(); for a in "$@"; do [[ "$a" == "--apply" ]] || ARGV+=("$a"); done; set -- "${ARGV[@]:-}"
ADDR=${1:?ödül adresi (fkm1…) gerekli}
MSG=${2:-fikrimdir}
[[ "$ADDR" =~ ^fkm1[a-z0-9]{20,}$ ]] || die "geçersiz adres biçimi"
[[ "$MSG" =~ ^[A-Za-z0-9\ ._-]{0,64}$ ]] || die "mesaj yalnız güvenli karakterler (≤64) içerebilir"
UNIT="$(dirname "$0")/../systemd/fkmd.service"
ARGS="-net mainnet -data /project/fikrimdir/data/chain -mine -miner $ADDR -miner-msg '$MSG' -seeds 10.10.0.21:7717,10.10.0.102:7717"

step "nodeL: dizinler /project/fikrimdir/data (tucibeyin 750)" && \
  ssh nodeL 'sudo mkdir -p /project/fikrimdir/data/chain /etc/fikrimdir && sudo chown -R tucibeyin:tucibeyin /project/fikrimdir && sudo chmod 750 /project/fikrimdir /project/fikrimdir/data'
step "nodeL: fkmd ikilisi /usr/local/bin/fkmd" && \
  ssh nodeL 'sudo install -m 0755 ~/chain-dev/bin/fkmd /usr/local/bin/fkmd'
step "nodeL: /etc/fikrimdir/fkmd.env  FKMD_ARGS=$ARGS" && \
  ssh nodeL "echo \"FKMD_ARGS=$ARGS\" | sudo tee /etc/fikrimdir/fkmd.env >/dev/null && sudo chmod 640 /etc/fikrimdir/fkmd.env && sudo chown root:tucibeyin /etc/fikrimdir/fkmd.env"
step "nodeL: fkmd.service (MemoryMax=1500M, CPUQuota=250%) kur ve başlat" && {
  sed -e 's/MemoryMax=400M/MemoryMax=1500M/' -e '/^LimitNOFILE/a CPUQuota=250%\nNice=10' "$UNIT" | ssh nodeL 'sudo tee /etc/systemd/system/fkmd.service >/dev/null'
  ssh nodeL 'sudo systemctl daemon-reload && sudo systemctl enable fkmd && sudo systemctl restart fkmd'
}
if (( APPLY )); then sleep 5; ssh nodeL 'systemctl is-active fkmd; curl -s 127.0.0.1:7718/status; echo'; fi
