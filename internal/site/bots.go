package site

import (
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

// Bot is one of the NLP chatbots. Slug is the URL segment, Name the
// short name ("Educators & Parents"); the full title is "Ask!Jea " + Name. Desc, Icon
// (symbol id in partials.html) and CTA are the landing page copy (the Pentas
// pages draw rooms, so Icon and CTA are currently unused by the templates).
// Examples are the three starter questions on the bot's page. Notice, when set,
// is a short statement shown on the bot's page (logged out and in). The bot's system
// prompt is server-side only (chat_prompts.go).
type Bot struct {
	Slug     string
	Name     string
	Desc     string
	DescEN   string // English Desc (the home cards; the rest of the bot copy follows in the accounts part of #127)
	Icon     string
	CTA      string
	Examples []string
	Notice   string
	NoticeEN string
	Short    string // two letters on the bot's avatar
	Hue      string // colour class (chat.css) of the avatar and the pills
}

var bots = []Bot{
	{Slug: "educators", Name: "Educators & Parents",
		Desc:   "Membantu pendidik dan ibu bapa memahami tingkah laku, meningkatkan komunikasi dan membimbing perkembangan anak.",
		DescEN: "Helps educators and parents understand behaviour, communicate better and guide a child's development.",
		Icon:   "i-mortarboard", CTA: "Terokai Educators & Parents Bot", Short: "EP", Hue: "c-blue",
		Examples: []string{
			"Macam mana nak pastikan murid fokus dalam kelas?",
			"Anak saya cepat marah bila disuruh buat kerja sekolah. Bagaimana nak bercakap dengannya?",
			"Saya rasa letih dan hilang semangat mengajar. Apa saya boleh buat?",
		}},
	{Slug: "sales-marketing", Name: "Sales & Marketing",
		Desc:   "Memahami psikologi pelanggan, memperkukuh strategi pemasaran dan meningkatkan keberkesanan jualan.",
		DescEN: "Understand customer psychology, strengthen your marketing strategy and sell more effectively.",
		Icon:   "i-target", CTA: "Terokai Sales & Marketing Bot", Short: "SM", Hue: "c-green",
		Examples: []string{
			"Macam mana nak bina rapport dengan pelanggan baharu dalam 5 minit pertama?",
			"Pelanggan kata harga mahal. Bagaimana nak jawab?",
			"Bagaimana nak tutup jualan tanpa nampak terlalu mendesak?",
		}},
	{Slug: "hr", Name: "Management",
		Desc:   "Membantu pemimpin mengurus pasukan, menangani konflik dan membuat keputusan strategik dengan lebih yakin.",
		DescEN: "Helps leaders manage their teams, handle conflict and make strategic decisions with more confidence.",
		Icon:   "i-users", CTA: "Terokai Management Bot", Short: "MG", Hue: "c-violet",
		Examples: []string{
			"Dua orang pekerja saya selalu berkonflik. Bagaimana nak tangani?",
			"Macam mana nak beri maklum balas prestasi yang sukar tanpa mematahkan semangat?",
			"Apa cara untuk membina semangat berpasukan dalam pasukan baharu?",
		}},
	{Slug: "stres", Name: "Self-Development",
		Desc:   "Membantu anda memahami diri, mengurus emosi, membina keyakinan dan mengembangkan potensi diri.",
		DescEN: "Helps you understand yourself, manage your emotions, build confidence and grow your potential.",
		Icon:   "i-shield", CTA: "Terokai Self-Development Bot", Short: "SD", Hue: "c-pink",
		Notice:   "Bot ini bukan ahli terapi, kaunselor atau perkhidmatan perubatan. Jika anda dalam krisis, hubungi 999 atau Befrienders KL 03-7627 2929 (24 jam).",
		NoticeEN: "This bot is not a therapist, counsellor or medical service. If you are in crisis, call 999 or Befrienders KL on 03-7627 2929 (24 hours).",
		Examples: []string{
			"Saya rasa tertekan dengan beban kerja yang tak habis-habis. Apa saya boleh buat?",
			"Saya kurang yakin bila perlu bercakap di depan orang ramai. Bagaimana nak membina keyakinan?",
			"Saya ada beberapa matlamat tetapi tak tahu nak mula dari mana. Bagaimana nak kenal pasti potensi saya?",
		}},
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
		rooms[i] = homeRoom{Bot: b, No: i + 1, Audience: botAudience[b.Slug]}
	}
	data := map[string]any{"Rooms": rooms, "WA": waLink("Salam, saya ingin tahu tentang pelan Ask!Jea The Cave Academy.")}
	if u := s.currentUser(r); u != nil {
		e := s.entitlementOf(u)
		data["Free"], data["Monthly"], data["Limit"], data["Remaining"], data["PlanNote"] = e.Limit >= 0, e.Monthly, e.Limit, s.remaining(u), e.note()
		if !s.unlockedAll(u) { // free account with a chosen bot: the others are locked
			data["Own"] = u.FreeBot
		}
	}
	s.render(w, "bots", Page{Title: "Ask!Jea", Description: "Rakan AI berasaskan NLP untuk pendidik dan ibu bapa, pasukan jualan, pemimpin dan pembangunan diri. Daftar percuma, pilih satu bot dan tanya 5 soalan sehari.", Nav: "bots", Crumb: "Ask!Jea", CSS: []string{"bots"}, Data: data})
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
	PlanNote  string        // "Pelan Pro hingga 12/12/2026" while a subscription runs, else ""

	Sessions   []sesiRow // "Sesi lepas": the latest past sessions with this bot
	ReadOnly   bool      // Messages are a past session's: no form, no chips
	ViewID     int64     // the past session being read
	ViewWhen   string    // when it began
	NewHidden  bool      // the current session is empty, so "Sesi baharu" waits for its first reply
	OverMemory bool      // the session has more questions than the bot remembers

	Locked     bool   // a free account's other bot: a subscription block instead of the chat
	Restricted bool   // a free account tied to one bot: locked bots in the sidebar and the subscription popup
	OwnName    string // the free account's own bot, for the Locked block
	OwnSlug    string

	Bots    []botRow // the sidebar's bot list (logged in)
	Initial string   // first letter of the user's name, for the sidebar avatar
}

// botRow is one bot in the chat sidebar.
type botRow struct {
	Bot     Bot
	Current bool // the page's bot
	Own     bool // a restricted account's chosen bot
	Locked  bool // a restricted account's other bot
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
		http.Error(w, "Kaedah tidak dibenarkan", http.StatusMethodNotAllowed)
	}
}

// renderBot shows the bot page. sid is a past session to show read-only (0, or
// the current session's id, for the current one); another user's or bot's
// session is a 404.
func (s *Server) renderBot(w http.ResponseWriter, r *http.Request, status int, bot Bot, u *User, errMsg, draft string, sid int64) {
	v := botView{Bot: bot, Audience: botAudience[bot.Slug], Next: lp(r, r.URL.Path), Limit: freeDaily, Draft: draft}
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
			v.Bots = append(v.Bots, botRow{Bot: b, Current: b.Slug == bot.Slug, Own: v.Restricted && b.Slug == v.OwnSlug, Locked: v.Restricted && b.Slug != v.OwnSlug})
		}
		e := s.entitlementOf(u)
		v.Free, v.Monthly, v.Limit, v.PlanNote = e.Limit >= 0, e.Monthly, e.Limit, e.note()
		v.Remaining = s.remaining(u)
	}
	if u != nil && !s.canUseBot(u, bot.Slug) {
		v.Locked = true
	} else if u != nil {
		cur := s.currentSession(u, bot)
		v.Messages = s.pageHistory(u, bot, cur)
		v.NewHidden = len(v.Messages) == 0
		if sid != 0 && sid != cur {
			when, ok := s.sessionStart(u, bot, sid)
			if !ok {
				s.notFound(w, r)
				return
			}
			v.ReadOnly, v.ViewID, v.ViewWhen = true, sid, when
			v.Messages = s.pageHistory(u, bot, sid)
		}
		v.Sessions = s.pastSessions(u, bot, cur)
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
	s.renderStatus(w, status, "bot", Page{Title: "Ask!Jea " + bot.Name, Description: bot.Desc, Nav: "bots", Crumb: bot.Name, CrumbParent: "Ask!Jea", CrumbParentURL: "/ai-nlp-bots", CSS: []string{"chat"}, User: u, Data: v})
}
