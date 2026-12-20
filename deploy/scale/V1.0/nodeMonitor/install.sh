#!/bin/bash
# nodeMonitor'de root olarak çalıştırılır (tekrar çalıştırılabilir): sudo bash ~/fikrimdir-agent-install/install.sh
# Dizinde bulunması gerekenler: agent.py metrics.py fikrimdir-agent.service prometheus.d/fikrimdir.yml; ilk kurulumda ayrıca env.
# Yalnız EKLER/GÜNCELLER: /opt/fikrimdir-agent, /etc/fikrimdir-agent, fikrimdir-agent.service, sistem kullanıcısı, Prometheus hedef dosyası.
set -euo pipefail
D="$(cd "$(dirname "$0")" && pwd)"
id fikrimdir-agent >/dev/null 2>&1 || useradd --system --no-create-home --shell /usr/sbin/nologin fikrimdir-agent
install -d -m 0755 /opt/fikrimdir-agent /opt/fikrimdir-agent/prometheus.d
install -m 0644 "$D/agent.py" "$D/metrics.py" /opt/fikrimdir-agent/
install -m 0644 "$D/prometheus.d/fikrimdir.yml" /opt/fikrimdir-agent/prometheus.d/fikrimdir.yml
install -m 0644 "$D/fikrimdir-agent.service" /etc/systemd/system/fikrimdir-agent.service
install -d -m 0750 -o root -g fikrimdir-agent /etc/fikrimdir-agent
if [[ -f "$D/env" ]]; then   # yalnız ilk kurulumda (token); sonra mevcut env korunur
  install -m 0640 -o root -g fikrimdir-agent "$D/env" /etc/fikrimdir-agent/env
  shred -u "$D/env"
fi
[[ -f /etc/fikrimdir-agent/env ]] || { echo "HATA: /etc/fikrimdir-agent/env yok"; exit 1; }
systemctl daemon-reload
systemctl enable fikrimdir-agent >/dev/null 2>&1
systemctl restart fikrimdir-agent
sleep 6
systemctl is-active fikrimdir-agent
curl -s -m5 http://127.0.0.1:9477/metrics | grep -E '^fikrimdir_(chain_height|api_up|fikir_count) ' || echo "UYARI: /metrics henüz yanıt vermedi"
journalctl -u fikrimdir-agent -n 4 --no-pager | cut -c1-160
