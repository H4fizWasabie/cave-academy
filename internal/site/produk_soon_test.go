package site

import (
	"strings"
	"testing"
)

// The eBook shelf is not out yet: tagged coming soon, with a notify-me message; other shelves still take enquiries.
func TestEbooksComingSoon(t *testing.T) {
	s := newTestServer(t)
	_, body := get(t, s, "/produk-digital")
	for _, want := range []string{
		`<h3 id="kit-ebook">E-Buku <span class="soon-tag">Akan datang</span></h3>`,
		"?text=Salam%2C%20tolong%20maklumkan%20saya%20apabila%20e-buku%20Leadership%20360%C2%B0%20tersedia.",
		"Maklumkan saya apabila tersedia",
		"?text=Salam%2C%20saya%20berminat%20dengan%20produk%20digital%20DISC%20at%20Work.",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("/produk-digital missing %q", want)
		}
	}
	if strings.Contains(body, "berminat%20dengan%20produk%20digital%20Leadership") {
		t.Error("an eBook still has the enquiry message")
	}
	if n := strings.Count(body, `class="is-soon"`); n != 3 {
		t.Errorf("%d covers marked coming soon, want 3", n)
	}
}
