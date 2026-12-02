# P0-20 — Secrets backup and backup watchdog

Date: 2026-11-26. Status: installed on staging; Telegram delivery pending the
operator's bot token. [Spec](../../TASKS/specs/P0-20-secrets-backup-and-watchdog.md),
[runbook](../../deploy/vm/RUNBOOK-secrets-backup.md).

## Why

The secrets directory was lost twice and nothing held a copy (`PG-29`). After the
second loss the nightly backup failed for nine nights unnoticed (`BL-01`).

## Built

- Daily archive of `secrets/` and `.env`, verified by extraction and against the
  keys the database and environment file name. Root-only copy outside
  `auth-state`; AES-256-GCM copy for off-host collection.
- Hourly watchdog: missing state or referenced key, service mounted on a removed
  directory, database or secrets backup older than 36 hours, no off-host copy in
  7 days. Telegram, repeated daily, with a recovery message.
- Windows collector with an SSH key limited to a three-command gate.
- The database backup unit records success, and now recreates a deleted
  `auth-state` as the operator's rather than root's.

## Verified

- `scripts/test-vm-watch.sh`: 56 passed. Seven deliberate breakages of the
  scripts each made it fail.
- Staging: both backups succeed. The collected copy decrypts on the PC and all
  five files hash the same as on the VM. The collector key is refused a shell,
  other commands and port forwarding. The watchdog reports healthy, and reports
  simulated missing secrets and stale backups. The scheduled task ran with
  result 0.
- No Telegram message has been delivered yet.

## Open

- `watchdog.sh configure` on the VM, then `watchdog.sh test`.
- The backup private key is on the same PC as the collected copies; it belongs in
  a password manager.
- Database dumps are still on the VM disk only.
- The watchdog cannot report a VM that is down.
