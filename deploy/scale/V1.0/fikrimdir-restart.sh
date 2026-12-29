#!/usr/bin/env bash
# fikrimdir-restart — nodeDE'de fikrimdir için güvenli GitOps dağıtımı + ADR-16 Nginx sync + otomatik geri alma
# Kullanım: fikrimdir-restart [--force]     (tucibeyin, 2gai veya root olarak; systemctl/nginx için sudo destekler)
set -euo pipefail

WEBROOT="/var/www/fikrimdir.com"
PROJECT="fikrimdir"
REPO="git@github.com:tucibeyin/fikrimdir.git"
BRANCH="main"
HEALTH_URL="http://127.0.0.1:8210/api/health"
SSL_CERT="/etc/letsencrypt/live/fikrimdir.com/fullchain.pem"
LOG_TAG="[fikrimdir-restart]"
log() { echo "$LOG_TAG $(date '+%Y-%m-%d %H:%M:%S') $*"; }
umask 002

RUN_SUDO=""
[[ "$(id -u)" -ne 0 ]] && RUN_SUDO="sudo"

g() {
    if [[ "$(id -u)" -eq 0 ]]; then
        sudo -Hu 2gai git -c safe.directory="$WEBROOT" -C "$WEBROOT" "$@"
    else
        git -c safe.directory="$WEBROOT" -C "$WEBROOT" "$@"
    fi
}

# ADR-16 / teqlif standardı: proje kapsamlı conf.d/<proje>/*.conf senkronizasyonu (00-* atlanır, .bak + nginx -t atomik rollback)
sync_nginx() {
    local conf_root="$1"
    local allowed_project="$2"
    local src_dir="${conf_root}/${allowed_project}"
    [[ -d "$src_dir" ]] || return 0
    [[ "$allowed_project" == 00-* ]] && return 0

    local dst_dir="/etc/nginx/conf.d/${allowed_project}"
    $RUN_SUDO mkdir -p "$dst_dir"

    local reloaded=""
    local all_updated=() all_added=()

    for live_conf in "$dst_dir"/*.conf; do
        [[ -f "$live_conf" ]] || continue
        local live_fname
        live_fname="$(basename "$live_conf")"
        if [[ ! -f "$src_dir/$live_fname" ]]; then
            $RUN_SUDO cp -f "$live_conf" "${live_conf}.bak"
            all_updated+=("$live_conf")
            $RUN_SUDO rm -f "$live_conf"
            log "Nginx config silindi (repo'da yok): ${allowed_project}/${live_fname}"
            reloaded="yes"
        fi
    done

    for conf in "$src_dir"/*.conf; do
        [[ -f "$conf" ]] || continue
        local fname dst
        fname="$(basename "$conf")"
        dst="$dst_dir/$fname"
        if ! cmp -s "$conf" "$dst" 2>/dev/null; then
            if [[ -f "$dst" ]]; then
                $RUN_SUDO cp -f "$dst" "${dst}.bak"
                all_updated+=("$dst")
            else
                all_added+=("$dst")
            fi
            $RUN_SUDO install -m 0644 -o root -g root "$conf" "$dst"
            log "Nginx config güncellendi: ${allowed_project}/${fname}"
            reloaded="yes"
        fi
    done

    if [[ -n "$reloaded" ]]; then
        if ! $RUN_SUDO systemctl is-active nginx >/dev/null 2>&1; then
            log "Nginx durmuş — test ve reload atlandı"
        elif $RUN_SUDO nginx -t >/dev/null 2>&1; then
            $RUN_SUDO systemctl reload nginx
            log "nginx reload tamamlandı"
            local f
            for f in ${all_updated[@]+"${all_updated[@]}"}; do
                $RUN_SUDO rm -f "${f}.bak"
            done
        else
            log "HATA: nginx -t başarısız — değişen dosyalar geri yükleniyor..."
            local f
            for f in ${all_updated[@]+"${all_updated[@]}"}; do
                [[ -f "${f}.bak" ]] && { $RUN_SUDO cp -f "${f}.bak" "$f"; $RUN_SUDO rm -f "${f}.bak"; }
            done
            for f in ${all_added[@]+"${all_added[@]}"}; do
                $RUN_SUDO rm -f "$f"
            done
            $RUN_SUDO nginx -t >/dev/null 2>&1 && $RUN_SUDO systemctl reload nginx || true
            return 1
        fi
    fi
    return 0
}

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
        $RUN_SUDO systemctl restart fikrimdir-api || true
    fi
    exit 1
}

# 3b. GÜVENCE: webroot bir git checkout'udur. nginx kökü frontend/ olmalı (fikrimdir-frontend-v1).
CONF_ROOT="$WEBROOT/deploy/scale/V1.0/$(hostname -s)/resources/nginx/conf.d"
CHECK_CONF="$CONF_ROOT/$PROJECT/main.conf"
[[ -f "$CHECK_CONF" ]] || CHECK_CONF="/etc/nginx/conf.d/$PROJECT/main.conf"
if ! grep -q 'fikrimdir-frontend-v1' "$CHECK_CONF" 2>/dev/null; then
    log "HATA: nginx config içinde frontend kökü işaretçisi (fikrimdir-frontend-v1) yok ($CHECK_CONF)."
    rollback
fi

# 4. Uygulama (yalnızca backend varsa). fkmd (zincir düğümü) burada yeniden BAŞLATILMAZ: ayrı yaşam döngüsü (§17).
if (( HAS_APP )); then
    [[ -d venv ]] || python3 -m venv venv
    venv/bin/pip install -q -r backend/requirements.txt || rollback
    if [[ -f backend/alembic.ini ]]; then
        (cd backend && set -a && source /etc/fikrimdir/fikrimdir.env && set +a && ../venv/bin/alembic upgrade head) || rollback
    fi
    $RUN_SUDO systemctl restart fikrimdir-api || rollback
    ok=0; for _ in $(seq 1 20); do curl -fsS "$HEALTH_URL" >/dev/null 2>&1 && { ok=1; break; }; sleep 1; done
    (( ok )) || { log "sağlık kontrolü başarısız: $HEALTH_URL"; rollback; }
fi

# 5. ADR-16 proje kapsamlı Nginx senkronizasyonu (SSL mevcutsa) + doğrula + reload
if $RUN_SUDO test -f "$SSL_CERT"; then
    sync_nginx "$CONF_ROOT" "$PROJECT" || rollback
fi

if $RUN_SUDO nginx -t >/dev/null 2>&1; then
    $RUN_SUDO systemctl reload nginx
    log "nginx yeniden yüklendi."
else
    log "HATA: nginx config testi başarısız."
    rollback
fi
log "Dağıtım başarıyla tamamlandı: $(g rev-parse --short HEAD)"
