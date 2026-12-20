#!/usr/bin/env bash
# nodeM_sshd.sh — nodeM ssh sertleştirmesi (root ve parola girişi KAPALI, yalnız anahtar). nodeM'de root çalışır:
#   ssh nodeM 'sudo bash -s' < scripts/nodeM_sshd.sh
# Sağlayıcının root/parola AÇAN dosyaları (00-deluxhost-root-password.conf, 50-cloud-init.conf) etkisizleştirilir, özgünleri
# *.fikrimdir-orig olarak saklanır; ayar dosya sırasına güvenmez. UYARI: parola girişini DIŞARIDAN denemek crowdsec'i tetikler
# (ssh-bf, 4 saat ban); test için tek deneme yeter, ban gerekirse `ssh -J nodeD nodeM` ile girip `cscli decisions delete --ip <ip>`.
set -euo pipefail
cat > /etc/ssh/sshd_config.d/00-0-nodeM.conf <<'SSHD'
PermitRootLogin no
PasswordAuthentication no
KbdInteractiveAuthentication no
PubkeyAuthentication yes
AuthenticationMethods publickey
PermitEmptyPasswords no
AllowUsers tucibeyin 2gai
MaxAuthTries 3
LoginGraceTime 30
X11Forwarding no
SSHD
for f in /etc/ssh/sshd_config.d/00-deluxhost-root-password.conf /etc/ssh/sshd_config.d/50-cloud-init.conf; do
  [ -f "$f" ] && [ ! -f "$f.fikrimdir-orig" ] && cp -a "$f" "$f.fikrimdir-orig"
  [ -f "$f" ] && printf '# fikrimdir: devre dışı (root/parola girişi kapalı; bkz. 00-0-nodeM.conf). Özgün: %s.fikrimdir-orig\n' "$f" > "$f"
done
sshd -t
EFF="$(sshd -T)"
for k in 'permitrootlogin no' 'passwordauthentication no' 'kbdinteractiveauthentication no' 'authenticationmethods publickey'; do
  grep -qx "$k" <<<"$EFF" || { echo "HATA: etkin ayar yok: $k"; exit 1; }
done
systemctl reload ssh 2>/dev/null || systemctl reload sshd
sshd -T | grep -E '^(permitrootlogin|passwordauthentication|kbdinteractiveauthentication|authenticationmethods|maxauthtries|logingracetime|allowusers) '
