---
name: The Cave Academy
description: Corporate training by Coach Adam Yusuf, staged as a bright Malaysian seminar hall in royal blue and sun yellow, with Ask!Jea AI NLP bots to try before you buy.
colors:
  navy-brand: "#0d1a4a"
  ink: "#33406b"
  royal: "#1d3fae"
  royal-2: "#2952d9"
  royal-deep: "#16318c"
  on-royal: "#e6ecff"
  sun: "#ffc93c"
  sun-2: "#ffe08a"
  ribbon-sky: "#8fb4ff"
  sky: "#eef5ff"
  sky-mist: "#f7fbff"
  white: "#ffffff"
  header-line: "#e3ecfb"
  pale-line: "#c9d6f5"
  control-edge: "#7c859f"
  accent-blue: "#2563eb"
  accent-green: "#0b7a3a"
  accent-violet: "#7c3aed"
  accent-pink: "#d12a6f"
  jea-red: "#b30d22"
  jea-flame: "#c92a14"
  jea-orange: "#d93a10"
  jea-amber: "#f39c12"
  whatsapp-green: "#15803d"
  whatsapp-deep: "#166534"
  crisis-rust: "#7a2a12"
  error-red: "#b42318"
  footer-gold: "#f6c445"
  on-footer: "#e9ecf5"
  on-footer-muted: "#aab3cf"
typography:
  display:
    fontFamily: "Poppins, Montserrat, system-ui, sans-serif"
    fontSize: "clamp(2.4rem, 5.2vw, 4.4rem)"
    fontWeight: 800
    lineHeight: 1.1
    letterSpacing: "-0.02em"
  page-title:
    fontFamily: "Poppins, Montserrat, system-ui, sans-serif"
    fontSize: "clamp(2rem, 4.6vw, 3.2rem)"
    fontWeight: 800
    lineHeight: 1.1
    letterSpacing: "-0.02em"
  headline:
    fontFamily: "Poppins, Montserrat, system-ui, sans-serif"
    fontSize: "clamp(1.8rem, 4.4vw, 2.7rem)"
    fontWeight: 800
    lineHeight: 1.1
    letterSpacing: "-0.02em"
  title:
    fontFamily: "Poppins, Montserrat, system-ui, sans-serif"
    fontSize: "1.3rem"
    fontWeight: 700
    lineHeight: 1.1
    letterSpacing: "-0.02em"
  quote:
    fontFamily: "Poppins, Montserrat, system-ui, sans-serif"
    fontSize: "1.3rem"
    fontWeight: 600
    lineHeight: 1.45
    letterSpacing: "-0.01em"
  numeral:
    fontFamily: "Poppins, Montserrat, system-ui, sans-serif"
    fontSize: "3.4rem"
    fontWeight: 800
    lineHeight: 1
    letterSpacing: "-0.03em"
    fontFeature: "tnum"
  button:
    fontFamily: "Poppins, Montserrat, system-ui, sans-serif"
    fontSize: "1rem"
    fontWeight: 700
    lineHeight: 1.2
  printed-label:
    fontFamily: "Poppins, Montserrat, system-ui, sans-serif"
    fontSize: "0.78rem"
    fontWeight: 700
    lineHeight: 1
    letterSpacing: "0.18em"
  lead:
    fontFamily: "Noto Sans, system-ui, -apple-system, Segoe UI, Roboto, Arial, sans-serif"
    fontSize: "1.15rem"
    fontWeight: 400
    lineHeight: 1.6
  body:
    fontFamily: "Noto Sans, system-ui, -apple-system, Segoe UI, Roboto, Arial, sans-serif"
    fontSize: "1.0625rem"
    fontWeight: 400
    lineHeight: 1.6
rounded:
  cover: "10px"
  control: "14px"
  panel: "20px"
  panel-lg: "28px"
  pill: "999px"
spacing:
  tap: "44px"
  tap-pill: "52px"
  field: "48px"
  gutter: "16px"
  section: "4.5rem"
  wrap: "1180px"
  container: "1280px"
  header: "68px"
  header-wide: "72px"
components:
  button-primary:
    backgroundColor: "{colors.sun}"
    textColor: "{colors.navy-brand}"
    typography: "{typography.button}"
    rounded: "{rounded.pill}"
    padding: "0 1.4rem"
    height: "{spacing.tap-pill}"
  button-secondary:
    backgroundColor: "{colors.white}"
    textColor: "{colors.royal}"
    typography: "{typography.button}"
    rounded: "{rounded.pill}"
    padding: "0 1.4rem"
    height: "{spacing.tap-pill}"
  button-secondary-hover:
    backgroundColor: "{colors.royal}"
    textColor: "{colors.white}"
  button-jea:
    backgroundColor: "{colors.jea-red}"
    textColor: "{colors.white}"
    typography: "{typography.button}"
    rounded: "{rounded.pill}"
    height: "{spacing.tap-pill}"
  button-whatsapp:
    backgroundColor: "{colors.whatsapp-green}"
    textColor: "{colors.white}"
    rounded: "{rounded.pill}"
    height: "{spacing.tap}"
  button-whatsapp-hover:
    backgroundColor: "{colors.whatsapp-deep}"
  header-bar:
    backgroundColor: "{colors.white}"
    textColor: "{colors.navy-brand}"
    height: "{spacing.header}"
  page-stage:
    backgroundColor: "{colors.sky}"
    textColor: "{colors.navy-brand}"
    typography: "{typography.page-title}"
  section-sky:
    backgroundColor: "{colors.sky}"
    textColor: "{colors.ink}"
  card:
    backgroundColor: "{colors.white}"
    textColor: "{colors.ink}"
    rounded: "{rounded.panel}"
    padding: "1.2rem 1.4rem"
  room:
    backgroundColor: "{colors.white}"
    textColor: "{colors.navy-brand}"
    rounded: "{rounded.panel}"
    padding: "1.4rem 1.6rem"
  room-placard:
    backgroundColor: "{colors.accent-blue}"
    textColor: "{colors.white}"
    rounded: "{rounded.control}"
    size: "4.5rem"
  royal-panel:
    backgroundColor: "{colors.royal}"
    textColor: "{colors.on-royal}"
    rounded: "{rounded.panel-lg}"
    padding: "3rem"
  badge:
    backgroundColor: "{colors.white}"
    textColor: "{colors.navy-brand}"
    rounded: "{rounded.panel}"
    width: "360px"
  badge-head:
    backgroundColor: "{colors.royal}"
    textColor: "{colors.white}"
    typography: "{typography.numeral}"
  plan-head:
    backgroundColor: "{colors.jea-red}"
    textColor: "{colors.white}"
    padding: "1.6rem 1.6rem 1.3rem"
  chip-area:
    backgroundColor: "{colors.white}"
    textColor: "{colors.navy-brand}"
    rounded: "{rounded.pill}"
    padding: ".35rem .8rem"
    height: "{spacing.tap}"
  chip-area-selected:
    backgroundColor: "{colors.navy-brand}"
    textColor: "{colors.white}"
  field:
    backgroundColor: "{colors.white}"
    textColor: "{colors.navy-brand}"
    rounded: "{rounded.control}"
    padding: ".7rem .9rem"
    height: "{spacing.field}"
  footer:
    backgroundColor: "{colors.navy-brand}"
    textColor: "{colors.on-footer}"
---

# Design System: The Cave Academy

## Overview

**Creative North Star: "The Bright Seminar Hall"**

The site is still a Malaysian seminar hall, but the hall is lit. Every page opens on a sky stage: a pale blue ground that fades to white, with three ribbon curves (royal blue, sun yellow, light blue, `static/img/ribbon.svg`) sweeping up from the bottom right. Headings are heavy navy Poppins; the page H1 carries a short royal-and-sun bar under it, the ribbon in miniature. Below the stage, the hall's objects keep their shape: a participant badge on a lanyard that holds a working form, numbered breakout rooms for the four Ask!Jea bots, step cards for the running order, product covers, and a royal rounded panel for the quote desk and the closing call. The home page (`home.css`) and every inner page (`base.css` "Pentas" blocks) share this one world.

Density is calm and friendly. Sections alternate white and sky. Royal is the structural colour (panels, badge heads, links, focus); sun is the action and highlight colour (primary buttons, highlighter marks, ribbon, lanyard edges). Sets of cards take one of four accent colours in a fixed rotation (blue, green, violet, pink). The warm Ask!Jea red-to-flame gradient is reserved for Ask!Jea things. Proof comes from real things: the crest, Coach Adam's real photo, registration logos and the working bots. Never invented testimonials or stock imagery.

The world rejects two earlier looks. The 2026-11 look, which the client found generic and AI-made: AI stock photos; the hero, icon strip, equal card grid and yellow banner sequence; a navy panel with a big gold icon. And the 2026-12 navy "Pentas" stage (navy weave hero, gold stage edge, paper ground, gold lanyard), which was replaced by this colour direction; its tokens survive only in the footer and admin pages.

Scope: every public page uses this world. Shared building blocks live in `static/css/base.css` (the Pentas section) under generic names, scoped by a `.pentas` wrapper that maps `--navy` to `--navy-brand` and `--navy-soft` to `--ink`. Home-only parts live under `.home` in `static/css/home.css`. A page's own CSS file holds only layout that belongs to that page. Rebuilt pages never edit base.css: if a block is missing, it is added to base.css in its own change first. Admin pages and the chat use the global tokens only.

**Key Characteristics:**
- Sky stage heroes with ribbon curves; white and sky section grounds; white header, navy footer.
- Royal for structure, sun for action and highlight, four rotating accents for card sets.
- Warm Ask!Jea gradient only on Ask!Jea things.
- Generously rounded panels (20px and 28px) and pill buttons.
- Real objects as components: lanyard badge, breakout rooms, step cards, product covers, quote desk.
- Poppins 800 navy headings with tight tracking over Noto Sans body in ink.
- Malay public copy, server-rendered, works without JavaScript.

## Colors

A bright two-pole palette, royal blue and sun yellow, on white and sky, with navy for headings and a separate warm gradient for the AI product.

### Primary
- **Navy Brand** (navy-brand): every heading, the brand name in the header, label text, the chip selected fill, the footer ground. Inside `.pentas` it is what `--navy` resolves to.
- **Royal** (royal): the structural blue. Badge heads, the quote desk and finale panels (gradient to Royal Deep), room and trainer card hover borders, links, the secondary button's edge and hover fill, the current nav item, the 404 code, list markers.
- **Royal 2** (royal-2): the focus ring on light grounds (3px, 3px offset), the lighter end of the home title ribbon, the top ribbon curve.
- **Royal Deep** (royal-deep): the dark end of the royal panel gradient (`linear-gradient(135deg, royal, royal-deep)`).
- **On Royal** (on-royal): body text on royal panels and the badge head's small text.

### Secondary
- **Sun** (sun): primary button fill, the yellow ribbon curve, the sun half of the H1 bar, the lanyard's edge stripes, the desktop current-nav underline, the badge-head printed label, the board head's bottom edge, the home highlight strip and trainer join card.
- **Sun 2** (sun-2): the highlighter mark behind an `em` in a page title and a `mark` in a home section heading (`linear-gradient(transparent 58%, sun-2 58%)`).
- **Ribbon Sky** (ribbon-sky): the third, thinnest ribbon curve. Only inside `ribbon.svg`.

### Tertiary
- **Accents** (accent-blue, accent-green, accent-violet, accent-pink): one per card in a set, assigned by `:nth-child(4n+1..4)` through a local `--c`: step numbers and borders, training-area colour bands, room placards and "Masuk" links, Ask!Jea door titles on home, trainer initials. Accent Green also marks success and check icons.
- **Ask!Jea warm** (jea-red to jea-flame): `--jea-dark`, `linear-gradient(100deg, #b30d22, #c92a14)`, on inner pages. Home uses a longer three-stop version (`--jea`, jea-red, jea-orange at 70%, jea-amber) for the Ask!Jea section and the demo chat bar. White text only.
- **WhatsApp Green** (whatsapp-green) and **WhatsApp Deep** (whatsapp-deep): only the WhatsApp pill and button fill and hover.
- **Crisis Rust** (crisis-rust): the stress bot's not-a-therapist notice.
- **Error Red** (error-red): required markers, field error borders and messages.

### Neutral
- **White** (white): the page ground, cards, rooms, badges, the header bar.
- **Sky** (sky) and **Sky Mist** (sky-mist): sky sections (`.on-stage`, `.shelf`), the stage gradient (sky to sky-mist at 75% to white), selected choice cards, quote boxes, the desk card head.
- **Ink** (ink): body text everywhere on light grounds.
- **Header Line** (header-line): hairlines and 2px card borders, the header's bottom border.
- **Pale Line** (pale-line): dividers in lists (credentials, offers, kit groups), dashed empty states.
- **Control Edge** (control-edge): 1px borders of chips, the stepper and form fields.
- **Footer** (footer-gold, on-footer, on-footer-muted): the navy footer's headings and link hover (Footer Gold), text and muted text. Legacy stage tokens kept for the footer, the header's account item and admin pages only.

### Named Rules
**The Royal Structure, Sun Action Rule.** Royal carries structure and links; sun carries the one primary action and highlights. Sun is never text on white; text on sun is Navy Brand.

**The Ask!Jea Warmth Rule.** The warm red gradient appears only on Ask!Jea things: the home Ask!Jea section and demo chat bar, Pelan plan heads and subscribe buttons, the bots landing finale. A non-Ask!Jea panel is royal. The "soon" plan, which is not yet an Ask!Jea product, uses the royal gradient.

**The Accent Rotation Rule.** Accent colours come in sets of four by position, never picked per card for meaning, and appear as borders, bands, numbers and placards on white. They never fill a section.

**The Crisis Notice Rule.** Wherever the stress bot (Self-Development, slug `stres`) is listed, its not-a-therapist notice and crisis numbers render in full, in Crisis Rust, and are never collapsed, truncated or hidden behind an interaction.

## Typography

**Display Font:** Poppins 600/700/800 (with Montserrat, system-ui fallback)
**Body Font:** Noto Sans 400/600 (with system-ui fallback)

**Character:** Heavy geometric Poppins 800 in navy does the speaking; Noto Sans in ink is plain and very legible in Malay. Both are self-hosted woff2 latin subsets. No italic face ships: emphasis is weight, colour or the sun highlighter, never italic.

### Hierarchy
- **Display** (800, clamp 2.4rem to 4.4rem, 1.1): the Tentang stage H1, max 14ch. The home hero uses its own pair: "hello" line (800, clamp 1.7rem to 3rem, 1.05) and the skewed royal title ribbon (clamp 1.6rem to 3.4rem).
- **Page title** (800, clamp 2rem to 3.2rem, 1.1): the `.page-stage` H1 and error page H1, Navy Brand, max 20ch, balanced, followed by the 4.5rem x 8px royal-and-sun bar. An optional `em` clause is upright with the Sun 2 highlighter.
- **Headline** (800, clamp 1.8rem to 2.7rem, 1.1): section titles (`.h2`), max 20ch inner, full width on home. The finale headline uses clamp 2rem to 3.2rem, max 18ch.
- **Title** (700, 1.15rem to 1.3rem): room names, step and session names, plan names, offer names.
- **Quote** (600 Poppins, 1.3rem, 1.45): the Tentang pull quote, max 34ch, under an 800 royal opening quote mark. Home's quote box is 1.15rem/1.5 on sky.
- **Numeral** (800, 3.4rem, 1, tabular): badge count and trainer initials. Plan prices 3.2rem, error codes clamp 4rem to 7rem in royal.
- **Lead** (400, 1.15rem from 640px, 1rem on phones, 1.6): stage leads, max 46ch.
- **Body** (400, 1.0625rem/1.6 inside `.pentas`, 1rem/1.6 on home, 16px rising to 17px at 1100px elsewhere): intros max 58ch; reading pages 68ch at 1.7.
- **Button** (700 Poppins, 1rem): all pill buttons.
- **Printed label** (700, .78rem, .18em tracking, uppercase): only on objects (badge head, trainer badge, information board head; board and fact `dt` at .72rem/.16em).

### Named Rules
**The Tight Display Rule.** Poppins headings run at 1.1 line height (1.12 on home) and -0.02em tracking with `text-wrap: balance`. Body text uses `text-wrap: pretty`.

**The Printed Label Rule.** Small tracked uppercase text exists only as text printed on an object: a badge head, a placard ("BILIK"), an information board. It is never a section label above a section heading.

## Layout

Mobile first. Shared shell: a sticky white 68px header (72px from 1280px) on a 1280px container with 16px gutters (24px from 640px). Page content uses `.wrap`, `min(1180px, 100% - 32px)`, on home and inner pages alike.

Sections (`.sec`) pad 4.5rem vertically; a heading that is not first in its block gets 4.5rem above it, an intro sits 1rem below its heading and the list after it 3rem below. Pages with a single reading or form block use 3.5rem top and 6rem bottom. The `.page-stage` hero pads 1rem top and 4.5rem bottom (1.25rem and 4rem from 640px). Every inner page ends on its own section and the footer keeps a 4.5rem gap below it (4rem on home). Short pages (auth, error) let the stage grow to fill the viewport above the footer.

Shared breakpoints: 359/374/400px (header tightening, WhatsApp pill to icon), 640px (tablet: two-column card sets, larger lead), 760px (royal panel padding, two-column RFQ form), 960px (rooms, covers and multi-column page grids restack; covers become a scroll-snap row at 62%), 1100px (body 17px, footer three columns, the stage ribbon at 620px), 1280px (inline desktop nav replaces the burger).

Card sets: step cards and training sessions are one column, two from 640px (home steps four from 960px). Rooms are a 4.5rem / 15rem / 1fr / auto row on desktop. Covers are five across. The home hero is a 1.05fr / .95fr grid from 960px with the demo chat on the right.

## Elevation & Depth

Soft and lifted. Grounds are flat (white or sky); white panels that sit on them carry one long, soft, navy-tinted shadow. The stage gets depth only from its gradient and ribbon.

### Shadow Vocabulary
- **Panel** (`--shadow`, `0 18px 40px -22px rgba(13,26,74,.45)`): the registration strip, plan passes, desk card, information board, Tentang photo, and the hover state of rooms and trainer cards.
- **Badge** (`0 24px 44px -18px rgba(13,26,74,.5)`): the hanging participant and trainer badges.
- **Cover** (`0 16px 24px -14px rgba(13,26,74,.55)`): product covers.
- **Demo chat** (`0 30px 60px -28px rgba(13,26,74,.55)`): the home chat window.
- **Sun button** (`0 8px 18px -8px rgba(180,120,0,.7)`, `0 12px 22px -8px rgba(180,120,0,.75)` on hover with a 2px lift).
- **Jea button** (`0 10px 20px -10px rgba(140,10,20,.7)`).
- **Menu panel** (`0 18px 30px -12px rgba(13,26,74,.3)`, `.35` for desktop submenus).

### Named Rules
**The Soft Lift Rule.** Shadows are long, soft and tinted navy (or amber and red under sun and Jea buttons). Sections never cast shadows.

## Shapes

Generously rounded and friendly. Panels are 20px (cards, rooms, badges, step cards, the desk card, the information board) and 28px (the royal panels, plan passes, the registration strip, home chat and photos). Controls are 14px (fields, notices, room placards, choice cards); covers 10px. Every button and chip is a pill. Step numbers and trainer faces are circles. Dividers are 1px hairlines; card borders 2px; colour bands 6px (training areas) and the H1 bar 8px. The badge keeps its punched slot (a 56x9px navy capsule near the top) and the strap ends in a grey clip outline. Product covers sit at small alternating tilts (-1.5deg and 1.2deg). Pelan passes have a perforated tear line with punched notches.

## Components

### Buttons
- **Shape:** pill, 52px tall inside `.pentas` and on home, no border except the secondary.
- **Primary (`.btn--primary`, home `.btn--sun`):** Sun fill, Navy Brand text, sun button shadow, lifts 2px on hover. One per view.
- **Secondary (`.btn--line`, `.btn--outline`, home `.btn--blue`):** white fill, Royal text, 2px Royal edge; hover fills Royal with white text. On a royal panel the hover turns into a white outline instead.
- **Ask!Jea (`.plan .btn--primary`):** the `--jea-dark` gradient with white text and the Jea shadow; brightens on hover.
- **WhatsApp:** WhatsApp Green fill, white text, darker on hover. Only for WhatsApp.
- **Focus:** 3px outline. Royal 2 on light grounds; white on royal and Jea panels and badge heads.
- **Text links as actions:** underlined, 600 to 700 weight, 44px tall, royal, with an arrow that slides 4px on hover.

### Navigation
- **Header:** sticky white bar at 92% with a 10px backdrop blur and a Header Line bottom border. Crest (40px) plus "The Cave Academy" in Navy Brand Poppins 700. A green WhatsApp pill on the right.
- **Below 1280px:** a burger opens a white panel listing every link with submenus expanded; the current page is Royal.
- **1280px and up:** inline links in Poppins 600 14px in Ink, Royal on hover; the current page gets a 3px Sun underline. Submenus drop as white 10px-radius panels; items hover to sky with royal text.
- **Footer:** Navy Brand ground, crest on a white plate, Footer Gold headings and link hover, 44px links on phones, a hairline above the copyright row.

### Page Stage (`.page-stage`)
The short inner-page hero: the stage ground (sky gradient with the ribbon at the bottom right, 300px on phones, 620px from 1100px), an optional breadcrumb (royal links), the H1 in the page-title style with the royal-and-sun bar, a lead in Ink (max 46ch) and an optional `.page-stage__actions` row. No crest, because the header has it. `.stage` is the same ground for a custom hero (Tentang, auth, trainer, error). Markup: `<section class="page-stage on-stage"><div class="wrap"><h1>Title <em>clause.</em></h1><p class="page-stage__lead">Lead</p></div></section>`.

### Participant Badge (`.lanyard`, `.strap`, `.badge`)
A working form hung on a lanyard. Width `min(var(--lanyard-w, 360px), 100%)`. A 34px Royal strap with 5px Sun edges ends in a grey clip outline. The white badge (20px radius, badge shadow, punched slot) has a Royal head with the printed label in Sun, the numeral count in white and small text in On Royal. Used for the auth and password-reset counter (`.auth`, `lupa`), the trainer application and, as the `.tp` speaker badge, trainer profiles. The quote-request start is no longer a badge: it is the home royal RFQ panel (below). The trainer badge (`.tp`) uses a Navy Brand head; its Moden template is all navy with a sun edge, its Ringkas template is white with a royal top edge and a navy initials placard.

**Motion:** `.lanyard--swing` swings once on load (9deg, -5deg, 2.6deg, -1deg, settle, 2.4s ease-out); `.bump` nudges a changed count up 4px over .35s. Both off under reduced motion.

### Card sets (`.agenda-rows`, `.sessions`, home `.steps`)
White 20px cards on a sky section, one accent each by position. Step cards: a 2px border tinted 22% of the accent and a 2.4rem accent circle with the step number. Training-area cards: a 6px accent band painted along the top and an accent arrow link; hover draws the border in the accent. The small "Langkah N" and "Sesi N" lines the build prints above these card titles are carried, not part of the system: the circle already gives the number, and new card sets do not add a label above the title.

### Breakout Rooms (`.rooms`, `.room`, `.room__no`)
One white 20px card per Ask!Jea bot with a 14px accent placard ("BILIK" printed line and number), the bot name with its audience, a real example question and an accent "Masuk" link. The whole card is the link. Hover draws the border in the accent and adds the panel shadow; focus outlines the card. On `/ai-nlp-bots` each room grows into a large placard with its description and every example question (accent-tinted left rules). The stress bot's room carries the crisis notice.

### Royal panel (`.finale`, `.desk`, home `.rfq`)
A 28px rounded panel in the royal gradient with the ribbon at its bottom right, inside a white section. White headings, On Royal text, white focus ring. The finale closes a page with the crest, a headline, a line and primary plus secondary actions. The quote desk holds a white form card with a sky head. On the bots landing the finale is Ask!Jea warm instead.

### Plan passes (`.plan`, Pelan)
Event passes: a 28px white card with the panel shadow, a Jea-warm head (name, tabular price, a white quota pill), a perforated tear line, a white body with green check list and the Ask!Jea subscribe button.

### Fields (`.field`, `.rfq__field`, `.auth__field`)
48px minimum, white, 14px radius (10px in auth), Control Edge or soft royal border turning Royal on hover and focus; errors get a 2px Error Red border and a 600-weight message. Choice cards (`.tp-choice`, `.auth__bot`) select to sky with a royal edge.

### Quote request start (home `.rfq`)
The royal RFQ panel on home holds a white 20px form card: training-area picks (pills with a 2px Pale Line edge, checked fills Royal), a round pax stepper (48px circle buttons, a 14px tabular input clamped 5 to 500) and a full-width sun button. The form is a plain GET to `/corporate-training#rfq` and works without JavaScript.

### Chips (`.chip-pick`) and Stepper (`.stepper`)
Still defined in base.css but no template uses them since the RFQ start moved to the home panel. White pills with a 1px Control Edge border, checked fills Navy Brand; a 10px stepper group of 48px buttons around a 72px input.

### Registration Strip (`.reg-strip`, home `.reg`)
A white 28px panel of the HRD Corp, MOF and JPK logos (44px tall) with captions, pulled up 1.5rem over the bottom of the stage, with the panel shadow.

### Covers (`.shelf`, `.covers`)
Product covers on a sky section, 10px radius, cover shadow, alternating tilts; five across, a scroll-snap row below 960px (Produk wraps them two across in category groups).

### Home-only (`home.css`)
The hero (crest, "hello" line, skewed royal title ribbon, sun highlight strip, demo Ask!Jea chat window with accent chips), the coach photo on a sun block with a caption card, credentials and quote box, the Ask!Jea section with white doors on the warm gradient, the royal RFQ panel with picks and the round pax stepper, and the trainer cards with a sun join card.

## Do's and Don'ts

### Do:
- **Do** open every page on the sky stage with the ribbon; alternate white and sky sections below it.
- **Do** keep one sun primary button per view; pair it with the white-and-royal secondary.
- **Do** colour card sets by position with the four accents, as borders, bands, numbers and placards on white.
- **Do** keep the Ask!Jea warm gradient to Ask!Jea things; everything else that needs a dark panel is royal.
- **Do** use Royal 2 for the 3px focus ring on light grounds and white on royal or Jea grounds.
- **Do** show the crest in its own colours (`crest.png`); on navy it sits on a white plate (`.crest-plate`). Never recolour it.
- **Do** build sections from real objects (badge, rooms, step cards, covers, quote desk) and real proof (Coach Adam's photo, registration logos, working bots).
- **Do** keep every tap target at least 44px.
- **Do** honour `prefers-reduced-motion`: no swing, no bump, no hover lift, no smooth scroll, no typing dots.
- **Do** keep everything working without JavaScript and within the strict CSP: no inline script or style, fonts self-hosted, no third-party scripts or font CDNs.
- **Do** write public copy in Malay; product and bot names may stay English.
- **Do** keep the stress bot's crisis notice visible in full wherever the bot appears.

### Don't:
- **Don't** bring back the navy stage: no navy weave hero, gold stage edge, paper ground or gold lanyard on public pages.
- **Don't** use AI stock photos or invented testimonials, client names or numbers.
- **Don't** compose pages as hero, icon strip, equal card grid, then yellow banner.
- **Don't** put a big gold or yellow icon on a navy panel.
- **Don't** put the Ask!Jea gradient on training, trainer or contact content.
- **Don't** set small tracked uppercase labels above section headings; tracked caps exist only as printed text on objects.
- **Don't** use sun as text on white, or fill whole sections with sun or an accent.
- **Don't** add hard offset shadows; the home title ribbon and the Tentang name plate carry one, which is not a pattern to copy.
- **Don't** load fonts or scripts from a third-party host.
