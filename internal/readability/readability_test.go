package readability

import (
	"testing"
)

func TestSyllables(t *testing.T) {
	cases := []struct{ word string; want int }{
		{"", 0},
		{"cat", 1},
		{"dog", 1},
		{"the", 1},
		{"be", 1},
		{"rhythm", 1},
		{"education", 4},
		{"beautiful", 3},
		{"walked", 1},
		{"complicated", 4},
	}
	for _, c := range cases {
		if got := syllables(c.word); got != c.want {
			t.Errorf("syllables(%q) = %d, want %d", c.word, got, c.want)
		}
	}
}

func TestCountSentences(t *testing.T) {
	cases := []struct{ text string; want int }{
		{"no punctuation", 1},
		{"One sentence.", 1},
		{"One. Two. Three.", 3},
		{"Hello! Are you there? Yes.", 3},
	}
	for _, c := range cases {
		if got := countSentences(c.text); got != c.want {
			t.Errorf("countSentences(%q) = %d, want %d", c.text, got, c.want)
		}
	}
}

func TestTokenise(t *testing.T) {
	cases := []struct{ text string; want []string }{
		{"", nil},
		{"Hello, world!", []string{"hello", "world"}},
		{"well-known", []string{"well-known"}},
		{"123 abc", []string{"abc"}},
	}
	for _, c := range cases {
		got := tokenise(c.text)
		if len(got) != len(c.want) {
			t.Errorf("tokenise(%q) = %v, want %v", c.text, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("tokenise(%q)[%d] = %q, want %q", c.text, i, got[i], c.want[i])
			}
		}
	}
}

func TestFleschLabel(t *testing.T) {
	cases := []struct{ score float64; want string }{
		{95, "Very Easy"},
		{85, "Easy"},
		{75, "Fairly Easy"},
		{65, "Standard"},
		{55, "Fairly Difficult"},
		{40, "Difficult"},
		{20, "Very Confusing"},
	}
	for _, c := range cases {
		if got := FleschLabel(c.score); got != c.want {
			t.Errorf("FleschLabel(%v) = %q, want %q", c.score, got, c.want)
		}
	}
}

func TestAnalyseEmpty(t *testing.T) {
	m := Analyse("")
	if m.Words != 0 || m.Sentences != 0 {
		t.Errorf("expected zero metrics for empty input, got %+v", m)
	}
}

func TestAnalyseWordAndSentenceCounts(t *testing.T) {
	m := Analyse("The cat sat. The dog ran.")
	if m.Sentences != 2 {
		t.Errorf("Sentences = %d, want 2", m.Sentences)
	}
	if m.Words != 6 {
		t.Errorf("Words = %d, want 6", m.Words)
	}
}
