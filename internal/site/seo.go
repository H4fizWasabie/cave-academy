package site

import (
	"fmt"
	"log"
	"net/http"
	"strings"
)

const (
	defaultBaseURL       = "https://thecaveacademy.com"
	defaultDescription   = "The Cave Academy: pembangunan kompetensi berasaskan AI, NLP dan pengalaman praktikal untuk individu, pasukan dan organisasi."
	defaultDescriptionEN = "The Cave Academy: competency development built on AI, NLP and practical experience for individuals, teams and organisations."
)

// seoMeta is what the layout needs for the canonical link and the Open Graph
// and Twitter tags. render fills it in; handlers only set Page.Description.
type seoMeta struct {
	Canonical   string
	Image       string
	Description string
	Locale      string // og:locale
	AltMS       string // absolute URLs of this page in each language, for hreflang; "" when the page has no pair
	AltEN       string
	HrefMS      string // the same, as paths with the query string, for the header's language switch
	HrefEN      string
}

// baseURL is the public origin without a trailing slash.
func (s *Server) baseURL() string {
	if b := strings.TrimRight(s.config.BaseURL, "/"); b != "" {
		return b
	}
	return defaultBaseURL
}

func (s *Server) fillSEO(p *Page, r *http.Request, status int) {
	p.SEO.Description = p.Description
	if p.SEO.Description == "" {
		p.SEO.Description = defaultDescription
		if p.Lang == "en" {
			p.SEO.Description = defaultDescriptionEN
		}
	}
	p.SEO.Image = s.baseURL() + "/static/img/og-image.jpg"
	p.SEO.Locale = map[string]string{"ms": "ms_MY", "en": "en_MY"}[p.Lang]
	path := r.URL.Path // the route path: /en is already stripped
	if status == http.StatusOK {
		p.SEO.Canonical = s.baseURL() + langPath(p.Lang, path)
	}
	switch {
	case isUnprefixed(path): // the back office is Malay only
	case status == http.StatusNotFound: // no pair: the switch goes to the home page
		p.SEO.HrefMS, p.SEO.HrefEN = "/", "/en"
	default:
		q := ""
		if r.URL.RawQuery != "" {
			q = "?" + r.URL.RawQuery
		}
		p.SEO.HrefMS, p.SEO.HrefEN = path+q, langPath("en", path)+q
		if status == http.StatusOK {
			p.SEO.AltMS, p.SEO.AltEN = s.baseURL()+path, s.baseURL()+langPath("en", path)
		}
	}
}

// sitemapPaths are the public, indexable pages. Account, admin and form
// result pages are left out.
var sitemapPaths = []string{
	"/", "/corporate-training", "/ai-nlp-bots", "/ai-nlp-bots/educators", "/ai-nlp-bots/sales-marketing",
	"/ai-nlp-bots/hr", "/ai-nlp-bots/stres", "/produk-digital", "/tentang-kami", "/hubungi-kami", "/trainer-panel",
	"/dasar-privasi", "/terma", "/pelan", "/trainer",
}

func (s *Server) robots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "User-agent: *\nAllow: /\nDisallow: /admin\nDisallow: /log-keluar\nDisallow: /healthz\n\nSitemap: %s/sitemap.xml\n", s.baseURL())
}

func (s *Server) sitemap(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	fmt.Fprint(w, `<?xml version="1.0" encoding="UTF-8"?>`+"\n"+`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">`+"\n")
	paths := sitemapPaths
	if rows, err := s.db.Query(`SELECT slug FROM trainer_profiles WHERE published = 1 AND status = ? ORDER BY slug`, statusCaveTrainer); err != nil {
		log.Printf("sitemap: %v", err)
	} else {
		defer rows.Close()
		for rows.Next() {
			var slug string
			if rows.Scan(&slug) == nil {
				paths = append(paths[:len(paths):len(paths)], "/trainer/"+slug)
			}
		}
	}
	for _, p := range paths {
		ms, en := s.baseURL()+p, s.baseURL()+langPath("en", p)
		for _, loc := range []string{ms, en} {
			fmt.Fprintf(w, "  <url><loc>%s</loc>"+
				`<xhtml:link rel="alternate" hreflang="ms" href="%s"/><xhtml:link rel="alternate" hreflang="en" href="%s"/>`+
				`<xhtml:link rel="alternate" hreflang="x-default" href="%s"/></url>`+"\n", loc, ms, en, ms)
		}
	}
	fmt.Fprint(w, "</urlset>\n")
}
