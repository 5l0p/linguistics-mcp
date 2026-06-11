package wordnet

import (
	"testing"
)

// buildTestDB constructs a minimal synthetic DB for testing without needing
// WordNet data files on disk.
//
// Synsets:
//   n/1  entity   (root noun)
//   n/2  animal   → hypernym n/1
//   n/3  dog,canine → hypernym n/2
//   n/4  cat      → hypernym n/2
//   a/10 good     ←antonym→ a/11 bad
func buildTestDB() *DB {
	entity := &Synset{Offset: 1, POS: Noun, Words: []string{"entity"}, Gloss: "the most abstract thing"}
	animal := &Synset{Offset: 2, POS: Noun, Words: []string{"animal"}, Gloss: "a living organism",
		Ptrs: []Pointer{{Symbol: "@", TargetOffset: 1, TargetPOS: Noun}}}
	dog := &Synset{Offset: 3, POS: Noun, Words: []string{"dog", "canine"}, Gloss: "a domesticated mammal",
		Ptrs: []Pointer{{Symbol: "@", TargetOffset: 2, TargetPOS: Noun}}}
	cat := &Synset{Offset: 4, POS: Noun, Words: []string{"cat"}, Gloss: "a small domesticated mammal",
		Ptrs: []Pointer{{Symbol: "@", TargetOffset: 2, TargetPOS: Noun}}}
	good := &Synset{Offset: 10, POS: Adjective, Words: []string{"good"}, Gloss: "having positive qualities",
		Ptrs: []Pointer{{Symbol: "!", TargetOffset: 11, TargetPOS: Adjective, SourceWord: 1, TargetWord: 1}}}
	bad := &Synset{Offset: 11, POS: Adjective, Words: []string{"bad"}, Gloss: "having negative qualities",
		Ptrs: []Pointer{{Symbol: "!", TargetOffset: 10, TargetPOS: Adjective, SourceWord: 1, TargetWord: 1}}}

	db := &DB{
		synsets: map[POS]map[int64]*Synset{
			Noun:      {1: entity, 2: animal, 3: dog, 4: cat},
			Adjective: {10: good, 11: bad},
		},
		index: map[string][]*Synset{
			"entity":  {entity},
			"animal":  {animal},
			"dog":     {dog},
			"canine":  {dog},
			"cat":     {cat},
			"good":    {good},
			"bad":     {bad},
		},
	}
	return db
}

func TestDefine(t *testing.T) {
	db := buildTestDB()
	defs, err := db.Define("dog", "")
	if err != nil || len(defs) == 0 {
		t.Fatalf("Define(dog) err=%v defs=%v", err, defs)
	}
	if defs[0].Definition != "a domesticated mammal" {
		t.Errorf("definition = %q", defs[0].Definition)
	}
}

func TestDefine_POSFilter(t *testing.T) {
	db := buildTestDB()
	defs, _ := db.Define("dog", "verb")
	if len(defs) != 0 {
		t.Errorf("expected no results for dog/verb, got %v", defs)
	}
}

func TestDefine_Unknown(t *testing.T) {
	db := buildTestDB()
	defs, err := db.Define("xyz", "")
	if err != nil || len(defs) != 0 {
		t.Errorf("expected nil for unknown word, got err=%v defs=%v", err, defs)
	}
}

func TestSynonyms(t *testing.T) {
	db := buildTestDB()
	groups, _ := db.Synonyms("dog", "")
	if len(groups) == 0 {
		t.Fatal("expected synonym group for dog/canine")
	}
	words := groups[0].Words
	found := false
	for _, w := range words {
		if w == "canine" {
			found = true
		}
	}
	if !found {
		t.Errorf("canine not in synonyms: %v", words)
	}
}

func TestSynonyms_SingleWordSynset(t *testing.T) {
	db := buildTestDB()
	groups, _ := db.Synonyms("cat", "")
	// cat is the only word in its synset, so no synonym groups
	if len(groups) != 0 {
		t.Errorf("expected no synonym groups for single-word synset, got %v", groups)
	}
}

func TestAntonyms(t *testing.T) {
	db := buildTestDB()
	ants, err := db.Antonyms("good", "")
	if err != nil || len(ants) == 0 {
		t.Fatalf("Antonyms(good) err=%v ants=%v", err, ants)
	}
	if ants[0].Word != "bad" {
		t.Errorf("antonym = %q, want bad", ants[0].Word)
	}
}

func TestHypernyms(t *testing.T) {
	db := buildTestDB()
	groups, err := db.Hypernyms("dog", "")
	if err != nil || len(groups) == 0 {
		t.Fatalf("Hypernyms(dog) err=%v groups=%v", err, groups)
	}
	found := false
	for _, g := range groups {
		for _, r := range g.Related {
			for _, w := range r.Words {
				if w == "animal" {
					found = true
				}
			}
		}
	}
	if !found {
		t.Error("animal not found in hypernyms of dog")
	}
}

func TestSemanticSimilarity(t *testing.T) {
	db := buildTestDB()
	res, err := db.SemanticSimilarity("dog", "cat", "")
	if err != nil {
		t.Fatal(err)
	}
	if res == nil {
		t.Fatal("expected a similarity result")
	}
	if res.Score <= 0 || res.Score > 1 {
		t.Errorf("score %f out of (0,1]", res.Score)
	}
}

func TestSemanticSimilarity_UnknownWord(t *testing.T) {
	db := buildTestDB()
	res, err := db.SemanticSimilarity("dog", "xyz", "")
	if err != nil || res != nil {
		t.Errorf("expected nil result for unknown word, got res=%v err=%v", res, err)
	}
}

func TestPOSName(t *testing.T) {
	cases := []struct{ p POS; want string }{
		{Noun, "noun"}, {Verb, "verb"}, {Adjective, "adjective"}, {Adverb, "adverb"},
		{"x", "x"},
	}
	for _, c := range cases {
		if got := c.p.Name(); got != c.want {
			t.Errorf("POS(%q).Name() = %q, want %q", c.p, got, c.want)
		}
	}
}
