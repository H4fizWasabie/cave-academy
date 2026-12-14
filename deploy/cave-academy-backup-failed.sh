#!/usr/bin/env bash
# Emails ALERT_EMAIL through Brevo when cave-academy-backup fails. Installed to /usr/local/bin/cave-academy-backup-failed
# by deploy/production.sh and run by cave-academy-backup-failed.service (OnFailure of the backup unit).
set -euo pipefail
set -a; . /etc/cave-academy/backup.env; set +a
# /etc/cave-academy/env is a systemd EnvironmentFile (MAIL_FROM has unquoted <>), not bash: read the two values.
envval() { sed -n "s/^$1=//p" /etc/cave-academy/env | tail -n 1 | sed 's/^"\(.*\)"$/\1/'; }
BREVO_API_KEY=$(envval BREVO_API_KEY)
from=$(envval MAIL_FROM)
from=${from:-The Cave Academy <noreply@thecaveacademy.com>}
re='^(.*[^ ]) *<(.+)>$'
if [[ $from =~ $re ]]; then name=${BASH_REMATCH[1]} addr=${BASH_REMATCH[2]}; else name="" addr=$from; fi
log=$(journalctl -u cave-academy-backup -n 40 --no-pager -o cat)
body=$(jq -n --arg name "$name" --arg addr "$addr" --arg to "$ALERT_EMAIL" --arg host "$(hostname)" --arg log "$log" \
	'{sender: {name: $name, email: $addr}, to: [{email: $to}], subject: "The Cave Academy backup FAILED on \($host)",
	  textContent: "The Cave Academy database backup failed. The last log lines:\n\n\($log)\n\nRun it again by hand: systemctl start cave-academy-backup"}')
# The key goes in a curl config file, not the command line other users can see.
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
(umask 077; printf 'header = "api-key: %s"\n' "$BREVO_API_KEY" >"$work/curlrc")
curl -fsS -m 20 -o /dev/null -K "$work/curlrc" https://api.brevo.com/v3/smtp/email \
	-H "Content-Type: application/json" -H "Accept: application/json" -d "$body"
