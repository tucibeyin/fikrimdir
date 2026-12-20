#!/usr/bin/env bash
# nodeM_miner.sh — nodeM'de fkmd madencisi + İKİNCİ HALKA AÇIK SEED (0.0.0.0:7717, nodeDE kalıbı). nodeM'de root çalışır.
# Kullanım: ssh nodeM 'sudo bash -s -- fkm1…(ödül adresi) /tmp/fkmd.new' < scripts/nodeM_miner.sh
# CPU %200 (3 vCPU makinede 2 çekirdek, kullanıcı kararı), MemoryMax=600M. Halka açık tek port 7717/tcp (+22 ssh).
set -euo pipefail
ADDR=${1:?ödül adresi}; BIN=${2:?ikili yolu}
[[ "$ADDR" =~ ^fkm1[a-z0-9]{20,}$ ]] || { echo "geçersiz adres"; exit 1; }
install -m 0755 "$BIN" /usr/local/bin/fkmd
install -d -m 755 -o tucibeyin -g 2gai /fikrimdir/data/chain
install -d -m 755 /etc/fikrimdir
echo "FKMD_ARGS=-net mainnet -data /fikrimdir/data/chain -mine -miner $ADDR -listen 0.0.0.0:7717 -miner-msg 'fikrimdir nodeM' -seeds 31.56.7.48:7717" > /etc/fikrimdir/fkmd.env
chmod 640 /etc/fikrimdir/fkmd.env; chown root:tucibeyin /etc/fikrimdir/fkmd.env
cat > /etc/systemd/system/fkmd.service <<'UNIT'
[Unit]
Description=fikrimdir zincir düğümü (fkmd, nodeM dış madenci)
After=network-online.target
Wants=network-online.target
[Service]
User=tucibeyin
EnvironmentFile=/etc/fikrimdir/fkmd.env
ExecStart=/usr/local/bin/fkmd $FKMD_ARGS
Restart=on-failure
RestartSec=5
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
PrivateTmp=true
ReadWritePaths=/fikrimdir/data
MemoryMax=600M
CPUQuota=200%
Nice=10
LimitNOFILE=4096
[Install]
WantedBy=multi-user.target
UNIT
ufw allow 7717/tcp comment 'fikrimdir fkmd seed (public)' >/dev/null
systemctl daemon-reload; systemctl enable --now fkmd; systemctl restart fkmd
sleep 8
systemctl is-active fkmd; curl -s 127.0.0.1:7718/status; echo
