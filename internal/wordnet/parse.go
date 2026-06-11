package wordnet

import (
	"bufio"
	"io"
	"strconv"
	"strings"
)

// parseSynsetLine parses a single line from a WordNet data.* file.
// Returns (offset, synset, nil) for data lines, (0, nil, nil) for header lines.
// Format: synset_offset lex_filenum ss_type w_cnt word lex_id [...] p_cnt [ptr ...] | gloss
func parseSynsetLine(line string) (int64, *Synset) {
	if len(line) == 0 || line[0] == ' ' {
		return 0, nil
	}

	// Split gloss from the structural data.
	var gloss string
	dataStr := line
	if idx := strings.Index(line, " | "); idx >= 0 {
		gloss = line[idx+3:]
		dataStr = line[:idx]
	}

	fields := strings.Fields(dataStr)
	if len(fields) < 4 {
		return 0, nil
	}

	offset, err := strconv.ParseInt(fields[0], 10, 64)
	if err != nil {
		return 0, nil
	}

	// fields[1] = lex_filenum (ignored)
	pos := POS(fields[2])
	if pos == "s" {
		pos = Adjective // satellite adjective → adjective
	}

	// w_cnt is 2-digit hex.
	wCnt64, err := strconv.ParseInt(fields[3], 16, 32)
	if err != nil {
		return 0, nil
	}
	wCnt := int(wCnt64)

	fi := 4
	words := make([]string, 0, wCnt)
	for i := 0; i < wCnt; i++ {
		if fi+1 >= len(fields) {
			return 0, nil
		}
		words = append(words, strings.ReplaceAll(fields[fi], "_", " "))
		fi += 2 // word + lex_id
	}

	if fi >= len(fields) {
		return 0, nil
	}

	// p_cnt is 3-digit decimal.
	pCnt64, err := strconv.ParseInt(fields[fi], 10, 32)
	if err != nil {
		return 0, nil
	}
	pCnt := int(pCnt64)
	fi++

	ptrs := make([]Pointer, 0, pCnt)
	for i := 0; i < pCnt; i++ {
		if fi+3 >= len(fields) {
			break
		}
		sym := fields[fi]
		tOff, _ := strconv.ParseInt(fields[fi+1], 10, 64)
		tPOS := POS(fields[fi+2])
		if tPOS == "s" {
			tPOS = Adjective
		}
		srctgt := fields[fi+3]
		var src, tgt int64
		if len(srctgt) == 4 {
			src, _ = strconv.ParseInt(srctgt[:2], 16, 32)
			tgt, _ = strconv.ParseInt(srctgt[2:], 16, 32)
		}
		ptrs = append(ptrs, Pointer{
			Symbol:       sym,
			TargetOffset: tOff,
			TargetPOS:    tPOS,
			SourceWord:   int(src),
			TargetWord:   int(tgt),
		})
		fi += 4
	}

	def, examples := splitGloss(gloss)

	return offset, &Synset{
		Offset:   offset,
		POS:      pos,
		Words:    words,
		Ptrs:     ptrs,
		Gloss:    def,
		Examples: examples,
	}
}

// splitGloss splits "definition; \"example1\"; \"example2\"" into its parts.
// Items enclosed in double quotes are treated as examples.
func splitGloss(gloss string) (definition string, examples []string) {
	parts := strings.Split(gloss, "; ")
	var defParts []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if strings.HasPrefix(p, `"`) {
			examples = append(examples, strings.Trim(p, `"`))
		} else if p != "" {
			defParts = append(defParts, p)
		}
	}
	definition = strings.Join(defParts, "; ")
	return
}

// parseDataFile reads a WordNet data.* file and returns offset→Synset.
func parseDataFile(r io.Reader) map[int64]*Synset {
	result := make(map[int64]*Synset, 32768)
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 512*1024), 512*1024)
	for scanner.Scan() {
		offset, s := parseSynsetLine(scanner.Text())
		if s != nil {
			result[offset] = s
		}
	}
	return result
}
