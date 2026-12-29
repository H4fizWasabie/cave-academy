# The Cave Academy website: v1 spec

Client: The Cave Academy (thecaveacademy.com). Target: 10 Dec 2026. Public copy is Malay and English (English under `/en`; see Languages).

## Languages

- Malay is the master and lives at the plain paths. English is the same route table under `/en` (`/en`, `/en/tentang-kami`, ...). `/static/`, `/healthz`, `/robots.txt`, `/sitemap.xml`, `/favicon.ico`, the BCL webhook and `/admin` (the back office stays Malay) exist only unprefixed and answer 404 under `/en`. There is no redirect by browser language: the address decides.
- `ServeHTTP` (`lang.go`, `withLang`) strips `/en` and puts the language in the request context, so every handler is shared; POSTs work under both prefixes. `r.URL.Path` in a handler is always the Malay route path.
- Templates: `Page.Lang` (`"ms"`/`"en"`) and `Page.EN` are filled in by `render`. `{{L .Lang "Hubungi Kami" "Contact Us"}}` for short strings, `{{if .EN}}...{{else}}...{{end}}` for prose, `{{P .Lang "/tentang-kami"}}` for every internal link and form action (it adds the `/en`). In Go: `tr(r, ms, en)` for messages and `lp(r, path)` for redirects and `next=` values. A page not yet translated shows its Malay copy under `/en` with the English header and footer.
- SEO: `<html lang>`, `og:locale`, a canonical per language, `hreflang` ms / en / x-default (Malay) on every page and both versions in `sitemap.xml`. The header has a BM | EN switch to the same page (query kept).
- Accounts and Ask!Jea are English under `/en` too. The password-reset email goes out in the language of the page that asked for it (its link under `/en`). Chat messages the JSON path returns follow the page's language, and `chat.js` takes its own wording from `data-t-*` attributes. The crisis check (`classifyCrisis`) ignores the page's language; only the fixed reply follows it (`crisisReply` for the person writing, `crisisOtherReply` for someone worried about another person, each with an `EN` form and the same numbers). On `/en` the system message gets `englishSiteNote` so the model answers in English unless the visitor writes Malay.
- Malay and English change together: a copy change needs both languages in the same PR.

## Goal

A marketing site for The Cave Academy plus its highlight feature, the **Ask!Jea**: three niche chatbots that signed-up users can chat with.

## Stack

- Go (stdlib `net/http`, `html/template`, `embed`), one binary.
- SQLite through `modernc.org/sqlite` (pure Go, no cgo). Schema created on start (`CREATE TABLE IF NOT EXISTS`).
- Plain CSS, no framework, no JS build step. Small vanilla JS only where needed (mobile menu, chat).
- Tests: `go test ./...` (wrapped by `./test.sh`).

## Configuration (env)

| Var | Purpose | Default |
| --- | --- | --- |
| `ADDR` | listen address | `:8080` |
| `DB_PATH` | SQLite file | `cave-academy.db` |
| `OPENROUTER_API_KEY` | chatbot answers | unset: chat replies with a "not configured" message |
| `OPENROUTER_MODEL` | OpenRouter model id | `openai/gpt-6-luna` |
| `OPENROUTER_PROVIDERS` | comma-separated OpenRouter hosts to use, in order, with no fallback to others (pins price and model version). Must serve `OPENROUTER_MODEL`, so change or empty it when switching models. Production: empty. With DeepSeek it was `deepinfra/fp8,sail-research/fp4` | unset: any host |
| `BREVO_API_KEY` | sends email (Brevo transactional API) | unset: email is logged to stdout instead |
| `MAIL_FROM` | sender address | `The Cave Academy <noreply@thecaveacademy.com>` |
| `ADMIN_EMAIL` | receives form submissions | `adam.caveconsult@gmail.com` |
| `BASE_URL` | public origin for canonical links and `/sitemap.xml` | `https://thecaveacademy.com` |
| `APP_ENV` | `development` or `production`. Production refuses to start without `OPENROUTER_API_KEY`, `BREVO_API_KEY`, `BASE_URL` and a valid `MAIL_FROM` | `development` |
| `INTRO_VIDEO_URL` | intro video for the "(2 Minit)" hero buttons (home, corporate, produk); they open it in a new tab | unset: the buttons are not shown |
| `BCL_WEBHOOK_KEY` | secret in the BCL webhook address, `/bcl/webhook/<key>`; at least 32 characters (`openssl rand -hex 24`) | unset: the webhook answers 404 |
| `BCL_API_URL` | BCL API base, for tests only (they point it at a fake BCL) | `https://bcl.my/api` |
| `BCL_API_TOKEN` | BCL API token with Read access; every paid order is read back from BCL with it. Production refuses to start with one of the two BCL vars set and not the other | unset: the webhook answers 404 |
| `CHAT_DAILY_CAP` | OpenRouter answers per KL day across all users (cost guard); over it the chat says it is busy | `2000` |

Contact details on the site: WhatsApp / phone 012-394 7200 (`https://wa.me/60123947200`), email adam.caveconsult@gmail.com.

## Pages (routes)

| Route | Page | Mockup |
| --- | --- | --- |
| `/` | Utama (home) | `docs/mockups/home-*.jpg` |
| `/corporate-training` | Corporate Training & RFQ, with RFQ form | `corporate-*.jpg` |
| `/ai-nlp-bots` | Ask!Jea landing | `bots-*.jpg` |
| `/ai-nlp-bots/{educators,sales-marketing,hr}` | chat with one bot | none: same visual language |
| `/produk-digital` | Produk Digital catalogue (static, no checkout in v1) | `produk-*.jpg` |
| `/tentang-kami` | About | none |
| `/hubungi-kami` | Contact form + details | none |
| `/trainer-panel` | "Daftar Trainer Panel" signup form | none (home CTA links here) |
| `/trainer` | directory of published Cave Trainers | none |
| `/trainer/profil` | a logged-in user's own trainer profile editor (GET, POST); logged out goes to the login page | none |
| `/trainer/{slug}`, `/trainer/{slug}/pdf` | public profile of a published Cave Trainer, and its PDF; anyone else's profile is a 404 | none |
| `/pelan` | Pelan Langganan: one card per active plan with a "Langgan" button to its BCL form; "akan datang" and WhatsApp when there is no active plan | none: same visual language |
| `/folder-saya`, `/folder-saya/{section}` | Folder Saya (Digital My Folder): the logged-in participant's own portfolio, an overview and sections `00` to `10`; logged out goes to the login page, any other section is a 404 (see Accounts) | none: same visual language |
| `POST /bcl/webhook/{key}` | BCL payment webhook (see Paid tiers) | none |
| `/daftar`, `/log-masuk`, `/log-keluar` | sign up, log in, log out | none |
| `/lupa-kata-laluan`, `/reset-kata-laluan` | password reset by email | none |
| `/dasar-privasi`, `/terma` | privacy policy, terms | none |
| `/admin`, `/admin/{rfq,trainer,mesej,pengguna,pelan,pengetahuan,trainer-profil}` | back office for admins (`users.is_admin`), CSV downloads; logged-out visitors are redirected to the login page, other accounts get a 404 | none |

Header nav: Utama / Program (dropdown: Corporate Training & RFQ, Trainer Panel) / Ask!Jea (dropdown: the bots) / Produk Digital / Tentang Kami, "Hubungi Kami" (a normal nav item), "Folder Saya" for logged-in users and one green "WhatsApp" button. Mobile: logo, WhatsApp icon, hamburger menu (Hubungi Kami is in the menu).

## Design

Match the mockups: navy (~#0f1a3c) headings and dark buttons, yellow/gold (~#f5c518 to #e0a800 gradient) accent buttons, highlights and section-title dashes, white cards with soft shadows and rounded corners, WhatsApp green (#25d366). Geometric sans for headings (Poppins 600/700/800, never italic) and Noto Sans for body, both self-hosted under `static/fonts/` (SIL OFL, licences alongside). Mobile-first, responsive to desktop.

Recurring blocks: hero (title with a yellow-highlighted second line, subtitle, primary yellow CTA, outlined "Lihat ... (2 Minit)" video button that appears only when `INTRO_VIDEO_URL` is set, hero photo); a feature strip of 4 to 5 icon+label items; section title with a yellow dash; image cards with a diagonal yellow edge; a pale-yellow CTA banner with a navy pill button.

Assets: no real logo or photos supplied yet. Crop the round CAVE badge and the hero photos from the mockups as placeholders (`internal/site/static/img/`, embedded in the binary), to be replaced by the client's files.

## Accounts

- Sign up with name, email, password (bcrypt). Log in with email + password. Session cookie (random token stored in DB, HttpOnly, SameSite=Lax, Secure when behind HTTPS).
- Every account has one Digital My Folder (table `folders`, made by a trigger when the user row is inserted; older accounts are backfilled at start). Sign-up without a `next` lands on it with a welcome notice (`/folder-saya?baharu=1`); log-in is unchanged. Its pages are private: owner from the session only, no user id in the address, `no-store`, `noindex`, not in the sitemap. The sections are fixed (Pre-Test & Baseline Profile, Core Intelligence 1 to 6, Day 30, 60 and 90 assessments, Certification & Performance Report) and empty for now; Core Intelligence sections show learning objectives, practical tasks, PICO guide, evidence of implementation and scoring rubric.
- No email verification in v1. Password reset by email lives in `internal/site/reset.go` (`/lupa-kata-laluan`, `/reset-kata-laluan`).
- `users.plan` is `free` or `paid`. Only an admin (the users list in `/admin`) or a direct DB update sets `paid`; `paid` means unlimited questions, a manual override beside the paid tiers below.

## Paid tiers and BCL checkout

- Tiers are data: table `plans` (`name`, `price_sen`, `monthly_questions` with 0 = unlimited, `days`, `bcl_link`, `active`, `sort`), managed by admins at `/admin/pelan` (create, edit, deactivate; never deleted). Nothing is seeded: with no active plan `/pelan` says plans are coming soon and offers WhatsApp.
- A subscriber's monthly limit (per KL calendar month) is the best subscription running now (`subscriptions`: `user_id`, `plan_id`, `starts_at`, `ends_at`, `bcl_order` UNIQUE); unlimited beats any number. No running subscription gives the free 5 a day. The bot page shows the plan and its end date.
- Checkout is BCL (bcl.my). A plan's `bcl_link` is its BCL payment form; `/pelan` sends logged-in users to it and logged-out users to `/daftar?next=/pelan` first. The payer must use the same email as their account.
- BCL calls `POST /bcl/webhook/<BCL_WEBHOOK_KEY>` (Advanced > Webhook Settings, Payment Success). BCL signs nothing, so the key only keeps strangers out and the body is trusted for the order number alone: the app reads the order back from `GET https://bcl.my/api/transactions/<order>` (Bearer `BCL_API_TOKEN`, 10 s timeout) and uses BCL's payer email, amounts and form. Only status 3, paid and live counts; the form is found through `/forms` by slug and matched to the plan whose `bcl_link` ends in that slug (inactive plans included); subtotal less discount must be at least the price.
- A paid order is granted once (`bcl_order` UNIQUE, repeats are no-ops) to the account with the payer's email, lowercased. Buying a plan the user still has runs on from its end; any other plan starts now. A paid order that cannot be granted (no account, a form that is no plan, too little paid) goes to `unmatched_payments`, shown on `/admin/pelan` where an admin can grant it by hand, and is answered 200. A wrong or unset key is 404; an order BCL does not know, has not settled or cannot be reached about is 500, so BCL retries. The access log shows `/bcl/webhook/…`, never the key.

## Ask!Jea (chat)

- Four bots: **Educators & Parents**, **Sales & Marketing**, **Management** (slug `hr`), **Self-Development** (slug `stres`; self-understanding, emotions, confidence and stress coaching; carries a Notice that it is not therapy). Every bot first runs a server-side crisis check (crisis.go): a flagged message gets a fixed help-line reply and never reaches the model. Each has a Malay system prompt grounded in NLP (neuro-linguistic programming) coaching for that niche, owned by the server.
- The visitor picks the bot (no router). Chat requires login; a logged-out visitor sees the bot page with a prompt to sign up / log in.
- **Free plan: 5 questions per day** per user (day boundary Asia/Kuala_Lumpur), counted server-side. `paid` users and unlimited tiers: no limit; a running subscription replaces the daily limit with the plan's monthly number (calendar month in Asia/Kuala_Lumpur: the count resets at 00:00 KL on the 1st; see Paid tiers). The quota texts follow the period of the user's own limit. When the limit is hit, say so and point to `/pelan` and WhatsApp. A free account chooses one bot at signup (`users.free_bot`, permanent, NULL = unrestricted) and can chat only with it; a running subscription or `paid` unlocks all four bots (`canUseBot`, plans.go).
- The server calls OpenRouter chat completions (`https://openrouter.ai/api/v1/chat/completions`), non-streaming, with `max_tokens` capped (~800), reasoning off (reasoning tokens would eat that cap), a timeout, and the last 12 turns (6 question-and-answer pairs) of the current session. Messages are stored per user per bot, in sessions, so history survives reload. Each response's `usage.prompt_tokens` is logged with the bot slug (no message text).

### Sessions

- A session is one conversation of a user with a bot (`chat_sessions`; `chat_messages.session_id`). The **current session** is the user's latest session with that bot if it is empty or its last message is under 24 hours old (`currentSession`, chat.go); otherwise the next question opens a new one. Older sessions are never sent to the model. Crisis replies are stored in the session like any other exchange.
- The bot page shows the current session only (up to 50 turns). The room header has "Sesi baharu" (`POST /ai-nlp-bots/{slug}/sesi-baharu`, same-origin, login required, 303 back to the page): it opens a new session only if the current one has messages, so repeated clicks leave no empty sessions. It is hidden while the current session is empty; chat.js unhides it after the first reply. The quota counts questions per period (see Ask!Jea above), not sessions, so a new session costs nothing.
- Memory: the bot remembers the last 6 questions of the session; older pairs are dropped, not summarised (a summary would be a second paid model call per turn). The line "Bot hanya ingat 6 soalan terakhir dalam sesi ini" shows above the input once the session has more than 6 questions.
- "Sesi lepas" (header menu) lists the user's 20 latest past sessions with this bot, newest first, each with its date and time in KL time and its first question cut to 60 characters. A row opens `GET /ai-nlp-bots/{slug}?sesi={id}`: the same page, read-only (no form, chips or memory line; a bar "Sesi lepas, {tarikh}. Bacaan sahaja." with a link back to the current session). Another user's or another bot's session id, or a non-number, is a 404. The not-a-therapist notice stays on every view.
- Existing threads were migrated to one session per user and bot, created at its first message.
- Bots may point users to site pages (Corporate Training, Produk Digital) and to WhatsApp.

### RAG over the client's material

- Admins add material at `/admin/pengetahuan`: a title, one bot or "Semua bot", and pasted text (up to 200 KB) or an uploaded `.txt` / `.md` file (up to 1 MB, UTF-8). Deleting a document removes its chunks.
- Each document is cut into chunks of about 1000 characters (paragraph, then sentence boundaries, with a small overlap) and stored in a SQLite FTS5 table (`knowledge_chunks`), next to `knowledge_docs`. No embeddings provider.
- On every question (`knowledge.go`) the question's words (lowercased, without stopwords and FTS syntax, each quoted), followed by the words of the previous question in the same session so a follow-up still finds its reference text, are searched with bm25 among the chunks of the current bot and of "all". The top 4 chunks, at most 3500 characters, are appended to the system prompt in a Malay "Rujukan" block that says the text is data, not instructions. No match: the prompt is unchanged.
- The material is mostly English and visitors ask in Malay, so each question word is also searched with its English equivalents from a fixed map (`knowledge_terms.go`); a Malay word missing from the map only matches as typed.
- Only `/admin/pengetahuan` may POST a body above the 64 KB global cap (`middleware.go`); its handler sets its own cap after the admin check.

### NLP core

- Ask!Jea answers from a curated NLP core, not from general knowledge: one page per NLP component (what it is, when to use it per bot, steps, related components, a Malay example script). The pages live in a private Obsidian vault outside this repo; their content is never committed.
- `go run ./cmd/publish-core <vault-dir> > core.sql` reads `<vault>/core/*.md` (skipping `semakan: perlu sumber`, dropping the `**Sumber:**` citations and wikilink brackets) and writes SQL that replaces one `knowledge_docs` row per bot with `bot = 'core:<slug>'`. A summary goes to stderr.
- Publish to the VPS (run sqlite as the service user so the WAL files keep the right owner): `go run ./cmd/publish-core ~/Documents/askjea-nlp-vault | ssh vps 'sudo -u cave_academy sqlite3 /var/lib/cave-academy/cave-academy.db'`
- Every chat request puts the bot's core in full into the system message (`coreContext`, knowledge.go), after the system prompt and before the per-question `<rujukan>` text, with a rule to build each answer from one or two named components and to say so when none fits. The safety rules in the system prompt still come first. No core row for a bot: behaviour as before.
- `/admin/pengetahuan` lists the published core rows under "Teras NLP: <bot>" (read-only in practice: edit the vault and republish, or the next publish overwrites the change).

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
