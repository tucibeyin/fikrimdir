#!/bin/bash
# nodeMonitor'de root olarak (tekrar çalıştırılabilir): sudo bash ~/nodemonitor-hub-install/install_hub.sh
# Merkezi MAKİNE izleme: nodemonitor-hub-prometheus (127.0.0.1:9092) + nodemonitor-hub-alertmanager (127.0.0.1:9096).
# Dizinde: hub/ (yapılandırma + unit'ler) ve ilk kurulumda env (NODEMONITOR_TG_BOT_TOKEN, NODEMONITOR_TG_CHAT_ID).
# Proje yığınlarına (teqlif-*, fikrimdir-*) DOKUNMAZ. Sır /etc/nodemonitor-hub/'da, repoda yok.
set -euo pipefail
D="$(cd "$(dirname "$0")" && pwd)"; H="$D/hub"; C=/etc/nodemonitor-hub
id nodemonitor-hub >/dev/null 2>&1 || useradd --system --no-create-home --shell /usr/sbin/nologin nodemonitor-hub
install -d -m 0750 -o root -g nodemonitor-hub "$C"
if [[ -f "$D/env" ]]; then   # yalnız ilk kurulumda
  set -a; . "$D/env"; set +a
  [[ -n "${NODEMONITOR_TG_BOT_TOKEN:-}" && "${NODEMONITOR_TG_CHAT_ID:-}" =~ ^-?[0-9]+$ ]] || { echo "HATA: env'de token / sayısal chat id yok"; exit 1; }
  umask 027
  printf '%s' "$NODEMONITOR_TG_BOT_TOKEN" > "$C/bot_token"
  printf 'NODEMONITOR_TG_CHAT_ID=%s\n' "$NODEMONITOR_TG_CHAT_ID" > "$C/env"
  chown root:nodemonitor-hub "$C/bot_token" "$C/env"; chmod 0640 "$C/bot_token" "$C/env"
  shred -u "$D/env"
fi
[[ -f "$C/bot_token" && -f "$C/env" ]] || { echo "HATA: $C altında bot_token/env yok (ilk kurulum için env gerekir)"; exit 1; }
CHAT="$(sed -n 's/^NODEMONITOR_TG_CHAT_ID=//p' "$C/env")"
install -m 0644 "$H/prometheus.yml" "$H/alert_rules.yml" "$C/"
sed "s/__CHAT_ID__/$CHAT/" "$H/alertmanager.yml.tmpl" > "$C/alertmanager.yml"
chown root:nodemonitor-hub "$C/alertmanager.yml"; chmod 0640 "$C/alertmanager.yml"
grep -q '__' "$C/alertmanager.yml" && { echo "HATA: doldurulmamış yer tutucu"; exit 1; }
promtool check config "$C/prometheus.yml"
amtool check-config "$C/alertmanager.yml"
install -m 0644 "$H"/nodemonitor-hub-prometheus.service "$H"/nodemonitor-hub-alertmanager.service /etc/systemd/system/
systemctl daemon-reload
systemctl enable nodemonitor-hub-alertmanager nodemonitor-hub-prometheus >/dev/null 2>&1
systemctl restart nodemonitor-hub-alertmanager nodemonitor-hub-prometheus
sleep 10
for u in nodemonitor-hub-alertmanager nodemonitor-hub-prometheus; do printf '%s: ' "$u"; systemctl is-active "$u"; done
curl -s -m5 http://127.0.0.1:9096/-/ready; curl -s -m5 http://127.0.0.1:9092/-/ready; echo
curl -s -m5 http://127.0.0.1:9092/api/v1/targets | python3 -c 'import sys,json;d=json.load(sys.stdin)["data"]["activeTargets"];print("hedef:",len(d),"up:",sum(t["health"]=="up" for t in d));[print("  YOK:",t["labels"]["node"],t["lastError"][:60]) for t in d if t["health"]!="up"]'
# temizlik: kurulum paketi bu betiğin işi bitince kullanıcı tarafından silinir
echo "bitti. Temizlik: rm -rf ~/nodemonitor-hub-install"
