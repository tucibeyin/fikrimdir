#!/bin/bash
# nodeMonitor'de root olarak çalıştırılır: sudo bash ~/fikrimdir-agent-install/install.sh
# Yalnız EKLER: /opt/fikrimdir-agent, /etc/fikrimdir-agent, fikrimdir-agent.service, sistem kullanıcısı.
set -euo pipefail
D="$(cd "$(dirname "$0")" && pwd)"
id fikrimdir-agent >/dev/null 2>&1 || useradd --system --no-create-home --shell /usr/sbin/nologin fikrimdir-agent
install -d -m 0755 /opt/fikrimdir-agent
install -m 0644 "$D/agent.py" /opt/fikrimdir-agent/agent.py
install -m 0644 "$D/fikrimdir-agent.service" /etc/systemd/system/fikrimdir-agent.service
install -d -m 0750 -o root -g fikrimdir-agent /etc/fikrimdir-agent
install -m 0640 -o root -g fikrimdir-agent "$D/env" /etc/fikrimdir-agent/env
shred -u "$D/env"
systemctl daemon-reload
systemctl enable --now fikrimdir-agent
sleep 6
systemctl is-active fikrimdir-agent
journalctl -u fikrimdir-agent -n 5 --no-pager | cut -c1-160
