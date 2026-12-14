#!/usr/bin/env bash
# Daily consistent copy of the SQLite database, 14 days kept on the VPS and shipped off-site to R2 with restic. Installed to /usr/local/bin/cave-academy-backup by
# deploy/production.sh and run by cave-academy-backup.timer. See docs/deploy.md, Backups.
set -euo pipefail
db=/var/lib/cave-academy/cave-academy.db
dir=/var/backups/cave-academy
out="$dir/cave-academy-$(date +%F).db"
trap 'rm -f "$out.tmp"' EXIT

# .backup is safe while the app writes, unlike cp.
sqlite3 "$db" ".backup '$out.tmp'"
[ "$(sqlite3 "$out.tmp" 'PRAGMA integrity_check')" = ok ] || { echo "backup failed the integrity check" >&2; exit 1; }
mv "$out.tmp" "$out"
find "$dir" -name 'cave-academy-*.db' -mtime +14 -delete

# Off-site: a restic snapshot of today's copy in Cloudflare R2. The local copy above is already written
# when this fails. /etc/cave-academy/backup.env (root:cave_academy, 0640) sets RESTIC_REPOSITORY,
# RESTIC_PASSWORD and the R2 keys; see docs/deploy.md, Backups.
set -a; . /etc/cave-academy/backup.env; set +a
restic cat config >/dev/null 2>&1 || restic init
restic backup --quiet "$out"
restic forget --quiet --keep-daily 7 --keep-weekly 4 --keep-monthly 6 --prune
echo "backup done: $out (and R2)"
