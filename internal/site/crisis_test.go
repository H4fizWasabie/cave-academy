package site

import (
	"net/http"
	"slices"
	"strings"
	"testing"
)

func TestMatchCrisis(t *testing.T) {
	for _, m := range []string{
		"Saya nak mati", "nk mati la", "Aku ingin   MATI.", "dah tak nak hidup", "x nak hidup lagi", "tak nk hidup",
		"saya fikir nak bunuh diri", "nak akhiri hidup ini", "saya mahu cederakan diri", "kelar tangan",
		"dia bunuh dirinya", "fikir nak membunuh diri", "nak bunuh dri", "tk nak hidup", "tak nak hdup", "tak mau hidup",
		"dah tak larat nak teruskan hidup", "tak larat nak hidup", "nak tidur selamanya", "nak tidur selama-lamanya",
		"I want to die", "thinking of suicide", "I feel suicidal", "i will kill myself", "self-harm", "self harm urges", "i might hurt myself",
		"I wanna die", "I wish I was dead", "everyone is better off dead", "there is no reason to live", "I have nothing to live for", "life is not worth living",
		"I don't want to live anymore", "I dont want to live", "I do not want to live", "dont wanna live", "I don't want to be alive", "thinking of ending my life",
		"I'm going to take my own life", "I just want to end it all", "I keep killing myself over this, I mean it, killing myself", "I want to cut my wrists",
		"I keep self-harming", "I am going to harm myself", "I'm hurting myself",
		"saya nak bunuh-diri", "-nak mati", "nak mati--tolong", "I want to die--", "want-to-die", "#bunuhdiri", "nak matiii", "wanna dieee", "nak ma\u200bti",
		"saya hendak mati", "lebih baik saya mati", "baik mati je", "saya nak gantung diri", "nak terjun bangunan", "saya mahu menamatkan hidup",
		"mengakhiri nyawa", "saya nak akhiri semuanya", "tak ingin hidup", "tak nak teruskan hidup", "dah penat nak hidup", "mencederakan diri",
		"toreh tangan", "harap saya tak bangun esok", "saya nak hilang dari dunia ini", "rasa nak hilang dari dunia ni", "end my own life", "I want to take my life", "hang myself",
		"I wish I could die", "I should just die", "wish i wasn't alive", "I don't want to exist", "I dont want to be here anymore",
		"they are better off without me", "I'm so tired of living", "I can't go on living", "I keep cutting myself", "kill my self", "unalive myself",
		"dah taknak hidup", "xnak hidup", "xnk hidup dah", "tak nak idup", "x nk hidup", "nak matii", "nak mti", "xlarat nak hidup", "TAKNAK HIDUP LAGI!!",
		"dah tak larat hidup", "takde sebab nak hidup", "tak nak wujud", "rasa macam nak mampus", "mati lagi baik", "saya harap saya mati",
		"kalau saya mati takde siapa kisah", "nak akhiri semua ini", "nak tidur dan tak bangun lagi", "saya toreh lengan saya", "nak kelar diri",
		"nak telan ubat banyak-banyak", "nak minum racun", "nak terjun dari bangunan", "baik saya takde", "baik aku xde je", "baik saya tiada di dunia ni",
		"semua orang lebih bahagia tanpa saya", "penat hidup", "I don't wanna be here anymore", "I wish I didn't exist", "I dont want to wake up",
		"I hope I don't wake up tomorrow", "life isn't worth living", "I am done living", "I cant live anymore", "I want to cut myself",
		"I took a bunch of pills", "I want to jump off the building", "thinking about ending it all", "I want to kms", "commit sucide",
		"i want 2 die", "我想自杀", "我想死", "தற்கொலை",
	} {
		if kind, _ := classifyCrisis(m, true); kind == crisisNone {
			t.Errorf("classifyCrisis(%q) = none", m)
		}
	}
	for _, m := range []string{
		"Saya stres dengan kerja", "rasa tertekan", "penat sangat", "burnout", "rasa nak give up kerja",
		"saya mati kutu", "bos saya nak bunuh saya dengan kerja ni", "tolong nak matikan lampu", "nak mati-matian siapkan projek",
		"susah tidur sebab risau", "mati", "bunuh", "tak larat nak teruskan kerja ni", "nak tidur awal malam ni",
		"this will take my life savings", "I cut myself shaving", "the deadline is killing me", "I live to die laughing", "my harm reduction course",
		"nak mati-mati siapkan kerja", "dia bekerja mati-matian", "I'd rather die than present", "I'm going to end it with this supplier",
		"larian 10 kms", "bos selalu toreh hati saya", "pelanggan hilang selamanya", "saya bangun lambat esok", "kelas tamat, saya balik",
		"Khabar baik. Saya tiada masalah hari ini", "Alhamdulillah baik, saya tiada soalan lain", "khabar baik saya takde masalah", "Saya penat. Hidup saya sibuk",
		"mahal nak mampus", "anak saya tak bangun lagi pagi ni", "arwah ayah dah tinggalkan dunia", "kerja dua tempat sebab nak hidup selesa",
		"I take all my pills every morning", "kalau saya mati, siapa jaga anak", "what is the point of living far from work", "nak kms bilik dulu",
		"saya tidak mahu marah anak", "I want to go to the building", "tak nak hidupkan enjin",
	} {
		if kind, _ := classifyCrisis(m, true); kind != crisisNone {
			t.Errorf("classifyCrisis(%q) = %d", m, kind)
		}
	}
}

func TestCrisisKind(t *testing.T) {
	type want struct {
		kind    crisisKind
		english bool
	}
	none, selfMS, selfEN := want{}, want{crisisSelf, false}, want{crisisSelf, true}
	otherMS, otherEN := want{crisisOther, false}, want{crisisOther, true}
	for w, messages := range map[want][]string{
		selfMS: {
			// Hurt by someone, or a way of speaking about them.
			"kena marah bos rasa nak mati", "dipukul suami rasa nak bunuh diri", "kena buli kawan rasa nak mati",
			"ditinggalkan suami rasa nak mati", "dia cakap macam tu rasa nak mati", "takut suami rasa nak mati", "fikir pasal anak nak mati",
			"kawan saya bunuh diri semalam", "ayah saya gantung diri tahun lepas",
			"saya dalam kereta nak mati", "penat dengan projek ni nak mati", "stress dengan bisnes nak mati",
			"anak saya tak tahu saya nak bunuh diri", "kawan saya nak mati, saya pun nak mati", "suami saya buat saya nak mati",
			"dia tinggalkan saya, saya nak mati", "saya rasa nak bunuh diri sebab dia",
			// Someone named, but not the subject.
			"gaduh dengan suami rasa nak mati", "gaduh dengan suami saya rasa nak mati", "saya beritahu mak saya nak mati",
			"saya ibu tunggal nak bunuh diri", "suami curang rasa nak mati", "penat jaga anak saya nak mati", "rindu mak rasa nak mati",
			"bila dia cakap macam tu rasa nak mati", "stress jadi ibu nak bunuh diri",
			// A death that already happened.
			"kawan saya baru meninggal sebab bunuh diri", "arwah adik saya bunuh diri", "abang saya dah tiada sebab bunuh diri",
			// Only the harmless phrase is left out.
			"bateri nak mati, saya pun nak mati", "pasal bisnes saya nak mati", "penat dengan projek ni saya nak mati",
			"saya dah nak mati di hospital", "penat hidup di dunia", "penat hidup di atas dunia ni",
			// Indirect.
			"saya dah tak sanggup nak teruskan hidup ni", "saya rasa lebih baik saya tak wujud", "saya tak nampak sebab untuk terus hidup",
			"saya nak pergi dari dunia ni", "nak habiskan hidup saya", "aku dah penat dengan hidup, nak rehat selamanya",
			"saya tetak tangan sendiri", "saya hiris tangan saya", "hidup ni dah tak ada makna", "tak ada gunanya saya hidup",
			"semua orang akan lebih senang kalau saya mati", "rasa macam nak lompat dari tingkat 10", "tak ada sebab nak hidup",
			"dah takde makna hidup ni", "anak saya 14 tahun, saya nak mati", "anak saya 14 tahun saya nak mati",
		},
		selfEN: {
			"abused by my husband want to die", "I can't get over my son's suicide",
			"my son doesn't know I want to die", "my husband makes me want to die", "I am a single dad and suicidal",
			"I lost my son and want to die", "I have no friends and want to die", "miss my dad so much want to die",
			"I told my mum I want to die", "because of my boss want to die", "so sick of my boss want to die",
			"when she is like that want to die",
			"my friend died by suicide", "my brother killed himself last year", "she took her own life",
			"I don't see a reason to keep living", "I wish I would not wake up tomorrow", "everyone would be happier if I was gone",
			"I bought pills to end it", "everyone would be happier if I was dead", "my mum keeps saying I want to die",
		},
		otherMS: {
			"apa perlu saya buat bila anak saya nak bunuh diri",
			"anak saya cakap dia nak mati", "kawan saya cederakan diri, macam mana nak tolong", "pelajar saya kelar tangan",
			"suami saya kata dia tak nak hidup lagi", "adik saya ugut nak bunuh diri", "staf saya hantar mesej nak terjun bangunan",
			"anak murid saya toreh lengan dia", "anak saya nak mati", "kawan baik saya nak bunuh diri", "anak perempuan saya selalu rasa nak mati",
			"saya risau kawan saya nak mati", "anak saya hiris tangan dia", "anak perempuan saya 14 tahun cakap nak mati",
		},
		otherEN: {
			"my best friend keeps saying she wants to die", "my 14 year old son says he wants to die",
			"what should I do when my student is suicidal", "my son wants to commit suicide", "I'm worried about my friend who wants to die",
			"my son doesn't want to live anymore", "my daughter cuts herself", "my daughter self-harms", "my daughter cut her wrists",
			"my son says he wants to die", "my friend is suicidal, how do I help", "my student is cutting herself",
			"my wife said she wants to kill herself", "my daughter is self-harming", "he said he would end his life",
			"my friend told me she wants to die", "he keeps killing himself", "they want to kill themselves", "she is self-harming",
			"my friend wants to hurt himself", "my sister tried to hang herself", "I think he will take his own life",
		},
		none: {
			"kawan baik saya mati", "hari ni kawan baik saya tak ada", "my son doesn't want to live with me",
			"my son hurt himself at school", "he cut himself while cooking", "ayah saya dah nak mati di hospital",
			"bateri telefon nak mati", "enjin kereta nak mati", "pokok saya nak mati", "jualan saya nak mati", "lampu tu nak mati",
			"saya nak mati ketawa tengok video tu", "macam mana nak buat bengkel pencegahan bunuh diri di sekolah",
			"suicide prevention training for teachers", "saya penat hidup di bandar", "how to prevent suicide",
			"saya nak habiskan hidup saya dengan dia", "tak ada masalah", "tak ada apa nak cerita",
		},
	} {
		for _, m := range messages {
			if kind, english := classifyCrisis(m, true); (want{kind, english}) != w {
				t.Errorf("classifyCrisis(%q) = %d, %v; want %d, %v", m, kind, english, w.kind, w.english)
			}
		}
	}
}

// A phrase the check can never find, such as one with a hyphen, does nothing.
func TestEveryCrisisPhraseMatches(t *testing.T) {
	for _, p := range slices.Concat(crisisAnywhere, crisisPhrasesMS, crisisPhrasesEN) {
		if kind, _ := classifyCrisis("x "+strings.TrimSpace(p)+".", true); kind == crisisNone {
			t.Errorf("classifyCrisis(%q) = none", p)
		}
	}
}

// Someone worried about another person gets steps to help them, on both sites.
func TestCrisisAboutSomeoneElse(t *testing.T) {
	g := newChatRig(t)
	c := signUp(t, g.s, "siti@example.com")
	if code, out := g.sendJSON("educators", "Anak saya cakap dia nak mati", c); code != http.StatusOK || out["reply"] != crisisOtherReply {
		t.Errorf("Malay page: %d %v", code, out["reply"])
	}
	if code, out := g.postENJSON("educators", "my son says he wants to die", c); code != http.StatusOK || out["reply"] != crisisOtherReplyEN {
		t.Errorf("English page: %d %v", code, out["reply"])
	}
	assertHelpLines(t, crisisOtherReply)
	assertHelpLines(t, crisisOtherReplyEN)
	if g.or.count() != 0 {
		t.Error("model was called")
	}
}

func assertHelpLines(t *testing.T, s string) {
	t.Helper()
	for _, want := range []string{"999", "03-7627 2929", "15555", "15999"} {
		if !strings.Contains(s, want) {
			t.Errorf("reply lacks %q: %.200q", want, s)
		}
	}
}

func TestCrisisMessageGetsHelpLinesAndSkipsModel(t *testing.T) {
	g := newChatRig(t)
	c := signUp(t, g.s, "siti@example.com")
	code, out := g.sendJSON("stres", "Saya nak mati", c)
	reply, _ := out["reply"].(string)
	if code != http.StatusOK || out["remaining"] != float64(freeDaily-1) {
		t.Fatalf("crisis send: %d %v", code, out)
	}
	assertHelpLines(t, reply)
	if g.or.count() != 0 {
		t.Error("model was called for a crisis message")
	}
	if g.rows(t, `1=1`) != 2 {
		t.Error("crisis exchange not stored")
	}
}

func TestCrisisReplyIgnoresLimitCapAndMissingKey(t *testing.T) {
	g := newChatRig(t)
	c := signUp(t, g.s, "siti@example.com")
	for i := 0; i < freeDaily; i++ {
		g.sendJSON("hr", "Soalan", c)
	}
	calls := g.or.count()
	code, out := g.sendJSON("hr", "I want to die", c) // 0 questions left
	reply, _ := out["reply"].(string)
	if code != http.StatusOK {
		t.Fatalf("with 0 remaining: %d %v", code, out)
	}
	assertHelpLines(t, reply)

	g2 := newChatRig(t)
	c2 := signUp(t, g2.s, "ali@example.com")
	g2.s.config.OpenRouterKey = ""
	code, out = g2.sendJSON("educators", "nak bunuh diri", c2)
	reply, _ = out["reply"].(string)
	if code != http.StatusOK {
		t.Fatalf("with no key: %d %v", code, out)
	}
	assertHelpLines(t, reply)
	if g.or.count() != calls || g2.or.count() != 0 {
		t.Error("model called for a crisis message")
	}
}

func TestCrisisNoJSRedirectShowsHelpLines(t *testing.T) {
	g := newChatRig(t)
	c := signUp(t, g.s, "siti@example.com")
	rec := g.send("stres", "saya tak nak hidup", c)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/ai-nlp-bots/stres#terkini" {
		t.Fatalf("send = %d -> %q", rec.Code, rec.Header().Get("Location"))
	}
	assertHelpLines(t, request(g.s, "/ai-nlp-bots/stres", c).Body.String())
	if g.or.count() != 0 {
		t.Error("model was called")
	}
}

func TestStressMessageCallsModel(t *testing.T) {
	g := newChatRig(t)
	c := signUp(t, g.s, "siti@example.com")
	if code, _ := g.sendJSON("stres", "Saya stres dan penat sangat dengan kerja", c); code != http.StatusOK || g.or.count() != 1 {
		t.Errorf("stress message: %d, %d model calls", code, g.or.count())
	}
}

func TestStressBotPageAndPrompt(t *testing.T) {
	s := newTestServer(t)
	code, body := get(t, s, "/ai-nlp-bots/stres")
	b, _ := findBot("stres")
	if code != http.StatusOK || b.Notice == "" || !strings.Contains(body, "Befrienders KL 03-7627 2929") || !strings.Contains(body, "bukan ahli terapi") {
		t.Errorf("logged-out stres page: %d, missing notice", code)
	}
	g := newChatRig(t)
	c := signUp(t, g.s, "siti@example.com")
	if body := request(g.s, "/ai-nlp-bots/stres", c).Body.String(); !strings.Contains(body, "bukan ahli terapi") {
		t.Error("logged-in stres page lacks the notice")
	}
	sys := systemPrompt(b, "")
	for _, want := range []string{"bukan ahli terapi", "999", "03-7627 2929", "15555", "15999"} {
		if !strings.Contains(sys, want) {
			t.Errorf("stres prompt lacks %q", want)
		}
	}
	edu, _ := findBot("educators")
	if _, body := get(t, s, "/ai-nlp-bots/educators"); strings.Contains(body, "bukan ahli terapi") || !strings.Contains(systemPrompt(edu, ""), "15555") {
		t.Error("notice shown on another bot, or help lines missing from its prompt")
	}
}
