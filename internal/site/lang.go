package site

import (
	"context"
	"html/template"
	"net/http"
	"strings"
)

// Languages: Malay is the master and lives at the plain paths; English is the
// same route table under /en. ServeHTTP strips the prefix and puts the
// language in the request context (withLang), so every handler is shared.
// Templates use L and P, Go code uses tr and lp (all below).

type langKey struct{}

// unprefixed are the routes that exist only without /en: assets, machine
// endpoints, the payment webhook and the Malay-only back office.
var unprefixed = []string{"/static/", "/healthz", "/robots.txt", "/sitemap.xml", "/favicon.ico", "/bcl/", "/admin"}

func isUnprefixed(path string) bool {
	for _, p := range unprefixed {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

// withLang returns r for the mux. For /en and /en/... it is a copy with the
// prefix stripped and the language set; served is false when the stripped path
// is one that only exists unprefixed (the copy then keeps its full path, so
// the caller can answer 404).
func withLang(r *http.Request) (req *http.Request, served bool) {
	p, ok := strings.CutPrefix(r.URL.Path, "/en")
	if !ok || (p != "" && p[0] != '/') {
		return r, true
	}
	if p == "" {
		p = "/"
	}
	req = r.Clone(context.WithValue(r.Context(), langKey{}, "en"))
	if isUnprefixed(p) {
		return req, false
	}
	req.URL.Path, req.URL.RawPath = p, ""
	return req, true
}

// langOf is "en" for a request that came in under /en, else "ms".
func langOf(r *http.Request) string {
	if l, _ := r.Context().Value(langKey{}).(string); l == "en" {
		return "en"
	}
	return "ms"
}

// tr picks the Malay or English text for the request, for messages written in Go.
func tr(r *http.Request, ms, en string) string {
	if langOf(r) == "en" {
		return en
	}
	return ms
}

// langPath is the public address of the (Malay) route path p in lang:
// unchanged for Malay, under /en for English. p may carry a query or fragment.
func langPath(lang, p string) string {
	if lang != "en" {
		return p
	}
	if p == "/" {
		return "/en"
	}
	return "/en" + p
}

// lp keeps a redirect or link in the request's language.
func lp(r *http.Request, p string) string { return langPath(langOf(r), p) }

// stripEN removes a leading /en from a local path ("/en/ai-nlp-bots/hr" -> "/ai-nlp-bots/hr").
func stripEN(p string) string {
	if p == "/en" {
		return "/"
	}
	if rest, ok := strings.CutPrefix(p, "/en/"); ok {
		return "/" + rest
	}
	return p
}

// templateFuncs: {{L .Lang "Hubungi Kami" "Contact Us"}} and {{P .Lang "/tentang-kami"}}.
var templateFuncs = template.FuncMap{
	"L": func(lang, ms, en string) string {
		if lang == "en" {
			return en
		}
		return ms
	},
	"P":  langPath,
	"WA": waAskJea,
}

// waAskJea is the WhatsApp chat link with a ready-made first message in lang.
func waAskJea(lang string) string {
	if lang == "en" {
		return waLink("Could I find out more about Ask!Jea?")
	}
	return waLink("Boleh saya tahu tentang Ask!Jea ini?")
}
