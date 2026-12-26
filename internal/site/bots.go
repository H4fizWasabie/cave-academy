package site

import "net/http"

// Ask!Jea and its PICO bots moved to their own site. What is left here is the
// short list the home page and the signup form still draw, and the redirects
// for the old addresses.

// Bot is one of the PICO bots. Slug is its id (and the value signup stores in
// users.free_bot), Name the short name ("Educators & Parents", English in both
// languages); the full title is Title() ("PICO for " + Name). Desc is the home
// page copy. Notice, when set, is a short statement shown with it. The *EN
// fields are the English site's copy.
type Bot struct {
	Slug     string
	Name     string
	Desc     string
	DescEN   string
	Notice   string
	NoticeEN string
}

// Title is the bot's full name, the same on the BM and EN sites.
func (b Bot) Title() string { return "PICO for " + b.Name }

var bots = []Bot{
	{Slug: "educators", Name: "Educators & Parents",
		Desc:   "Membantu pendidik dan ibu bapa memahami tingkah laku anak, berkomunikasi dengan lebih baik dan membimbing perkembangan mereka.",
		DescEN: "Helps educators and parents understand behaviour, communicate better and guide a child's development."},
	{Slug: "sales-marketing", Name: "Sales & Marketing",
		Desc:   "Membantu anda memahami psikologi pelanggan, memperkukuh strategi pemasaran dan menjual dengan lebih berkesan.",
		DescEN: "Understand customer psychology, strengthen your marketing strategy and sell more effectively."},
	{Slug: "hr", Name: "Management",
		Desc:   "Membantu pemimpin mengurus pasukan, menangani konflik dan membuat keputusan strategik dengan lebih yakin.",
		DescEN: "Helps leaders manage their teams, handle conflict and make strategic decisions with more confidence."},
	{Slug: "stres", Name: "Self-Development",
		Desc:     "Membantu anda memahami diri, mengurus emosi, membina keyakinan dan mengembangkan potensi diri.",
		DescEN:   "Helps you understand yourself, manage your emotions, build confidence and grow your potential.",
		Notice:   "Bot ini bukan ahli terapi, kaunselor atau perkhidmatan perubatan. Jika anda dalam krisis, hubungi 999 atau Befrienders KL 03-7627 2929 (24 jam).",
		NoticeEN: "This bot is not a therapist, counsellor or medical service. If you are in crisis, call 999 or Befrienders KL on 03-7627 2929 (24 hours)."},
}

func findBot(slug string) (Bot, bool) {
	for _, b := range bots {
		if b.Slug == slug {
			return b, true
		}
	}
	return Bot{}, false
}

// askJeaOrigin is where Ask!Jea moved.
const askJeaOrigin = "https://askjea.com"

// movedToAskJea redirects to path on the new site, in the request's language
// (it uses the same /en prefix). The query string is dropped. 302, not 301:
// browsers must not remember it, so that a rollback works.
func movedToAskJea(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, askJeaOrigin+lp(r, path), http.StatusFound)
	}
}
