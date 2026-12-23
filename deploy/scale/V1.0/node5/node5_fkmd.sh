#!/usr/bin/env bash
# node5_fkmd.sh — node5'te bağımsız fkmd düğümü + 1 çekirdeklik madenci; halka açık 7717/tcp. node5'te root çalışır.
# node5 teqlif'le PAYLAŞIMLIDIR: yalnız eklemeli değişiklik (kendi unit'i, kendi dizini, tek ufw kuralı).
# Kullanım: ssh node5 'sudo bash -s -- fkm1…(ödül adresi) [/tmp/fkmd.new]' < node5/node5_fkmd.sh
# Sınırlar (kullanıcı kararı: 4 vCPU'dan en çok 1): CPUQuota=100%, MemoryMax=600M.
set -euo pipefail
ADDR=${1:?ödül adresi}; BIN=${2:-}
[[ "$ADDR" =~ ^fkm1[a-z0-9]{20,}$ ]] || { echo "geçersiz adres"; exit 1; }
[ -z "$BIN" ] || install -m 0755 "$BIN" /usr/local/bin/fkmd
install -d -m 755 -o tucibeyin -g tucibeyin /project/fikrimdir/data/chain
install -d -m 755 /etc/fikrimdir
echo "FKMD_ARGS=-net mainnet -data /project/fikrimdir/data/chain -mine -miner $ADDR -miner-msg 'fikrimdir node5' -listen 0.0.0.0:7717 -seeds 31.56.7.48:7717,62.105.221.41:7717 -checkpoints /project/fikrimdir/data/chain/checkpoints.txt -checkpoints-url https://fikrimdir.com/api/v1/anchors/checkpoints" > /etc/fikrimdir/fkmd.env
chmod 644 /etc/fikrimdir/fkmd.env
cat > /etc/systemd/system/fkmd.service <<'UNIT'
[Unit]
Description=fikrimdir zincir düğümü (fkmd, node5 bağımsız düğüm)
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
ReadWritePaths=/project/fikrimdir/data
MemoryMax=600M
CPUQuota=100%
Nice=10
LimitNOFILE=4096
[Install]
WantedBy=multi-user.target
UNIT
ufw allow 7717/tcp comment 'fikrimdir fkmd (public)' >/dev/null
systemctl daemon-reload; systemctl enable --now fkmd; systemctl restart fkmd
sleep 10
systemctl is-active fkmd; curl -s 127.0.0.1:7718/status; echo
