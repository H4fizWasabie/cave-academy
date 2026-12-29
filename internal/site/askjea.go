package site

import "net/http"

// Ask!Jea and its PICO bots moved to their own site. What is left here is the
// redirects for the old addresses.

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
