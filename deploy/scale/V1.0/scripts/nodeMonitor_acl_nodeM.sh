#!/usr/bin/env bash
# nodeMonitor_acl_nodeM.sh — nodeMonitor'de (sudo parolalı: KULLANICI çalıştırır) nodeM için erişim sınırı + Prometheus hedefi.
# Kullanım (nodeMonitor'de): sudo bash ~/nodeMonitor_acl_nodeM.sh
# 1) ufw: wg0'da 10.10.0.110'dan YALNIZ 3100/tcp (Loki push) izinli, geri kalan HER ŞEY reddedilir. Kurallar mevcut
#    blanket "10.10.0.0/24 ALLOW" kuralından ÖNCE eklenir (node2'deki "özel allow, sonra deny" kalıbı). Yalnız EKLER.
# 2) /opt/fikrimdir-agent/prometheus.d/fikrimdir.yml: fikrimdir Prometheus hedefleri (include satırını kullanıcı/ajan prometheus.yml'e ekler).
# Her adım: ön/son probe (10.10.0.99:3100) ve nodeM erişimi (22, 9100); başarısızsa eklenen kurallar geri alınır.
set -euo pipefail
[[ $EUID -eq 0 ]] || { echo "root olmalı (sudo)"; exit 1; }
NM=10.10.0.110
probe() { timeout 4 bash -c 'exec 3<>/dev/tcp/10.10.0.99/3100' 2>/dev/null; }
nm_ok() { timeout 4 bash -c "exec 3<>/dev/tcp/$NM/9100" 2>/dev/null && timeout 4 bash -c "exec 3<>/dev/tcp/$NM/22" 2>/dev/null; }
echo "ÖN: probe $(probe && echo ok || echo FAIL); nodeM 22+9100 $(nm_ok && echo ok || echo FAIL)"
ufw status > "/root/ufw-status.before-nodeM.$(date +%Y%m%d%H%M%S)"
if ufw status | grep -F "$NM" | grep -q DENY; then echo "ufw: nodeM kuralları zaten var, dokunulmadı"
else
  ufw insert 1 allow in on wg0 from "$NM" to any port 3100 proto tcp comment 'fikrimdir nodeM: yalniz Loki push' >/dev/null
  ufw insert 2 deny in on wg0 from "$NM" comment 'fikrimdir nodeM: baska hicbir sey' >/dev/null
  sleep 2
  if ! probe || ! nm_ok; then
    echo "HATA: probe/erişim bozuldu, kurallar GERİ ALINIYOR"
    ufw --force delete deny in on wg0 from "$NM" >/dev/null 2>&1 || true
    ufw --force delete allow in on wg0 from "$NM" to any port 3100 proto tcp >/dev/null 2>&1 || true
    exit 1
  fi
fi
install -d -m 755 /opt/fikrimdir-agent/prometheus.d
cat > /opt/fikrimdir-agent/prometheus.d/fikrimdir.yml <<'YML'
# fikrimdir Prometheus hedefleri (include: teqlif prometheus.yml'deki scrape_config_files). nodeDE/node102/nodeD zaten teqlif dosyasında.
scrape_configs:
  - job_name: 'nodeM'
    static_configs:
      - targets: ['10.10.0.110:9100']
        labels: { node: nodeM, role: miner-seed }
YML
chmod 644 /opt/fikrimdir-agent/prometheus.d/fikrimdir.yml
echo "SON: probe $(probe && echo ok || echo FAIL); nodeM 22+9100 $(nm_ok && echo ok || echo FAIL)"
ufw status numbered | sed -n '1,9p'
