package site

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

func TestSignupLandsOnItsOneNewFolder(t *testing.T) {
	for _, pre := range []string{"", "/en"} {
		s := newTestServer(t)
		rec := authPost(t, s, pre+"/daftar", signupForm("a@example.com"), nil)
		if loc := rec.Header().Get("Location"); rec.Code != http.StatusSeeOther || loc != pre+"/folder-saya?baharu=1" {
			t.Fatalf("signup = %d -> %q", rec.Code, loc)
		}
		var n int
		s.db.QueryRow(`SELECT COUNT(*) FROM folders f JOIN users u ON u.id = f.user_id`).Scan(&n)
		if n != 1 {
			t.Errorf("%d folders, want 1", n)
		}
		want := "Akaun anda sudah siap."
		if pre == "/en" {
			want = "Your account is ready."
		}
		c := sessionOf(rec)
		if body := request(s, pre+"/folder-saya?baharu=1", c).Body.String(); !strings.Contains(body, want) {
			t.Errorf("%s welcome page lacks %q", pre, want)
		}
		if body := request(s, pre+"/folder-saya", c).Body.String(); strings.Contains(body, want) {
			t.Errorf("%s folder shows the welcome notice without baharu=1", pre)
		}
	}
}

func TestSignupExplicitNextBeatsTheFolder(t *testing.T) {
	s := newTestServer(t)
	form := signupForm("a@example.com")
	form.Set("next", "/pelan")
	if loc := authPost(t, s, "/daftar", form, nil).Header().Get("Location"); loc != "/pelan" {
		t.Errorf("signup next = %q, want /pelan", loc)
	}
}

func TestSignupWithoutAFolderLeavesNoUser(t *testing.T) {
	s := newTestServer(t)
	if _, err := s.db.Exec(`DROP TABLE folders`); err != nil {
		t.Fatal(err)
	}
	rec := authPost(t, s, "/daftar", signupForm("a@example.com"), nil)
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusInternalServerError || sessionOf(rec) != nil || n != 0 {
		t.Errorf("signup = %d, cookie %v, %d users; want 500, none, 0", rec.Code, sessionOf(rec), n)
	}
}

func TestOpenDBBackfillsFoldersOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	db, err := OpenDB(path)
	if err != nil {
		t.Fatal(err)
	}
	// An account from before folders existed.
	for _, q := range []string{`DROP TRIGGER users_folder`, `DROP TABLE folders`,
		`INSERT INTO users (name, email, password_hash) VALUES ('A', 'a@example.com', 'x')`} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()
	for range 2 { // the second start must add nothing
		if db, err = OpenDB(path); err != nil {
			t.Fatal(err)
		}
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM folders`).Scan(&n); err != nil || n != 1 {
			t.Errorf("folders = %d, %v; want 1", n, err)
		}
		db.Close()
	}
	// The dropped trigger is back: a new account on the upgraded database gets its folder.
	if db, err = OpenDB(path); err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO users (name, email, password_hash) VALUES ('B', 'b@example.com', 'x')`); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM folders`).Scan(&n); err != nil || n != 2 {
		t.Errorf("folders = %d, %v; want 2", n, err)
	}
}

func TestFolderNeedsLogin(t *testing.T) {
	s := newTestServer(t)
	for path, want := range map[string]string{
		"/folder-saya":           "/log-masuk?next=%2Ffolder-saya",
		"/folder-saya/00":        "/log-masuk?next=%2Ffolder-saya%2F00",
		"/en/folder-saya/10":     "/en/log-masuk?next=%2Fen%2Ffolder-saya%2F10",
		"/en/folder-saya?user=1": "/en/log-masuk?next=%2Fen%2Ffolder-saya%3Fuser%3D1",
	} {
		rec := request(s, path)
		if loc := rec.Header().Get("Location"); rec.Code != http.StatusSeeOther || loc != want {
			t.Errorf("%s = %d -> %q, want 303 -> %q", path, rec.Code, loc, want)
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: redirect is cacheable", path)
		}
	}
}

func TestFolderShowsOnlyItsOwner(t *testing.T) {
	s := newTestServer(t)
	siti := signUp(t, s, "siti@example.com") // "Siti Aminah"
	form := signupForm("ali@example.com")
	form.Set("name", "Ali Bakar")
	ali := sessionOf(authPost(t, s, "/daftar", form, nil))
	// Query parameters cannot select another account.
	for _, path := range []string{"/folder-saya", "/folder-saya?user=1&user_id=1&id=1", "/en/folder-saya?user_id=1"} {
		body := request(s, path, ali).Body.String()
		if !strings.Contains(body, "Ali Bakar.") || strings.Contains(body, "Siti") {
			t.Errorf("%s as Ali does not show Ali alone", path)
		}
	}
	if body := request(s, "/folder-saya", siti).Body.String(); !strings.Contains(body, "Siti Aminah.") || strings.Contains(body, "Ali Bakar") {
		t.Error("Siti does not see Siti alone")
	}
	// Nor can extra path parts, and unknown sections do not exist.
	for _, path := range []string{"/folder-saya/1", "/folder-saya/11", "/folder-saya/001", "/folder-saya/x", "/folder-saya/", "/folder-saya/01/1", "/en/folder-saya/99"} {
		if rec := request(s, path, ali); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), `class="site-header`) {
			t.Errorf("%s = %d, want the styled 404", path, rec.Code)
		}
	}
}

func TestFolderPages(t *testing.T) {
	s := newTestServer(t)
	c := signUp(t, s, "siti@example.com")
	for _, pre := range []string{"", "/en"} {
		overview := request(s, pre+"/folder-saya", c).Body.String()
		for i, sec := range folderSections {
			path := pre + "/folder-saya/" + sec.No
			if !strings.Contains(overview, `href="`+path+`"`) {
				t.Errorf("overview lacks a link to %s", path)
			}
			rec := request(s, path, c)
			body := rec.Body.String()
			h := rec.Header()
			if rec.Code != http.StatusOK || h.Get("Cache-Control") != "no-store" || !strings.Contains(body, `<meta name="robots" content="noindex">`) {
				t.Errorf("%s = %d, Cache-Control %q, or no noindex", path, rec.Code, h.Get("Cache-Control"))
			}
			parts, empty := 0, 1
			if i >= 1 && i <= 6 {
				parts, empty = 5, 5
			}
			if got := strings.Count(body, `class="folder__part"`); got != parts {
				t.Errorf("%s: %d parts, want %d", path, got, parts)
			}
			if got := strings.Count(body, `class="folder__empty"`); got != empty {
				t.Errorf("%s: %d empty boxes, want %d", path, got, empty)
			}
			buttons := 2
			if sec.No == "10" {
				buttons = 1
			} else if !strings.Contains(body, `href="`+pre+"/folder-saya/"+folderSections[i+1].No+`"`) {
				t.Errorf("%s: no link to the next section", path)
			}
			if got := strings.Count(body, `class="btn btn--line"`); got != buttons {
				t.Errorf("%s: %d bottom links, want %d", path, got, buttons)
			}
		}
		rec := request(s, pre+"/folder-saya", c)
		if rec.Header().Get("Cache-Control") != "no-store" || !strings.Contains(rec.Body.String(), `content="noindex"`) {
			t.Errorf("%s/folder-saya: cacheable or indexable", pre)
		}
		if !strings.Contains(overview, `href="`+pre+`/folder-saya" aria-current="page"`) {
			t.Errorf("%s/folder-saya: nav item not current", pre)
		}
	}
	if _, body := get(t, s, "/sitemap.xml"); strings.Contains(body, "folder-saya") {
		t.Error("sitemap lists the folder")
	}
	if _, body := get(t, s, "/"); strings.Contains(body, "folder-saya") {
		t.Error("logged-out header links to the folder")
	}
}
