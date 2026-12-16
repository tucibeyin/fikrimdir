#!/usr/bin/env bash
# fikrimdir-restart — nodeDE üzerinde fikrimdir.com için güvenli GitOps dağıtımı
# Kurulum: /usr/local/sbin/fikrimdir-restart (chmod +x)
# Kullanım: fikrimdir-restart [--force]
set -euo pipefail

WEBROOT="/var/www/fikrimdir.com"
REPO="git@github.com:tucibeyin/fikrimdir.git"
BRANCH="main"
LOG_TAG="[fikrimdir-restart]"

log() { echo "$LOG_TAG $(date '+%Y-%m-%d %H:%M:%S') $*"; }

# 1. Hedef dizin kontrolü
if [[ ! -d "$WEBROOT/.git" ]]; then
    log "Webroot Git repo değil. İlk kurulum yapılıyor..."
    mkdir -p "$WEBROOT"
    git clone --branch "$BRANCH" --single-branch "$REPO" "$WEBROOT"
    log "İlk klon tamamlandı."
    exit 0
fi

# 2. Yerel değişiklik var mı? (varsa güvenlik için dur)
cd "$WEBROOT"
if [[ -n "$(git status --porcelain)" ]]; then
    if [[ "${1:-}" == "--force" ]]; then
        log "UYARI: Yerel değişiklikler --force ile sıfırlanıyor."
        git checkout -- .
    else
        log "HATA: Yerel değişiklikler mevcut. --force ile sıfırlayın veya elle inceleyin."
        exit 1
    fi
fi

# 3. Güncel main'i çek
log "main dalı güncelleniyor..."
git fetch origin "$BRANCH"
git reset --hard "origin/$BRANCH"

# 4. nginx'i doğrula ve yeniden yükle
if nginx -t >/dev/null 2>&1; then
    systemctl reload nginx
    log "nginx yeniden yüklendi."
else
    log "HATA: nginx config testi başarısız. Değişiklik uygulanmadı."
    exit 1
fi

log "Dağıtım başarıyla tamamlandı: $(git rev-parse --short HEAD)"
