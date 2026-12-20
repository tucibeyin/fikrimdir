#!/bin/bash
# nodeMonitor'de root olarak (tekrar çalıştırılabilir): sudo bash ~/fikrimdir-agent-install/install_monitor.sh
# fikrimdir'e ÖZEL Prometheus (127.0.0.1:9091) + Alertmanager (127.0.0.1:9095) kurar. teqlif yığınlarına DOKUNMAZ.
# Önkoşul: install.sh çalışmış olmalı (fikrimdir-agent kullanıcısı + /etc/fikrimdir-agent/env: FKM_TG_BOT_TOKEN, FKM_TG_CHAT_ID).
set -euo pipefail
D="$(cd "$(dirname "$0")" && pwd)/monitor"
C=/etc/fikrimdir-monitor
[[ -f /etc/fikrimdir-agent/env ]] || { echo "HATA: önce install.sh çalıştırın"; exit 1; }
# env dosyasını kaynak olarak okurken değerleri ekrana basma
set +x; set -a; . /etc/fikrimdir-agent/env; set +a
TOKEN="${FKM_TG_BOT_TOKEN:-${TG_BOT_TOKEN:-}}"; CHAT="${FKM_TG_CHAT_ID:-${TG_CHAT_ID:-}}"
[[ -n "$TOKEN" && "$CHAT" =~ ^-?[0-9]+$ ]] || { echo "HATA: env içinde bot token / sayısal chat id yok"; exit 1; }

install -d -m 0750 -o root -g fikrimdir-agent "$C"
install -m 0644 "$D/prometheus.yml" "$D/alert_rules.yml" "$C/"
umask 027
printf '%s' "$TOKEN" > "$C/bot_token"
sed "s/__CHAT_ID__/$CHAT/" "$D/alertmanager.yml.tmpl" > "$C/alertmanager.yml"
chown root:fikrimdir-agent "$C/bot_token" "$C/alertmanager.yml"; chmod 0640 "$C/bot_token" "$C/alertmanager.yml"
grep -q '__' "$C/alertmanager.yml" && { echo "HATA: alertmanager.yml içinde doldurulmamış yer tutucu var"; exit 1; }

# etkinleştirmeden önce doğrula
promtool check config "$C/prometheus.yml"
amtool check-config "$C/alertmanager.yml"

install -m 0644 "$D/fikrimdir-prometheus.service" "$D/fikrimdir-alertmanager.service" /etc/systemd/system/
systemctl daemon-reload
systemctl enable fikrimdir-alertmanager fikrimdir-prometheus >/dev/null 2>&1
systemctl restart fikrimdir-alertmanager fikrimdir-prometheus
sleep 8
for u in fikrimdir-alertmanager fikrimdir-prometheus; do printf '%s: ' "$u"; systemctl is-active "$u"; done
curl -s -m5 http://127.0.0.1:9095/-/ready; curl -s -m5 http://127.0.0.1:9091/-/ready
echo; echo "hedefler:"
curl -s -m5 http://127.0.0.1:9091/api/v1/targets | python3 -c 'import sys,json;[print(" ",t["labels"]["job"],t["health"]) for t in json.load(sys.stdin)["data"]["activeTargets"]]'
