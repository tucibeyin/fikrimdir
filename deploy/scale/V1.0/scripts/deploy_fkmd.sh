#!/usr/bin/env bash
# deploy_fkmd.sh — fkmd (zincir düğümü) seed olarak nodeDE ve node102'ye kurar. YEREL makineden çalışır.
# Varsayılan DRY-RUN; değişiklik için --apply. Madencilik KAPALI (miner yalnızca nodeD).
# İkili: nodeD'de derlenmiş ~/chain-dev/bin/fkmd, ssh borusuyla aktarılır (scp yok), sha256 doğrulanır.
# Ağ: şimdilik testnet (mainnet Ready=false). nodeDE 7717/tcp herkese açık; node102 yalnızca WG IP'sinde dinler.
# nodeMonitor/2gAI WG erişimine ve mevcut ufw kurallarına dokunmaz; yalnızca belirli kurallar EKLER.
set -euo pipefail
source "$(dirname "$0")/_common.sh"
parse_apply "$@"
BIN='~/chain-dev/bin/fkmd'
UNIT="$(dirname "$0")/../systemd/fkmd.service"
NET=${NET:-testnet}   # mainnet için: NET=mainnet deploy_fkmd.sh --apply

probe() { # nodeMonitor erişim probu (WG 10.10.0.99:3100) bir node üzerinden
  ssh "$1" 'timeout 5 bash -c "</dev/tcp/10.10.0.99/3100"' 2>/dev/null && echo ok || echo FAIL
}

SUM=$(ssh nodeD "sha256sum $BIN" | cut -d' ' -f1)
log "ikili sha256: $SUM"

deploy() { # düğüm, listen, seeds, ufw komutları
  local node=$1 listen=$2 seeds=$3; shift 3
  log "=== $node ==="
  log "önce erişim probu: $(probe "$node")"
  step "$node: fkmd ikilisi /usr/local/bin/fkmd (nodeD'den ssh boru)" && {
    ssh nodeD "cat $BIN" | ssh "$node" 'sudo tee /usr/local/bin/fkmd.new >/dev/null && sudo chmod 0755 /usr/local/bin/fkmd.new'
    GOT=$(ssh "$node" 'sha256sum /usr/local/bin/fkmd.new' | cut -d' ' -f1)
    [[ "$GOT" == "$SUM" ]] || die "$node: sha256 uyuşmuyor"
    ssh "$node" 'sudo mv /usr/local/bin/fkmd.new /usr/local/bin/fkmd'
  }
  step "$node: /project/fikrimdir/data (tucibeyin 750)" && \
    ssh "$node" 'sudo mkdir -p /project/fikrimdir/data/chain && sudo chown -R tucibeyin:tucibeyin /project/fikrimdir && sudo chmod 750 /project/fikrimdir /project/fikrimdir/data'
  step "$node: /etc/fikrimdir/fkmd.env  FKMD_ARGS=-net $NET -data /project/fikrimdir/data/chain -listen $listen -seeds $seeds" && \
    ssh "$node" "echo 'FKMD_ARGS=-net $NET -data /project/fikrimdir/data/chain -listen $listen -seeds $seeds' | sudo tee /etc/fikrimdir/fkmd.env >/dev/null && sudo chmod 640 /etc/fikrimdir/fkmd.env && sudo chown root:tucibeyin /etc/fikrimdir/fkmd.env"
  step "$node: fkmd.service kur, etkinleştir, başlat" && {
    ssh "$node" 'sudo tee /etc/systemd/system/fkmd.service >/dev/null' < "$UNIT"
    ssh "$node" 'sudo systemctl daemon-reload && sudo systemctl enable fkmd && sudo systemctl restart fkmd'
  }
  local r
  for r in "$@"; do
    step "$node: ufw $r" && ssh "$node" "sudo ufw $r"
  done
  if (( APPLY )); then
    sleep 3
    ssh "$node" 'systemctl is-active fkmd; curl -s 127.0.0.1:7718/status; echo; sudo ss -ltn | grep 7717'
    log "sonra erişim probu: $(probe "$node")"
  fi
}

deploy nodeDE  0.0.0.0:7717        10.10.0.102:7717 \
  "allow 7717/tcp comment 'fikrimdir fkmd seed (public)'" \
  "allow in on wg0 from 10.10.0.102 to any port 7717 proto tcp comment 'fikrimdir fkmd node102'"
deploy node102 10.10.0.102:7717    10.10.0.21:7717 \
  "allow in on wg0 from 10.10.0.21 to any port 7717 proto tcp comment 'fikrimdir fkmd nodeDE'" \
  "allow in on wg0 from 10.10.0.104 to any port 7717 proto tcp comment 'fikrimdir fkmd nodeD'"
