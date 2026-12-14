package site

import (
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

// Bot is one of the NLP chatbots. Slug is the URL segment, Name the
// short name ("Educators & Parents", English in both languages); the full title
// is Title() ("PICO for " + Name). Desc, Icon (symbol id in partials.html) and CTA are the
// landing page copy (the Pentas pages draw rooms, so Icon and CTA are currently
// unused by the templates). Examples are the three starter questions on the
// bot's page. Notice, when set, is a short statement shown on the bot's page
// (logged out and in). The *EN fields are the English site's copy. The bot's
// system prompt is server-side only (chat_prompts.go).
type Bot struct {
	Slug       string
	Name       string
	Desc       string
	DescEN     string
	Icon       string
	CTA        string
	CTAEN      string
	Examples   []string
	ExamplesEN []string
	Notice     string
	NoticeEN   string
	Short      string // two letters on the bot's avatar
	Hue        string // colour class (chat.css) of the avatar and the pills
}

// Title is the bot's full name, the same on the BM and EN sites.
func (b Bot) Title() string { return "PICO for " + b.Name }

var bots = []Bot{
	{Slug: "educators", Name: "Educators & Parents",
		Desc:   "Membantu pendidik dan ibu bapa memahami tingkah laku anak, berkomunikasi dengan lebih baik dan membimbing perkembangan mereka.",
		DescEN: "Helps educators and parents understand behaviour, communicate better and guide a child's development.",
		Icon:   "i-mortarboard", CTA: "Terokai Educators & Parents Bot", CTAEN: "Explore the Educators & Parents Bot", Short: "EP", Hue: "c-blue",
		Examples: []string{
			"Macam mana nak pastikan murid fokus dalam kelas?",
			"Anak saya cepat marah bila disuruh buat kerja sekolah. Bagaimana nak bercakap dengannya?",
			"Saya rasa letih dan hilang semangat mengajar. Apa saya boleh buat?",
		},
		ExamplesEN: []string{
			"How do I keep students focused in class?",
			"My child gets angry whenever I ask them to do their homework. How should I talk to them?",
			"I feel tired and have lost my enthusiasm for teaching. What can I do?",
		}},
	{Slug: "sales-marketing", Name: "Sales & Marketing",
		Desc:   "Membantu anda memahami psikologi pelanggan, memperkukuh strategi pemasaran dan menjual dengan lebih berkesan.",
		DescEN: "Understand customer psychology, strengthen your marketing strategy and sell more effectively.",
		Icon:   "i-target", CTA: "Terokai Sales & Marketing Bot", CTAEN: "Explore the Sales & Marketing Bot", Short: "SM", Hue: "c-green",
		Examples: []string{
			"Macam mana nak bina rapport dengan pelanggan baharu dalam 5 minit pertama?",
			"Pelanggan kata harga mahal. Bagaimana nak jawab?",
			"Bagaimana nak tutup jualan tanpa nampak terlalu mendesak?",
		},
		ExamplesEN: []string{
			"How can I build rapport with a new customer in the first five minutes?",
			"A customer says the price is too high. How should I respond?",
			"How do I close a sale without coming across as pushy?",
		}},
	{Slug: "hr", Name: "Management",
		Desc:   "Membantu pemimpin mengurus pasukan, menangani konflik dan membuat keputusan strategik dengan lebih yakin.",
		DescEN: "Helps leaders manage their teams, handle conflict and make strategic decisions with more confidence.",
		Icon:   "i-users", CTA: "Terokai Management Bot", CTAEN: "Explore the Management Bot", Short: "MG", Hue: "c-violet",
		Examples: []string{
			"Dua orang pekerja saya selalu berkonflik. Bagaimana nak tangani?",
			"Macam mana nak beri maklum balas prestasi yang sukar tanpa mematahkan semangat?",
			"Apa cara untuk membina semangat berpasukan dalam pasukan baharu?",
		},
		ExamplesEN: []string{
			"Two of my team members keep clashing. How should I handle it?",
			"How do I give tough performance feedback without crushing morale?",
			"What are some ways to build team spirit in a new team?",
		}},
	{Slug: "stres", Name: "Self-Development",
		Desc:   "Membantu anda memahami diri, mengurus emosi, membina keyakinan dan mengembangkan potensi diri.",
		DescEN: "Helps you understand yourself, manage your emotions, build confidence and grow your potential.",
		Icon:   "i-shield", CTA: "Terokai Self-Development Bot", CTAEN: "Explore the Self-Development Bot", Short: "SD", Hue: "c-pink",
		Notice:   "Bot ini bukan ahli terapi, kaunselor atau perkhidmatan perubatan. Jika anda dalam krisis, hubungi 999 atau Befrienders KL 03-7627 2929 (24 jam).",
		NoticeEN: "This bot is not a therapist, counsellor or medical service. If you are in crisis, call 999 or Befrienders KL on 03-7627 2929 (24 hours).",
		Examples: []string{
			"Saya rasa tertekan dengan beban kerja yang tak habis-habis. Apa saya boleh buat?",
			"Saya kurang yakin bila perlu bercakap di depan orang ramai. Bagaimana nak membina keyakinan?",
			"Saya ada beberapa matlamat tetapi tak tahu nak mula dari mana. Bagaimana nak kenal pasti potensi saya?",
		},
		ExamplesEN: []string{
			"I feel stressed by a workload that never ends. What can I do?",
			"I lack confidence when speaking in front of a crowd. How can I build it?",
			"I have a few goals but I don't know where to start. How do I discover my potential?",
		}},
}

// DescIn, ExamplesIn and NoticeIn are the bot's copy in lang ("en" or "ms"), for the templates.
func (b Bot) DescIn(lang string) string {
	if lang == "en" {
		return b.DescEN
	}
	return b.Desc
}

func (b Bot) ExamplesIn(lang string) []string {
	if lang == "en" {
		return b.ExamplesEN
	}
	return b.Examples
}

func (b Bot) NoticeIn(lang string) string {
	if lang == "en" {
		return b.NoticeEN
	}
	return b.Notice
}

// BotSlugs lists the bot slugs in display order (cmd/publish-core validates against it).
func BotSlugs() []string {
	out := make([]string, len(bots))
	for i, b := range bots {
		out[i] = b.Slug
	}
	return out
}

func findBot(slug string) (Bot, bool) {
	for _, b := range bots {
		if b.Slug == slug {
			return b, true
		}
	}
	return Bot{}, false
}

func (s *Server) botsLanding(w http.ResponseWriter, r *http.Request) {
	rooms := make([]homeRoom, len(bots))
	for i, b := range bots {
		rooms[i] = homeRoom{Bot: b, No: i + 1, Audience: audienceOf(r, b.Slug)}
	}
	data := map[string]any{"Rooms": rooms, "WA": waLink(tr(r, "Salam, saya ingin tahu tentang pelan Ask!Jea The Cave Academy.", "Hello, I would like to know about the Ask!Jea plans from The Cave Academy."))}
	if u := s.currentUser(r); u != nil {
		e := s.entitlementOf(u)
		data["Free"], data["Monthly"], data["Limit"], data["Remaining"], data["PlanNote"] = e.Limit >= 0, e.Monthly, e.Limit, s.remaining(u), e.note(langOf(r))
		if !s.unlockedAll(u) { // free account with a chosen bot: the others are locked
			data["Own"] = u.FreeBot
		}
	}
	s.render(w, "bots", Page{Title: "Ask!Jea", Description: tr(r, "Rakan AI berasaskan NLP untuk pendidik dan ibu bapa, pasukan jualan, pemimpin dan pembangunan diri. Daftar percuma, pilih satu bot dan tanya 5 soalan sehari.",
		"An NLP-based AI companion for educators and parents, sales teams, leaders and self-development. Sign up free, choose one bot and ask 5 questions a day."), Nav: "bots", Crumb: "Ask!Jea", CSS: []string{"bots"}, Data: data})
}

// botView is Page.Data for bot.html. Logged-out visitors only get Bot and Next.
type botView struct {
	Bot       Bot
	No        int    // the bot's room number (its place in bots, from 1)
	Audience  string // "Untuk pendidik dan ibu bapa"
	LoggedIn  bool
	Next      string // this page, for the daftar / log-masuk links
	Messages  []chatMsg
	Free      bool // the user has a question limit: show the counter
	Monthly   bool // the limit is per KL month (a subscription), else per KL day
	Remaining int
	Limit     int
	Error     template.HTML // message of a refused or failed send (no-JS path)
	Draft     string        // the refused message, so the user does not lose it

	Sessions   []sesiRow // "Sesi lepas": the latest past sessions with this bot
	ReadOnly   bool      // Messages are a past session's: no form, no chips
	ViewID     int64     // the past session being read
	ViewWhen   string    // when it began
	NewHidden  bool      // the current session is empty, so "Sesi baharu" waits for its first reply
	OverMemory bool      // the session has more questions than the bot remembers

	Locked     bool   // a free account's other bot: a subscription block instead of the chat
	Restricted bool   // a free account tied to one bot: locked bots in the switcher and the subscription popup
	OwnName    string // the free account's own bot, for the Locked block
	OwnSlug    string

	Bots     []botRow // the bot switcher's list (logged in)
	Initial  string   // first letter of the user's name, for the account avatar
	PlanName string   // the running subscription's plan, for the account menu
}

// botRow is one bot in the chat's bot switcher.
type botRow struct {
	Bot      Bot
	Audience string // "Untuk pendidik dan ibu bapa"
	Current  bool   // the page's bot
	Own      bool   // a restricted account's chosen bot
	Locked   bool   // a restricted account's other bot
}

// botPage is /ai-nlp-bots/{slug}: GET shows the bot (and the chat when logged
// in), POST sends one message (chat.go).
func (s *Server) botPage(w http.ResponseWriter, r *http.Request) {
	bot, ok := findBot(r.PathValue("slug"))
	if !ok {
		s.notFound(w, r)
		return
	}
	switch {
	case isGet(r):
		var sid int64 // ?sesi=: a past session to read, 0 for the current one
		if q := r.URL.Query().Get("sesi"); q != "" {
			var err error
			if sid, err = strconv.ParseInt(q, 10, 64); err != nil || sid <= 0 {
				s.notFound(w, r)
				return
			}
		}
		s.renderBot(w, r, http.StatusOK, bot, s.currentUser(r), "", "", sid)
	case r.Method == http.MethodPost:
		s.chatPost(w, r, bot)
	default:
		http.Error(w, tr(r, "Kaedah tidak dibenarkan", "Method not allowed"), http.StatusMethodNotAllowed)
	}
}

// renderBot shows the bot page. sid is a past session to show read-only (0, or
// the current session's id, for the current one); another user's or bot's
// session is a 404.
func (s *Server) renderBot(w http.ResponseWriter, r *http.Request, status int, bot Bot, u *User, errMsg, draft string, sid int64) {
	v := botView{Bot: bot, Audience: audienceOf(r, bot.Slug), Next: lp(r, r.URL.Path), Limit: freeDaily, Draft: draft}
	for i, b := range bots {
		if b.Slug == bot.Slug {
			v.No = i + 1
		}
	}
	if errMsg != "" {
		v.Error = formatBody(errMsg)
	}
	if u != nil {
		v.LoggedIn = true
		for _, r := range u.Name {
			v.Initial = strings.ToUpper(string(r))
			break
		}
		if !s.unlockedAll(u) {
			own, _ := findBot(u.FreeBot)
			v.Restricted, v.OwnName, v.OwnSlug = true, own.Name, own.Slug
		}
		for _, b := range bots {
			v.Bots = append(v.Bots, botRow{Bot: b, Audience: audienceOf(r, b.Slug), Current: b.Slug == bot.Slug, Own: v.Restricted && b.Slug == v.OwnSlug, Locked: v.Restricted && b.Slug != v.OwnSlug})
		}
		e := s.entitlementOf(u)
		v.Free, v.Monthly, v.Limit, v.PlanName = e.Limit >= 0, e.Monthly, e.Limit, e.Plan
		v.Remaining = s.remaining(u)
	}
	if u != nil && !s.canUseBot(u, bot.Slug) {
		v.Locked = true
	} else if u != nil {
		cur := s.currentSession(u, bot)
		v.Messages = s.pageHistory(u, bot, cur)
		v.NewHidden = len(v.Messages) == 0
		if sid != 0 && sid != cur {
			when, ok := s.sessionStart(langOf(r), u, bot, sid)
			if !ok {
				s.notFound(w, r)
				return
			}
			v.ReadOnly, v.ViewID, v.ViewWhen = true, sid, when
			v.Messages = s.pageHistory(u, bot, sid)
		}
		v.Sessions = s.pastSessions(langOf(r), u, bot, cur)
		if !v.ReadOnly {
			questions := 0
			for _, m := range v.Messages {
				if m.Role == "user" {
					questions++
				}
			}
			v.OverMemory = questions > historyTurns/2
		}
	}
	s.renderStatus(w, status, "bot", Page{Title: bot.Title(), Description: tr(r, bot.Desc, bot.DescEN), Nav: "bots", Crumb: bot.Title(), CrumbParent: "Ask!Jea", CrumbParentURL: "/ai-nlp-bots", CSS: []string{"chat"}, User: u, Data: v})
}
