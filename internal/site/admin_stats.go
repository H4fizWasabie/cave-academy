package site

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

// /admin/statistik: visitor counts (stats.go) next to the Ask!Jea funnel from
// the accounts, chat and subscription tables.

type statCard struct{ Label, Num, Strong, Sub string }

type funnelStep struct {
	Label string
	N     int
	Width string // bar width as a percent of step 1, as text for <progress value>
	Pct   string // percent of the previous step, "" for step 1
	Drop  bool   // the step that loses the most
}

type dayBar struct {
	X, Y, H int
	Tip     string
}

type statRow struct {
	Name string
	N    int
}

// adminStatsView is Page.Data for admin_stats.html.
type adminStatsView struct {
	Days             int
	Cards            []statCard
	Funnel           []funnelStep
	Bars             []dayBar
	W                int // SVG width in bar slots
	First, Max, Last string
	Refs, Paths      []statRow
	Since            string // first day with visitor data, "" when none
}

// statDay is "8 Dis" for the KL day "2026-12-08".
func statDay(t time.Time) string { return fmt.Sprintf("%d %s", t.Day(), malayMonths[t.Month()-1]) }

func (s *Server) statInt(q string, args ...any) int {
	n := 0
	if err := s.db.QueryRow(q, args...).Scan(&n); err != nil {
		log.Printf("admin statistik: %v", err)
	}
	return n
}

// statRows runs a (name, n) query.
func (s *Server) statRows(q string, args ...any) (out []statRow) {
	rs, err := s.db.Query(q, args...)
	if err != nil {
		log.Printf("admin statistik: %v", err)
		return nil
	}
	defer rs.Close()
	for rs.Next() {
		var r statRow
		if rs.Scan(&r.Name, &r.N) == nil {
			out = append(out, r)
		}
	}
	return out
}

func (s *Server) adminStats(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	d := 7
	switch r.URL.Query().Get("d") {
	case "30":
		d = 30
	case "90":
		d = 90
	}
	today := s.now().In(klZone)
	first := today.AddDate(0, 0, -(d - 1)) // the period is the last d KL days including today
	prev := first.AddDate(0, 0, -d)
	ymd := func(t time.Time) string { return t.Format("2006-01-02") }
	f, l, pf, pl := ymd(first), ymd(today), ymd(prev), ymd(first.AddDate(0, 0, -1))
	// users.created_at and subscriptions.starts_at are UTC text: bound them by the KL day starts.
	from, to := dayStart(first), dayStart(today.AddDate(0, 0, 1))

	visitors := func(key, a, b string) int {
		return s.statInt(`SELECT COALESCE(SUM(n), 0) FROM stat_visitors WHERE key = ? AND day BETWEEN ? AND ?`, key, a, b)
	}
	vAll, vPrev := visitors("all", f, l), visitors("all", pf, pl)
	views := s.statInt(`SELECT COALESCE(SUM(views), 0) FROM stat_views WHERE day BETWEEN ? AND ?`, f, l)
	signups := s.statInt(`SELECT COUNT(*) FROM users WHERE is_admin = 0 AND created_at >= ? AND created_at < ?`, from, to)
	var paid, sen int
	if err := s.db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(p.price_sen), 0) FROM subscriptions x JOIN plans p ON p.id = x.plan_id
		WHERE x.starts_at >= ? AND x.starts_at < ?`, from, to).Scan(&paid, &sen); err != nil {
		log.Printf("admin statistik: %v", err)
	}
	asked := s.statInt(`SELECT COUNT(*) FROM (SELECT c.user_id, MIN(c.created_at) AS f FROM chat_messages c JOIN users u ON u.id = c.user_id
		WHERE c.role = 'user' AND u.is_admin = 0 GROUP BY c.user_id) WHERE f >= ? AND f < ?`, from, to)
	limit := s.statInt(`SELECT COUNT(DISTINCT user_id) FROM (SELECT c.user_id, date(c.created_at, '+8 hours') AS d FROM chat_messages c
		JOIN users u ON u.id = c.user_id WHERE c.role = 'user' AND u.is_admin = 0 AND u.plan = 'free' AND c.created_at >= ? AND c.created_at < ?
		AND NOT EXISTS (SELECT 1 FROM subscriptions x WHERE x.user_id = c.user_id AND c.created_at >= x.starts_at AND c.created_at < x.ends_at)
		GROUP BY c.user_id, d HAVING COUNT(*) >= ?)`, from, to, freeDaily)

	v := adminStatsView{Days: d}
	sub := "Tiada data tempoh sebelumnya"
	strong := ""
	if vPrev > 0 {
		strong = fmt.Sprintf("%+.0f%%", float64(vAll-vPrev)*100/float64(vPrev))
		sub = fmt.Sprintf("berbanding %d hari sebelumnya", d)
	}
	per := func(n int, of int, unit string) string {
		if of == 0 {
			return "-"
		}
		return fmt.Sprintf("%.1f%s", float64(n)/float64(of), unit)
	}
	v.Cards = []statCard{
		{"Pelawat", thousands(vAll), strong, sub},
		{"Paparan halaman", thousands(views), "", per(views, vAll, " halaman setiap pelawat")},
		{"Akaun baharu", thousands(signups), "", per(signups*100, vAll, "% daripada pelawat")},
		{"Bayaran Ask!Jea Pro", thousands(paid), "", formatRM(sen)},
	}

	steps := []funnelStep{
		{Label: "Pelawat laman", N: vAll},
		{Label: "Buka halaman Ask!Jea", N: visitors("askjea", f, l)},
		{Label: "Daftar akaun", N: signups},
		{Label: "Tanya soalan pertama", N: asked},
		{Label: "Guna semua soalan percuma", N: limit},
		{Label: "Buka halaman Pelan", N: visitors("pelan", f, l)},
		{Label: "Bayar", N: paid},
	}
	worst := -1.0
	drop := -1
	for i := range steps {
		st := &steps[i]
		st.Width = "0"
		if vAll > 0 {
			st.Width = fmt.Sprintf("%.1f", float64(st.N)*100/float64(vAll))
		}
		if i == 0 || steps[i-1].N == 0 {
			continue
		}
		p := float64(st.N) * 100 / float64(steps[i-1].N)
		st.Pct = fmt.Sprintf("%.0f%%", p)
		if worst < 0 || p < worst {
			worst, drop = p, i
		}
	}
	if drop > 0 {
		steps[drop].Drop = true
	}
	v.Funnel = steps

	// Visitors per day, one bar per KL day; zero days have no row.
	perDay := map[string]int{}
	for _, r := range s.statRows(`SELECT day, n FROM stat_visitors WHERE key = 'all' AND day BETWEEN ? AND ?`, f, l) {
		perDay[r.Name] = r.N
	}
	peak, maxAt := 0, first
	for i := 0; i < d; i++ {
		if n := perDay[ymd(first.AddDate(0, 0, i))]; n > peak {
			peak, maxAt = n, first.AddDate(0, 0, i)
		}
	}
	for i := 0; i < d; i++ {
		t := first.AddDate(0, 0, i)
		n := perDay[ymd(t)]
		h := 0
		if peak > 0 {
			h = n * 100 / peak
		}
		if n > 0 && h < 1 {
			h = 1
		}
		v.Bars = append(v.Bars, dayBar{X: i * 10, Y: 100 - h, H: h, Tip: fmt.Sprintf("%s: %d", statDay(t), n)})
	}
	v.W = d * 10
	v.First, v.Last = statDay(first), statDay(today)
	if peak > 0 {
		v.Max = fmt.Sprintf("%s: %s", statDay(maxAt), thousands(peak))
	}

	v.Refs = s.statRows(`SELECT ref, SUM(views) AS n FROM stat_views WHERE day BETWEEN ? AND ? GROUP BY ref ORDER BY n DESC, ref LIMIT 8`, f, l)
	for i := range v.Refs {
		if v.Refs[i].Name == "" {
			v.Refs[i].Name = "Terus / WhatsApp"
		}
	}
	v.Paths = s.statRows(`SELECT path, SUM(views) AS n FROM stat_views WHERE day BETWEEN ? AND ? GROUP BY path ORDER BY n DESC, path LIMIT 10`, f, l)
	var since *string
	if err := s.db.QueryRow(`SELECT MIN(day) FROM stat_visitors`).Scan(&since); err == nil && since != nil {
		if t, err := time.ParseInLocation("2006-01-02", *since, klZone); err == nil {
			v.Since = statDay(t) + " " + fmt.Sprint(t.Year())
		}
	}
	s.render(w, "admin_stats", Page{Title: "Admin: Statistik", CSS: []string{"admin", "admin_stats"}, User: u, Data: v})
}
