package site

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// newTestServer builds a Server on a temp SQLite file. Reuse it in page tests.
func newTestServer(t *testing.T) *Server {
	t.Helper()
	s, err := New(Config{DBPath: filepath.Join(t.TempDir(), "test.db"), MailFrom: "Test <test@example.com>", AdminEmail: "admin@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// get requests path from s and returns status and body.
func get(t *testing.T, s *Server, path string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec.Code, rec.Body.String()
}

func TestEveryRouteResponds200(t *testing.T) {
	s := newTestServer(t)
	for _, path := range []string{
		"/", "/corporate-training",
		"/produk-digital", "/tentang-kami", "/hubungi-kami", "/trainer-panel",
		"/daftar", "/log-masuk", "/log-keluar", "/static/css/base.css",
	} {
		if code, _ := get(t, s, path); code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200", path, code)
		}
	}
}

func TestUnknownPathsAre404(t *testing.T) {
	s := newTestServer(t)
	for _, path := range []string{"/pelan/unknown", "/tiada-halaman"} {
		if code, _ := get(t, s, path); code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, code)
		}
	}
}

func TestHomeHasKeyContent(t *testing.T) {
	s := newTestServer(t)
	_, body := get(t, s, "/")
	for _, want := range []string{
		"Transforming People. Empowering Organisations.", "Mohon Sebut Harga",
		"Corporate Training &amp; RFQ", "Ask!Jea", "Produk Digital", `href="/trainer-panel"`,
		`href="/corporate-training"`, `href="https://askjea.com"`, `href="/produk-digital"`,
		"https://wa.me/60123947200", "012-394 7200", "adam.caveconsult@gmail.com",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("home page missing %q", want)
		}
	}
}

func TestActiveNavItemIsMarked(t *testing.T) {
	s := newTestServer(t)
	for path, label := range map[string]string{"/": "Utama", "/produk-digital": "Produk Digital"} {
		_, body := get(t, s, path)
		re := regexp.MustCompile(`aria-current="page"[^>]*>\s*` + regexp.QuoteMeta(label))
		if !re.MatchString(body) {
			t.Errorf("GET %s: nav item %q not marked active", path, label)
		}
		if n := strings.Count(body, `aria-current="page"`); n != 1 {
			t.Errorf("GET %s: %d active nav items, want 1", path, n)
		}
	}
}

func TestHomeAssetsExist(t *testing.T) {
	s := newTestServer(t)
	_, body := get(t, s, "/")
	paths := regexp.MustCompile(`(?:src|href)="(/static/[^"]+)"`).FindAllStringSubmatch(body, -1)
	if len(paths) == 0 {
		t.Fatal("no static assets referenced")
	}
	for _, m := range paths {
		if code, _ := get(t, s, m[1]); code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200", m[1], code)
		}
	}
}

func TestFontsServedAsWoff2(t *testing.T) {
	s := newTestServer(t)
	rec := request(s, "/static/fonts/poppins-latin-700-normal.woff2")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "font/woff2" || rec.Header().Get("Cache-Control") == "" {
		t.Errorf("font: %d, type %q, cache %q", rec.Code, rec.Header().Get("Content-Type"), rec.Header().Get("Cache-Control"))
	}
}

func TestIntroVideoButtonsFollowConfig(t *testing.T) {
	s := newTestServer(t)
	pages := []string{"/", "/corporate-training", "/produk-digital"}
	for _, path := range pages {
		if _, body := get(t, s, path); strings.Contains(body, "(2 Minit)") {
			t.Errorf("GET %s shows a video button with no INTRO_VIDEO_URL", path)
		}
	}
	s.config.IntroVideoURL = "https://video.example/intro"
	for _, path := range pages {
		_, body := get(t, s, path)
		if !strings.Contains(body, `href="https://video.example/intro" target="_blank" rel="noopener"`) || !strings.Contains(body, "(2 Minit)") {
			t.Errorf("GET %s lacks the video button", path)
		}
	}
}

func TestFaviconAndAdminSlashRedirect(t *testing.T) {
	s := newTestServer(t)
	for path, want := range map[string]string{"/favicon.ico": "/static/img/favicon.png", "/admin/": "/admin"} {
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusMovedPermanently || rec.Header().Get("Location") != want {
			t.Errorf("GET %s = %d -> %q, want 301 -> %q", path, rec.Code, rec.Header().Get("Location"), want)
		}
	}
}

func TestStaticFilesHaveETagAndShortCache(t *testing.T) {
	s := newTestServer(t)
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest("GET", "/static/css/base.css", nil))
	tag := rec.Header().Get("ETag")
	if rec.Code != 200 || tag == "" || rec.Header().Get("Cache-Control") != "public, max-age=600" {
		t.Fatalf("base.css: code %d, ETag %q, Cache-Control %q", rec.Code, tag, rec.Header().Get("Cache-Control"))
	}
	req := httptest.NewRequest("GET", "/static/css/base.css", nil)
	req.Header.Set("If-None-Match", tag)
	rec = httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotModified {
		t.Errorf("revalidation: code %d, want 304", rec.Code)
	}
	rec = httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest("GET", "/static/fonts/poppins-latin-800-normal.woff2", nil))
	if rec.Header().Get("Cache-Control") != "public, max-age=2592000" {
		t.Errorf("fonts keep their long cache, got %q", rec.Header().Get("Cache-Control"))
	}
}

// Every static file a template, stylesheet, script or rendered page names is in the binary.
func TestStaticReferencesExist(t *testing.T) {
	s := newTestServer(t)
	admin := adminCookie(t, s, "admin@example.com")
	exists := func(from, file string) {
		t.Helper()
		if _, err := fs.Stat(assets, file); err != nil {
			t.Errorf("%s refers to %s, which is not there", from, file)
		}
	}
	// Refs built by a template ({{...}}) do not match here; the rendered pages below cover them.
	static := regexp.MustCompile(`/static/[A-Za-z0-9_./-]+\.[a-z0-9]+`)
	relative := regexp.MustCompile(`url\("?(\.\./[^")]+)`)
	err := fs.WalkDir(assets, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !slices.Contains([]string{".html", ".css", ".js"}, path.Ext(p)) {
			return err
		}
		b, err := fs.ReadFile(assets, p)
		if err != nil {
			return err
		}
		for _, ref := range static.FindAllString(string(b), -1) {
			exists(p, ref[1:])
		}
		for _, m := range relative.FindAllStringSubmatch(string(b), -1) {
			exists(p, path.Join(path.Dir(p), m[1]))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range []string{"/", "/corporate-training", "/produk-digital", "/tentang-kami", "/hubungi-kami", "/trainer-panel", "/trainer",
		"/daftar", "/log-masuk", "/log-keluar", "/lupa-kata-laluan", "/dasar-privasi", "/terma", "/trainer/profil",
		"/admin", "/admin/statistik", "/admin/pengguna", "/admin/pelan", "/admin/trainer-profil"} {
		var cookies []*http.Cookie
		if strings.HasPrefix(page, "/admin") || page == "/trainer/profil" {
			cookies = []*http.Cookie{admin}
		}
		rec := request(s, page, cookies...)
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200", page, rec.Code)
		}
		for _, ref := range static.FindAllString(rec.Body.String(), -1) {
			exists(page, ref[1:])
		}
	}
}
