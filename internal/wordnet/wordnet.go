// Package wordnet provides an offline dictionary and thesaurus backed by
// WordNet 3.1 data files (Princeton University, wordnet.princeton.edu).
package wordnet

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// POS represents a WordNet part of speech.
type POS string

const (
	Noun      POS = "n"
	Verb      POS = "v"
	Adjective POS = "a"
	Adverb    POS = "r"
)

func (p POS) Name() string {
	switch p {
	case Noun:
		return "noun"
	case Verb:
		return "verb"
	case Adjective:
		return "adjective"
	case Adverb:
		return "adverb"
	default:
		return string(p)
	}
}

func posFromName(name string) (POS, bool) {
	switch strings.ToLower(name) {
	case "noun", "n":
		return Noun, true
	case "verb", "v":
		return Verb, true
	case "adjective", "adj", "a":
		return Adjective, true
	case "adverb", "adv", "r":
		return Adverb, true
	}
	return "", false
}

// Pointer is a directional relation to another synset in the graph.
type Pointer struct {
	Symbol       string // e.g. "!" = antonym, "@" = hypernym, "~" = hyponym
	TargetOffset int64
	TargetPOS    POS
	SourceWord   int // 0 = whole synset
	TargetWord   int
}

// Synset is a WordNet synonym set: a group of words sharing a sense.
type Synset struct {
	Offset   int64
	POS      POS
	Words    []string // all words in this synset are synonyms of each other
	Ptrs     []Pointer
	Gloss    string   // the definition
	Examples []string // usage examples from the gloss
}

// DB is a loaded WordNet database.
type DB struct {
	// synsets maps (POS, offset) → Synset.
	synsets map[POS]map[int64]*Synset
	// index maps lowercase word → all synsets containing that word.
	index map[string][]*Synset
}

// LoadFromReader builds a DB from four readers (noun, verb, adj, adv) in that
// order. Useful for testing without needing files on disk.
func LoadFromReader(noun, verb, adj, adv io.Reader) (*DB, error) {
	db := &DB{
		synsets: make(map[POS]map[int64]*Synset, 4),
		index:   make(map[string][]*Synset, 0),
	}
	for _, pf := range []struct {
		pos POS
		r   io.Reader
	}{{Noun, noun}, {Verb, verb}, {Adjective, adj}, {Adverb, adv}} {
		parsed := parseDataFile(pf.r)
		db.synsets[pf.pos] = parsed
		for _, s := range parsed {
			for _, w := range s.Words {
				key := strings.ToLower(w)
				db.index[key] = append(db.index[key], s)
			}
		}
	}
	return db, nil
}

// Load reads WordNet data files from dataDir (expects data.noun, data.verb,
// data.adj, data.adv) and builds an in-memory index.
func Load(dataDir string) (*DB, error) {
	db := &DB{
		synsets: make(map[POS]map[int64]*Synset, 4),
		index:   make(map[string][]*Synset, 150000),
	}

	posFiles := []struct {
		pos      POS
		filename string
	}{
		{Noun, "data.noun"},
		{Verb, "data.verb"},
		{Adjective, "data.adj"},
		{Adverb, "data.adv"},
	}

	for _, pf := range posFiles {
		path := filepath.Join(dataDir, pf.filename)
		f, err := os.Open(path)
		if err != nil {
			return nil, fmt.Errorf("open %s: %w", pf.filename, err)
		}
		parsed := parseDataFile(f)
		f.Close()

		db.synsets[pf.pos] = parsed

		// Build word index from synset words.
		for _, s := range parsed {
			for _, w := range s.Words {
				key := strings.ToLower(w)
				db.index[key] = append(db.index[key], s)
			}
		}
	}

	return db, nil
}

// SynsetCount returns the total number of synsets loaded.
func (db *DB) SynsetCount() int {
	n := 0
	for _, m := range db.synsets {
		n += len(m)
	}
	return n
}

// Definition is one sense of a word.
type Definition struct {
	POS        string
	Definition string
	Examples   []string
	Synonyms   []string // other words in the same synset
}

// Define returns all definitions for word, optionally filtered by pos name
// (e.g. "noun", "verb", "adjective", "adverb"). Returns up to 20 senses.
func (db *DB) Define(word, posFilter string) ([]Definition, error) {
	synsets := db.lookupSynsets(word, posFilter)
	if len(synsets) == 0 {
		return nil, nil
	}

	result := make([]Definition, 0, len(synsets))
	for _, s := range synsets {
		result = append(result, Definition{
			POS:        s.POS.Name(),
			Definition: s.Gloss,
			Examples:   s.Examples,
			Synonyms:   s.Words,
		})
	}
	return result, nil
}

// SynonymGroup is a set of synonyms sharing one sense.
type SynonymGroup struct {
	POS        string
	Definition string
	Words      []string
}

// Synonyms returns synonym groups for word, optionally filtered by pos.
func (db *DB) Synonyms(word, posFilter string) ([]SynonymGroup, error) {
	synsets := db.lookupSynsets(word, posFilter)
	if len(synsets) == 0 {
		return nil, nil
	}

	result := make([]SynonymGroup, 0, len(synsets))
	for _, s := range synsets {
		if len(s.Words) < 2 {
			continue // no synonyms, just the word itself
		}
		result = append(result, SynonymGroup{
			POS:        s.POS.Name(),
			Definition: s.Gloss,
			Words:      s.Words,
		})
	}
	return result, nil
}

// Antonym is an opposite of a word in a given sense.
type Antonym struct {
	Word       string
	POS        string
	Definition string
}

// Antonyms returns antonyms for word via WordNet's "!" (antonym) pointers.
// Antonym pointers are word-level (not synset-level), so we respect the
// source/target word indices when they're set.
func (db *DB) Antonyms(word, posFilter string) ([]Antonym, error) {
	synsets := db.lookupSynsets(word, posFilter)
	if len(synsets) == 0 {
		return nil, nil
	}

	seen := make(map[string]bool)
	var result []Antonym

	lword := strings.ToLower(word)

	for _, s := range synsets {
		for _, ptr := range s.Ptrs {
			if ptr.Symbol != "!" {
				continue
			}
			targetMap, ok := db.synsets[ptr.TargetPOS]
			if !ok {
				continue
			}
			target, ok := targetMap[ptr.TargetOffset]
			if !ok {
				continue
			}

			// Determine which word in the target synset is the antonym.
			// TargetWord == 0 means the whole synset; otherwise it's 1-based index.
			if ptr.SourceWord > 0 {
				// The pointer is from a specific source word; check it matches.
				if ptr.SourceWord-1 >= len(s.Words) {
					continue
				}
				if !strings.EqualFold(s.Words[ptr.SourceWord-1], lword) {
					continue
				}
			}

			var antonymWord string
			if ptr.TargetWord > 0 && ptr.TargetWord-1 < len(target.Words) {
				antonymWord = target.Words[ptr.TargetWord-1]
			} else if len(target.Words) > 0 {
				antonymWord = target.Words[0]
			}

			if antonymWord == "" || seen[strings.ToLower(antonymWord)] {
				continue
			}
			seen[strings.ToLower(antonymWord)] = true

			result = append(result, Antonym{
				Word:       antonymWord,
				POS:        target.POS.Name(),
				Definition: target.Gloss,
			})
		}
	}
	return result, nil
}

// RelatedGroup is one sense of a word paired with its related synsets.
type RelatedGroup struct {
	SensePOS        string
	SenseDefinition string
	Related         []RelatedSynset
}

// RelatedSynset is a synset reachable via a pointer from a source sense.
type RelatedSynset struct {
	Words      []string
	POS        string
	Definition string
}

// Hypernyms returns broader/more-general terms for word via WordNet "@" pointers.
// Instance hypernyms ("@i") are included.
func (db *DB) Hypernyms(word, posFilter string) ([]RelatedGroup, error) {
	return db.followPointers(word, posFilter, "@", "@i")
}

// Hyponyms returns narrower/more-specific terms for word via WordNet "~" pointers.
// Results per sense are capped at 20 to avoid flooding output for broad words.
func (db *DB) Hyponyms(word, posFilter string) ([]RelatedGroup, error) {
	return db.followPointers(word, posFilter, "~", "~i")
}

// Meronyms returns part-of / member-of / made-from relationships for word.
// Covers all three WordNet meronym types:
//   - "%p" part meronym    (e.g. hand → finger, palm, wrist)
//   - "%m" member meronym  (e.g. forest → tree)
//   - "%s" substance meronym (e.g. bread → flour)
func (db *DB) Meronyms(word, posFilter string) ([]RelatedGroup, error) {
	return db.followPointers(word, posFilter, "%p", "%m", "%s")
}

func (db *DB) followPointers(word, posFilter string, symbols ...string) ([]RelatedGroup, error) {
	synsets := db.lookupSynsets(word, posFilter)
	if len(synsets) == 0 {
		return nil, nil
	}

	symSet := make(map[string]bool, len(symbols))
	for _, s := range symbols {
		symSet[s] = true
	}

	var groups []RelatedGroup
	for _, s := range synsets {
		var related []RelatedSynset
		for _, ptr := range s.Ptrs {
			if !symSet[ptr.Symbol] {
				continue
			}
			targetMap, ok := db.synsets[ptr.TargetPOS]
			if !ok {
				continue
			}
			target, ok := targetMap[ptr.TargetOffset]
			if !ok {
				continue
			}
			related = append(related, RelatedSynset{
				Words:      target.Words,
				POS:        target.POS.Name(),
				Definition: target.Gloss,
			})
			if len(related) == 20 {
				break // cap per-sense to keep output manageable
			}
		}
		if len(related) == 0 {
			continue
		}
		groups = append(groups, RelatedGroup{
			SensePOS:        s.POS.Name(),
			SenseDefinition: s.Gloss,
			Related:         related,
		})
	}
	return groups, nil
}

// FamilyMember is one derivationally related word.
type FamilyMember struct {
	Word       string
	POS        string
	Definition string
}

// WordFamily returns all words derivationally related to word via WordNet "+"
// (derivationally related form) pointers. These are word-level pointers that
// link words across POS sharing the same root (e.g. act→action, act→actor).
func (db *DB) WordFamily(word, posFilter string) ([]FamilyMember, error) {
	synsets := db.lookupSynsets(word, posFilter)
	if len(synsets) == 0 {
		return nil, nil
	}

	lword := strings.ToLower(word)
	seen := make(map[string]bool)
	var result []FamilyMember

	for _, s := range synsets {
		// Find which position word occupies in this synset (1-based).
		wordPos := 0
		for i, w := range s.Words {
			if strings.ToLower(w) == lword {
				wordPos = i + 1
				break
			}
		}

		for _, ptr := range s.Ptrs {
			if ptr.Symbol != "+" {
				continue
			}
			// "+" is word-level: only follow pointers from our specific word.
			if ptr.SourceWord != 0 && ptr.SourceWord != wordPos {
				continue
			}
			targetMap, ok := db.synsets[ptr.TargetPOS]
			if !ok {
				continue
			}
			target, ok := targetMap[ptr.TargetOffset]
			if !ok {
				continue
			}

			// Resolve the specific target word if index is given.
			var targetWord string
			if ptr.TargetWord > 0 && ptr.TargetWord-1 < len(target.Words) {
				targetWord = target.Words[ptr.TargetWord-1]
			} else if len(target.Words) > 0 {
				targetWord = target.Words[0]
			}
			if targetWord == "" || strings.EqualFold(targetWord, word) {
				continue
			}
			key := strings.ToLower(targetWord) + "/" + string(target.POS)
			if seen[key] {
				continue
			}
			seen[key] = true
			result = append(result, FamilyMember{
				Word:       targetWord,
				POS:        target.POS.Name(),
				Definition: target.Gloss,
			})
		}
	}
	return result, nil
}

// SimilarityResult holds Wu-Palmer similarity between two words.
type SimilarityResult struct {
	Score float64 // 0–1; 1 = identical synset
	Word1Sense string
	Word2Sense string
	LCSSynset  string // label of the lowest common subsumer
}

// SemanticSimilarity computes Wu-Palmer similarity between word1 and word2.
// It evaluates all pairs of senses (filtered by pos) and returns the highest
// scoring pair. Returns nil if no hypernym path connects the words.
//
// Wu-Palmer: 2*depth(LCS) / (depth(s1) + depth(s2))
// Depth = edges from root to synset, following "@"/"@i" (hypernym/instance-hypernym).
// Score is guaranteed in [0, 1].
func (db *DB) SemanticSimilarity(word1, word2, posFilter string) (*SimilarityResult, error) {
	s1list := db.lookupSynsets(word1, posFilter)
	s2list := db.lookupSynsets(word2, posFilter)
	if len(s1list) == 0 || len(s2list) == 0 {
		return nil, nil
	}

	var best *SimilarityResult

	for _, s1 := range s1list {
		anc1 := db.hyperAncestors(s1) // set of all hypernym ancestors of s1
		d1 := db.depthFromRoot(s1)

		for _, s2 := range s2list {
			lcs := db.lcsFromAncestors(s2, anc1) // deepest common ancestor
			if lcs == nil {
				continue
			}
			d2 := db.depthFromRoot(s2)
			denom := d1 + d2
			if denom == 0 {
				continue
			}
			lcsDepth := db.depthFromRoot(lcs)
			score := float64(2*lcsDepth) / float64(denom)
			if best == nil || score > best.Score {
				best = &SimilarityResult{
					Score:      score,
					Word1Sense: s1.Gloss,
					Word2Sense: s2.Gloss,
					LCSSynset:  lcs.Gloss,
				}
			}
		}
	}
	return best, nil
}

// hyperAncestors returns all hypernym ancestors of s (including s itself)
// as a map of offset → *Synset. Follows both "@" and "@i" pointers.
func (db *DB) hyperAncestors(s *Synset) map[int64]*Synset {
	result := make(map[int64]*Synset)
	queue := []*Synset{s}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if result[cur.Offset] != nil {
			continue
		}
		result[cur.Offset] = cur
		for _, ptr := range cur.Ptrs {
			if ptr.Symbol != "@" && ptr.Symbol != "@i" {
				continue
			}
			if m := db.synsets[ptr.TargetPOS]; m != nil {
				if t := m[ptr.TargetOffset]; t != nil {
					queue = append(queue, t)
				}
			}
		}
	}
	return result
}

// depthFromRoot counts hypernym edges from s to the root of the IS-A tree,
// following the first "@" or "@i" pointer at each step.
func (db *DB) depthFromRoot(s *Synset) int {
	depth := 0
	visited := make(map[int64]bool)
	cur := s
	for cur != nil && !visited[cur.Offset] {
		visited[cur.Offset] = true
		var next *Synset
		for _, ptr := range cur.Ptrs {
			if ptr.Symbol == "@" || ptr.Symbol == "@i" {
				if m := db.synsets[ptr.TargetPOS]; m != nil {
					next = m[ptr.TargetOffset]
					break
				}
			}
		}
		if next == nil {
			break
		}
		cur = next
		depth++
	}
	return depth
}

// lcsFromAncestors walks the hypernym chain of s2 and returns the synset in
// candidates with the greatest depth from root (the lowest common subsumer).
func (db *DB) lcsFromAncestors(s2 *Synset, candidates map[int64]*Synset) *Synset {
	visited := make(map[int64]bool)
	queue := []*Synset{s2}
	var best *Synset
	bestDepth := -1
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if visited[cur.Offset] {
			continue
		}
		visited[cur.Offset] = true
		if candidates[cur.Offset] != nil {
			d := db.depthFromRoot(cur)
			if d > bestDepth {
				bestDepth = d
				best = cur
			}
		}
		for _, ptr := range cur.Ptrs {
			if ptr.Symbol != "@" && ptr.Symbol != "@i" {
				continue
			}
			if m := db.synsets[ptr.TargetPOS]; m != nil {
				if t := m[ptr.TargetOffset]; t != nil && !visited[t.Offset] {
					queue = append(queue, t)
				}
			}
		}
	}
	return best
}

// lookupSynsets returns all synsets for word, filtered by optional pos name.
// Returns at most 20 senses.
func (db *DB) lookupSynsets(word, posFilter string) []*Synset {
	key := strings.ToLower(word)
	synsets, ok := db.index[key]
	if !ok {
		return nil
	}

	var filterPOS POS
	if posFilter != "" {
		p, ok := posFromName(posFilter)
		if !ok {
			return nil
		}
		filterPOS = p
	}

	result := make([]*Synset, 0, len(synsets))
	for _, s := range synsets {
		if filterPOS != "" && s.POS != filterPOS {
			continue
		}
		result = append(result, s)
	}

	if len(result) > 20 {
		result = result[:20]
	}
	return result
}
