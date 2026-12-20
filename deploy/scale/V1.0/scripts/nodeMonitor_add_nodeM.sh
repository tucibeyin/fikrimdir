#!/usr/bin/env bash
# nodeMonitor_add_nodeM.sh — nodeMonitor'de nodeM peer'ini EKLER (sudo parolalı: kullanıcı çalıştırır).
# Kullanım (nodeMonitor'de): sudo bash ~/nodeMonitor_add_nodeM.sh
# YALNIZ ekler: AllowedIPs /32; mevcut peer/ufw'ye dokunmaz; IP çakışırsa durur; probe başarısızsa geri alır.
# Spoke kalıbı: Endpoint YOK (bağlantıyı nodeM başlatır ve nodeMonitor endpoint'i öğrenir; nodeM'de keepalive 25).
set -euo pipefail
PEER_PUB='i+11a5YRJjUN3YNfz9Erlx4+ND6NYZb9BBrMMUmSMBc='   # nodeM açık anahtarı (gizli değil)
PEER_IP=10.10.0.110
[[ $EUID -eq 0 ]] || { echo "root olmalı (sudo)"; exit 1; }
probe() { timeout 4 bash -c 'exec 3<>/dev/tcp/10.10.0.99/3100' 2>/dev/null; }
echo "ÖN: probe $(probe && echo ok || echo FAIL); peer sayısı $(wg show wg0 peers | wc -l)"
if wg show wg0 allowed-ips | grep -F "${PEER_IP}/32" | grep -vq "^${PEER_PUB}"; then
  echo "HATA: ${PEER_IP} başka bir peer'de zaten var, DURDU (hiçbir şey değişmedi)"; exit 1
fi
bak="/etc/wireguard/wg0.conf.bak.$(date +%Y%m%d%H%M%S)"; cp -a /etc/wireguard/wg0.conf "$bak"; echo "yedek: $bak"
if ! wg show wg0 peers | grep -qx "$PEER_PUB"; then
  wg set wg0 peer "$PEER_PUB" allowed-ips "${PEER_IP}/32"
  printf '\n# fikrimdir: nodeM (dış madenci VPS; nodeMonitor nodeM e erişir, nodeM nodeMonitor e erişemez: nodeM ufw deny out on wg0)\n[Peer]\nPublicKey = %s\nAllowedIPs = %s/32\n' "$PEER_PUB" "$PEER_IP" >> /etc/wireguard/wg0.conf
else echo "peer zaten var"; fi
sleep 3
if ! probe; then echo "HATA: probe başarısız, GERİ ALINIYOR"; wg set wg0 peer "$PEER_PUB" remove; cp -a "$bak" /etc/wireguard/wg0.conf; exit 1; fi
echo "SON: probe ok; peer sayısı $(wg show wg0 peers | wc -l)"
echo "el sıkışma (nodeM bağlanınca görünür): $(wg show wg0 latest-handshakes | awk -v k="$PEER_PUB" '$1==k{print $2}')"
