#!/usr/bin/env bash
# nodeM_secure.sh — nodeM'i nodeDE kalıbına getirir: crowdsec (+nftables bouncer), WG spoke (yalnız nodeMonitor peer'i),
# node_exporter (yalnız WG adresinde, yalnız nodeMonitor'e açık), WG üzerinden ÇIKIŞ kapalı (nodeMonitor → nodeM evet, nodeM → nodeMonitor hayır).
# Kullanım (yerelden): ssh nodeM 'sudo bash -s -- --apply' < scripts/nodeM_secure.sh      Varsayılan DRY-RUN.
# Özel WG anahtarı yalnız nodeM'de üretilir (600), ekrana yazılmaz. nodeMonitor tarafı nodeMonitor_add_nodeM.sh ile (sudo parolalı: kullanıcı çalıştırır).
set -euo pipefail
APPLY=0; [[ "${1:-}" == "--apply" ]] && APPLY=1
WGIP=10.10.0.110; MON_PUB_IP=94.16.105.135; MON_WG=10.10.0.99
MON_PUBKEY='BlXEtl9dMmyg2zdpSqqDKdHkelBQKG4Xug5MOfKOYTs='   # nodeMonitor açık anahtarı (gizli değil)
step() { if (( APPLY )); then echo "[nodeM] ADIM: $1"; return 0; else echo "[nodeM] [dry-run] $1"; return 1; fi; }
[[ $EUID -eq 0 ]] || { echo "root olmalı (sudo)"; exit 1; }
export DEBIAN_FRONTEND=noninteractive

if step "WireGuard: wg0 ${WGIP}/32, MTU 1380, peer nodeMonitor (${MON_PUB_IP}:51820, AllowedIPs ${MON_WG}/32, keepalive 25)"; then
  apt-get install -y -qq wireguard-tools >/dev/null
  if [[ ! -e /etc/wireguard/wg0.conf ]]; then
    install -d -m 700 /etc/wireguard; umask 077
    priv="$(wg genkey)"
    { printf '[Interface]\nMTU = 1380\nListenPort = 51820\nAddress = %s/32\nPrivateKey = %s\n' "$WGIP" "$priv"
      printf '\n# nodeMonitor (2gAI ve izleme köprüsü)\n[Peer]\nPublicKey = %s\nAllowedIPs = %s/32\nEndpoint = %s:51820\nPersistentKeepalive = 25\n' "$MON_PUBKEY" "$MON_WG" "$MON_PUB_IP"
    } > /etc/wireguard/wg0.conf
    systemctl enable --now wg-quick@wg0
  else echo "wg0.conf zaten var, dokunulmadı"; fi
  echo "nodeM WG açık anahtar: $(wg show wg0 public-key)"
fi
if step "ufw: 51820/udp yalnız nodeMonitor'den; wg0'da nodeMonitor'e 22/tcp ve 9100/tcp; wg0 ÇIKIŞI reddet (yanıtlar conntrack ile geçer)"; then
  ufw allow from "$MON_PUB_IP" to any port 51820 proto udp comment 'WireGuard nodeMonitor' >/dev/null
  ufw allow in on wg0 from "$MON_WG" to any port 22 proto tcp comment 'SSH via WG nodeMonitor' >/dev/null
  ufw allow in on wg0 from "$MON_WG" to any port 9100 proto tcp comment 'Prometheus nodeMonitor' >/dev/null
  ufw deny out on wg0 comment 'nodeM -> WG: baslatilamaz (nodeMonitor nodeM e erisir, tersi yok)' >/dev/null
  ufw reload >/dev/null
fi
if step "node_exporter: yalnız ${WGIP}:9100 (Debian paketi), wg0'dan sonra başlar"; then
  apt-get install -y -qq prometheus-node-exporter >/dev/null
  sed -i "s|^ARGS=.*|ARGS=\"--web.listen-address=${WGIP}:9100\"|" /etc/default/prometheus-node-exporter
  grep -q '^ARGS=' /etc/default/prometheus-node-exporter || echo "ARGS=\"--web.listen-address=${WGIP}:9100\"" >> /etc/default/prometheus-node-exporter
  install -d /etc/systemd/system/prometheus-node-exporter.service.d
  printf '[Unit]\nAfter=wg-quick@wg0.service\nRequires=wg-quick@wg0.service\n' > /etc/systemd/system/prometheus-node-exporter.service.d/wg.conf
  systemctl daemon-reload; systemctl enable prometheus-node-exporter; systemctl restart prometheus-node-exporter
fi
if step "crowdsec (resmi depo, nodeDE ile aynı) + nftables bouncer, yerel LAPI 127.0.0.1:8080, sshd/linux koleksiyonları"; then
  apt-get install -y -qq gnupg ca-certificates curl >/dev/null
  install -d -m 755 /etc/apt/keyrings
  [[ -s /etc/apt/keyrings/crowdsec_crowdsec-archive-keyring.gpg ]] || \
    curl -fsSL https://packagecloud.io/crowdsec/crowdsec/gpgkey | gpg --dearmor > /etc/apt/keyrings/crowdsec_crowdsec-archive-keyring.gpg
  printf 'deb [signed-by=/etc/apt/keyrings/crowdsec_crowdsec-archive-keyring.gpg] https://packagecloud.io/crowdsec/crowdsec/any/ any main\n' > /etc/apt/sources.list.d/crowdsec_crowdsec.list
  apt-get update -qq
  apt-get install -y -qq crowdsec crowdsec-firewall-bouncer-nftables >/dev/null
  cscli collections install crowdsecurity/linux crowdsecurity/sshd >/dev/null 2>&1 || true
  systemctl enable --now crowdsec crowdsec-firewall-bouncer; systemctl restart crowdsec crowdsec-firewall-bouncer
fi
echo "[nodeM] durum: wg0=$(systemctl is-active wg-quick@wg0) crowdsec=$(systemctl is-active crowdsec) bouncer=$(systemctl is-active crowdsec-firewall-bouncer) node_exporter=$(systemctl is-active prometheus-node-exporter)"
echo "[nodeM] dinleyenler: $(ss -ltnu | awk 'NR>1{print $5}' | sort -u | tr '\n' ' ')"
