// Package readability computes standard readability metrics for English text.
// All algorithms are purely arithmetic — no external data required.
package readability

import (
	"math"
	"strings"
	"unicode"
)

// Metrics holds all computed scores for a passage.
type Metrics struct {
	// Flesch Reading Ease: 0–100, higher = easier.
	// ~90 = very easy (comic books), ~30 = very difficult (academic journals).
	FleschReadingEase float64

	// Flesch-Kincaid Grade Level: US school grade equivalent (e.g. 8.0 = 8th grade).
	FleschKincaidGrade float64

	// Gunning Fog Index: years of formal education needed to understand on first read.
	GunningFog float64

	// Automated Readability Index: US grade level.
	ARI float64

	// Coleman-Liau Index: US grade level.
	ColemanLiau float64

	// Raw counts.
	Sentences int
	Words     int
	Syllables int
	Chars     int // letters only (no spaces/punctuation), used by ARI/Coleman-Liau
	ComplexWords int // words with 3+ syllables (for Gunning Fog)
}

// Analyse computes readability metrics for text.
func Analyse(text string) Metrics {
	sents := countSentences(text)
	words := tokenise(text)
	if len(words) == 0 || sents == 0 {
		return Metrics{}
	}

	totalSyllables := 0
	totalChars := 0
	complexWords := 0
	for _, w := range words {
		s := syllables(w)
		totalSyllables += s
		totalChars += len([]rune(w))
		if s >= 3 {
			complexWords++
		}
	}

	nW := float64(len(words))
	nS := float64(sents)
	nSyl := float64(totalSyllables)
	nCh := float64(totalChars)
	nCW := float64(complexWords)

	asl := nW / nS   // average sentence length
	asw := nSyl / nW // average syllables per word

	fre := 206.835 - 1.015*asl - 84.6*asw
	fkg := 0.39*asl + 11.8*asw - 15.59
	fog := 0.4 * (asl + 100*(nCW/nW))
	ari := 4.71*(nCh/nW) + 0.5*asl - 21.43
	cli := 5.89*(nCh/nW) - 0.3*(nS/nW)*100 - 15.8 // Coleman-Liau

	return Metrics{
		FleschReadingEase:  round2(fre),
		FleschKincaidGrade: round2(fkg),
		GunningFog:         round2(fog),
		ARI:                round2(ari),
		ColemanLiau:        round2(cli),
		Sentences:          sents,
		Words:              len(words),
		Syllables:          totalSyllables,
		Chars:              totalChars,
		ComplexWords:       complexWords,
	}
}

// FleschLabel returns a human-readable label for a Flesch Reading Ease score.
func FleschLabel(score float64) string {
	switch {
	case score >= 90:
		return "Very Easy"
	case score >= 80:
		return "Easy"
	case score >= 70:
		return "Fairly Easy"
	case score >= 60:
		return "Standard"
	case score >= 50:
		return "Fairly Difficult"
	case score >= 30:
		return "Difficult"
	default:
		return "Very Confusing"
	}
}

// tokenise splits text into lowercase word tokens (letters/hyphens only).
func tokenise(text string) []string {
	var words []string
	var cur strings.Builder
	for _, r := range text {
		if unicode.IsLetter(r) || r == '-' {
			cur.WriteRune(unicode.ToLower(r))
		} else if cur.Len() > 0 {
			w := strings.Trim(cur.String(), "-")
			if w != "" {
				words = append(words, w)
			}
			cur.Reset()
		}
	}
	if cur.Len() > 0 {
		if w := strings.Trim(cur.String(), "-"); w != "" {
			words = append(words, w)
		}
	}
	return words
}

// countSentences counts sentence-ending punctuation (.  !  ?).
// Falls back to 1 if none found so division never blows up.
func countSentences(text string) int {
	n := 0
	for _, r := range text {
		if r == '.' || r == '!' || r == '?' {
			n++
		}
	}
	if n == 0 {
		return 1
	}
	return n
}

// syllables estimates the syllable count for a single lowercase word using
// a vowel-run heuristic with common suffix/prefix adjustments.
// Accurate to within ±1 for most English words.
func syllables(word string) int {
	if len(word) == 0 {
		return 0
	}
	word = strings.ToLower(word)

	// Remove trailing silent 'e' (but not "the", "be", "me", "he", "she", "we").
	if len(word) > 2 && word[len(word)-1] == 'e' {
		switch word {
		case "the", "be", "me", "he", "she", "we", "ye":
			// keep as-is
		default:
			word = word[:len(word)-1]
		}
	}

	const vowels = "aeiouy"
	count := 0
	prevVowel := false
	for _, r := range word {
		isVowel := strings.ContainsRune(vowels, r)
		if isVowel && !prevVowel {
			count++
		}
		prevVowel = isVowel
	}

	// Common suffix adjustments.
	switch {
	case strings.HasSuffix(word, "tion") || strings.HasSuffix(word, "sion"):
		// already counted correctly most of the time
	case strings.HasSuffix(word, "le") && len(word) > 2:
		if !strings.ContainsRune(vowels, rune(word[len(word)-3])) {
			count++ // "bottle" → bot-tle
		}
	case strings.HasSuffix(word, "ed") && len(word) > 3:
		if !strings.ContainsAny(string(word[len(word)-3]), "td") {
			count-- // "walked" loses the -ed syllable
		}
	}

	if count < 1 {
		return 1
	}
	return count
}

func round2(f float64) float64 {
	return math.Round(f*100) / 100
}
