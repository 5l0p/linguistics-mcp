package spelling

import (
	"testing"
)

func TestNormalise_WordMap(t *testing.T) {
	cases := []struct{ british, american string }{
		{"colour", "color"},
		{"theatre", "theater"},
		{"grey", "gray"},
		{"licence", "license"},
		{"programme", "program"},
		{"aluminium", "aluminum"},
		{"aeroplane", "airplane"},
	}
	for _, c := range cases {
		am, note := Normalise(c.british)
		if am != c.american {
			t.Errorf("Normalise(%q) american = %q, want %q", c.british, am, c.american)
		}
		if note == "" {
			t.Errorf("Normalise(%q) note should be non-empty", c.british)
		}
	}
}

func TestNormalise_SuffixOur(t *testing.T) {
	cases := []struct{ british, american string }{
		{"honour", "honor"},
		{"flavour", "flavor"},
		{"valour", "valor"},
	}
	for _, c := range cases {
		am, _ := Normalise(c.british)
		if am != c.american {
			t.Errorf("Normalise(%q) = %q, want %q", c.british, am, c.american)
		}
	}
}

func TestNormalise_SuffixOurGuard(t *testing.T) {
	// These should NOT be converted: -our is not a detachable suffix.
	for _, w := range []string{"tour", "pour", "four", "your", "hour"} {
		am, note := Normalise(w)
		if note != "" {
			t.Errorf("Normalise(%q) should not convert, got %q", w, am)
		}
	}
}

func TestNormalise_SuffixIse(t *testing.T) {
	cases := []struct{ british, american string }{
		{"organise", "organize"},
		{"hospitalise", "hospitalize"},
		{"normalise", "normalize"},
	}
	for _, c := range cases {
		am, _ := Normalise(c.british)
		if am != c.american {
			t.Errorf("Normalise(%q) = %q, want %q", c.british, am, c.american)
		}
	}
}

func TestNormalise_IseExceptions(t *testing.T) {
	for _, w := range []string{"advertise", "surprise", "exercise", "advise", "revise"} {
		_, note := Normalise(w)
		if note != "" {
			t.Errorf("Normalise(%q) should not convert -ise exception", w)
		}
	}
}

func TestNormalise_SuffixYse(t *testing.T) {
	am, _ := Normalise("paralyse")
	if am != "paralyze" {
		t.Errorf("Normalise(paralyse) = %q, want paralyze", am)
	}
}

func TestNormalise_SuffixOgue(t *testing.T) {
	am, _ := Normalise("monologue")
	if am != "monolog" {
		t.Errorf("Normalise(monologue) = %q, want monolog", am)
	}
}

func TestNormalise_SuffixRe(t *testing.T) {
	cases := []struct{ british, american string }{
		{"centre", "center"},
		{"fibre", "fiber"},
		{"metre", "meter"},
	}
	for _, c := range cases {
		am, _ := Normalise(c.british)
		if am != c.american {
			t.Errorf("Normalise(%q) = %q, want %q", c.british, am, c.american)
		}
	}
}

func TestNormalise_NoConversion(t *testing.T) {
	for _, w := range []string{"cat", "dog", "run", "table"} {
		am, note := Normalise(w)
		if note != "" {
			t.Errorf("Normalise(%q) should not convert, got note %q", w, note)
		}
		if am != w {
			t.Errorf("Normalise(%q) = %q, want unchanged", w, am)
		}
	}
}

func TestNormalise_CaseInsensitive(t *testing.T) {
	am, note := Normalise("COLOUR")
	if am != "color" {
		t.Errorf("Normalise(COLOUR) = %q, want color", am)
	}
	if note == "" {
		t.Error("Normalise(COLOUR) note should be non-empty")
	}
}
