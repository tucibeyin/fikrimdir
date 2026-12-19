#!/usr/bin/env bash
# fikrimdir-restart — nodeDE'de fikrimdir için güvenli GitOps dağıtımı + otomatik geri alma
# Kullanım: fikrimdir-restart [--force]     (tucibeyin olarak; systemctl/nginx için sudo kullanır)
# Not: webroot'un sahibi tucibeyin olmalı (bootstrap_nodeDE.sh ayarlar).
set -euo pipefail

WEBROOT="/var/www/fikrimdir.com"
REPO="git@github.com:tucibeyin/fikrimdir.git"
BRANCH="main"
HEALTH_URL="http://127.0.0.1:8210/api/health"
LOG_TAG="[fikrimdir-restart]"
log() { echo "$LOG_TAG $(date '+%Y-%m-%d %H:%M:%S') $*"; }
# tucibeyin ve 2gai'nin her biri kendi GitHub anahtarıyla çeker; checkout ortak grupta (2gai, setgid, g+rw) olduğundan
# betik iki kullanıcıyla da çalışır (CLAUDE.md, Deploy Workflow).
umask 002
g() { git -c safe.directory="$WEBROOT" "$@"; }

# 1. İlk kurulum
if [[ ! -d "$WEBROOT/.git" ]]; then
    log "Webroot Git repo değil. İlk kurulum..."
    mkdir -p "$WEBROOT"
    git clone --branch "$BRANCH" --single-branch "$REPO" "$WEBROOT"
    log "İlk klon tamamlandı."
    exit 0
fi
cd "$WEBROOT"

# 2. Yerel değişiklik koruması
if [[ -n "$(g status --porcelain)" ]]; then
    if [[ "${1:-}" == "--force" ]]; then
        log "UYARI: Yerel değişiklikler --force ile sıfırlanıyor."
        g checkout -- .
    else
        log "HATA: Yerel değişiklikler mevcut. --force ile sıfırlayın veya elle inceleyin."
        exit 1
    fi
fi

# 2b. GÜVENCE: webroot bir git checkout'udur. nginx kökü frontend/ olmalı (nginx-fikrimdir.conf); aksi halde
#     deploy/, backend/, *.md (mimari, IP'ler) internetten okunabilir olur. Bu durumda dağıtım reddedilir.
if ! grep -q 'fikrimdir-frontend-v1' /etc/nginx/sites-enabled/fikrimdir.com 2>/dev/null; then
    log "HATA: canlı nginx'te frontend kökü işaretçisi (fikrimdir-frontend-v1) yok. Önce deploy/scale/V1.0/nginx-fikrimdir.conf'u uygulayın."
    exit 1
fi

# 3. Güncelle (geri alma noktası kaydedilir)
PREV="$(g rev-parse HEAD)"
g fetch origin "$BRANCH"
g reset --hard "origin/$BRANCH"
NEW="$(g rev-parse HEAD)"
log "Sürüm: ${PREV:0:7} -> ${NEW:0:7}"

HAS_APP=0; [[ -f backend/requirements.txt ]] && HAS_APP=1

rollback() {
    log "HATA: geri alınıyor -> ${PREV:0:7}"
    g reset --hard "$PREV"
    if (( HAS_APP )); then
        [[ -f backend/requirements.txt ]] && venv/bin/pip install -q -r backend/requirements.txt || true
        sudo systemctl restart fikrimdir-api || true
    fi
    exit 1
}

# 4. Uygulama (yalnızca backend varsa). fkmd (zincir düğümü) burada yeniden BAŞLATILMAZ: ayrı yaşam döngüsü (§17).
if (( HAS_APP )); then
    [[ -d venv ]] || python3 -m venv venv
    venv/bin/pip install -q -r backend/requirements.txt || rollback
    if [[ -f backend/alembic.ini ]]; then
        (cd backend && set -a && source /etc/fikrimdir/fikrimdir.env && set +a && ../venv/bin/alembic upgrade head) || rollback
    fi
    sudo systemctl restart fikrimdir-api || rollback
    ok=0; for _ in $(seq 1 20); do curl -fsS "$HEALTH_URL" >/dev/null 2>&1 && { ok=1; break; }; sleep 1; done
    (( ok )) || { log "sağlık kontrolü başarısız: $HEALTH_URL"; rollback; }
fi

# 5. nginx doğrula ve yeniden yükle
if sudo nginx -t >/dev/null 2>&1; then
    sudo systemctl reload nginx
    log "nginx yeniden yüklendi."
else
    log "HATA: nginx config testi başarısız."; (( HAS_APP )) && rollback || exit 1
fi
log "Dağıtım başarıyla tamamlandı: $(g rev-parse --short HEAD)"
