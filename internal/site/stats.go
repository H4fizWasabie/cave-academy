package site

import (
	"crypto/rand"
	"crypto/sha256"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

// Cookieless visit counting. Every counted page view adds one to stat_views
// (day, path, referrer host). Visitors are estimated per KL day from a hash of
// a random salt, the day, the IP and the User-Agent. The salt lives only in
// memory and changes every day, so a stored count cannot be traced back to an
// IP or linked across days; the hashes themselves are never written anywhere.

// maxStatRows caps the stat_views rows (path x referrer) added per day.
const maxStatRows = 2000

// notPeople are the User-Agent fragments (lowercase) that are not people: crawlers,
// link previews, monitors and scripts.
var notPeople = []string{"bot", "crawl", "spider", "slurp", "preview", "fetch", "curl", "wget", "python",
	"go-http", "headless", "monitor", "lighthouse", "facebookexternalhit", "whatsapp"}

// visitorSets holds today's seen hashes per key ("all", "askjea", "pelan").
// The zero value is ready: the empty day triggers the first reset.
// ponytail: a restart mid-day forgets the sets, so that day's visitors count a little high.
type visitorSets struct {
	mu   sync.Mutex
	day  string
	salt [32]byte
	seen map[string]map[[32]byte]struct{}
}

// firstSeen reports, for each key, whether this visitor is new today.
func (v *visitorSets) firstSeen(day, ip, ua string, keys []string) (fresh []string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.day != day {
		v.day, v.seen = day, map[string]map[[32]byte]struct{}{}
		if _, err := rand.Read(v.salt[:]); err != nil {
			log.Printf("stats: salt: %v", err) // the salt stays as it was; still never stored
		}
	}
	h := sha256.Sum256([]byte(string(v.salt[:]) + "|" + day + "|" + ip + "|" + ua))
	for _, k := range keys {
		if v.seen[k] == nil {
			v.seen[k] = map[[32]byte]struct{}{}
		}
		if _, ok := v.seen[k][h]; !ok {
			v.seen[k][h] = struct{}{}
			fresh = append(fresh, k)
		}
	}
	return fresh
}

// countView records one finished request when it was a person reading a public
// page. r is the request as received, req the one the mux saw (language stripped).
func (s *Server) countView(r, req *http.Request, sw *statusWriter) {
	if r.Method != http.MethodGet || sw.status != http.StatusOK ||
		!strings.HasPrefix(sw.Header().Get("Content-Type"), "text/html") || isUnprefixed(req.URL.Path) {
		return
	}
	ua := r.UserAgent()
	low := strings.ToLower(ua)
	if ua == "" {
		return
	}
	for _, b := range notPeople {
		if strings.Contains(low, b) {
			return
		}
	}
	if u := s.currentUser(r); u != nil && u.IsAdmin {
		return
	}
	day := s.now().In(klZone).Format("2006-01-02")
	page := langPath(langOf(req), req.URL.Path)
	keys := []string{"all"}
	if strings.HasPrefix(req.URL.Path, "/ai-nlp-bots") {
		keys = append(keys, "askjea")
	}
	if req.URL.Path == "/pelan" {
		keys = append(keys, "pelan")
	}
	// New rows stop at maxStatRows a day: the Referer is the client's to invent, so junk hosts cannot grow the table without end.
	ref := refHost(r)
	if res, err := s.db.Exec(`UPDATE stat_views SET views = views + 1 WHERE day = ? AND path = ? AND ref = ?`, day, page, ref); err != nil {
		log.Printf("stats: view: %v", err)
	} else if n, _ := res.RowsAffected(); n == 0 {
		if _, err := s.db.Exec(`INSERT OR IGNORE INTO stat_views (day, path, ref, views)
			SELECT ?, ?, ?, 1 WHERE (SELECT COUNT(*) FROM stat_views WHERE day = ?) < ?`, day, page, ref, day, maxStatRows); err != nil {
			log.Printf("stats: view: %v", err)
		}
	}
	for _, k := range s.stats.firstSeen(day, clientIP(r), ua, keys) {
		if _, err := s.db.Exec(`INSERT INTO stat_visitors (day, key, n) VALUES (?, ?, 1)
			ON CONFLICT (day, key) DO UPDATE SET n = n + 1`, day, k); err != nil {
			log.Printf("stats: visitor: %v", err)
		}
	}
}

// refHost is the referring site: the Referer's host, lowercase, without "www.".
// "" when there is none, it is unreadable, or it is this site itself.
func refHost(r *http.Request) string {
	u, err := url.Parse(r.Referer())
	if err != nil {
		return ""
	}
	h := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	own := strings.TrimPrefix(strings.ToLower((&url.URL{Host: r.Host}).Hostname()), "www.")
	if h == own || h == "thecaveacademy.com" || len(h) > 100 {
		return ""
	}
	return h
}
