# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Primary: an HR or training manager at a Malaysian company, government department or agency, looking for a training provider for their staff. They need a provider that is HRD Corp claimable and MOF registered, they read Malay, and their job is to shortlist and send a request for quote (RFQ).

Secondary: teachers, salespeople, HR practitioners and individuals who try the Ask!Jea AI NLP bots (free account: 5 questions a day for one bot chosen at signup; paid plans via BCL), people browsing the digital products, and trainers applying to the Trainer Panel.

## Product Purpose

The Cave Academy sells corporate training (leadership and management, organisational effectiveness, team building, AI/NLP and high-impact communication) to organisations, plus digital learning: the Ask!Jea bots and digital products (management games, workbooks, eBooks). Success on the site: an organisation sends an RFQ or a WhatsApp enquiry.

## Positioning

One accredited trainer, Coach Adam Yusuf, combining NLP, hypnotherapy and applied AI with more than 25 years of practical business experience (confirmed by Abah, 2026-12-09), and backing his training with AI NLP bots that already work and that clients can try before they buy.

## Operating Context

Visitors arrive mostly on phones, often from WhatsApp links. Buying runs through the RFQ form on `/corporate-training` or WhatsApp (012-394 7200). Organisations check HRD Corp, MOF (ePerolehan) and JPK credentials before shortlisting. Training is delivered in person and runs as discussion, proposal, delivery, then evaluation.

## Capabilities and Constraints

- Go server-rendered site (`html/template`, plain CSS, no JS framework), self-hosted fonts, strict CSP (`font-src 'self'`, no third-party scripts or font CDNs).
- Four bots: Educators & Parents, Sales & Marketing, Management, Self-Development (slug `stres`). The stress bot must always show its not-a-therapist notice and crisis numbers.
- Products: Leadership 360, NLP for Educators, AI for Educators, DISC at Work, Strategic Management Game. Catalogue only, no checkout.
- Public copy is Malay; product and bot names may stay English.

## Brand Commitments

- Logo (binding, client-supplied 2026-12-10, replaces the flat crest of early 2026-12): a glossy navy and gold crest. `docs/client/logo-2026-12-10.jpg` (1098x673 JPEG on light grey) is the master file; `crest.png` is cut from it without the tagline and URL lines; it is never recoloured. A navy shield with an open book (navy panel) and mortarboard (gold panel), the white "CAVE" wordmark with a gold chevron A, a small AI-chip brain, laurel wreath, a gold star, "THE CAVE ACADEMY" above, and in the master the tagline "EMPOWER MINDS . SHAPE LEADERS" and www.thecaveacademy.com below. Navy about #0d1730, gold about #e8a50f.
- Names: The Cave Academy (TCA), Ask!Jea, Coach Adam Yusuf, The Cave Consult.
- Anti-reference (client feedback, 2026-11): the 2026-11 revamp read as generic and AI-made. Do not use AI stock photos, the hero / icon strip / card grid / yellow banner template, or a navy panel with a big gold icon.

## Evidence on Hand

- `internal/site/static/img/coach-adam.jpg`: the only real photo (Coach Adam at a podium).
- Credentials: Executive Master in Business Management (Hons), UMPSA; HRD Corp accredited trainer; Certified Generative AI (Associates With Distinction), ICTC; JPK accredited trainer. The Tentang Kami copy (25+ years of experience, the UKM degree, the SERP credential, the founder quote) predates the redesign and stays (Abah, 2026-12-09).
- Registration logos: `hrd-corp-logo.png`, `eperolehan-logo.png` (MOF), `jpk-logo.png`.
- The four working bots and their example questions (`internal/site/bots.go`).
- Product covers (`product-*.jpg`, low resolution).
- Absent: workshop photos, client names, testimonials, numbers. Do not invent them; previews mark such slots as placeholders.

## Product Principles

1. Prove before claiming: credentials, the real coach and the working bots beat adjectives.
2. The organisation buyer comes first; every page leads to an RFQ or WhatsApp.
3. A real person, not a faceless platform: Coach Adam is the face of the brand.
4. Malay first, plain and specific; no stock marketing lines.
5. Mobile first; the RFQ path must be short on a phone.

## Accessibility & Inclusion

Keep the existing baseline: WCAG AA contrast, 44px tap targets, skip link, visible focus, reduced-motion respected. Crisis information on the stress bot stays prominent and legible.
