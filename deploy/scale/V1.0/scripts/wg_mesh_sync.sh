#!/usr/bin/env bash
# wg_mesh_sync.sh — A topolojisi: "projeler" grubu iç mesh'i + node2 köprüsü (YERELDEN çalışır)
# Kullanım: bash wg_mesh_sync.sh [--apply]
# Bugünkü çiftler: nodeDE<->node102, nodeDE<->node2, node102<->node2, nodeL<->nodeDE, nodeL<->node102 (nodeL madenci: seed'lere 7717). Yeni node eklemek = NODES/PAIRS/SVC'ye satır.
# DEĞİŞMEZLER (CLAUDE.md): yalnız EKLER; AllowedIPs /32; mevcut peer ve ufw kurallarına (özellikle 10.10.0.99) dokunmaz;
#   her değişiklikte nodeMonitor probu, başarısızsa o node'daki değişiklik GERİ ALINIR.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"; source "$HERE/_common.sh"; parse_apply "$@"

# ad|ssh-host|wg_ip|public_ip|wg_port|probe(tcp: 10.10.0.99:3100 | hs: .99 el sıkışması)
NODES=(
  "nodeDE|nodeDE|10.10.0.21|31.56.7.48|51820|tcp"
  "node102|node102|10.10.0.102|195.206.234.5|51820|tcp"
  "node2|node2|10.10.0.2|135.125.223.43|51820|hs"
  "nodeL|nodeL|10.10.0.104|148.135.207.239|51820|tcp"
)
PAIRS=("nodeDE node102" "nodeDE node2" "node102 node2" "nodeDE nodeL" "node102 nodeL")   # nodeL yalnız seed'lere bağlanır (node2 ile eşleşmez)
# svc: "<host> <peer>" -> TCP portu (host'un peer'den kabul edeceği). 0 = yok
declare -A SVC=( ["nodeDE node102"]="$LEDGER_EXPORT_PORT" ["node102 nodeDE"]="$BLOB_PORT"
                 ["node2 nodeDE"]="$NODE2_REST_PORT" ["node2 node102"]="$NODE2_REST_PORT"
                 ["nodeDE nodeL"]="$FKM_P2P_PORT" ["node102 nodeL"]="$FKM_P2P_PORT" )

field() { local n="$1" i="$2" row; for row in "${NODES[@]}"; do IFS='|' read -ra f <<<"$row"; [[ "${f[0]}" == "$n" ]] && { echo "${f[$i]}"; return; }; done; die "bilinmeyen node: $n"; }
pubkey() { ssh -o BatchMode=yes "$(field "$1" 1)" 'sudo wg show wg0 public-key'; }

add_peer() { # add_peer <host-ad> <peer-ad>
  local h="$1" p="$2" key wgip pubip port probe svc mode=spoke
  key="$(pubkey "$p")"; wgip="$(field "$p" 2)"; pubip="$(field "$p" 3)"; port="$(field "$p" 4)"
  probe="$(field "$h" 5)"; svc="${SVC["$h $p"]:-0}"; [[ "$h" == node2 ]] && mode=node2
  if ! step "$h: peer $p (${wgip}, endpoint ${pubip}:${port}) ekle; servis portu ${svc}; mod ${mode}; probe ${probe}"; then return 0; fi
  ssh -o BatchMode=yes "$(field "$h" 1)" sudo bash -s -- "$key" "$wgip" "$pubip" "$port" "$svc" "$mode" "$probe" "$p" <<'REMOTE'
set -euo pipefail
key="$1"; wgip="$2"; pubip="$3"; port="$4"; svc="$5"; mode="$6"; probe="$7"; peername="$8"
MON=10.10.0.99
probe_mon() {
  if [[ "$probe" == tcp ]]; then timeout 4 bash -c "exec 3<>/dev/tcp/${MON}/3100" 2>/dev/null
  else
    local k t; k="$(wg show wg0 allowed-ips | awk -v m="${MON}/32" '$2==m{print $1}')"; [[ -n "$k" ]] || return 1
    t="$(wg show wg0 latest-handshakes | awk -v k="$k" '$1==k{print $2}')"; [[ -n "${t:-}" && "$t" -gt 0 ]] && (( $(date +%s) - t < 300 ))
  fi
}
bak="/etc/wireguard/wg0.conf.bak.$(date +%Y%m%d%H%M%S)"; cp -a /etc/wireguard/wg0.conf "$bak"
before=0; probe_mon && before=1
(( before )) || echo "UYARI: değişiklik ÖNCESİ nodeMonitor probu başarısız; geri alma güvencesi devre dışı" >&2
added=0
if ! wg show wg0 peers | grep -qx "$key"; then
  wg set wg0 peer "$key" endpoint "${pubip}:${port}" allowed-ips "${wgip}/32" persistent-keepalive 25   # YALNIZ /32
  ip route replace "${wgip}/32" dev wg0
  printf '\n# fikrimdir: peer %s\n[Peer]\nPublicKey = %s\nAllowedIPs = %s/32\nEndpoint = %s:%s\nPersistentKeepalive = 25\n' \
    "$peername" "$key" "$wgip" "$pubip" "$port" >> /etc/wireguard/wg0.conf
  added=1
else echo "peer zaten var: $peername"; fi
sleep 2
if (( before )) && ! probe_mon; then
  echo "HATA: nodeMonitor erişimi kesildi, GERİ ALINIYOR" >&2
  (( added )) && { wg set wg0 peer "$key" remove; ip route del "${wgip}/32" dev wg0 2>/dev/null || true; }
  cp -a "$bak" /etc/wireguard/wg0.conf; exit 1
fi
# ufw: yalnızca EKLEME
if [[ "$mode" == spoke ]]; then
  ufw allow from "$pubip" to any port "$port" proto udp comment 'WireGuard fikrimdir peer' >/dev/null
  (( svc )) && ufw allow in on wg0 from "$wgip" to any port "$svc" proto tcp comment "fikrimdir ${peername}" >/dev/null
else
  # node2: blanket kural [10.10.0.0/24] var; bu peer için ÖNCE özel allow, SONRA deny (ikisi de en üste)
  if ! ufw status | grep -F "$wgip" | grep -qF "${svc}/tcp on wg0"; then
    ufw insert 1 allow in on wg0 from "$wgip" to any port "$svc" proto tcp comment "fikrimdir offsite ${peername}" >/dev/null
    ufw insert 2 deny in on wg0 from "$wgip" comment "fikrimdir ${peername}: yalniz ${svc}/tcp" >/dev/null
  else echo "node2 ufw kuralı zaten var: $peername"; fi
fi
if (( before )) && ! probe_mon; then echo "HATA: ufw sonrası nodeMonitor probu başarısız!" >&2; exit 1; fi
echo "OK: $peername"
REMOTE
}

# ONLY=<node> verilirse yalnız o node'u içeren çiftler işlenir (ör. ONLY=nodeL bash wg_mesh_sync.sh --apply)
for pr in "${PAIRS[@]}"; do
  [[ -z "${ONLY:-}" || " $pr " == *" $ONLY "* ]] || continue
  read -r a b <<<"$pr"; add_peer "$a" "$b"; add_peer "$b" "$a"
done

if step "doğrulama: el sıkışmalar ve nodeMonitor erişimi"; then
  sleep 5
  for n in nodeDE node102 node2 nodeL; do echo "== $n"; ssh -o BatchMode=yes "$(field "$n" 1)" 'sudo wg show wg0 latest-handshakes | awk "{print \$1, (\$2>0 ? systime()-\$2 \"s önce\" : \"hiç\")}" | head -20' || true; done
fi
