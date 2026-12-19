#!/usr/bin/env bash
# nodeD_base.sh — nodeD temel ayarları: 2 GB swap, swappiness, LLMNR/mDNS kapatma, ufw (varsayılan reddet, yalnız 22/tcp)
# Kullanım (yerelden): ssh nodeD 'sudo bash -s -- [--apply]' < scripts/nodeD_base.sh      Varsayılan DRY-RUN.
# Sonra eklenecekler (ayrı adım): WG peer'i için 51820/udp ve servis portları.
set -euo pipefail
APPLY=0; [[ "${1:-}" == "--apply" ]] && APPLY=1
step() { if (( APPLY )); then echo "[nodeD] ADIM: $1"; return 0; else echo "[nodeD] [dry-run] $1"; return 1; fi; }
[[ $EUID -eq 0 ]] || { echo "root olmalı (sudo)"; exit 1; }

if step "swap: 2 GB /swapfile (yoksa), fstab, vm.swappiness=10"; then
  if ! swapon --show=NAME --noheadings | grep -qx /swapfile; then
    [[ -f /swapfile ]] || { fallocate -l 2G /swapfile; chmod 600 /swapfile; mkswap /swapfile >/dev/null; }
    swapon /swapfile
  fi
  grep -q '^/swapfile ' /etc/fstab || echo '/swapfile none swap sw 0 0' >> /etc/fstab
  echo 'vm.swappiness=10' > /etc/sysctl.d/99-nodeD.conf; sysctl -q -p /etc/sysctl.d/99-nodeD.conf
fi
if step "LLMNR ve mDNS kapat (5355/tcp dinlemesin)"; then
  install -d /etc/systemd/resolved.conf.d
  printf '[Resolve]\nLLMNR=no\nMulticastDNS=no\n' > /etc/systemd/resolved.conf.d/10-nodeD.conf
  systemctl restart systemd-resolved
fi
if step "ufw: varsayılan reddet, yalnız 22/tcp açık, etkinleştir"; then
  command -v ufw >/dev/null || { DEBIAN_FRONTEND=noninteractive apt-get install -y -qq ufw >/dev/null; }
  ufw default deny incoming >/dev/null; ufw default allow outgoing >/dev/null
  ufw allow 22/tcp comment 'ssh' >/dev/null
  ufw --force enable >/dev/null
  ufw status verbose | sed -n '1,8p'
fi
echo "[nodeD] swap: $(swapon --show=NAME,SIZE --noheadings | tr '\n' ' ') | dinleyenler: $(ss -ltn | awk 'NR>1{print $4}' | tr '\n' ' ')"
