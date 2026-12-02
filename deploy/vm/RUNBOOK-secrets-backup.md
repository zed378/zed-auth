# Runbook — Secrets backup and watchdog

Spec: [`TASKS/specs/P0-20-secrets-backup-and-watchdog.md`](../../TASKS/specs/P0-20-secrets-backup-and-watchdog.md).

## What runs

| When (UTC) | Unit | Does |
|---|---|---|
| 03:15 | `zed-auth-backup` | Database dump with a verified restore; records success |
| 03:45 | `zed-auth-secrets-backup` | Archives `secrets/` and `.env`, verifies, writes both copies |
| hourly | `zed-auth-watchdog` | Alerts on missing state and on backups that stopped |

| Copy | Where | Readable by |
|---|---|---|
| Local | `/var/backups/zed-auth-secrets/*.tar` | root |
| Off-host | `/var/backups/zed-auth-offsite/*.tar.cms`, collected by the Windows PC | whoever holds the private key |

Both are kept 30 days. The local copy survives the loss of `auth-state`; only the
off-host copy survives the loss of the disk. Database dumps are **not** off-host.

## Install or update (on the VM)

```bash
cd ~/auth && git pull
sudo deploy/vm/watch/install.sh /path/to/recipient.pem   # the certificate is needed once
sudo systemctl start zed-auth-backup zed-auth-secrets-backup
```

## Create the backup key (on the PC, once; renew yearly)

```bash
openssl req -x509 -newkey rsa:4096 -nodes -days 730 \
  -subj "/CN=zed-auth staging secrets backup" \
  -keyout backup-private.pem -out recipient.pem
```

Only `recipient.pem` goes to the VM. Keep `backup-private.pem` in a password
manager: without it the off-host copies cannot be read, and anyone with it and a
copy can sign tokens as this deployment (`deploy/SECRETS.md`).

## Alerts

Create a bot with `@BotFather`, then on the VM:

```bash
sudo /usr/local/lib/zed-auth/watchdog.sh configure   # asks for the token, no echo
sudo /usr/local/lib/zed-auth/watchdog.sh test
```

The configuration is `/etc/zed-auth-watch/telegram.env` (root, 0600), outside
`auth-state`. Until it exists the unit fails and says so in the journal.

The watchdog runs on the machine it watches. A VM that is down sends nothing.

## The Windows collector

Its key is limited on the VM by this `authorized_keys` line:

```text
restrict,command="/usr/local/lib/zed-auth/pull-gate.sh" ssh-ed25519 AAAA… zed-auth-secrets-pull
```

`Pull-SecretsBackup.ps1` runs daily from a scheduled task while the user is logged
on. Its log is `%USERPROFILE%\ZedAuthBackups\staging\pull.log`. The watchdog
alerts when no copy has been acknowledged for 7 days.

## Restore the secrets

From the local copy, on the VM:

```bash
sudo ls /var/backups/zed-auth-secrets
work=$(sudo mktemp -d) && sudo tar -xf /var/backups/zed-auth-secrets/<archive>.tar -C "$work"
sudo install -d -o infra -g infra -m 0700 /home/infra/auth-state
sudo install -m 0600 -o infra -g infra "$work/env" /home/infra/auth-state/.env
sudo mkdir -p /home/infra/auth-state/secrets && sudo cp "$work/secrets/"* /home/infra/auth-state/secrets/
sudo AUTH_SECRETS_DIR=/home/infra/auth-state/secrets ~/auth/deploy/vm/secrets.sh fix
sudo rm -rf "$work"
```

From an off-host copy, decrypt first (on a trusted machine), then copy the `.tar`
to the VM over SSH and continue as above:

```bash
openssl cms -decrypt -binary -inform DER -in <archive>.tar.cms \
  -inkey backup-private.pem -out secrets.tar
```

Afterwards recreate the service so it mounts the restored directory, and run the
acceptance scripts. A key rotated after the archive was taken is not in it: check
`keyctl list` against the restored files before restarting.

## Reading an alert

| Alert | Do |
|---|---|
| secrets or environment file missing; service not mounted on the current directory | **Do not restart.** Restore as above, then recreate the service |
| referenced secret missing | Restore that file |
| database or secrets backup stale | `systemctl status` and `journalctl -u` the unit named |
| off-host copy stale | Check the PC is on and read `pull.log` |
