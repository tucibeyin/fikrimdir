#!/usr/bin/env bash
# nodeD_firstboot.sh — YENİ node'un ilk kurulumu. ROOT olarak, node üzerinde çalışır (repo klonu yoktur, komut ssh oturumuna yapıştırılır).
# Kullanım: bash -s -- [--apply] < nodeD_firstboot.sh      (varsayılan DRY-RUN: ne yapacağını yazar)
# Yapar: hostname, kullanıcılar tucibeyin ve 2gai (+grup 2gai), şifresiz sudo, anahtar kurulumu, /project/fikrimdir düzeni,
#        sshd sertleştirme (root girişi ve parola girişi kapalı), root parolası kilitli.
# Sırası güvenlidir: sudo ve anahtar doğrulanmadan sshd/root kapatılmaz; mevcut root oturumu açık kalır (yeniden başlatma oturumu düşürmez).
# Burada yalnızca GENEL anahtarlar bulunur, secret yoktur.
set -euo pipefail
APPLY=0; [[ "${1:-}" == "--apply" ]] && APPLY=1
HOST=nodeD
TUCI_KEY='ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAILJOyQwnTNS/gBKHSgZFBLPxOo+zQ/kw5mQ1W5ceQHWy tucibeyin@nodeD'
GAI_KEY='ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIBJXfN9TvieSdoQTMMleFPPENGioDWJet2ly06RffsIj 2gai-cluster@nodeMonitor'
step() { if (( APPLY )); then echo "[nodeD] ADIM: $1"; return 0; else echo "[nodeD] [dry-run] $1"; return 1; fi; }
[[ $EUID -eq 0 ]] || { echo "root olmalı"; exit 1; }
command -v apt-get >/dev/null || { echo "apt-get yok: Debian/Ubuntu bekleniyor, durduruldu"; exit 1; }

if step "paketler: sudo, openssh-server, ufw (yoksa)"; then
  export DEBIAN_FRONTEND=noninteractive; apt-get update -qq; apt-get install -y -qq sudo openssh-server ufw ca-certificates >/dev/null
fi
if step "hostname=$HOST; grup 2gai; kullanıcılar tucibeyin (grup 2gai'de) ve 2gai"; then
  hostnamectl set-hostname "$HOST"
  grep -q "127.0.1.1 $HOST" /etc/hosts || echo "127.0.1.1 $HOST" >> /etc/hosts
  getent group 2gai >/dev/null || groupadd 2gai
  id tucibeyin >/dev/null 2>&1 || useradd -m -s /bin/bash tucibeyin
  id 2gai >/dev/null 2>&1 || useradd -m -s /bin/bash -g 2gai 2gai
  usermod -aG 2gai tucibeyin
fi
if step "SSH anahtarları: tucibeyin ve 2gai (2gai: nodeMonitor'ün 2gai-cluster anahtarı)"; then
  for u in tucibeyin 2gai; do
    install -d -m 700 -o "$u" -g "$u" "/home/$u/.ssh"
  done
  printf '%s\n' "$TUCI_KEY" > /home/tucibeyin/.ssh/authorized_keys
  printf '%s\n' "$GAI_KEY"  > /home/2gai/.ssh/authorized_keys
  chown tucibeyin:tucibeyin /home/tucibeyin/.ssh/authorized_keys; chown 2gai:2gai /home/2gai/.ssh/authorized_keys
  chmod 600 /home/tucibeyin/.ssh/authorized_keys /home/2gai/.ssh/authorized_keys
fi
if step "sudo: tucibeyin tam şifresiz; 2gai diğer node'lardaki gibi kısıtlı şifresiz (restart/deploy/status/journal)"; then
  cat > /etc/sudoers.d/10-nodeD <<'SUDO'
tucibeyin ALL=(ALL) NOPASSWD:ALL
2gai ALL=(ALL) NOPASSWD: /usr/local/sbin/*-restart, /usr/local/sbin/*-deploy, /usr/bin/systemctl status *, /usr/bin/systemctl is-active *, /usr/bin/journalctl -u *
SUDO
  chmod 440 /etc/sudoers.d/10-nodeD; visudo -cf /etc/sudoers.d/10-nodeD >/dev/null
  su -s /bin/bash tucibeyin -c 'sudo -n true' && echo "  sudo doğrulandı (tucibeyin)"
fi
if step "dizin düzeni (node1/node2 gibi): /project/fikrimdir/{data,config,logs}"; then
  install -d -m 755 -o root -g root /project
  install -d -m 755 -o tucibeyin -g tucibeyin /project/fikrimdir /project/fikrimdir/data /project/fikrimdir/logs
  install -d -m 750 -o tucibeyin -g tucibeyin /project/fikrimdir/config
  install -d -m 2775 -o tucibeyin -g 2gai /var/lib/fikrimdir 2>/dev/null || true
fi
if step "sshd sertleştirme: root girişi KAPALI, parola KAPALI, yalnız tucibeyin ve 2gai (drop-in 00-0-nodeD.conf, sağlayıcının 00-deluxhost-root-password.conf dosyasından önce okunur)"; then
  cat > /etc/ssh/sshd_config.d/00-0-nodeD.conf <<'SSHD'
PermitRootLogin no
PasswordAuthentication no
KbdInteractiveAuthentication no
PubkeyAuthentication yes
AllowUsers tucibeyin 2gai
SSHD
  sshd -t
  EFF="$(sshd -T)"   # önce değişkene al: 'grep -q' erken çıkınca pipefail SIGPIPE'ı hata sayar
  if ! grep -qx 'permitrootlogin no' <<<"$EFF" || ! grep -qx 'passwordauthentication no' <<<"$EFF"; then
    echo "HATA: etkin ayar sertleştirmeyi yansıtmıyor (başka bir drop-in öne geçiyor), geri alınıyor"; rm -f /etc/ssh/sshd_config.d/00-0-nodeD.conf; exit 1
  fi
  systemctl reload ssh 2>/dev/null || systemctl reload sshd
  passwd -l root >/dev/null
  echo "  sshd etkin ayarlar:"; sshd -T | grep -E '^(permitrootlogin|passwordauthentication|kbdinteractiveauthentication|pubkeyauthentication|allowusers) '
fi
echo "[nodeD] genel IP: $(ip -4 route get 1.1.1.1 | sed -n 's/.* src \([0-9.]*\).*/\1/p')"
if (( APPLY )); then echo "[nodeD] TAMAM. Bu root oturumunu KAPATMA: önce yerelden 'ssh nodeD' dene."; else echo "[nodeD] dry-run bitti (--apply ile uygula)."; fi
