#!/usr/bin/env bash
# nodeM_firstboot.sh — dış (WG dışı) madenci/hesap VPS'i nodeM'in ilk kurulumu. ROOT olarak, VPS üzerinde çalışır.
# Kullanım: bash -s -- [--apply] < nodeM_firstboot.sh      (varsayılan DRY-RUN: ne yapacağını yazar)
# Yapar: hostname nodeM, kullanıcılar tucibeyin ve 2gai (ikisi de şifresiz tam sudo), anahtarlar, 3 GB swap, btop+curl,
#        /fikrimdir/{data,config,logs}, ufw (varsayılan reddet, yalnız 22/tcp).
# YAPMAZ: sshd sertleştirme (root/parola girişi kapatma). Anahtar girişi doğrulandıktan sonra ayrı adımda yapılır.
# Burada yalnızca GENEL anahtarlar bulunur, secret yoktur. nodeM WireGuard ağına KATILMAZ: dışarıdan biri gibi davranır.
set -euo pipefail
APPLY=0; [[ "${1:-}" == "--apply" ]] && APPLY=1
HOST=nodeM
TUCI_KEY='ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIHOVY8TdbwtZS3QVQR4J6lB7FzXDXZul5ENf1v1djvQL tucibeyin@nodeM'
GAI_KEY='ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIBJXfN9TvieSdoQTMMleFPPENGioDWJet2ly06RffsIj 2gai-cluster@nodeMonitor'
step() { if (( APPLY )); then echo "[nodeM] ADIM: $1"; return 0; else echo "[nodeM] [dry-run] $1"; return 1; fi; }
[[ $EUID -eq 0 ]] || { echo "root olmalı"; exit 1; }
command -v apt-get >/dev/null || { echo "apt-get yok: Debian/Ubuntu bekleniyor, durduruldu"; exit 1; }

if step "paketler: sudo, openssh-server, ufw, curl, btop, ca-certificates"; then
  export DEBIAN_FRONTEND=noninteractive; apt-get update -qq
  apt-get install -y -qq sudo openssh-server ufw curl btop ca-certificates >/dev/null
fi
if step "hostname=$HOST; grup 2gai; kullanıcılar tucibeyin (grup 2gai'de) ve 2gai"; then
  hostnamectl set-hostname "$HOST"
  grep -q "127.0.1.1 $HOST" /etc/hosts || echo "127.0.1.1 $HOST" >> /etc/hosts
  getent group 2gai >/dev/null || groupadd 2gai
  id tucibeyin >/dev/null 2>&1 || useradd -m -s /bin/bash tucibeyin
  id 2gai >/dev/null 2>&1 || useradd -m -s /bin/bash -g 2gai 2gai
  usermod -aG 2gai tucibeyin
fi
if step "SSH anahtarları: tucibeyin (nodeM anahtarı) ve 2gai (2gai-cluster anahtarı)"; then
  for u in tucibeyin 2gai; do install -d -m 700 -o "$u" -g "$u" "/home/$u/.ssh"; done
  printf '%s\n' "$TUCI_KEY" > /home/tucibeyin/.ssh/authorized_keys
  printf '%s\n' "$GAI_KEY"  > /home/2gai/.ssh/authorized_keys
  chown tucibeyin:tucibeyin /home/tucibeyin/.ssh/authorized_keys; chown 2gai:2gai /home/2gai/.ssh/authorized_keys
  chmod 600 /home/tucibeyin/.ssh/authorized_keys /home/2gai/.ssh/authorized_keys
fi
if step "sudo: tucibeyin ve 2gai tam şifresiz (root seviyesi)"; then
  printf 'tucibeyin ALL=(ALL) NOPASSWD:ALL\n2gai ALL=(ALL) NOPASSWD:ALL\n' > /etc/sudoers.d/10-nodeM
  chmod 440 /etc/sudoers.d/10-nodeM; visudo -cf /etc/sudoers.d/10-nodeM >/dev/null
  su -s /bin/bash tucibeyin -c 'sudo -n true' && echo "  sudo doğrulandı (tucibeyin)"
  su -s /bin/bash 2gai -c 'sudo -n true' && echo "  sudo doğrulandı (2gai)"
fi
if step "swap: 3 GB /swapfile (yoksa), fstab, vm.swappiness=10"; then
  if ! swapon --show=NAME --noheadings | grep -qx /swapfile; then
    [[ -f /swapfile ]] || { fallocate -l 3G /swapfile; chmod 600 /swapfile; mkswap /swapfile >/dev/null; }
    swapon /swapfile
  fi
  grep -q '^/swapfile ' /etc/fstab || echo '/swapfile none swap sw 0 0' >> /etc/fstab
  echo 'vm.swappiness=10' > /etc/sysctl.d/99-nodeM.conf; sysctl -q -p /etc/sysctl.d/99-nodeM.conf
fi
if step "dizin düzeni: /fikrimdir/{data,config,logs}"; then
  install -d -m 755 -o tucibeyin -g 2gai /fikrimdir /fikrimdir/data /fikrimdir/logs
  install -d -m 750 -o tucibeyin -g 2gai /fikrimdir/config
fi
if step "ufw: varsayılan reddet, yalnız 22/tcp açık, etkinleştir"; then
  ufw default deny incoming >/dev/null; ufw default allow outgoing >/dev/null
  ufw allow 22/tcp comment 'ssh' >/dev/null
  ufw --force enable >/dev/null
fi
echo "[nodeM] hostname: $(hostname) | bellek: $(free -m | awk '/Mem:/{print $2" MB"}') | swap: $(swapon --show=NAME,SIZE --noheadings | tr '\n' ' ') | CPU: $(nproc)"
echo "[nodeM] genel IP: $(ip -4 route get 1.1.1.1 | sed -n 's/.* src \([0-9.]*\).*/\1/p')"
if (( APPLY )); then echo "[nodeM] TAMAM. Bu root oturumunu KAPATMA: önce yerelden 'ssh nodeM' dene."; else echo "[nodeM] dry-run bitti (--apply ile uygula)."; fi
