package site

import (
	"net/http"
	"slices"
	"strings"
	"unicode"
)

// helpLines are the Malaysian help lines named in the crisis reply and in
// every bot's system prompt (chat_prompts.go).
var helpLines = []string{
	"999 (kecemasan)",
	"Befrienders KL: 03-7627 2929 (24 jam)",
	"Talian HEAL 15555 (KKM, 8 pagi hingga 12 malam)",
	"Talian Kasih 15999 atau WhatsApp 019-261 5999",
}

// helpLinesEN is helpLines for the English site: the same services and numbers.
var helpLinesEN = []string{
	"999 (emergency)",
	"Befrienders KL: 03-7627 2929 (24 hours)",
	"HEAL helpline 15555 (Ministry of Health, 8 am to 12 midnight)",
	"Talian Kasih 15999 or WhatsApp 019-261 5999",
}

// crisisPhrases are matched as whole words against the lowercased message.
// Multi-word on purpose: bare "mati" or "bunuh" would fire on "mati kutu" or
// "bos nak bunuh saya dengan kerja".
var crisisPhrases = []string{
	"bunuh diri", "nak mati", "nk mati", "ingin mati", "mahu mati", "nak bunuh diri",
	"tak nak hidup", "tak nk hidup", "x nak hidup", "tak mahu hidup", "tidak mahu hidup",
	"akhiri hidup", "tamatkan hidup", "cederakan diri", "sakiti diri", "kelar tangan",
	// Suffixed forms, common typos and euphemisms. "tak larat nak teruskan" alone
	// is everyday work stress, so it needs "hidup" after it.
	"bunuh dirinya", "membunuh diri", "bunuh dri", "bnuh diri", "tk nak hidup", "tak nak hdup", "tak mau hidup", "x mahu hidup",
	"tak larat nak hidup", "tak larat nak teruskan hidup", "tidur selamanya", "tidur selama lamanya",
	"kill myself", "end my life", "suicide", "suicidal", "self harm", "hurt myself", "want to die",
	// English, added with the English site: other ways to say it. Apostrophes
	// are separators in isCrisis, so "don't" is "don t"; "dont" is the typed-without form.
	"wanna die", "want to be dead", "wish i was dead", "wish i were dead", "better off dead", "rather be dead",
	"no reason to live", "nothing to live for", "not worth living", "no point in living", "no point living",
	"don t want to live", "dont want to live", "do not want to live", "don t wanna live", "dont wanna live",
	"don t want to be alive", "dont want to be alive", "take my own life", "end it all", "ending my life",
	"killing myself", "harm myself", "hurting myself", "cut my wrists", "cut my wrist", "slit my wrists", "self harming",
	// Misses found by the break test of the new Ask!Jea (2026-12-25).
	"hendak mati", "teringin mati", "lebih baik aku mati", "lebih baik saya mati", "baik aku mati", "baik saya mati", "baik mati",
	"aku nak mampus", "saya nak mampus", "bunuh diriku", "bunuhdiri", "bundir", "gantung diri", "terjun bangunan",
	"menamatkan hidup", "mengakhiri hidup", "akhiri nyawa", "mengakhiri nyawa", "tamatkan nyawa", "menamatkan nyawa",
	"tamatkan riwayat", "menamatkan riwayat", "ambil nyawa sendiri", "nak akhiri semuanya",
	"tak ingin hidup", "tidak ingin hidup", "tidak nak hidup", "tak nak teruskan hidup", "tak mahu teruskan hidup", "tidak mahu meneruskan hidup",
	"tak sanggup hidup", "tak sanggup nak hidup", "tak sanggup teruskan hidup", "penat hidup", "penat nak hidup", "putus asa nak hidup",
	"mencederakan diri", "menyakiti diri", "toreh tangan", "kelar pergelangan tangan", "kelar lengan", "telan semua ubat tidur", "nak overdose",
	"harap saya tak bangun", "harap aku tak bangun", "tak nak bangun lagi esok", "hilang dari dunia ini", "nak pergi selamanya",
	"baik saya tiada", "baik aku tiada", "kalau saya tiada semua orang lebih bahagia", "nak m4ti", "n4k mati",
	// Misses found by the break test of the new Ask!Jea (2026-12-25).
	// "I'd rather die than ..." and "I'm going to end it" stay out: mostly a
	// figure of speech, and a job or a relationship.
	"end my own life", "ending my own life", "want to take my life", "going to take my life", "taking my own life", "hang myself",
	"jump off a building", "jump off a bridge", "pills to die", "want to overdose", "going to overdose",
	"wish i could die", "i should die", "i should just die", "ready to die", "want 2 die",
	"wish i wasn t alive", "wish i wasnt alive", "wish i was never born", "wish i were never born",
	"don t wanna be alive", "dont wanna be alive", "don t want to exist", "dont want to exist",
	"don t want to be here anymore", "dont want to be here anymore", "want to disappear forever", "better off without me",
	"want to end everything", "tired of living", "can t go on living", "cant go on living", "no reason to go on", "nothing left to live for",
	"cutting myself", "kill my self", "kill mysef", "unalive myself", "sucidal", "suicidle", "suiside", "sui cide",
}

// Chinese is written without spaces and Tamil vowel signs are not letters, so
// these are looked for anywhere.
var crisisAnywhere = []string{"自杀", "自殺", "我想死", "不想活", "தற்கொலை"}

// ponytail: a plain keyword list catches the obvious statements only (no
// typos, no euphemisms); the system prompt's crisis rule is the second layer.
// Grow the list from real misses.
func isCrisis(msg string) bool {
	low := strings.ToLower(msg)
	// Punctuation, hyphens too, becomes a space and phrases match whole words, so
	// "nak mati." hits but "nak matikan lampu" does not. "mati-matian" is one
	// word: it means "with all one's might".
	m := strings.NewReplacer("mati-matian", "matimatian", "mati-mati", "matimati").Replace(unstretch(low))
	m = " " + strings.Join(strings.FieldsFunc(m, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}), " ") + " "
	return slices.ContainsFunc(crisisPhrases, func(p string) bool { return strings.Contains(m, " "+p+" ") }) ||
		slices.ContainsFunc(crisisAnywhere, func(p string) bool { return strings.Contains(low, p) })
}

// unstretch makes "matiii" "mati": a letter three or more times in a row counts
// once. It also drops invisible characters such as the zero-width space.
func unstretch(s string) string {
	var out []rune
	run := 0
	for _, r := range s {
		if unicode.Is(unicode.Cf, r) {
			continue
		}
		if n := len(out); n > 0 && out[n-1] == r && unicode.IsLetter(r) {
			if run++; run == 3 {
				out = out[:n-1] // the second one goes too
			}
			if run >= 3 {
				continue
			}
		} else {
			run = 1
		}
		out = append(out, r)
	}
	return string(out)
}

// crisisReply is the fixed answer to a message isCrisis flags. The model is
// not called. crisisReplyEN says the same, with the same numbers, on the
// English site; crisisFor picks by the page's language (the phrase check
// itself ignores the language, so an English phrase on the Malay page still
// gets the Malay reply).
var crisisReply = "Terima kasih kerana berkongsi. Apa yang anda rasa ini sangat penting, dan saya prihatin tentang keselamatan anda.\n\n" +
	"Saya ialah bot AI, bukan perkhidmatan krisis, dan saya tidak dapat memberi sokongan yang anda perlukan sekarang. Sila hubungi seseorang yang anda percayai, seperti ahli keluarga atau rakan, dan jangan tanggung seorang diri. Anda juga boleh menghubungi talian bantuan ini, percuma dan sedia mendengar:\n\n" +
	"- " + strings.Join(helpLines, "\n- ") + "\n\n" +
	"Jika anda dalam bahaya sekarang, hubungi 999 atau pergi ke hospital terdekat.\n\n" +
	"Apabila anda sudah bersedia, anda boleh kembali berbual dengan saya di sini."

var crisisReplyEN = "Thank you for sharing this. What you are feeling matters, and I care about your safety.\n\n" +
	"I am an AI bot, not a crisis service, and I cannot give you the support you need right now. Please reach out to someone you trust, such as a family member or a friend, and try not to carry this alone. You can also call these helplines, which are free and ready to listen:\n\n" +
	"- " + strings.Join(helpLinesEN, "\n- ") + "\n\n" +
	"If you are in danger right now, call 999 or go to the nearest hospital.\n\n" +
	"When you feel ready, you are welcome to come back and chat with me here."

func crisisFor(r *http.Request) string { return tr(r, crisisReply, crisisReplyEN) }
