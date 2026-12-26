# Deploy runbook

Production is https://thecaveacademy.com/, on the same VPS as cave LMS (ssh host `vps`, root): one Go binary `/usr/local/bin/cave-academy` under systemd (`cave-academy`, port 8097), Caddy in front, SQLite at `/var/lib/cave-academy/cave-academy.db`. Staging is separate (`deploy/staging.sh`, see README).

| What | Where |
| --- | --- |
| Binary, previous binary | `/usr/local/bin/cave-academy`, `.prev` |
| Env file (secrets, mode 600) | `/etc/cave-academy/env` |
| Database | `/var/lib/cave-academy/cave-academy.db` |
| Deployed commit | `/var/lib/cave-academy/deployed` |
| Caddy site | `/etc/caddy/sites/cave-academy.caddy` |
| Backups | `/var/backups/cave-academy/cave-academy-YYYY-MM-DD.db` (14 days) |

## One-time setup

1. **DNS.** A records for `thecaveacademy.com` and `www.thecaveacademy.com` to `13.140.65.183`, at whoever hosts the DNS. In Cloudflare set them to DNS only (grey cloud): Caddy gets its certificates from Let's Encrypt and needs to reach the VPS directly. Do this before the first deploy; without it Caddy cannot get a certificate and the smoke test fails.
2. **Brevo domain authentication** (so mail from `noreply@thecaveacademy.com` is not marked as spam). In Brevo, Senders, Domains & Dedicated IPs, add `thecaveacademy.com` and create the records it shows: the `brevo-code` TXT, the two DKIM CNAMEs (`brevo1._domainkey`, `brevo2._domainkey`) and the DMARC TXT, with the proxy off (DNS only). Click Authenticate until it is green. Create a transactional API key (Settings, SMTP & API) for `BREVO_API_KEY`.
3. **`sqlite3` and `restic`** are already on the VPS (`which sqlite3 restic`); nothing to install.
4. **Env file.** The first `deploy/production.sh` creates `/etc/cave-academy/env` (mode 600), prints a reminder and stops. Edit it on the VPS (`ssh vps`, `nano /etc/cave-academy/env`) and fill in:

   | Key | Value |
   | --- | --- |
   | `BREVO_API_KEY` | the Brevo key from step 2, required (empty means email only goes to the log) |
   | `MAIL_FROM` | `The Cave Academy <noreply@thecaveacademy.com>` |
   | `ADMIN_EMAIL` | receives form submissions |
   | `BASE_URL` | `https://thecaveacademy.com`, required |
   | `BCL_WEBHOOK_KEY` | optional: a random key of at least 32 characters (`openssl rand -hex 24`) for paid tiers; see BCL checkout below |
   | `BCL_API_TOKEN` | optional: BCL API token; set together with `BCL_WEBHOOK_KEY` |

   Later deploys refuse to run while `BREVO_API_KEY` or `BASE_URL` is empty, and the unit sets `APP_ENV=production`, so the app itself refuses to start without them (or with an unparseable `MAIL_FROM`). Optional: `INTRO_VIDEO_URL` (default empty) is the intro video the "(2 Minit)" hero buttons open, and with it empty those buttons are hidden. `GET /healthz` returns `ok` when the database answers; the app shuts down gracefully on SIGTERM.
5. **First deploy**, then **first admin.** After `deploy/production.sh` has run:

   ```bash
   ssh vps 'runuser -u cave_academy -- env DB_PATH=/var/lib/cave-academy/cave-academy.db /usr/local/bin/cave-academy make-admin you@example.com'
   ```

   `make-admin <email>` (usage in the README) needs an account that already exists. Run it as `cave_academy` (not root) so the database file keeps its owner.
6. **Restic (optional, recommended).** See Backups below.

## Operations

### Deploy

```bash
git checkout main && git pull --ff-only
deploy/production.sh
```

It refuses a dirty tree and anything that is not `origin/main`'s HEAD, runs `./test.sh`, builds a linux/amd64 binary, keeps the old one as `cave-academy.prev`, installs the binary, systemd units and Caddy site, validates Caddy before reloading it, then checks `https://thecaveacademy.com/` and `/static/css/base.css` for 200. If the install or the smoke test fails it puts `.prev` back and exits non-zero. On success it writes the commit to `/var/lib/cave-academy/deployed`.

Deploy to staging first (`deploy/staging.sh`) when a change needs a real run.

### Rollback

```bash
deploy/production.sh rollback
```

Restores `cave-academy.prev` and restarts. It does not undo database changes: restore a backup for that (below). Only one step back exists; a second rollback in a row restores the binary that was just replaced.

### Logs and status

```bash
ssh vps journalctl -u cave-academy -f          # app log; without BREVO_API_KEY form emails show up here
ssh vps systemctl status cave-academy
ssh vps cat /var/lib/cave-academy/deployed     # the running commit
```

### Backups

`cave-academy-backup.timer` runs `/usr/local/bin/cave-academy-backup` daily at 03:30 (VPS time, after the cave LMS backup at 03:00). It makes a consistent copy with `sqlite3 .backup`, checks it with `PRAGMA integrity_check`, writes `/var/backups/cave-academy/cave-academy-YYYY-MM-DD.db` and deletes copies older than 14 days.

```bash
ssh vps systemctl list-timers cave-academy-backup.timer
ssh vps systemctl start cave-academy-backup.service   # run one now
ssh vps ls -l /var/backups/cave-academy
```

The same run then ships that copy off the VPS: a restic snapshot in Cloudflare R2, in its own repository at `cave-academy/` inside the cave LMS backup bucket (beside the cave LMS repository, so neither project's prune touches the other). It keeps 7 daily, 4 weekly and 6 monthly snapshots. The settings are in `/etc/cave-academy/backup.env` on the VPS (`root:cave_academy`, mode 0640, never in git):

```bash
AWS_ACCESS_KEY_ID=...          # the cave LMS R2 backup keys
AWS_SECRET_ACCESS_KEY=...
RESTIC_REPOSITORY=s3:https://<account id>.r2.cloudflarestorage.com/<bucket>/cave-academy
RESTIC_PASSWORD=...            # same as /etc/cave-lms/restic-password
ALERT_EMAIL=...                # who gets the failure email
```

**Keep the restic password in a password manager**: if the VPS is lost, so is this file, and the R2 snapshots cannot be opened without it. When a run fails, `cave-academy-backup-failed.service` emails `ALERT_EMAIL` through Brevo (the key and `MAIL_FROM` from `/etc/cave-academy/env`) with the last log lines.

```bash
ssh vps 'set -a; . /etc/cave-academy/backup.env; set +a; restic snapshots'
```

To restore from R2 on any machine: export the first four values above, then `restic restore latest --target /tmp/cave-restore` and use the `.db` file under it as in "Restore a backup" below.

### Restore a backup

```bash
ssh vps
systemctl stop cave-academy
cd /var/lib/cave-academy
cp cave-academy.db cave-academy.db.broken        # keep the current file, just in case
rm -f cave-academy.db-wal cave-academy.db-shm
cp /var/backups/cave-academy/cave-academy-YYYY-MM-DD.db cave-academy.db
chown cave_academy:cave_academy cave-academy.db
chmod 600 cave-academy.db
systemctl start cave-academy
```

From restic instead: `restic -r /var/backups/cave-lms/restic restore latest --path /var/backups/cave-academy --target /tmp/restore`, then copy the `.db` from `/tmp/restore/var/backups/cave-academy/` as above. Everything since the backup is lost.

### Ask!Jea (moved to askjea.com)

`/ai-nlp-bots...` and `/pelan` redirect (302) to https://askjea.com, `/en` included. The domain askjea.com is served by the new product's own Caddy file, not by this repo. The chat tables stay in the database for the new site's import and for rollback.

Until rollback to a release with the chat is no longer wanted, leave `OPENROUTER_API_KEY` (and the other old variables) in `/etc/cave-academy/env`: this release ignores them, and the old binary refuses to start without the key. `deploy/production.sh rollback` puts back only the binary, not the Caddy site, so it does not take askjea.com back.

### BCL checkout (paid tiers)

The webhook and `/admin/pelan` stay until the last cutover step, so that late payments are still recorded. A subscription bought here unlocks nothing on this site.

Plans are created at `/admin/pelan`, each with the address of its BCL payment form (`https://<merchant>.bcl.my/form/<slug>`). Set it up once:

1. In BCL, Platform Setup > Integrations > Developer, create an API token with Read access, named for this site. Put it in `/etc/cave-academy/env` as `BCL_API_TOKEN`, and a random key (`openssl rand -hex 24`, at least 32 characters) as `BCL_WEBHOOK_KEY`. Set both or neither: the app refuses to start with only one. `systemctl restart cave-academy`.
2. In BCL, open each plan's payment form, Advanced > Webhook Settings, set the webhook address to `https://thecaveacademy.com/bcl/webhook/<BCL_WEBHOOK_KEY>` and turn on the Payment Success event.
3. Make the form's price equal to the plan's price. The app grants only when BCL says the order is successful, paid and live and the amount paid before BCL's fee (less any coupon) is at least the plan's price.

BCL signs no webhook, so the key in the address is the only thing keeping strangers from calling it; the order itself is always read back from BCL's API. Payers must use the same email as their account. Paid orders that gave nothing (no account with that email yet, a BCL form that is no plan, too little paid) wait under "Bayaran BCL belum dipadankan" on `/admin/pelan` for an admin to grant by hand once they have checked it in BCL. An order BCL does not know or has not settled, or BCL being unreachable, makes the webhook answer 500 so BCL retries; a refused token fails every order the same way, so `journalctl -u cave-academy | grep 'BCL API token refused'` means replace `BCL_API_TOKEN`. The app's access log writes the webhook address as `/bcl/webhook/…`; Caddy's own access log, if you turn it on for this site, would show the key. Rotate the key by changing it in the env file and in each BCL form.

### Rotating keys

Edit `/etc/cave-academy/env` on the VPS, then `systemctl restart cave-academy`. Create the new Brevo or BCL token first, switch, check the site (a contact-form email), then revoke the old one. If a key leaked, revoke first.

## Pre-launch checklist

- [ ] DNS: `dig +short thecaveacademy.com www.thecaveacademy.com` both give `13.140.65.183`, not proxied.
- [ ] Brevo: `thecaveacademy.com` shows Authenticated (DKIM, DMARC); `BREVO_API_KEY` is set in the env file.
- [ ] Env file has the four required keys (the two BCL keys are optional); `BASE_URL=https://thecaveacademy.com`.
- [ ] `deploy/production.sh` ends with `production: https://thecaveacademy.com at <commit>`; `https://www.thecaveacademy.com/` redirects to the apex.
- [ ] `ssh vps cat /var/lib/cave-academy/deployed` equals `git rev-parse origin/main`.
- [ ] Sign up with a real address: the mail arrives (inbox, not spam), the link uses `https://thecaveacademy.com`.
- [ ] First admin created with `make-admin`; admin pages load.
- [ ] Submit the contact and RFQ forms: `ADMIN_EMAIL` receives both.
- [ ] Run the backup once by hand, check the file, and do a restore rehearsal on a copy (`sqlite3 <copy> 'select count(*) from users'`).
- [ ] Restic: `/var/backups/cave-academy` added to the cave LMS backup, or a decision to skip it.
- [ ] Production has no `noindex` header and no basic auth (those are staging only).
- [ ] CI is green on `main`.
