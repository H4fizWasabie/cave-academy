package site

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"
)

// /admin/statistik: visitor counts (stats.go), new accounts and payments.

type statCard struct{ Label, Num, Strong, Sub string }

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
	Bars             []dayBar
	W                int // SVG width in bar slots
	First, Max, Last string
	Refs, Paths      []statRow
	Since            string // first day with visitor data, "" when none
}

var malayMonths = [...]string{"Jan", "Feb", "Mac", "Apr", "Mei", "Jun", "Jul", "Ogo", "Sep", "Okt", "Nov", "Dis"}

// statDay is "8 Dis" for the KL day "2026-12-08".
func statDay(t time.Time) string { return fmt.Sprintf("%d %s", t.Day(), malayMonths[t.Month()-1]) }

// thousands writes n with comma separators ("1,000").
func thousands(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0 && s[i-1] != '-'; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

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

	visitors := func(a, b string) int {
		return s.statInt(`SELECT COALESCE(SUM(n), 0) FROM stat_visitors WHERE key = 'all' AND day BETWEEN ? AND ?`, a, b)
	}
	vAll, vPrev := visitors(f, l), visitors(pf, pl)
	views := s.statInt(`SELECT COALESCE(SUM(views), 0) FROM stat_views WHERE day BETWEEN ? AND ?`, f, l)
	signups := s.statInt(`SELECT COUNT(*) FROM users WHERE is_admin = 0 AND created_at >= ? AND created_at < ?`, from, to)
	var paid, sen int
	if err := s.db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(p.price_sen), 0) FROM subscriptions x JOIN plans p ON p.id = x.plan_id
		WHERE x.starts_at >= ? AND x.starts_at < ?`, from, to).Scan(&paid, &sen); err != nil {
		log.Printf("admin statistik: %v", err)
	}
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
