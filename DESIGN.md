---
name: The Cave Academy
description: Corporate training by Coach Adam Daniel, staged as a Malaysian seminar hall, with Ask!Jea AI NLP bots to try before you buy.
colors:
  stage-navy: "#0b1431"
  stage-raised: "#111c40"
  stage-hover: "#1a2754"
  stage-deep: "#070d22"
  spotlight: "#2a3a78"
  ink-soft: "#3c4566"
  on-stage: "#e9ecf5"
  on-stage-muted: "#aab3cf"
  stage-gold: "#e9a60f"
  gold-hi: "#f6c445"
  gold-deep: "#b87d00"
  gold-text: "#8a5c00"
  paper: "#f7f5ef"
  white: "#ffffff"
  table-linen: "#ece8dc"
  line: "#e1ddd0"
  line-soft: "#ebe8de"
  whatsapp-green: "#15803d"
  whatsapp-deep: "#166534"
  crisis-rust: "#7a2a12"
typography:
  display:
    fontFamily: "Poppins, Montserrat, system-ui, sans-serif"
    fontSize: "clamp(2.4rem, 5.2vw, 4.4rem)"
    fontWeight: 800
    lineHeight: 1.1
    letterSpacing: "-0.02em"
  headline:
    fontFamily: "Poppins, Montserrat, system-ui, sans-serif"
    fontSize: "clamp(1.9rem, 3.6vw, 2.9rem)"
    fontWeight: 800
    lineHeight: 1.1
    letterSpacing: "-0.02em"
  title:
    fontFamily: "Poppins, Montserrat, system-ui, sans-serif"
    fontSize: "1.15rem"
    fontWeight: 700
    lineHeight: 1.1
    letterSpacing: "-0.02em"
  page-title:
    fontFamily: "Poppins, Montserrat, system-ui, sans-serif"
    fontSize: "clamp(2rem, 4.6vw, 3.2rem)"
    fontWeight: 800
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
    fontSize: "15px"
    fontWeight: 700
    lineHeight: 1.2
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
  cover: "3px"
  placard: "4px"
  panel: "6px"
  control: "10px"
  badge: "14px"
  pill: "999px"
spacing:
  tap: "44px"
  tap-home: "52px"
  gutter-mobile: "16px"
  gutter-tablet: "24px"
  section: "6rem"
  section-compact: "4.5rem"
  container: "1280px"
  wrap: "1200px"
  header: "68px"
  header-wide: "72px"
components:
  button-primary:
    backgroundColor: "{colors.stage-gold}"
    textColor: "{colors.stage-navy}"
    typography: "{typography.button}"
    rounded: "{rounded.control}"
    padding: "10px 24px"
    height: "{spacing.tap}"
  button-primary-hover:
    backgroundColor: "{colors.gold-hi}"
  button-whatsapp:
    backgroundColor: "{colors.whatsapp-green}"
    textColor: "{colors.white}"
    rounded: "{rounded.control}"
    padding: "10px 24px"
    height: "{spacing.tap}"
  button-whatsapp-hover:
    backgroundColor: "{colors.whatsapp-deep}"
  button-line:
    backgroundColor: "transparent"
    textColor: "{colors.white}"
    rounded: "{rounded.control}"
    padding: "0 1.4rem"
    height: "{spacing.tap-home}"
  page-stage:
    backgroundColor: "{colors.stage-navy}"
    textColor: "{colors.on-stage-muted}"
    typography: "{typography.page-title}"
  header-bar:
    backgroundColor: "{colors.stage-navy}"
    textColor: "{colors.on-stage}"
    height: "{spacing.header}"
  whatsapp-pill:
    textColor: "{colors.white}"
    rounded: "{rounded.pill}"
    padding: "0 16px"
    height: "{spacing.tap}"
  footer:
    backgroundColor: "{colors.stage-deep}"
    textColor: "{colors.on-stage}"
  badge:
    backgroundColor: "{colors.white}"
    textColor: "{colors.stage-navy}"
    rounded: "{rounded.badge}"
    width: "360px"
  badge-head:
    backgroundColor: "{colors.stage-raised}"
    textColor: "{colors.white}"
    typography: "{typography.numeral}"
  chip-area:
    backgroundColor: "{colors.white}"
    textColor: "{colors.stage-navy}"
    rounded: "{rounded.pill}"
    padding: ".35rem .8rem"
    height: "{spacing.tap}"
  chip-area-selected:
    backgroundColor: "{colors.stage-navy}"
    textColor: "{colors.white}"
  room-placard:
    backgroundColor: "{colors.stage-navy}"
    textColor: "{colors.gold-hi}"
    rounded: "{rounded.placard}"
    size: "4.5rem"
  room:
    backgroundColor: "{colors.white}"
    textColor: "{colors.stage-navy}"
    rounded: "{rounded.panel}"
    padding: "1.4rem 1.6rem"
  speaker-plate:
    backgroundColor: "{colors.stage-navy}"
    textColor: "{colors.white}"
    padding: ".9rem 1.1rem"
---

# Design System: The Cave Academy

## Overview

**Creative North Star: "The Seminar Stage"**

The site is a Malaysian seminar hall, not a landing-page template. A navy stage with a fine fabric weave and one spotlight from the top-left carries the speaker's headline. A gold stage edge marks where the stage ends. A white participant badge hangs from the header on a gold lanyard and holds the working quote request. Below the stage come the things you find in a real hall: a white sponsor strip of registration logos, the speaker with a name plate, the printed programme agenda, numbered breakout rooms for the four Ask!Jea bots, and a table of seminar kits. The system is built from these objects, not from generic cards and icon rows.

Density is calm and generous. Sections alternate between navy stage grounds and quiet paper or linen grounds. Gold is rare and functional: the stage edge, the lanyard, primary buttons, emphasis words and step numbers. Proof comes from real things: the crest, Coach Adam's real photo, registration logos and the working bots. Never invented testimonials or stock imagery.

The world explicitly rejects the 2026-11 look, which the client found generic and AI-made: AI stock photos; the hero, icon strip, equal card grid and yellow banner sequence; a navy panel with a big gold icon in it.

Scope today: the home page, the header and the footer are built in this world. Corporate, Ask!Jea, products, about, contact, trainer, plans, auth and admin pages still use the older layouts (`.page-hero`, `.features`, `.cards`, `.cta-banner`, `.section-title`), which base.css now draws in the Pentas look so nothing reads as half-old; each page drops them when it is rebuilt. Every Pentas building block lives in `static/css/base.css` under generic names; a page's own CSS file holds only layout that belongs to that page. Rebuilt pages never edit base.css: if a block is missing, it is added to base.css in its own change first. Home-only parts (hero grid, speaker section) stay in `static/css/home.css`.

**Key Characteristics:**
- Navy stage grounds with a weave and a top-left spotlight; paper and linen for quiet sections.
- Gold as an edge and an accent, never as a large fill area.
- Real objects as components: lanyard badge, name plate, agenda, room placards, kit covers.
- Poppins 800 display with tight tracking over Noto Sans body.
- Deep shadows only under objects that stand on or hang over the stage; everything else stays flat.
- Malay public copy, server-rendered, works without JavaScript.

## Colors

A two-pole palette: deep stage navy and warm stage gold, set on warm paper neutrals.

### Primary
- **Stage Navy** (stage-navy): the stage ground, the header, the agenda and finale sections, room placards, the speaker plate. It is also the ink colour for all text on light grounds and the default focus ring.
- **Stage Raised** (stage-raised): one step up from the stage. Used for the badge head and the mobile menu panel.
- **Stage Hover** (stage-hover): desktop submenu item hover.
- **Stage Deep** (stage-deep): the footer, below the stage.
- **Spotlight** (spotlight): the centre of the top-left radial spotlight on every stage ground. A literal in base.css, not a custom property.

### Secondary
- **Stage Gold** (stage-gold): the stage edge (2px top border on the floor), the lanyard strap, primary button fills, the speaker plate's top edge, the quote mark, the active nav underline, text selection.
- **Gold Highlight** (gold-hi): gold text on navy grounds: emphasised words in the H1, step numbers, room numbers, badge-head label, footer headings, nav and footer hover, focus ring on navy grounds. Also the primary button hover fill.
- **Gold Deep** (gold-deep): gold parts of icons and large type on light grounds (3.4:1, large or non-text only).
- **Gold Text** (gold-text): any gold text or check icon on white or paper. Passes AA.

### Tertiary
- **WhatsApp Green** (whatsapp-green) and **WhatsApp Deep** (whatsapp-deep): only for the WhatsApp button fill and its hover. White text passes AA.
- **Crisis Rust** (crisis-rust): the stress-bot crisis notice text on the room row. A literal in base.css.

### Neutral
- **Paper** (paper): the ground of `.pentas` pages and the quiet sections.
- **White** (white): the badge, the registration strip, room rows, buttons on light grounds, and the body ground of older pages.
- **Table Linen** (table-linen): the ground of the seminar-kits section, one shade darker than paper. A literal in base.css.
- **Ink Soft** (ink-soft): secondary text on light grounds (intros, room audiences, captions, strip labels).
- **On Stage** (on-stage) and **On Stage Muted** (on-stage-muted): primary and secondary text on navy grounds.
- **Line** (line) and **Line Soft** (line-soft): hairlines and dividers on light grounds. On navy grounds, dividers are `rgba(255,255,255,.15)`.

### Named Rules
**The Two Golds Rule.** Stage Gold and Gold Highlight are for fills and for text on navy only. Gold text on white or paper always uses Gold Text. Gold Deep is only for icons and large type.

**The Edge, Not Field Rule.** Gold marks edges and small accents: a 2-3px border, a strap, a button, a word. It never fills a section or a panel.

**The Crisis Notice Rule.** Wherever the stress bot (Pengurusan Stres) is listed, its not-a-therapist notice and crisis numbers render in full, in Crisis Rust, and are never collapsed, truncated or hidden behind an interaction.

## Typography

**Display Font:** Poppins 600/700/800 (with Montserrat, system-ui fallback)
**Body Font:** Noto Sans 400/600 (with system-ui fallback)

**Character:** A heavy, geometric Poppins 800 headline does the speaking, like a stage banner. Noto Sans is plain and very legible in Malay for everything a visitor actually reads. Both are self-hosted woff2 latin subsets. The 700 Poppins and 400 Noto files are preloaded.

### Hierarchy
- **Display** (800, clamp 2.4rem to 4.4rem, 1.1): the home H1 only, max 13ch, white on the stage. The closing clause is wrapped in `em` and turns Gold Highlight, not italic.
- **Page title** (800, clamp 2rem to 3.2rem, 1.1): the H1 of `.page-stage` (and of the old `.page-hero`), white, max 22ch, balanced; an optional `em` clause turns Gold Highlight.
- **Headline** (800, clamp 1.9rem to 2.9rem, 1.1): section titles (`.h2`), max 20ch, balanced. The finale headline uses clamp 2rem to 3.2rem, max 18ch.
- **Title** (700, 1.15rem to 1.3rem, 1.1): room names, agenda step names, kit names (1rem).
- **Quote** (600 Poppins, 1.3rem, 1.45): the speaker's pull quote, max 34ch, under an 800 gold opening quote mark.
- **Numeral** (800, 3.4rem, 1, tabular): the live participant count on the badge. Room numbers use the same face at 1.6rem.
- **Lead** (400, 1.15rem, 1.6): the stage lead, max 46ch, Coach Adam's name in 600.
- **Body** (400, 1.0625rem on home, 16px base rising to 17px at 1100px; 1.6 on home, 1.5 elsewhere): intros max 58ch.
- **Button** (700 Poppins, 15px; 1rem on home): all buttons.

### Named Rules
**The Tight Display Rule.** Poppins headings in `.pentas` pages run at 1.1 line height and -0.02em tracking with `text-wrap: balance`. Body text uses `text-wrap: pretty`.

**The Printed Label Rule.** Small tracked uppercase text exists only as text printed on an object: the badge head label (700, .78rem, .18em tracking) and the "BILIK" line on room placards (600, .7rem, .14em). It is never a section label above a heading.

## Layout

Mobile first. Shared shell: a sticky 68px header (72px from 1280px) and a container of 1280px max with 16px gutters (24px from 640px). The home page uses its own wrap of `min(1200px, 100% - 2.5rem)`. This differs from the shell container and is not yet reconciled.

`.pentas` pages use the shared `.wrap` (`min(1200px, 100% - 2.5rem)`) and `.sec` sections that pad 6rem vertically, 4.5rem at 960px and below; a heading that is not first in its block gets 4.5rem above it, an intro sits 1rem below its heading and the list after it 3rem below. The stage and registration strip have no section padding; the home stage's grid pads 4.5rem at the top and ends on the gold floor. Older pages use a 40px section gap (56px from 640px).

Shared breakpoints: 375px (narrow-phone header tightening), 520px (WhatsApp pill collapses to its icon), 640px (tablet), 960px (Pentas blocks: sections tighten, agenda and room rows restack, the kit covers become a horizontal scroll-snap row at 62% per cover), 1100px (desktop body size and footer columns), 1280px (full desktop nav replaces the burger). Home also uses 960px to collapse its stage and speaker grids to one column.

Desktop compositions: the home stage is a 1.25fr / 0.9fr grid with the badge in the right column, pulled up 4.5rem so its strap hangs from under the header. The home speaker section is 0.85fr photo / 1fr text. Agenda rows are a 9rem / 18rem / 1fr grid. Room rows are a 4.5rem / 15rem / 1fr / auto grid. Kits are five equal columns.

On mobile the stage reads crest, H1, lead, a primary button that jumps to the badge, then the badge itself on a short 40px strap.

## Elevation & Depth

Hybrid. Quiet sections are flat. Depth belongs to physical objects that sit on or hang over the stage, and those cast deep, dark, offset-down shadows as if under stage lighting. The stage itself gets depth from layered gradients: a radial spotlight, a vertical weave and a horizontal weave over Stage Navy.

### Shadow Vocabulary
- **Badge** (`0 24px 50px -12px rgba(0,0,0,.65)` plus a 2px white inset top highlight): the hanging participant badge.
- **Plate** (`0 18px 30px -16px rgba(0,0,0,.65)`): the speaker name plate overlapping the photo.
- **Kit cover** (`0 16px 22px -14px rgba(11,20,49,.67)` plus a 1px white inset): seminar-kit covers on the linen table.
- **Room hover** (`0 14px 28px -18px rgba(11,20,49,.5)`): a room row lifts on hover, with its border turning navy.
- **Gold button** (`0 6px 14px -6px rgba(11,20,49,.4)`): under primary and WhatsApp buttons.
- **Menu panel** (`0 18px 30px -12px rgba(0,0,0,.5)`, `.6` for desktop submenus): the navigation panels over content.
- **Crest** (`drop-shadow(0 8px 10px rgba(0,0,0,.45))`): the crest on the stage.

### Named Rules
**The Stage Lighting Rule.** Shadows are cast by objects, never by sections. A white surface on paper stays flat unless it is an object (badge, plate, cover) or is being hovered.

## Shapes

Mostly square-edged objects with small radii, like printed and cut materials. Kit covers are nearly square (3px), room placards 4px, photos and room rows 6px, buttons and the stepper 10px, the badge 14px. Pills (999px) are only for training-area chips, the header WhatsApp pill and the skip link. The badge has a punched slot (a 56x9px navy capsule near its top) and the strap ends in a grey clip. Kit covers sit at small alternating rotations (-1.5deg and 1.2deg). Dividers are 1px hairlines; gold edges are 2-3px.

## Components

### Buttons
Solid, compact, confident.
- **Shape:** gently rounded (10px), 2px transparent border, 44px minimum height (52px inside `.pentas`).
- **Primary:** Stage Gold fill, Stage Navy text, gold-button shadow. Label "Mohon Sebut Harga" with a trailing arrow icon. Hover goes to Gold Highlight and lifts 1px.
- **WhatsApp:** WhatsApp Green fill with white text, darker on hover. Only for WhatsApp.
- **Line (`.btn--line`):** transparent, white text, 1px `rgba(255,255,255,.25)` border, faint white wash on hover. The secondary action on any navy ground, for example "WhatsApp 012-394 7200" in the finale.
- **Focus:** 3px solid outline, 2px offset. Navy on light grounds; Gold Highlight in the header, footer and any `.on-stage` section; navy again inside the white badge.
- **Text links as actions:** underlined, 600 weight, 44px tall, with an arrow that slides 4px on hover ("Kenali Coach Adam").

### Chips (`.chip-pick`)
- **Style:** white pill, 1px grey border, .86rem text, 44px tall, built from visually hidden radio inputs and their labels.
- **State:** hover borders navy; checked fills Stage Navy with white text; keyboard focus draws the navy focus ring on the label.

### Inputs / Fields (`.stepper`)
- **Style:** a 10px-rounded group with a 1px grey border: a 48px minus button, a 72px tabular number input, a 48px plus button. The buttons have a pale grey fill that darkens on hover.
- **Behaviour:** the minus and plus buttons start `hidden` and a page script reveals them (home.js on home); without JavaScript the number input works alone. Values clamp between 5 and 500.

### Navigation
- **Header:** sticky Stage Navy bar. Reversed crest (38px) plus "The Cave Academy" in Poppins 700. On the right, an outlined WhatsApp pill (Gold Highlight on hover).
- **Mobile and up to 1279px:** a burger opens a Stage Raised panel listing every link with submenus expanded, separated by white hairlines; the current page is Gold Highlight.
- **1280px and up:** inline links in Poppins 600 14px, muted, white on hover. The current page gets a 3px Stage Gold underline. Submenus drop as Stage Raised panels (10px radius) on hover or focus-within.
- **Footer:** Stage Deep ground, larger reversed crest (64px), Gold Highlight headings, links turn Gold Highlight on hover and are 44px tall on phones. A hairline separates the copyright row.

### Participant Badge (signature: `.lanyard`, `.strap`, `.badge`)
The working quote-request start, hung on a lanyard. Width is `min(var(--lanyard-w, 360px), 100%)`: set `--lanyard-w` in page CSS or size the container; page CSS also places it (home pulls it up under the header and shortens the strap to 40px at 960px and below). A 34px gold strap with fine Gold Highlight stitch lines ends in a grey clip. The white badge (max 360px, 14px radius, badge shadow) has a Stage Raised head showing the printed label "PESERTA PROGRAM" in Gold Highlight, the live participant count in the numeral style and the chosen training area beneath. Below are the area chips, the stepper, a full-width primary button and a small centred note on the next step. The form is a plain GET to `/corporate-training#rfq`. The head is `aria-live="polite"`.

**Motion:** the swing is opt-in with `.lanyard--swing`; on load the lanyard swings from its top (9deg, -5deg, 2.6deg, -1deg, settle) over 2.4s with a slow ease-out, once. The count (`.bump`) nudges up 4px over .35s when it changes. Both are disabled under reduced motion.

### Registration Strip (`.reg-strip`)
White band directly under the stage's gold edge, like a sponsor backdrop: a short label, then the HRD Corp, MOF (ePerolehan) and JPK logos at 44px tall, each with a one-line caption in Ink Soft. On mobile the captions stack under the logos.

### Speaker and Name Plate (home-only, `home.css`)
Coach Adam's real photo (4:5, 6px radius, slightly desaturated), with a Stage Navy name plate overlapping its bottom edge by 1.6rem, a 3px Stage Gold top edge and the plate shadow. Credentials are a check list with Gold Text check icons.

### Agenda (`.agenda-rows` in an `.on-stage` `.sec`)
A printed running order on a navy section: hairline-ruled rows (`.agenda-rows__no` holds "Langkah N") with "Langkah N" in Gold Highlight, a white step title and muted description.

### Breakout Rooms (`.rooms`, `.room`, `.room__no`)
One row per Ask!Jea bot: a navy square placard with the printed "BILIK" line and a Gold Highlight number, the bot name with its audience, a real example question in quotes and "Masuk" with an arrow. The whole row is the link (stretched link). Hover darkens the border and lifts the row; focus outlines the whole row. The stress bot's row carries the crisis notice.

### Seminar Kits (`.shelf`, `.covers`)
Product covers on a Table Linen ground, five across at slight alternating tilts with the kit cover shadow, each with a name and a one-line description. Below 960px the covers become a horizontal scroll-snap row.

### Finale (`.finale`)
Closing navy section: reversed crest, headline, a line of text and a row of actions (primary plus `.btn--line`). The footer follows it with no gap.

### Page Stage (`.page-stage`)
The short inner-page hero on the navy ground (weave and spotlight): H1 in the page-title style with an optional gold `em` clause, a lead in On Stage Muted (max 56ch), an optional `.page-stage__actions` row, closed by the gold stage edge, which the component draws itself. No crest, because the header has it. About 260 to 340px tall on desktop (16rem minimum from 640px) and shorter on phones. An optional breadcrumb inside it is drawn in On Stage Muted. Markup: `<section class="page-stage on-stage"><div class="wrap"><h1>Title <em>clause.</em></h1><p class="page-stage__lead">Lead</p></div></section>`.

### Shared building blocks in `base.css`
- `.pentas`: page scope (paper ground, 1.0625rem/1.6 body, tight headings, 52px buttons).
- `.wrap`: 1200px content width. `.sec`: 6rem section padding (4.5rem at 960px and below).
- `.h2` and `.intro`: section heading and its intro paragraph.
- `.on-stage`: navy section ground with on-stage text, heading and intro colours and the gold focus ring.
- `.stage`: the stage ground (weave and spotlight) for a custom hero; `.floor`: the gold stage edge.
- `.page-stage`: the inner-page stage hero above.
- `.btn--line`: ghost button on navy.
- `.lanyard`, `.lanyard--swing`, `.strap`, `.badge`, `.badge__head`, `.badge__count`, `.badge__note`: the participant badge.
- `.chip-pick`, `.stepper`: chips and stepper.
- `.reg-strip`, `.agenda-rows`, `.rooms`/`.room`, `.shelf`/`.covers`, `.finale`: the seminar objects.

### Old components, restyled until their pages are rebuilt
`.page-hero` (navy stage look, white title, gold edge; its `.gold` span turns Gold Highlight), `.features` (paper panel, hairline, 6px radius), `.cards` (flat white, hairline, 6px radius, square photo edges), `.cta-banner` (paper panel with a hairline) and `.section-title` (plain Poppins 800, no dash). Do not use them in new work; use `.page-stage`, `.h2` and the blocks above.

### Home-only (`home.css`)
The stage grid (`.stage__grid`, crest, lead, alternative links, the `.stage__cta` jump button), the home H1 size, the badge placement, the speaker photo and name plate, credentials list, pull quote and the free-account note under the rooms.
The `.more` arrow text link is shared (`base.css`).

## Do's and Don'ts

### Do:
- **Do** use Stage Navy grounds for the stage, agenda and finale, and paper or linen for quiet sections; alternate them.
- **Do** keep gold to edges and accents: the 2px stage edge, the lanyard, primary buttons, emphasis words, step and room numbers.
- **Do** use Gold Text for any gold text on white or paper; Stage Gold and Gold Highlight only on navy or as fills.
- **Do** use the reversed crest (`crest-reversed.png`) on navy grounds. `crest.png` (dark ink, transparent) exists for light grounds.
- **Do** build sections from real seminar objects (badge, plate, agenda, placards, kit covers) and real proof (Coach Adam's photo, registration logos, working bots).
- **Do** keep every tap target at least 44px, and give every control a visible 3px focus ring that contrasts with its ground.
- **Do** honour `prefers-reduced-motion`: no swing, no bump, no hover lift, no smooth scroll.
- **Do** keep everything working without JavaScript and within the strict CSP: no inline script or style, fonts self-hosted, no third-party scripts or font CDNs.
- **Do** write public copy in Malay; product and bot names may stay English.
- **Do** keep the stress bot's crisis notice visible in full wherever the bot appears.

### Don't:
- **Don't** use AI stock photos or invented testimonials, client names or numbers.
- **Don't** compose pages as hero, icon strip, equal card grid, then yellow banner.
- **Don't** put a big gold icon on a navy panel.
- **Don't** set small tracked uppercase labels above section headings; tracked caps exist only as printed text on the badge and placards.
- **Don't** fill sections or panels with gold.
- **Don't** add shadows to flat sections; only objects and hover states cast them.
- **Don't** load fonts or scripts from a third-party host.
