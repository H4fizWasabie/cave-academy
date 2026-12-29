# The Cave Academy

Website for The Cave Academy (thecaveacademy.com): marketing pages, accounts, trainer profiles and forms. The Ask!Jea chat moved to https://askjea.com; its old addresses redirect there. Spec: `docs/spec.md`.

## Run locally

```bash
cp .env.example .env   # then fill in BREVO_API_KEY to send real email
set -a; . ./.env; set +a; go run .
```

Open http://localhost:8080. Without `BREVO_API_KEY`, form emails are printed to the log.

## Admin

`/admin` has eight tabs: Ringkasan (overview), Statistik, RFQ, Trainer (applications), Mesej, Pengguna (with a free/paid switch), Pelan (plans and unmatched BCL payments), and Profil Trainer (moderate trainer profiles). The lists have CSV downloads. It is for accounts with `users.is_admin = 1`. Signup never sets it; only this command does, against the database in `DB_PATH`. The account must already exist (sign up on the site first):

```bash
DB_PATH=cave-academy.db go run . make-admin you@example.com      # locally
DB_PATH=cave-academy.db go run . revoke-admin you@example.com
```

On staging: `ssh vps sudo -u cave_academy_staging env DB_PATH=/var/lib/cave-academy-staging/cave-academy.db /usr/local/bin/cave-academy-staging make-admin you@example.com` (same shape for another service: its user, binary and `DB_PATH` from the unit file). It exits non-zero when there is no such account. Logged-out visitors are sent to the login page and other accounts get a 404 on `/admin`.

## Test

```bash
./test.sh
```

## Staging

```bash
deploy/staging.sh
```

From a clean, pushed `main`. Builds a Linux binary, installs it on the VPS as `cave-academy-staging` (systemd, port 8096) behind Caddy at https://cave-academy.13-140-65-183.sslip.io/ (the cave LMS staging login guards it, `noindex`). `BASE_URL` is set in the unit file to the staging origin (canonical links and the sitemap use it). Secrets live only in `/etc/cave-academy/staging.env` on the VPS (`BREVO_API_KEY`, `MAIL_FROM`); after editing it, `systemctl restart cave-academy-staging`. Without `BREVO_API_KEY`, form emails go to `journalctl -u cave-academy-staging`.

## Production

```bash
deploy/production.sh            # from a clean checkout at origin/main's HEAD
deploy/production.sh rollback   # previous binary
```

Runs the tests, builds, installs on the VPS behind Caddy at https://thecaveacademy.com/ and checks it; a failed smoke test rolls back. Daily SQLite backups run from a systemd timer. One-time setup (DNS, Brevo, env file, first admin), backups, restore and the pre-launch checklist: `docs/deploy.md`.
