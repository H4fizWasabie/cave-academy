package site

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

// The subscription popup is only for a free account tied to one bot; an
// unrestricted account gets neither the dialog nor locked bots in the bot switcher.
func TestSubscriptionPopupOnlyForRestrictedAccounts(t *testing.T) {
	g := newChatRig(t)
	free := signUpWith(t, g.s, "siti@example.com", "hr")
	body := request(g.s, "/ai-nlp-bots/hr", free).Body.String()
	for _, want := range []string{
		`<dialog class="up" id="jea-up"`, "Gunakan keempat-empat bot Ask!Jea", `href="/pelan">Lihat pelan dan harga`, "data-up-close", "data-upgrade", "Naik taraf untuk menggunakan semua bot",
		"Bot anda", `<span class="sr-only">Perlu langganan</span>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("free account's page lacks %q", want)
		}
	}
	if n := strings.Count(body, "data-lock-link"); n != 3 {
		t.Errorf("%d locked bot links, want 3", n)
	}
	if strings.Contains(body, "data-auto-popup") {
		t.Error("popup opens by itself on the account's own bot")
	}

	open := signUp(t, g.s, "ali@example.com") // free_bot NULL: every bot
	body = request(g.s, "/ai-nlp-bots/hr", open).Body.String()
	for _, bad := range []string{"<dialog", "data-lock-link", "data-upgrade", "Perlu langganan", "Bot anda"} {
		if strings.Contains(body, bad) {
			t.Errorf("unrestricted account's page contains %q", bad)
		}
	}
	if !strings.Contains(body, `href="/pelan">Lihat pelan langganan`) {
		t.Error("unrestricted free account has no plain link to /pelan in the account menu")
	}
}

// A locked bot: the popup opens by itself, there is no composer, and the stress
// bot's crisis notice is there in full.
func TestLockedPageOpensPopupAndKeepsTheStressNotice(t *testing.T) {
	g := newChatRig(t)
	c := signUpWith(t, g.s, "siti@example.com", "hr")
	body := request(g.s, "/ai-nlp-bots/stres", c).Body.String()
	for _, want := range []string{
		"data-auto-popup", "<dialog", `class="notice" role="note"`, "Befrienders KL 03-7627 2929", "bukan ahli terapi, kaunselor atau perkhidmatan perubatan",
		`href="/ai-nlp-bots/hr"`, `href="/pelan"`, "PICO for Management",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("locked stres page lacks %q", want)
		}
	}
	for _, bad := range []string{"<textarea", "data-chat-form", "sesi-baharu"} {
		if strings.Contains(body, bad) {
			t.Errorf("locked stres page contains %q", bad)
		}
	}
	// The bot switcher marks the current (locked) bot and still lists all four.
	if !strings.Contains(body, `href="/ai-nlp-bots/stres" aria-current="page" data-lock-link`) || strings.Count(body, `class="bot `) != len(bots) {
		t.Error("locked page's bot switcher does not list the four bots with the current one marked")
	}
}

// At the daily limit the server renders the limit box instead of the composer.
func TestLimitReachedReplacesTheComposer(t *testing.T) {
	g := newChatRig(t)
	c := signUpWith(t, g.s, "siti@example.com", "hr")
	body := request(g.s, "/ai-nlp-bots/hr", c).Body.String()
	if !strings.Contains(body, "data-limit-box hidden") || strings.Contains(body, "data-composer hidden") {
		t.Error("limit box shown, or composer hidden, with questions left")
	}
	for i := 0; i < freeDaily; i++ {
		if code, _ := g.sendJSON("hr", fmt.Sprintf("Soalan %d", i), c); code != http.StatusOK {
			t.Fatalf("question %d = %d", i, code)
		}
	}
	body = request(g.s, "/ai-nlp-bots/hr", c).Body.String()
	for _, want := range []string{"data-limit-box>", "data-composer hidden", fmt.Sprintf("Anda telah menggunakan kesemua %d soalan hari ini", freeDaily), `<progress class="meter" max="5" value="0"`} {
		if !strings.Contains(body, want) {
			t.Errorf("page at the limit lacks %q", want)
		}
	}
}

// The CSP forbids inline styles and scripts, so the markup must not rely on them.
func TestBotPageHasNoInlineStyleOrScript(t *testing.T) {
	g := newChatRig(t)
	c := signUpWith(t, g.s, "siti@example.com", "hr")
	g.sendJSON("hr", "Soalan", c)
	inline := regexp.MustCompile(`(?i)<style|<script[^>]*>[^<]|\sstyle="|\son[a-z]+=`)
	for name, body := range map[string]string{
		"chat":       request(g.s, "/ai-nlp-bots/hr", c).Body.String(),
		"locked":     request(g.s, "/ai-nlp-bots/stres", c).Body.String(),
		"logged out": pageBody(t, g.s, "/ai-nlp-bots/hr"),
	} {
		if m := inline.FindString(body); m != "" {
			t.Errorf("%s page has inline code: %q", name, m)
		}
	}
}

// The conversation: user turns and assistant turns with a copy button; the
// welcome state is hidden once there are messages.
func TestConversationMarkup(t *testing.T) {
	g := newChatRig(t)
	c := signUp(t, g.s, "siti@example.com")
	body := request(g.s, "/ai-nlp-bots/educators", c).Body.String()
	for _, want := range []string{"data-welcome>", "<h2>Apa yang boleh saya bantu, ", "data-example", "log--empty", `role="log" aria-live="polite"`} {
		if !strings.Contains(body, want) {
			t.Errorf("welcome state lacks %q", want)
		}
	}
	g.send("educators", "Soalan saya", c)
	body = request(g.s, "/ai-nlp-bots/educators", c).Body.String()
	for _, want := range []string{"data-welcome hidden", `class="msg msg--user"`, `class="msg msg--assistant"`, `aria-label="Salin jawapan"`, "data-copy-status"} {
		if !strings.Contains(body, want) {
			t.Errorf("conversation state lacks %q", want)
		}
	}
	if strings.Contains(body, "log--empty") {
		t.Error("conversation still marked empty")
	}
}

// The chat hides the site header, so it carries its own BM | EN switch (#220),
// pointing at the same bot in the other language.
func TestChatHasLanguageSwitch(t *testing.T) {
	g := newChatRig(t)
	c := signUp(t, g.s, "siti@example.com")
	body := request(g.s, "/ai-nlp-bots/hr", c).Body.String()
	for _, want := range []string{`<span class="bar__lang"><nav class="lang"`, `<span class="side__lang"><nav class="lang"`, `/en/ai-nlp-bots/hr"`, `aria-current="true">BM</a>`} {
		if !strings.Contains(body, want) {
			t.Errorf("chat page lacks %q", want)
		}
	}
	if en := request(g.s, "/en/ai-nlp-bots/hr", c).Body.String(); !strings.Contains(en, `aria-current="true">EN</a>`) {
		t.Error("English chat page does not mark EN as current")
	}
}
