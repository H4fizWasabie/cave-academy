// Package site is the whole Cave Academy web app: routes, templates, DB, mail.
//
// Layout of the package: shared plumbing lives here (server.go, config.go,
// db.go, mail.go); each page owns one handler file (home.go, corporate.go,
// produk.go, tentang.go, hubungi.go, trainer.go, auth.go), one
// template in templates/<name>.html and one stylesheet static/css/<page>.css.
package site

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/hex"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"path"
	"strings"
	"time"

	_ "time/tzdata" // Asia/Kuala_Lumpur must load on minimal servers too
)

// dbTime is the layout of the UTC timestamps in the database.
const dbTime = "2006-01-02 15:04:05"

var klZone = func() *time.Location {
	if l, err := time.LoadLocation("Asia/Kuala_Lumpur"); err == nil {
		return l
	}
	return time.FixedZone("MYT", 8*3600) // no DST in Malaysia
}()

// dayStart is 00:00 KL on the day t falls in (KL time), as a UTC dbTime string.
func dayStart(t time.Time) string {
	k := t.In(klZone)
	return time.Date(k.Year(), k.Month(), k.Day(), 0, 0, 0, 0, klZone).UTC().Format(dbTime)
}

func (s *Server) now() time.Time {
	if s.clock != nil {
		return s.clock()
	}
	return time.Now()
}

//go:embed templates static
var assets embed.FS

// Server holds the shared dependencies every page handler uses.
type Server struct {
	db        *sql.DB
	config    Config
	mailer    *Mailer
	templates map[string]*template.Template
	mux       *http.ServeMux
	clock     func() time.Time // tests replace it; nil = time.Now
	limits    *rateLimits      // ratelimit.go: login and signup throttling
	abuse     *abuseLimits     // middleware.go: form spam guards
	stats     visitorSets      // stats.go: today's visitor hashes
}

// Page is the data every template receives as ".". Handlers fill it in;
// page-specific values go in Data.
type Page struct {
	Title                       string   // <title> and page heading; "" gives the plain site title
	Nav                         string   // active nav item: home, program, produk, tentang, hubungi, folder ("" for none)
	CSS                         []string // extra stylesheets, e.g. "home" loads /static/css/home.css
	Description                 string   // <meta name="description">; "" gives the site default (seo.go)
	Crumb                       string   // breadcrumb label for {{template "breadcrumb" .}}; "" on the home page
	CrumbParent, CrumbParentURL string   // optional middle crumb, linked, before Crumb
	User                        *User    // logged-in user or nil; render fills it in, handlers leave it alone
	SEO                         seoMeta  // canonical URL and share image; render fills it in (seo.go)
	IntroVideo                  string   // Config.IntroVideoURL; render fills it in, templates hide the video button when ""
	Data                        any
	TS                          int64  // render time in unix seconds; render fills it in, forms post it back as "ts" (isBot)
	HasTrainers                 bool   // at least one live Cave Trainer; render fills it in, the nav hides /trainer when false
	Lang                        string // "ms" or "en", from the request (lang.go); render fills it in
	EN                          bool   // Lang == "en", for {{if .EN}}...{{else}}...{{end}}
}

// New opens the database, loads the templates and registers every route.
func New(cfg Config) (*Server, error) {
	db, err := OpenDB(cfg.DBPath)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	s := &Server{
		db:     db,
		config: cfg,
		mailer: &Mailer{APIKey: cfg.BrevoKey, From: cfg.MailFrom, ReplyTo: cfg.AdminEmail},
		mux:    http.NewServeMux(),
		limits: newRateLimits(),
		abuse:  newAbuseLimits(),
	}
	s.abuse.useClock(s.now) // s.now follows s.clock, so tests control it
	if s.templates, err = loadTemplates(); err != nil {
		db.Close()
		return nil, fmt.Errorf("templates: %w", err)
	}
	s.routes()
	return s, nil
}

func (s *Server) Close() error { return s.db.Close() }

// routes registers every v1 route. Patterns without a method accept GET and
// POST so a page's owner can handle its form in the same handler.
func (s *Server) routes() {
	staticFS, _ := fs.Sub(assets, "static")
	files := http.StripPrefix("/static/", http.FileServerFS(staticFS))
	etags := staticETags(staticFS)
	// Each file gets a content-hash ETag and a short cache: pages reuse it for
	// ten minutes, then revalidate cheaply (304). A deploy shows within ten minutes.
	// ponytail: hashed URLs with a long max-age if repeat-visit traffic grows.
	static := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if tag, ok := etags[strings.TrimPrefix(r.URL.Path, "/static/")]; ok {
			w.Header().Set("ETag", tag)
			if w.Header().Get("Cache-Control") == "" {
				w.Header().Set("Cache-Control", "public, max-age=600")
			}
		}
		files.ServeHTTP(w, r)
	})
	s.mux.Handle("GET /static/", static)
	// Fonts: the stdlib has no woff2 type on every OS, and they change about never.
	s.mux.HandleFunc("GET /static/fonts/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".woff2") {
			w.Header().Set("Content-Type", "font/woff2")
			w.Header().Set("Cache-Control", "public, max-age=2592000")
		}
		static.ServeHTTP(w, r)
	})

	// Home.
	s.mux.HandleFunc("GET /{$}", s.home)

	// Corporate Training & RFQ.
	s.mux.HandleFunc("/corporate-training", s.corporate)

	// Ask!Jea moved to askjea.com (askjea.go).
	askJea := movedToAskJea("/")
	s.mux.Handle("/ai-nlp-bots", askJea)
	s.mux.Handle("/ai-nlp-bots/{anything...}", askJea)
	s.mux.Handle("/pelan", movedToAskJea("/pelan"))

	// Produk Digital.
	s.mux.HandleFunc("/produk-digital", s.produk)

	// Tentang Kami.
	s.mux.HandleFunc("/tentang-kami", s.tentang)

	// Hubungi Kami.
	s.mux.HandleFunc("/hubungi-kami", s.hubungi)

	// Trainer Panel signup.
	s.mux.HandleFunc("/trainer-panel", s.trainerPanel)

	// Accounts.
	s.mux.HandleFunc("/daftar", s.daftar)
	s.mux.HandleFunc("/log-masuk", s.logMasuk)
	s.mux.HandleFunc("/log-keluar", s.logKeluar)

	// Admin back office (admin.go): admins only, anyone else gets a 404.
	s.mux.HandleFunc("/admin", s.adminOverview)
	s.mux.HandleFunc("/admin/{page}", s.adminPage)

	// Hardening (middleware.go): health check and the styled 404 for every unknown path.
	s.mux.HandleFunc("GET /healthz", s.healthz)
	s.mux.HandleFunc("/", s.notFound)
	s.mux.Handle("GET /favicon.ico", http.RedirectHandler("/static/img/favicon.png", http.StatusMovedPermanently))
	s.mux.Handle("GET /admin/{$}", http.RedirectHandler("/admin", http.StatusMovedPermanently))

	// Legal pages and SEO (legal.go, seo.go).
	s.mux.HandleFunc("GET /dasar-privasi", s.privasi)
	s.mux.HandleFunc("GET /terma", s.terma)
	s.mux.HandleFunc("GET /robots.txt", s.robots)
	s.mux.HandleFunc("GET /sitemap.xml", s.sitemap)

	// Password reset by email (reset.go).
	s.mux.HandleFunc("/lupa-kata-laluan", s.lupaKataLaluan)
	s.mux.HandleFunc("/reset-kata-laluan", s.resetKataLaluan)

	// Paid tiers (plans.go, admin_plans.go, bcl.go).
	s.mux.HandleFunc("/admin/pelan", s.adminPelan)
	s.mux.HandleFunc("POST /bcl/webhook/{key}", s.bclWebhook)

	// Digital My Folder (folder.go): the logged-in user's own folder.
	s.mux.HandleFunc("GET /folder-saya", s.folder)
	s.mux.HandleFunc("GET /folder-saya/{section}", s.folder)

	// Trainer profiles (trainers.go, trainer_pdf.go, admin_trainers.go).
	s.mux.HandleFunc("GET /trainer", s.trainerList)
	s.mux.HandleFunc("GET /trainer/profil", s.trainerEdit)
	s.mux.HandleFunc("POST /trainer/profil", s.trainerEdit)
	s.mux.HandleFunc("GET /trainer/{slug}", s.trainerShow)
	s.mux.HandleFunc("GET /trainer/{slug}/pdf", s.trainerPDF)
	s.mux.HandleFunc("/admin/trainer-profil", s.adminTrainerProfiles)

	// Visit statistics (stats.go, admin_stats.go); more specific than /admin/{page}.
	s.mux.HandleFunc("GET /admin/statistik", s.adminStats)
}

// loadTemplates parses layout.html + partials.html together with each page
// template, one set per page, so pages can all define "content" without
// clashing. The map key is the page file name without ".html".
func loadTemplates() (map[string]*template.Template, error) {
	files, err := fs.Glob(assets, "templates/*.html")
	if err != nil {
		return nil, err
	}
	out := map[string]*template.Template{}
	for _, f := range files {
		name := path.Base(f)
		if name == "layout.html" || name == "partials.html" {
			continue
		}
		t, err := template.New(name).Funcs(templateFuncs).ParseFS(assets, "templates/layout.html", "templates/partials.html", f)
		if err != nil {
			return nil, err
		}
		out[name[:len(name)-len(".html")]] = t
	}
	return out, nil
}

// render executes templates/<name>.html inside the layout with status 200.
func (s *Server) render(w http.ResponseWriter, name string, p Page) {
	s.renderStatus(w, http.StatusOK, name, p)
}

func (s *Server) renderStatus(w http.ResponseWriter, status int, name string, p Page) {
	t, ok := s.templates[name]
	if !ok {
		log.Printf("render: no template %q", name)
		http.Error(w, "Ralat dalaman", http.StatusInternalServerError)
		return
	}
	p.IntroVideo = s.config.IntroVideoURL
	p.TS = s.now().Unix()
	s.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM trainer_profiles WHERE published = 1 AND status = 'cave_trainer')`).Scan(&p.HasTrainers)
	if rw, ok := w.(*reqWriter); ok && p.User == nil {
		p.User = s.currentUser(rw.r)
	}
	p.Lang = "ms"
	if rw, ok := w.(*reqWriter); ok {
		p.Lang = langOf(rw.r)
		p.EN = p.Lang == "en"
		s.fillSEO(&p, rw.r, status)
	}
	var buf bytes.Buffer // buffer so a template error cannot leave half a page
	if err := t.ExecuteTemplate(&buf, "layout", p); err != nil {
		log.Printf("render %s: %v", name, err)
		http.Error(w, "Ralat dalaman", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}

// staticETags maps each embedded static file (path relative to static/) to a
// quoted ETag made from its content.
func staticETags(fsys fs.FS) map[string]string {
	tags := map[string]string{}
	fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(b)
		tags[p] = `"` + hex.EncodeToString(sum[:8]) + `"`
		return nil
	})
	return tags
}
