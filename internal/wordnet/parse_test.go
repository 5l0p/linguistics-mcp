package wordnet

import (
	"strings"
	"testing"
)

func TestSplitGloss_DefinitionOnly(t *testing.T) {
	def, ex := splitGloss("a domesticated carnivorous mammal")
	if def != "a domesticated carnivorous mammal" {
		t.Errorf("definition = %q", def)
	}
	if len(ex) != 0 {
		t.Errorf("examples = %v, want none", ex)
	}
}

func TestSplitGloss_WithExamples(t *testing.T) {
	def, ex := splitGloss(`having a strong pleasant flavor; "a rich pudding"; "rich food"`)
	if def != "having a strong pleasant flavor" {
		t.Errorf("definition = %q", def)
	}
	if len(ex) != 2 {
		t.Errorf("len(examples) = %d, want 2", len(ex))
	}
}

func TestSplitGloss_Empty(t *testing.T) {
	def, ex := splitGloss("")
	if def != "" || len(ex) != 0 {
		t.Errorf("expected empty, got def=%q ex=%v", def, ex)
	}
}

func TestParseSynsetLine_Header(t *testing.T) {
	off, s := parseSynsetLine("  Copyright notice line")
	if off != 0 || s != nil {
		t.Errorf("header line should return (0, nil)")
	}
}

func TestParseSynsetLine_Noun(t *testing.T) {
	line := "00001740 03 n 01 entity 0 000 | that which is perceived or known"
	off, s := parseSynsetLine(line)
	if off != 1740 {
		t.Errorf("offset = %d, want 1740", off)
	}
	if s == nil {
		t.Fatal("synset is nil")
	}
	if s.POS != Noun {
		t.Errorf("POS = %q, want noun", s.POS)
	}
	if len(s.Words) != 1 || s.Words[0] != "entity" {
		t.Errorf("words = %v, want [entity]", s.Words)
	}
	if s.Gloss != "that which is perceived or known" {
		t.Errorf("gloss = %q", s.Gloss)
	}
}

func TestParseSynsetLine_SatelliteAdjective(t *testing.T) {
	line := "00002000 00 s 01 cheerful 0 000 | noticeably happy and optimistic"
	_, s := parseSynsetLine(line)
	if s == nil {
		t.Fatal("synset is nil")
	}
	if s.POS != Adjective {
		t.Errorf("satellite adjective should map to Adjective, got %q", s.POS)
	}
}

func TestParseSynsetLine_WithPointer(t *testing.T) {
	line := "00000002 03 n 01 dog 0 001 @ 00000001 n 0000 | a domesticated mammal"
	_, s := parseSynsetLine(line)
	if s == nil {
		t.Fatal("synset is nil")
	}
	if len(s.Ptrs) != 1 {
		t.Fatalf("len(ptrs) = %d, want 1", len(s.Ptrs))
	}
	if s.Ptrs[0].Symbol != "@" {
		t.Errorf("ptr symbol = %q, want @", s.Ptrs[0].Symbol)
	}
	if s.Ptrs[0].TargetOffset != 1 {
		t.Errorf("ptr target offset = %d, want 1", s.Ptrs[0].TargetOffset)
	}
}

func TestParseSynsetLine_MultiWord(t *testing.T) {
	line := "00000010 03 n 02 hot_dog 0 frankfurter 0 000 | a cooked sausage"
	_, s := parseSynsetLine(line)
	if s == nil {
		t.Fatal("synset is nil")
	}
	if s.Words[0] != "hot dog" {
		t.Errorf("words[0] = %q, want 'hot dog' (underscore replaced)", s.Words[0])
	}
}

func TestParseDataFile(t *testing.T) {
	data := `  Copyright notice
00000001 03 n 01 entity 0 000 | the most abstract thing
00000002 03 n 01 animal 0 001 @ 00000001 n 0000 | a living organism
`
	m := parseDataFile(strings.NewReader(data))
	if len(m) != 2 {
		t.Errorf("len(map) = %d, want 2", len(m))
	}
	if m[1] == nil || m[1].Words[0] != "entity" {
		t.Errorf("synset 1 = %+v", m[1])
	}
}
