#!/usr/bin/env bash
# _common.sh — fikrimdir scriptleri için ortak yardımcılar (source edilir)
# Kural: scriptler varsayılan olarak DRY-RUN'dır; değişiklik için --apply gerekir.

APPLY=0
parse_apply() { local a; for a in "$@"; do [[ "$a" == "--apply" ]] && APPLY=1; done; return 0; }
log()  { printf '[fikrimdir] %s\n' "$*"; }
die()  { printf '[fikrimdir] HATA: %s\n' "$*" >&2; exit 1; }
# step "açıklama": --apply ise 0 (çalıştır), değilse açıklamayı yazıp 1 döner
step() { if (( APPLY )); then log "ADIM: $1"; return 0; else log "[dry-run] $1"; return 1; fi; }
need_root() { [[ $EUID -eq 0 ]] || die "root gerekli: sudo bash $0 [--apply]"; }
gen_secret() { openssl rand -hex 24; }

OS_USER="tucibeyin"
ETC_DIR="/etc/fikrimdir"
STATE_DIR="/var/lib/fikrimdir"
REPO_DIR="/var/www/fikrimdir.com"
V1="${REPO_DIR}/deploy/scale/V1.0"

# Node sabitleri (cluster.yaml ile aynı tutulur)
NODEDE_WG=10.10.0.21;  NODEDE_PUB=31.56.7.48
NODE102_WG=10.10.0.102; NODE102_PUB=195.206.234.5
NODE2_PUB=135.125.223.43; NODE2_SSH_PORT=2222
LEDGER_EXPORT_PORT=8211; BLOB_PORT=8300; NODE2_REST_PORT=8200
FKM_P2P_PORT=7717        # fkmd P2P (zincir node'u), spesifikasyon §6.1
