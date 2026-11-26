#!/usr/bin/env bash
#
# Installs the secrets backup and watchdog (P0-20). Idempotent. Run as root from
# a checkout:
#
#   sudo deploy/vm/watch/install.sh [recipient-certificate.pem]
#
# Scripts are copied out of the checkout and owned by root, so what the timers
# run does not change when the checkout does, and survives its deletion.

set -euo pipefail

[[ $EUID -eq 0 ]] || { echo "run as root" >&2; exit 1; }

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
readonly here
readonly LIB=/usr/local/lib/zed-auth
readonly OPERATOR="${ZW_OPERATOR:-infra}"

install -d -m 0755 "$LIB" /var/lib/zed-auth-watch
install -d -m 0700 /etc/zed-auth-watch /var/backups/zed-auth-secrets
install -d -m 0750 -g "$OPERATOR" /var/backups/zed-auth-offsite
install -d -m 0755 -o "$OPERATOR" -g "$OPERATOR" /var/lib/zed-auth-watch/offsite

for script in backup-secrets.sh watchdog.sh pull-gate.sh; do
  install -m 0755 "$here/$script" "$LIB/$script"
done

if [[ $# -ge 1 ]]; then
  openssl x509 -in "$1" -noout || { echo "$1 is not a certificate" >&2; exit 1; }
  if grep -q 'PRIVATE KEY' "$1"; then
    echo "$1 contains a private key; only the certificate belongs on this host" >&2
    exit 1
  fi
  install -m 0644 "$1" /etc/zed-auth-watch/backup-recipient.pem
fi

for unit in zed-auth-secrets-backup.service zed-auth-secrets-backup.timer \
  zed-auth-watchdog.service zed-auth-watchdog.timer; do
  install -m 0644 "$here/$unit" "/etc/systemd/system/$unit"
done
install -m 0644 "$here/../zed-auth-backup.service" /etc/systemd/system/zed-auth-backup.service

systemctl daemon-reload
systemctl enable --now zed-auth-secrets-backup.timer zed-auth-watchdog.timer
echo "installed. Configure alerts with: sudo $LIB/watchdog.sh configure"
