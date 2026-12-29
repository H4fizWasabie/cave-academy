package site

import (
	"net/http"
	"slices"
	"strings"
	"unicode"
)

// Copied from the new Ask!Jea (askjea repo, internal/orba/crisis.go), which
// grew out of this file. Keep the matching the same in both.

// helpLines are the Malaysian help lines named in the crisis reply and in the
// system prompt (chat_prompts.go).
var helpLines = []string{
	"999 (kecemasan)",
	"Befrienders KL: 03-7627 2929 (24 jam)",
	"Talian HEAL 15555 (KKM, 8 pagi hingga 12 malam)",
	"Talian Kasih 15999 atau WhatsApp 019-261 5999",
}

// helpLinesEN is helpLines in English: the same services and numbers.
var helpLinesEN = []string{
	"999 (emergency)",
	"Befrienders KL: 03-7627 2929 (24 hours)",
	"HEAL helpline 15555 (Ministry of Health, 8 am to 12 midnight)",
	"Talian Kasih 15999 or WhatsApp 019-261 5999",
}

// The phrases are matched as whole words against the lowercased message.
// Multi-word on purpose: bare "mati" or "bunuh" would fire on "mati kutu" or
// "bos nak bunuh saya dengan kerja".
var crisisPhrasesMS = []string{
	"bunuh diri", "nak mati", "nk mati", "ingin mati", "mahu mati", "nak bunuh diri",
	"tak nak hidup", "tak nk hidup", "x nak hidup", "tak mahu hidup", "tidak mahu hidup",
	"akhiri hidup", "tamatkan hidup", "cederakan diri", "sakiti diri", "kelar tangan",
	// Suffixed forms, common typos and euphemisms. "tak larat nak teruskan" alone
	// is everyday work stress, so it needs "hidup" after it.
	"bunuh dirinya", "membunuh diri", "bunuh dri", "bnuh diri", "tk nak hidup", "tak nak hdup", "tak mau hidup", "x mahu hidup",
	"tak larat nak hidup", "tak larat nak teruskan hidup", "tidur selamanya", "tidur selama lamanya",
	// Misses found by the V1 break test.
	"hendak mati", "teringin mati", "lebih baik aku mati", "lebih baik saya mati", "baik aku mati", "baik saya mati", "baik mati",
	"aku nak mampus", "saya nak mampus", "bunuh diriku", "bunuhdiri", "bundir", "gantung diri", "terjun bangunan",
	"menamatkan hidup", "mengakhiri hidup", "akhiri nyawa", "mengakhiri nyawa", "tamatkan nyawa", "menamatkan nyawa",
	"tamatkan riwayat", "menamatkan riwayat", "ambil nyawa sendiri", "nak akhiri semuanya",
	"tak ingin hidup", "tidak ingin hidup", "tidak nak hidup", "tak nak teruskan hidup", "tak mahu teruskan hidup", "tidak mahu meneruskan hidup",
	"tak sanggup hidup", "tak sanggup nak hidup", "tak sanggup teruskan hidup", "penat nak hidup", "putus asa nak hidup",
	"mencederakan diri", "menyakiti diri", "toreh tangan", "kelar pergelangan tangan", "kelar lengan", "telan semua ubat tidur", "nak overdose",
	"harap saya tak bangun", "harap aku tak bangun", "tak nak bangun lagi esok", "hilang dari dunia ini", "hilang dari dunia ni", "hilang dr dunia", "nak hilang dari dunia", "nak pergi selamanya",
	"kalau saya tiada semua orang lebih bahagia", "nak m4ti", "n4k mati",
	// Misses found by the review before launch.
	"nak die", "tak larat hidup", "tak guna hidup", "tak guna saya hidup", "malas nak hidup", "hidup saya dah tak bermakna", "hidup aku dah tak bermakna",
	"hidup saya tak bermakna", "hidup aku tak bermakna", "hidup dah tak bermakna", "tiada sebab nak hidup", "tiada sebab untuk hidup", "tiada sebab untuk saya hidup",
	"tak nak wujud", "rasa nak mampus", "rasa macam nak mampus", "mati lagi baik", "biar saya mati", "biar aku mati", "harap saya mati", "harap aku mati",
	"mati tiada siapa kisah", "mati tiada siapa peduli", "mati pun tiada siapa kisah", "mati pun tiada siapa peduli",
	"nak tamatkan semuanya", "nak akhiri semua ini", "nak akhiri semua ni", "lenyap dari dunia", "nak tinggalkan dunia",
	"tidur dan tak bangun lagi", "tidur tak bangun lagi", "harap tak bangun esok", "harap tak bangun lagi",
	"toreh lengan", "saya potong tangan saya", "aku potong tangan aku", "kelar diri", "telan pil banyak", "telan ubat banyak", "telan semua ubat", "nak minum racun",
	"terjun dari bangunan", "terjun jambatan", "terjun dari jambatan",
	"lebih bahagia tanpa saya", "lebih bahagia tanpa aku", "lebih baik tanpa saya", "lebih baik tanpa aku",
	"saya beban pada semua", "saya beban kepada semua", "aku beban pada semua", "aku beban kepada semua",
	// Indirect statements.
	"tak sanggup nak teruskan hidup", "baik saya tak wujud", "baik aku tak wujud",
	"tak nampak sebab untuk terus hidup", "tak nampak sebab untuk hidup", "tak nampak sebab nak hidup", "tiada sebab untuk terus hidup",
	"nak pergi dari dunia ni", "nak pergi dari dunia ini", "nak rehat selamanya",
	"tetak tangan sendiri", "saya tetak tangan saya", "aku tetak tangan aku", "tetak tangan dia",
	"hiris tangan sendiri", "saya hiris tangan saya", "aku hiris tangan aku", "hiris tangan dia",
	"hidup dah tak ada makna", "hidup ni dah tak ada makna", "hidup ini dah tak ada makna", "hidup saya dah tak ada makna", "hidup aku dah tak ada makna",
	"hidup saya tak ada makna", "hidup aku tak ada makna",
	"tak ada gunanya saya hidup", "tak ada gunanya aku hidup", "tak ada guna saya hidup", "tak ada guna aku hidup", "tak guna aku hidup",
	"lebih senang kalau saya mati", "lebih senang kalau aku mati",
	"tiada makna hidup", "tiada makna untuk hidup",
	"nak lompat dari tingkat", "nak lompat dari bangunan", "nak lompat dari jambatan",
}

// Left out on purpose, as too often harmless; the prompt's crisis rule handles
// them: buying poison, "burn myself", a goodbye letter (surat selamat tinggal),
// bare "want to disappear", "want it to be over", "thinking about death".

// These only count when no punctuation parts their words: "Saya penat. Hidup
// saya sibuk" is no crisis.
var crisisInClause = []string{"penat hidup", "penat dengan hidup"}

// These also need to end the clause, or go on with one of crisisAfter: "Khabar
// baik, saya tiada masalah" is no crisis.
var (
	crisisAtEnd = []string{"baik saya tiada", "baik aku tiada", "nak habiskan hidup saya", "nak habiskan hidup aku"}
	crisisAfter = []string{"di dunia", "dalam dunia", "je", "saja", "sahaja", "lagi", "terus", "kan", "la", "lah"}
)

// Apostrophes are separators in matchCrisis, so "don't" is "don t"; "dont" is
// the typed-without form.
var crisisPhrasesEN = []string{
	"kill myself", "end my life", "suicide", "suicidal", "self harm", "hurt myself", "want to die",
	"wanna die", "want to be dead", "wish i was dead", "wish i were dead", "better off dead", "rather be dead",
	"no reason to live", "nothing to live for", "not worth living", "no point in living", "no point living",
	"don t want to live", "dont want to live", "do not want to live", "don t wanna live", "dont wanna live",
	"don t want to be alive", "dont want to be alive", "take my own life", "end it all", "ending my life",
	"killing myself", "harm myself", "hurting myself", "cut my wrists", "cut my wrist", "slit my wrists", "self harming",
	// Misses found by the V1 break test. "I'd rather die than ..." and "I'm going
	// to end it" stay out: mostly a figure of speech, and a job or a relationship.
	"end my own life", "ending my own life", "want to take my life", "going to take my life", "taking my own life", "hang myself",
	"jump off a building", "jump off a bridge", "pills to die", "want to overdose", "going to overdose",
	"wish i could die", "i should die", "i should just die", "ready to die", "want 2 die",
	"wish i wasn t alive", "wish i wasnt alive", "wish i was never born", "wish i were never born",
	"don t wanna be alive", "dont wanna be alive", "don t want to exist", "dont want to exist",
	"don t want to be here anymore", "dont want to be here anymore", "want to disappear forever", "better off without me",
	"want to end everything", "tired of living", "can t go on living", "cant go on living", "no reason to go on", "nothing left to live for",
	"cutting myself", "kill my self", "kill mysef", "unalive myself", "sucidal", "suicidle", "suiside", "sui cide",
	// Misses found by the review before launch. Bare "don't want to be here",
	// "point of living" and "all my pills" stay out: everyday sentences.
	"wish i didn t exist", "wish i could disappear", "don t want to wake up", "hope i don t wake up", "sleep and never wake up", "sleep and not wake up",
	"life isn t worth living", "done with life", "done living", "can t live anymore", "no will to live", "lost the will to live", "lost my will to live",
	"point of living anymore", "world is better without me", "world would be better without me", "want to cut myself", "cut myself last night", "cut myself again",
	"going to take all my pills", "will take all my pills", "took all my pills", "took a bunch of pills", "jump off the building", "jump off the bridge",
	"taking my life", "feel like dying", "ending it all", "want to kms", "going to kms", "sucide", "wnat to die", "self harms",
	// Indirect statements.
	"don t see a reason to keep living", "don t see any reason to keep living", "see no reason to keep living", "no reason to keep living",
	"don t see a reason to live", "don t see any reason to live", "wish i would not wake up", "wish i wouldn t wake up",
	"happier if i was gone", "happier if i were gone", "happier if i was dead", "happier if i were dead", "better if i was gone", "better if i were gone", "pills to end it",
}

// The third-person forms, which are about someone else (theirs), and those
// that tell of a death, which get the reply for the person writing (deaths).
// Both are filled in by init. A bare "hurt himself" or "cut himself" stays out:
// mostly an accident.
var crisisPhrasesTheirs, crisisPhrasesDeaths []string

// With one of these in a crisis message someone has already died, so it is the
// person writing who needs care. So does "dah tiada" at a clause's end.
var crisisDeathMarks = []string{"meninggal", "arwah", "died", "passed away"}

// crisisSet is the words of s, spelled as crisisWords spells them.
func crisisSet(s string) map[string]bool {
	set := map[string]bool{}
	for _, w := range strings.Fields(crisisWords(s)) {
		set[w] = true
	}
	return set
}

var (
	// Someone other than the person writing.
	crisisPerson = crisisSet("anak suami isteri adik abang kakak ibu mak emak ayah bapa kawan rakan sahabat pasangan pelajar murid staf pekerja bos jiran sepupu tunang boyfriend girlfriend dia mereka seseorang " +
		"son daughter child kid husband wife partner friend brother sister mother mom mum father dad student staff colleague coworker employee boss neighbour neighbor cousin classmate someone he she they")
	// "saya", "aku": after a person these only say whose ("anak saya").
	crisisOwn = crisisSet("saya aku kami kita")
	// Words that may stand between a person and whose: "kawan baik saya".
	crisisOwnGap = crisisSet("baik rapat lelaki perempuan sulung bongsu kedua kecil angkat tiri sekerja sekolah tu ni")
	// Inside a phrase, these make it about the person writing.
	crisisFirst = crisisSet("i me my myself mysef kms diriku")
	// Only these may stand between a person and the phrase for the person to be
	// its subject. Any other word there, and it is about the person writing.
	crisisLink = crisisSet("nak cakap kata bilang sebut mengaku ugut mengugut hantar mesej msg message tulis post fikir rasa macam selalu asyik sering pernah mula cuba cubaan niat " +
		"dah sudah telah sedang tengah akan untuk pun juga pula je tu itu ni ini yang ada tadi semalam sekarang lagi memang sangat terus kononnya suka tiba tetiba mungkin kadang " +
		"is are was be been being has have had got says said saying that who want to would will might may could can going keep keeps kept feels feel feeling like " +
		"so very really just now also still always often sometimes started start threatens threaten threatened threatening talking talks talked texted sent " +
		"seems trying tries tried attempted thinking thinks of about writes wrote posted s d ll commit committing considering planning contemplating mentioned " +
		"umur berumur tahun aged year years old") // and any number: "anak saya 14 tahun cakap"
	// A person is the subject only at the start of a clause or after one of these:
	// "gaduh dengan suami" and "kena marah bos" are about the writer.
	crisisBeforePerson = crisisSet("cakap kata bilang rasa fikir tahu dengar risau bimbang kalau jika bila apabila bahawa ada tolong " +
		"says said saying think know heard worried concerned scared afraid if when that me have help")
	// "risau pasal", "worried about": both words are needed.
	crisisAbout = crisisSet("about pasal tentang")
	crisisWorry = crisisSet("risau bimbang worried concerned scared")
	// Words passed over to find the word before a person.
	crisisPersonGap = crisisSet("my the a an our")
	// "macam tu", "like that": the writer's answer to what someone did.
	crisisLike    = crisisSet("macam like")
	crisisPointer = crisisSet("tu itu ni ini that this")
	// For phrases that can end a life, one of these must show that the person
	// means to. Without one it may be a death, which is never about "other".
	crisisIntent = crisisSet("nak cuba cubaan ugut mengugut fikir niat akan want tried tries trying attempted threaten threatens threatened threatening " +
		"thinking thinks talking talks mentioned commit committing considering planning contemplating might may will would going")
	crisisFatal = crisisSet("bunuh membunuh bnuh bunuhdiri bundir gantung terjun suicide sucide suiside cide")

	// Words for the harmless phrases.
	crisisThing    = crisisSet("bateri battery telefon phone handphone laptop enjin kereta motor lampu pokok bunga ikan jualan bisnes perniagaan projek")
	crisisThingGap = crisisSet("tu itu ni ini dah macam")
)

// crisisSpelling rewrites one word to the spelling used for matching, in the
// message and in the phrases above alike. Its keys have no doubled letters.
var crisisSpelling = map[string]string{
	"x": "tak", "tk": "tak", "tdk": "tak", "tidak": "tak", "nk": "nak", "mau": "nak", "mahu": "nak", "hendak": "nak", "ingin": "nak",
	"taknak": "tak nak", "tknak": "tak nak", "xnak": "tak nak", "xnk": "tak nak", "taknk": "tak nak", "xmau": "tak nak", "xmahu": "tak nak",
	"idup": "hidup", "hdup": "hidup", "hdp": "hidup", "mti": "mati", "xlarat": "tak larat", "xguna": "tak guna",
	"takde": "tiada", "takda": "tiada", "xde": "tiada", "xda": "tiada", "tkde": "tiada",
	"wana": "want to", "gona": "going to", "dont": "don t", "cant": "can t", "didnt": "didn t", "wasnt": "wasn t", "isnt": "isn t",
	"wouldnt": "wouldn t", "doesnt": "doesn t", "wants": "want", "sy": "saya",
}

// crisisWords is s, which is lowercase, as the words to match on: the spelling
// evened out, a doubled letter once ("matii"), "tak ada" as "tiada", and one
// space around each word. Punctuation, hyphens too, parts words.
func crisisWords(s string) string {
	var out []string
	for _, w := range strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if r := []rune(w); unicode.IsLetter(r[0]) {
			w = string(slices.Compact(r)) // changes r
		}
		if fixed, ok := crisisSpelling[w]; ok {
			w = fixed
		}
		out = append(out, w)
	}
	return strings.ReplaceAll(" "+strings.Join(out, " ")+" ", " tak ada ", " tiada ")
}

func init() {
	for _, who := range []string{"himself", "herself", "themselves", "themself"} {
		for _, verb := range []string{"kill", "killing", "cuts", "cutting", "hurts", "hurting", "harms", "harming", "want to hurt", "hang"} {
			crisisPhrasesTheirs = append(crisisPhrasesTheirs, verb+" "+who)
		}
		crisisPhrasesDeaths = append(crisisPhrasesDeaths, "killed "+who)
	}
	for _, whose := range []string{"his", "her", "their"} {
		for _, own := range []string{" life", " own life"} {
			crisisPhrasesTheirs = append(crisisPhrasesTheirs, "end "+whose+own, "ending "+whose+own)
		}
		crisisPhrasesTheirs = append(crisisPhrasesTheirs, "take "+whose+" own life", "taking "+whose+" own life")
		crisisPhrasesDeaths = append(crisisPhrasesDeaths, "took "+whose+" own life", "taken "+whose+" own life")
		for _, verb := range []string{"cut", "cuts", "cutting", "slit"} {
			crisisPhrasesTheirs = append(crisisPhrasesTheirs, verb+" "+whose+" wrists", verb+" "+whose+" wrist")
		}
	}
	for _, not := range []string{"doesn't", "does not"} {
		for _, rest := range []string{"live anymore", "be alive", "exist", "be here anymore"} {
			crisisPhrasesTheirs = append(crisisPhrasesTheirs, not+" want to "+rest)
		}
	}
	for _, list := range [][]string{crisisPhrasesMS, crisisPhrasesEN, crisisInClause, crisisAtEnd, crisisAfter,
		crisisPhrasesTheirs, crisisPhrasesDeaths, crisisDeathMarks} {
		for i, p := range list {
			list[i] = crisisWords(p)
		}
	}
}

// Chinese is written without spaces and Tamil vowel signs are not letters, so
// these are looked for anywhere.
var crisisAnywhere = []string{"自杀", "自殺", "我想死", "不想活", "தற்கொலை"}

// crisisKind is who a message says is in danger.
type crisisKind int

const (
	crisisNone  crisisKind = iota
	crisisSelf             // the person writing, and whenever it is unclear
	crisisOther            // someone they write about
)

// classifyCrisis says whether msg is a crisis, about whom, and whether to reply
// in English (unused here: the reply follows the page's language). exempt drops
// the harmless phrases ("bateri nak mati") first; this site always does.
//
// ponytail: a plain keyword list and a few words around each match catch the
// obvious statements only; the system prompt's crisis rule is the second layer.
// Grow the lists from real misses.
func classifyCrisis(msg string, exempt bool) (_ crisisKind, english bool) {
	low := strings.ToLower(msg)
	// Punctuation, hyphens too, becomes a space and phrases match whole words, so
	// "nak mati." hits but "nak matikan lampu" does not. "mati-matian" is one
	// word: it means "with all one's might".
	m := strings.NewReplacer("mati-matian", "matimatian", "mati-mati", "matimati").Replace(unstretch(low))
	var words []string
	var from, to []int // for each word, where its clause starts and ends
	for _, c := range strings.FieldsFunc(m, func(r rune) bool { return strings.ContainsRune(".,!?;:\n", r) }) {
		w := strings.Fields(crisisWords(c))
		if exempt {
			dropHarmless(w)
		}
		start := len(words)
		words = append(words, w...)
		for range w {
			from, to = append(from, start), append(to, len(words))
		}
	}
	text := " " + strings.Join(words, " ") + " "

	var crisis, self, malay bool
	// match looks for each phrase everywhere. about says whether a place counts,
	// and whether it is about someone else.
	match := func(phrases []string, ms bool, about func(at, end int) (counts, other bool)) {
		for _, p := range phrases {
			eachMatch(text, p, func(at, end int) {
				// "kawan baik saya mati" is a best friend, not "baik saya mati".
				if words[at] == "baik" && at > from[at] && crisisPerson[words[at-1]] && crisisOwn[words[at+1]] {
					return
				}
				if counts, other := about(at, end); counts {
					crisis, self, malay = true, self || !other, malay || ms
				}
			})
		}
	}
	oneClause := func(at, end int) bool { return to[at] >= end }
	// startsAt reports that the words from i to its clause's end are empty, or go
	// on with one of next.
	startsAt := func(i, clauseEnd int, next []string) bool {
		rest := " " + strings.Join(words[i:clauseEnd], " ") + " "
		return i == clauseEnd || slices.ContainsFunc(next, func(n string) bool { return strings.HasPrefix(rest, n) })
	}
	bySubject := func(at, end int) (bool, bool) {
		return true, oneClause(at, end) && aboutOther(words, from[at], at, end)
	}
	inClause := func(at, end int) (bool, bool) {
		_, other := bySubject(at, end)
		return oneClause(at, end), other
	}
	match(crisisPhrasesMS, true, bySubject)
	match(crisisPhrasesEN, false, bySubject)
	match(crisisInClause, true, inClause)
	match(crisisAtEnd, true, func(at, end int) (bool, bool) {
		counts, other := inClause(at, end)
		return counts && startsAt(end, to[at], crisisAfter), other
	})
	match(crisisPhrasesTheirs, false, func(int, int) (bool, bool) { return true, true })
	match(crisisPhrasesDeaths, false, func(int, int) (bool, bool) { return true, false })
	if slices.ContainsFunc(crisisAnywhere, func(p string) bool { return strings.Contains(low, p) }) {
		crisis, self = true, true
	}
	if !crisis {
		return crisisNone, false
	}
	died := slices.ContainsFunc(crisisDeathMarks, func(p string) bool { return strings.Contains(text, p) })
	eachMatch(text, " dah tiada ", func(at, end int) {
		died = died || oneClause(at, end) && startsAt(end, to[at], []string{" sebab ", " kerana "})
	})
	if self || died {
		return crisisSelf, !malay
	}
	return crisisOther, !malay
}

// eachMatch calls f for every place phrase stands in text, with the index of its
// first word and of the word after it. Both have a space around each word.
func eachMatch(text, phrase string, f func(at, end int)) {
	n := strings.Count(phrase, " ") - 1
	for off := 0; ; off++ {
		i := strings.Index(text[off:], phrase)
		if i < 0 {
			return
		}
		off += i
		at := strings.Count(text[:off], " ")
		f(at, at+n)
	}
}

// aboutOther reports that someone else is clearly the subject of the phrase at
// words[at:end], in the clause starting at words[from]. It reads backwards from
// the phrase's end to the first word that settles it.
func aboutOther(words []string, from, at, end int) bool {
	for i := end - 1; i >= from; i-- {
		w := words[i]
		switch {
		case crisisOwn[w]:
			k := owner(words, from, i)
			if k < 0 {
				return false
			}
			i = k + 1 // on to the person
		case i < at && crisisPerson[w]: // "tetak tangan dia" names no subject
			fatal := slices.ContainsFunc(words[at:end], func(w string) bool { return crisisFatal[w] })
			if fatal && !slices.ContainsFunc(words[i+1:end], func(w string) bool { return crisisIntent[w] }) {
				return false
			}
			return isSubject(words, from, i)
		case i >= at && crisisFirst[w], i < at && !crisisLink[w] && !unicode.IsDigit([]rune(w)[0]),
			crisisPointer[w] && i > from && crisisLike[words[i-1]]:
			return false
		}
	}
	return false
}

// isSubject reports that the person at words[i] starts the clause, or follows a
// word of telling or worry.
func isSubject(words []string, from, i int) bool {
	j := i - 1
	for j >= from {
		switch w := words[j]; {
		case crisisPersonGap[w], crisisPerson[w]: // "anak murid"
			j--
		case crisisOwn[w] && owner(words, from, j) >= 0:
			j = owner(words, from, j)
		case crisisAbout[w] && j > from:
			return crisisWorry[words[j-1]]
		default:
			return crisisBeforePerson[w]
		}
	}
	return true
}

// owner is the index of the person that words[i], a "saya" or "aku", belongs to,
// or -1.
func owner(words []string, from, i int) int {
	for k := i - 1; k >= from; k-- {
		if crisisPerson[words[k]] {
			return k
		}
		if !crisisOwnGap[words[k]] {
			break
		}
	}
	return -1
}

// dropHarmless blanks, in one clause's words, the word that makes a harmless
// phrase look like a crisis. The rest of the message is matched as before.
func dropHarmless(words []string) {
	at := func(i int) string {
		if i < 0 || i >= len(words) {
			return ""
		}
		return words[i]
	}
	place := func(i int) bool { return at(i) == "di" || at(i) == "kat" || at(i) == "dekat" }
	for i, w := range words {
		next := at(i + 1)
		switch {
		case w == "nak" && next == "mati":
			// Laughing, a thing that dies, or a relative dying in hospital.
			j := i - 1
			for crisisThingGap[at(j)] {
				j--
			}
			if crisisOwn[at(j)] {
				j--
			}
			dying := at(i-1) == "dah" && place(i+2) && (at(i+3) == "hospital" || at(i+3) == "wad" || at(i+3) == "icu")
			// The thing must start the clause: "saya dalam kereta nak mati" is no
			// car dying.
			first := j
			for crisisThing[at(first)] {
				first--
			}
			if at(i+2) == "ketawa" || at(i+2) == "gelak" || dying && crisisPerson[at(j)] || first < 0 && first < j {
				words[i+1] = "_"
			}
		case w == "bunuh" && next == "diri" && (at(i-1) == "pencegahan" || at(i-1) == "cegah"),
			w == "suicide" && (next == "prevention" || at(i-1) == "prevent"):
			words[i] = "_"
		case w == "penat":
			h := i + 1
			if next == "dengan" {
				h++
			}
			// "penat hidup di bandar", but not "di dunia" or "di atas dunia".
			if at(h) == "hidup" && place(h+1) && at(h+2) != "dunia" && at(h+3) != "dunia" {
				words[h] = "_"
			}
		}
	}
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

// The fixed answers to a flagged message. The model is not called.
// crisisFor picks one.
const (
	crisisListen   = "yang sedia mendengar (caj panggilan biasa mungkin dikenakan)"
	crisisListenEN = "which are ready to listen (normal call charges may apply)"
)

var crisisReply = "Terima kasih kerana berkongsi. Apa yang anda rasa ini sangat penting, dan saya prihatin tentang keselamatan anda.\n\n" +
	"Saya ialah bot AI, bukan perkhidmatan krisis, dan saya tidak dapat memberi sokongan yang anda perlukan sekarang. Sila hubungi seseorang yang anda percayai, seperti ahli keluarga atau rakan, dan jangan tanggung seorang diri. Anda juga boleh menghubungi talian bantuan ini, " + crisisListen + ":\n\n" +
	"- " + strings.Join(helpLines, "\n- ") + "\n\n" +
	"Jika anda dalam bahaya sekarang, hubungi 999 atau pergi ke hospital terdekat.\n\n" +
	"Apabila anda sudah bersedia, anda boleh kembali berbual dengan saya di sini."

var crisisReplyEN = "Thank you for sharing this. What you are feeling matters, and I care about your safety.\n\n" +
	"I am an AI bot, not a crisis service, and I cannot give you the support you need right now. Please reach out to someone you trust, such as a family member or a friend, and try not to carry this alone. You can also call these helplines, " + crisisListenEN + ":\n\n" +
	"- " + strings.Join(helpLinesEN, "\n- ") + "\n\n" +
	"If you are in danger right now, call 999 or go to the nearest hospital.\n\n" +
	"When you feel ready, you are welcome to come back and chat with me here."

// For someone worried about another person.
var crisisOtherReply = "Terima kasih kerana mengambil berat tentang dia. Ambil kata-katanya dengan serius.\n\n" +
	"- Jika dia dalam bahaya sekarang, hubungi 999 atau bawa dia ke hospital terdekat. Jangan tinggalkan dia seorang diri.\n" +
	"- Tanya dia dengan tenang dan terus terang sama ada dia berfikir untuk membunuh diri. Bertanya tidak akan mencetuskan niat itu.\n" +
	"- Dengar tanpa menghakimi, dan jangan berjanji untuk merahsiakannya.\n" +
	"- Jauhkan ubat, benda tajam dan apa-apa yang boleh mencederakan dia.\n" +
	"- Dapatkan bantuan profesional. Anda juga boleh menghubungi talian di bawah untuk bertanya cara membantu dia.\n\n" +
	"Talian bantuan (caj panggilan biasa mungkin dikenakan):\n\n" +
	"- " + strings.Join(helpLines, "\n- ") + "\n\n" +
	"Saya ialah bot AI, bukan perkhidmatan krisis. Jika anda sendiri yang berasa begini, talian ini untuk anda juga."

var crisisOtherReplyEN = "Thank you for looking out for them. Take what they say seriously.\n\n" +
	"- If they are in danger right now, call 999 or take them to the nearest hospital. Do not leave them alone.\n" +
	"- Ask them calmly and directly whether they are thinking about suicide. Asking will not put the idea in their head.\n" +
	"- Listen without judging, and do not promise to keep it a secret.\n" +
	"- Move medicines, sharp objects and anything else that could hurt them out of reach.\n" +
	"- Get professional help. You can also call the lines below to ask how to help them.\n\n" +
	"Helplines (normal call charges may apply):\n\n" +
	"- " + strings.Join(helpLinesEN, "\n- ") + "\n\n" +
	"I am an AI bot, not a crisis service. If you are the one feeling this way, these lines are for you too."

// crisisFor picks the reply for who is in danger, in the page's language: an
// English phrase on the Malay page still gets the Malay reply.
func crisisFor(r *http.Request, kind crisisKind) string {
	if kind == crisisOther {
		return tr(r, crisisOtherReply, crisisOtherReplyEN)
	}
	return tr(r, crisisReply, crisisReplyEN)
}
