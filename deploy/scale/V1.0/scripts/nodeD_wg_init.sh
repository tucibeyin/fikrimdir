#!/usr/bin/env bash
# nodeD_wg_init.sh — nodeD'de WG arayüzünü kurar (spoke kalıbı: Address /32, MTU 1380, yalnız nodeMonitor peer'i)
# Kullanım (yerelden): ssh nodeD 'sudo bash -s -- [--apply]' < scripts/nodeD_wg_init.sh      Varsayılan DRY-RUN.
# Özel anahtar yalnız nodeD'de üretilir (/etc/wireguard/wg0.conf, 600), ekrana yazılmaz. nodeDE/node102 peer'leri wg_mesh_sync.sh ile eklenir.
# nodeMonitor tarafına nodeD'in peer'i ayrıca eklenmelidir (nodeMonitor'de sudo parolalıdır): 01_architecture.md §18.
set -euo pipefail
APPLY=0; [[ "${1:-}" == "--apply" ]] && APPLY=1
WGIP=10.10.0.104; MON_PUB_IP=94.16.105.135; MON_WG=10.10.0.99
MON_PUBKEY='BlXEtl9dMmyg2zdpSqqDKdHkelBQKG4Xug5MOfKOYTs='   # nodeMonitor açık anahtarı (gizli değil)
step() { if (( APPLY )); then echo "[nodeD] ADIM: $1"; return 0; else echo "[nodeD] [dry-run] $1"; return 1; fi; }
[[ $EUID -eq 0 ]] || { echo "root olmalı (sudo)"; exit 1; }
if step "wireguard-tools kur"; then DEBIAN_FRONTEND=noninteractive apt-get install -y -qq wireguard-tools >/dev/null; fi
if step "wg0: Address ${WGIP}/32, MTU 1380, ListenPort 51820; peer nodeMonitor (${MON_PUB_IP}:51820, AllowedIPs ${MON_WG}/32, keepalive 25)"; then
  [[ -e /etc/wireguard/wg0.conf ]] && { echo "wg0.conf zaten var, dokunulmadı"; exit 0; }
  install -d -m 700 /etc/wireguard
  umask 077
  priv="$(wg genkey)"
  { printf '[Interface]\nMTU = 1380\nListenPort = 51820\nAddress = %s/32\nPrivateKey = %s\n' "$WGIP" "$priv"
    printf '\n# nodeMonitor (2gAI ve izleme köprüsü)\n[Peer]\nPublicKey = %s\nAllowedIPs = %s/32\nEndpoint = %s:51820\nPersistentKeepalive = 25\n' "$MON_PUBKEY" "$MON_WG" "$MON_PUB_IP"
  } > /etc/wireguard/wg0.conf
  echo "nodeD açık anahtar: $(printf '%s' "$priv" | wg pubkey)"
  systemctl enable --now wg-quick@wg0
  echo "wg0 ayakta; nodeMonitor peer'i eklenene kadar el sıkışma olmaz"
fi
