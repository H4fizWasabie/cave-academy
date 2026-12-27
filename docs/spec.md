# The Cave Academy website: v1 spec

Client: The Cave Academy (thecaveacademy.com). Target: 10 Dec 2026. Public copy is Malay and English (English under `/en`; see Languages).

## Languages

- Malay is the master and lives at the plain paths. English is the same route table under `/en` (`/en`, `/en/tentang-kami`, ...). `/static/`, `/healthz`, `/robots.txt`, `/sitemap.xml`, `/favicon.ico`, the BCL webhook and `/admin` (the back office stays Malay) exist only unprefixed and answer 404 under `/en`. There is no redirect by browser language: the address decides.
- `ServeHTTP` (`lang.go`, `withLang`) strips `/en` and puts the language in the request context, so every handler is shared; POSTs work under both prefixes. `r.URL.Path` in a handler is always the Malay route path.
- Templates: `Page.Lang` (`"ms"`/`"en"`) and `Page.EN` are filled in by `render`. `{{L .Lang "Hubungi Kami" "Contact Us"}}` for short strings, `{{if .EN}}...{{else}}...{{end}}` for prose, `{{P .Lang "/tentang-kami"}}` for every internal link and form action (it adds the `/en`). In Go: `tr(r, ms, en)` for messages and `lp(r, path)` for redirects and `next=` values. A page not yet translated shows its Malay copy under `/en` with the English header and footer.
- SEO: `<html lang>`, `og:locale`, a canonical per language, `hreflang` ms / en / x-default (Malay) on every page and both versions in `sitemap.xml`. The header has a BM | EN switch to the same page (query kept).
- Accounts are English under `/en` too. The password-reset email goes out in the language of the page that asked for it (its link under `/en`).
- Malay and English change together: a copy change needs both languages in the same PR.

## Goal

A marketing site for The Cave Academy, with accounts, trainer profiles and forms. Its chatbot, **Ask!Jea** (PICO), moved to its own site, https://askjea.com.

## Stack

- Go (stdlib `net/http`, `html/template`, `embed`), one binary.
- SQLite through `modernc.org/sqlite` (pure Go, no cgo). Schema created on start (`CREATE TABLE IF NOT EXISTS`).
- Plain CSS, no framework, no JS build step. Small vanilla JS only where needed (mobile menu, carousel, trainer editor).
- Tests: `go test ./...` (wrapped by `./test.sh`).

## Configuration (env)

| Var | Purpose | Default |
| --- | --- | --- |
| `ADDR` | listen address | `:8080` |
| `DB_PATH` | SQLite file | `cave-academy.db` |
| `BREVO_API_KEY` | sends email (Brevo transactional API) | unset: email is logged to stdout instead |
| `MAIL_FROM` | sender address | `The Cave Academy <noreply@thecaveacademy.com>` |
| `ADMIN_EMAIL` | receives form submissions | `adam.caveconsult@gmail.com` |
| `BASE_URL` | public origin for canonical links and `/sitemap.xml` | `https://thecaveacademy.com` |
| `APP_ENV` | `development` or `production`. Production refuses to start without `BREVO_API_KEY`, `BASE_URL` and a valid `MAIL_FROM` | `development` |
| `INTRO_VIDEO_URL` | intro video for the "(2 Minit)" hero buttons (home, corporate, produk); they open it in a new tab | unset: the buttons are not shown |
| `BCL_WEBHOOK_KEY` | secret in the BCL webhook address, `/bcl/webhook/<key>`; at least 32 characters (`openssl rand -hex 24`) | unset: the webhook answers 404 |
| `BCL_API_URL` | BCL API base, for tests only (they point it at a fake BCL) | `https://bcl.my/api` |
| `BCL_API_TOKEN` | BCL API token with Read access; every paid order is read back from BCL with it. Production refuses to start with one of the two BCL vars set and not the other | unset: the webhook answers 404 |

Contact details on the site: WhatsApp / phone 012-394 7200 (`https://wa.me/60123947200`), email adam.caveconsult@gmail.com.

## Pages (routes)

| Route | Page | Mockup |
| --- | --- | --- |
| `/` | Utama (home) | `docs/mockups/home-*.jpg` |
| `/corporate-training` | Corporate Training & RFQ, with RFQ form | `corporate-*.jpg` |
| `/ai-nlp-bots`, `/ai-nlp-bots/...` | 302 to https://askjea.com/ (`/en`: https://askjea.com/en), any method, query string dropped | none |
| `/produk-digital` | Produk Digital catalogue (static, no checkout in v1) | `produk-*.jpg` |
| `/tentang-kami` | About | none |
| `/hubungi-kami` | Contact form + details | none |
| `/trainer-panel` | "Daftar Trainer Panel" signup form | none (home CTA links here) |
| `/trainer` | directory of published Cave Trainers | none |
| `/trainer/profil` | a logged-in user's own trainer profile editor (GET, POST); logged out goes to the login page | none |
| `/trainer/{slug}`, `/trainer/{slug}/pdf` | public profile of a published Cave Trainer, and its PDF; anyone else's profile is a 404 | none |
| `/pelan` | 302 to https://askjea.com/pelan (`/en/pelan` under `/en`) | none |
| `/folder-saya`, `/folder-saya/{section}` | Folder Saya (Digital My Folder): the logged-in participant's own portfolio, an overview and sections `00` to `10`; logged out goes to the login page, any other section is a 404 (see Accounts) | none: same visual language |
| `POST /bcl/webhook/{key}` | BCL payment webhook (see Paid tiers) | none |
| `/daftar`, `/log-masuk`, `/log-keluar` | sign up, log in, log out | none |
| `/lupa-kata-laluan`, `/reset-kata-laluan` | password reset by email | none |
| `/dasar-privasi`, `/terma` | privacy policy, terms | none |
| `/admin`, `/admin/{statistik,rfq,trainer,mesej,pengguna,pelan,trainer-profil}` | back office for admins (`users.is_admin`), CSV downloads; logged-out visitors are redirected to the login page, other accounts get a 404 | none |

Header nav: Utama / Program (dropdown: Corporate Training & RFQ, Trainer Panel) / Ask!Jea (a plain link to askjea.com) / Produk Digital / Tentang Kami, "Hubungi Kami" (a normal nav item) and one green "WhatsApp" button. Mobile: logo, WhatsApp icon, hamburger menu (Hubungi Kami is in the menu). Logged out, the header offers "Log Masuk" (and "Daftar" in the mobile menu); logged in, "Folder Saya" and "Log Keluar".

## Design

Match the mockups: navy (~#0f1a3c) headings and dark buttons, yellow/gold (~#f5c518 to #e0a800 gradient) accent buttons, highlights and section-title dashes, white cards with soft shadows and rounded corners, WhatsApp green (#25d366). Geometric sans for headings (Poppins 600/700/800, never italic) and Noto Sans for body, both self-hosted under `static/fonts/` (SIL OFL, licences alongside). Mobile-first, responsive to desktop.

Recurring blocks: hero (title with a yellow-highlighted second line, subtitle, primary yellow CTA, outlined "Lihat ... (2 Minit)" video button that appears only when `INTRO_VIDEO_URL` is set, hero photo); a feature strip of 4 to 5 icon+label items; section title with a yellow dash; image cards with a diagonal yellow edge; a pale-yellow CTA banner with a navy pill button.

Assets: no real logo or photos supplied yet. Crop the round CAVE badge and the hero photos from the mockups as placeholders (`internal/site/static/img/`, embedded in the binary), to be replaced by the client's files.

## Accounts

- Sign up with name, email, password (bcrypt). Log in with email + password. Session cookie (random token stored in DB, HttpOnly, SameSite=Lax, Secure when behind HTTPS).
- Every account has one Digital My Folder (table `folders`, made by a trigger when the user row is inserted; older accounts are backfilled at start). Sign-up without a `next` lands on it with a welcome notice (`/folder-saya?baharu=1`); log-in lands on it without the notice. Its pages are private: owner from the session only, no user id in the address, `no-store`, `noindex`, not in the sitemap. The sections are fixed (Pre-Test & Baseline Profile, Core Intelligence 1 to 6, Day 30, 60 and 90 assessments, Certification & Performance Report) and empty for now; Core Intelligence sections show learning objectives, practical tasks, PICO guide, evidence of implementation and scoring rubric.
- No email verification in v1. Password reset by email lives in `internal/site/reset.go` (`/lupa-kata-laluan`, `/reset-kata-laluan`).
- `users.plan` is `free` or `paid`. Only an admin (the users list in `/admin`) or a direct DB update sets `paid`; `paid` is a manual override beside the paid tiers below; the askjea.com import reads it.
- Signup asks for no bot. `users.free_bot` holds the choice of older accounts (NULL = unrestricted); nothing on this site reads it, the askjea.com import does.
- Signing in without a `next=` lands on `/folder-saya`.

## Paid tiers and BCL checkout

- Tiers are data: table `plans` (`name`, `price_sen`, `monthly_questions` with 0 = unlimited, `days`, `bcl_link`, `active`, `sort`), managed by admins at `/admin/pelan` (create, edit, deactivate; never deleted). Nothing is seeded. Plans are no longer sold on this site; the admin page and the webhook stay so that late payments are recorded.
- BCL calls `POST /bcl/webhook/<BCL_WEBHOOK_KEY>` (Advanced > Webhook Settings, Payment Success). BCL signs nothing, so the key only keeps strangers out and the body is trusted for the order number alone: the app reads the order back from `GET https://bcl.my/api/transactions/<order>` (Bearer `BCL_API_TOKEN`, 10 s timeout) and uses BCL's payer email, amounts and form. Only status 3, paid and live counts; the form is found through `/forms` by slug and matched to the plan whose `bcl_link` ends in that slug (inactive plans included); subtotal less discount must be at least the price.
- A paid order is granted once (`bcl_order` UNIQUE, repeats are no-ops) to the account with the payer's email, lowercased. Buying a plan the user still has runs on from its end; any other plan starts now. A paid order that cannot be granted (no account, a form that is no plan, too little paid) goes to `unmatched_payments`, shown on `/admin/pelan` where an admin can grant it by hand, and is answered 200. A wrong or unset key is 404; an order BCL does not know, has not settled or cannot be reached about is 500, so BCL retries. The access log shows `/bcl/webhook/…`, never the key.

## Ask!Jea (moved)

The chat, its knowledge base and the crisis check live on https://askjea.com. This site keeps links to it and the redirects (`askjea.go`). The `chat_sessions`, `chat_messages`, `knowledge_docs` and `knowledge_chunks` tables are no longer used but are never dropped: the new site imports from this database, and a rollback needs them.

## Forms and email

- RFQ (on `/corporate-training`): organisation, contact name, email, phone, training area (select), participants, preferred date, notes.
- Trainer panel (`/trainer-panel`): name, email, phone, expertise, years of experience, short bio.
- Contact (`/hubungi-kami`): name, email, message.
- Each submission is saved to SQLite and emailed to `ADMIN_EMAIL` via Brevo (`POST https://api.brevo.com/v3/smtp/email`).  The notification's Reply-To is the submitter's email; mail to users carries Reply-To `ADMIN_EMAIL`. The sender domain must be authenticated in Brevo (thecaveacademy.com is not yet; the free plan's 300 emails a day are shared with CAVELMS). Server-side validation; a thank-you message on success. Basic spam guard: a hidden honeypot field.

## Trainer profiles

- Every account may have one profile at `/trainer/profil`: display name, headline, bio, expertise tags, years, phone, location, LinkedIn URL and one of three layouts (`klasik`, `moden`, `ringkas`), with a live preview. A new profile is a `member` and hidden.
- An admin promotes a profile to `cave_trainer` and publishes it at `/admin/trainer-profil`, and can email the trainer from there. Only a published Cave Trainer is public: listed on `/trainer`, shown at `/trainer/{slug}` with a PDF, and in `/sitemap.xml`. Any other slug is a 404.

## Out of scope for v1

Done since the first draft: paid tiers with BCL checkout, the admin panel, deploy scripts (staging and production, backups), password reset, legal pages, SEO, hardening (headers, rate limits, graceful shutdown) and Brevo email.

Still to come: real images from the client. The header search icon stays omitted.
