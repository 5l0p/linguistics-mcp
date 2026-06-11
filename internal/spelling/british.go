// Package spelling normalises British English spellings to their American
// equivalents so lookups against WordNet (which uses American English) succeed.
package spelling

import (
	"strings"
	"unicode"
)

// Normalise returns the American spelling of word, and a non-empty note when
// a conversion was applied. If word is already American (or unknown), note is "".
func Normalise(word string) (american, note string) {
	lower := strings.ToLower(word)

	// Check explicit word map first (highest priority).
	if am, ok := wordMap[lower]; ok {
		return am, lower
	}

	// Apply systematic suffix rules.
	if am, ok := applySuffixRules(lower); ok {
		return am, lower
	}

	return lower, ""
}

// applySuffixRules converts common British suffixes to American equivalents.
// Returns the converted form and true if a rule matched.
func applySuffixRules(w string) (string, bool) {
	// -our → -or  (colour→color, honour→honor, favour→favor …)
	// Guard: don't convert words like "tour", "pour", "four", "your", "hour"
	// where -our is not a detachable suffix.
	if strings.HasSuffix(w, "our") {
		stem := w[:len(w)-3]
		if len(stem) >= 2 && isConsonant(rune(stem[len(stem)-1])) {
			return stem + "or", true
		}
	}

	// -iour → -ior (behaviour→behavior, saviour→savior)
	if strings.HasSuffix(w, "iour") {
		return w[:len(w)-4] + "ior", true
	}

	// -ise → -ize (realise→realize, organise→organize)
	// Exclude words that genuinely end in -ise (e.g. advertise, surprise, exercise)
	// by requiring a root that makes sense; in practice the list below covers exceptions.
	if strings.HasSuffix(w, "ise") && !iseExceptions[w] {
		return w[:len(w)-3] + "ize", true
	}

	// -yse → -yze (analyse→analyze, paralyse→paralyze)
	if strings.HasSuffix(w, "yse") {
		return w[:len(w)-3] + "yze", true
	}

	// -ogue → -og (catalogue→catalog, analogue→analog, dialogue→dialog)
	if strings.HasSuffix(w, "ogue") {
		return w[:len(w)-4] + "og", true
	}

	// -re → -er for nouns/adjectives where it's a suffix
	// (centre→center, theatre→theater, fibre→fiber, metre→meter, litre→liter)
	if strings.HasSuffix(w, "re") && reWords[w] {
		return w[:len(w)-2] + "er", true
	}

	// -ll + suffix → -l + suffix  (travelled→traveled, cancelled→canceled)
	// Handled via wordMap for common forms; systemic rule is risky.

	return "", false
}

func isConsonant(r rune) bool {
	return unicode.IsLetter(r) && !strings.ContainsRune("aeiou", unicode.ToLower(r))
}

// iseExceptions: words ending in -ise that are NOT -ize cognates.
var iseExceptions = map[string]bool{
	"advertise": true, "advise": true, "arise": true, "chastise": true,
	"circumcise": true, "comprise": true, "compromise": true, "despise": true,
	"devise": true, "disguise": true, "enterprise": true, "excise": true,
	"exercise": true, "expertise": true, "franchise": true, "guise": true,
	"improvise": true, "incise": true, "merchandise": true, "otherwise": true,
	"premise": true, "precise": true, "promise": true, "prise": true,
	"reprise": true, "revise": true, "rise": true, "supervise": true,
	"surmise": true, "surprise": true, "televise": true, "wise": true,
}

// reWords: British -re words that become -er in American English.
var reWords = map[string]bool{
	"acre": false, // acre stays acre
	"cadre": false,
	"centre": true, "centimetre": true, "kilometre": true, "litre": true,
	"lustre": true, "manoeuvre": false, // handled in wordMap
	"meagre": true, "metre": true, "mitre": true,
	"ochre": true, "sceptre": true, "sepulchre": true,
	"spectre": true, "theatre": true, "fibre": true,
	"sabre": true, "sombre": true, "calibre": true,
	"mediocre": false, // mediocre is the same in both
}

// wordMap: direct British→American word pairs for irregular cases.
var wordMap = map[string]string{
	// Miscellaneous
	"aeroplane":    "airplane",
	"ageing":       "aging",
	"aluminium":    "aluminum",
	"analyse":      "analyze",
	"anaemia":      "anemia",
	"anaesthetic":  "anesthetic",
	"anaesthetist": "anesthetist",
	"artefact":     "artifact",
	"axe":          "ax",
	"behaviour":    "behavior",
	"behaviours":   "behaviors",
	"burnt":        "burned",
	"catalogue":    "catalog",
	"catalyse":     "catalyze",
	"cheque":       "check",
	"cheques":      "checks",
	"colour":       "color",
	"colours":      "colors",
	"coloured":     "colored",
	"colouring":    "coloring",
	"colourful":    "colorful",
	"defence":      "defense",
	"defences":     "defenses",
	"diarrhoea":    "diarrhea",
	"dialogue":     "dialog",
	"dialogues":    "dialogs",
	"draught":      "draft",
	"draughts":     "drafts",
	"dreamt":       "dreamed",
	"encyclopaedia": "encyclopedia",
	"enquire":      "inquire",
	"enquiry":      "inquiry",
	"enrol":        "enroll",
	"favour":       "favor",
	"favours":      "favors",
	"favoured":     "favored",
	"favourite":    "favorite",
	"favourites":   "favorites",
	"fibre":        "fiber",
	"fibres":       "fibers",
	"flavour":      "flavor",
	"flavours":     "flavors",
	"foetus":       "fetus",
	"fulfil":       "fulfill",
	"grey":         "gray",
	"greys":        "grays",
	"harbour":      "harbor",
	"honour":       "honor",
	"honours":      "honors",
	"honoured":     "honored",
	"honourable":   "honorable",
	"humour":       "humor",
	"humours":      "humors",
	"humorous":     "humorous", // same
	"jewellery":    "jewelry",
	"kerb":         "curb",
	"kerbs":        "curbs",
	"labour":       "labor",
	"labours":      "labors",
	"laboured":     "labored",
	"learnt":       "learned",
	"licence":      "license", // noun; verb "license" is same in both
	"litre":        "liter",
	"litres":       "liters",
	"lustre":       "luster",
	"manoeuvre":    "maneuver",
	"manoeuvres":   "maneuvers",
	"mould":        "mold",
	"moulds":       "molds",
	"mouldy":       "moldy",
	"neighbour":    "neighbor",
	"neighbours":   "neighbors",
	"neighbourhood": "neighborhood",
	"offence":      "offense",
	"offences":     "offenses",
	"pyjamas":      "pajamas",
	"paralyse":     "paralyze",
	"plough":       "plow",
	"ploughs":      "plows",
	"practise":     "practice", // verb; "practice" is both noun+verb in American
	"pretence":     "pretense",
	"programme":    "program",
	"programmes":   "programs",
	"realise":      "realize",
	"recognise":    "recognize",
	"rumour":       "rumor",
	"rumours":      "rumors",
	"savour":       "savor",
	"sceptic":      "skeptic",
	"sceptics":     "skeptics",
	"sceptical":    "skeptical",
	"scepticism":   "skepticism",
	"smelt":        "smelled",
	"speciality":   "specialty",
	"spoilt":       "spoiled",
	"theatre":      "theater",
	"theatres":     "theaters",
	"tyre":         "tire",
	"tyres":        "tires",
	"valour":       "valor",
	"vapour":       "vapor",
	"vapours":      "vapors",
	"vigour":       "vigor",
	"woollen":      "woolen",
}
