package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/llm-stuff/linguistics-mcp/internal/readability"
	"github.com/llm-stuff/linguistics-mcp/internal/spelling"
	"github.com/llm-stuff/linguistics-mcp/internal/wordnet"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

var defineWordTool = mcp.NewTool("define_word",
	mcp.WithDescription("Look up the definition(s) of a word, including synonyms within each sense and usage examples. Supports British English spelling (e.g. colour, realise, centre)."),
	mcp.WithString("word",
		mcp.Required(),
		mcp.Description("The word to look up (British or American spelling accepted)"),
	),
	mcp.WithString("pos",
		mcp.Description("Filter by part of speech: noun, verb, adjective, adverb (default: all)"),
		mcp.Enum("noun", "verb", "adjective", "adverb"),
	),
)

func makeDefineHandler(db *wordnet.DB) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		word := strings.TrimSpace(req.GetString("word", ""))
		if word == "" {
			return mcp.NewToolResultError("word parameter is required"), nil
		}
		posFilter := req.GetString("pos", "")

		normalised, note := spelling.Normalise(word)
		senses, err := db.Define(normalised, posFilter)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("lookup failed: %v", err)), nil
		}
		if len(senses) == 0 {
			return mcp.NewToolResultText(fmt.Sprintf("No definitions found for %q.", word)), nil
		}

		var sb strings.Builder
		heading := fmt.Sprintf("**%s**", word)
		if note != "" {
			heading += fmt.Sprintf(" *(normalised: %s → %s)*", word, normalised)
		}
		sb.WriteString(heading + "\n\n")

		for i, s := range senses {
			sb.WriteString(fmt.Sprintf("%d. **(%s)** %s\n", i+1, s.POS, s.Definition))
			if len(s.Synonyms) > 1 {
				others := make([]string, 0, len(s.Synonyms)-1)
				for _, syn := range s.Synonyms {
					if !strings.EqualFold(syn, normalised) {
						others = append(others, syn)
					}
				}
				if len(others) > 0 {
					sb.WriteString(fmt.Sprintf("   *Synonyms in this sense:* %s\n", strings.Join(others, ", ")))
				}
			}
			for _, ex := range s.Examples {
				sb.WriteString(fmt.Sprintf("   > \"%s\"\n", ex))
			}
			sb.WriteString("\n")
		}

		return mcp.NewToolResultText(strings.TrimRight(sb.String(), "\n")), nil
	}
}

var findSynonymsTool = mcp.NewTool("find_synonyms",
	mcp.WithDescription("Find synonyms for a word, grouped by sense. Supports British English spelling."),
	mcp.WithString("word",
		mcp.Required(),
		mcp.Description("The word to find synonyms for"),
	),
	mcp.WithString("pos",
		mcp.Description("Filter by part of speech: noun, verb, adjective, adverb (default: all)"),
		mcp.Enum("noun", "verb", "adjective", "adverb"),
	),
)

func makeSynonymsHandler(db *wordnet.DB) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		word := strings.TrimSpace(req.GetString("word", ""))
		if word == "" {
			return mcp.NewToolResultError("word parameter is required"), nil
		}
		posFilter := req.GetString("pos", "")

		normalised, note := spelling.Normalise(word)
		groups, err := db.Synonyms(normalised, posFilter)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("lookup failed: %v", err)), nil
		}
		if len(groups) == 0 {
			return mcp.NewToolResultText(fmt.Sprintf("No synonyms found for %q.", word)), nil
		}

		var sb strings.Builder
		heading := fmt.Sprintf("**Synonyms for \"%s\"**", word)
		if note != "" {
			heading += fmt.Sprintf(" *(normalised: %s → %s)*", word, normalised)
		}
		sb.WriteString(heading + "\n\n")

		for i, g := range groups {
			sb.WriteString(fmt.Sprintf("**Sense %d** (%s) — %s\n", i+1, g.POS, g.Definition))
			sb.WriteString(fmt.Sprintf("Synonyms: %s\n\n", strings.Join(g.Words, ", ")))
		}

		return mcp.NewToolResultText(strings.TrimRight(sb.String(), "\n")), nil
	}
}

var findAntonymsTool = mcp.NewTool("find_antonyms",
	mcp.WithDescription("Find antonyms (opposites) for a word. Supports British English spelling."),
	mcp.WithString("word",
		mcp.Required(),
		mcp.Description("The word to find antonyms for"),
	),
	mcp.WithString("pos",
		mcp.Description("Filter by part of speech: noun, verb, adjective, adverb (default: all)"),
		mcp.Enum("noun", "verb", "adjective", "adverb"),
	),
)

func makeAntonymsHandler(db *wordnet.DB) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		word := strings.TrimSpace(req.GetString("word", ""))
		if word == "" {
			return mcp.NewToolResultError("word parameter is required"), nil
		}
		posFilter := req.GetString("pos", "")

		normalised, note := spelling.Normalise(word)
		antonyms, err := db.Antonyms(normalised, posFilter)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("lookup failed: %v", err)), nil
		}
		if len(antonyms) == 0 {
			return mcp.NewToolResultText(fmt.Sprintf("No antonyms found for %q.", word)), nil
		}

		var sb strings.Builder
		heading := fmt.Sprintf("**Antonyms for \"%s\"**", word)
		if note != "" {
			heading += fmt.Sprintf(" *(normalised: %s → %s)*", word, normalised)
		}
		sb.WriteString(heading + "\n\n")

		for _, a := range antonyms {
			sb.WriteString(fmt.Sprintf("- **%s** (%s)\n", a.Word, a.POS))
			if a.Definition != "" {
				sb.WriteString(fmt.Sprintf("  %s\n", a.Definition))
			}
		}

		return mcp.NewToolResultText(strings.TrimRight(sb.String(), "\n")), nil
	}
}

// Extended tools — only registered when --extended is passed.

var wordHypernymsTool = mcp.NewTool("word_hypernyms",
	mcp.WithDescription("Return broader/more-general terms for a word by following WordNet's hypernym (is-a) hierarchy. E.g. dog → canine → carnivore → animal. Supports British English spelling."),
	mcp.WithString("word",
		mcp.Required(),
		mcp.Description("Word to find hypernyms for"),
	),
	mcp.WithString("pos",
		mcp.Description("Filter by part of speech: noun, verb, adjective, adverb (default: all)"),
		mcp.Enum("noun", "verb", "adjective", "adverb"),
	),
)

func makeHypernymsHandler(db *wordnet.DB) server.ToolHandlerFunc {
	return makeRelatedHandler(db, "Hypernyms", "broader/more-general terms", db.Hypernyms)
}

var wordHyponymsTool = mcp.NewTool("word_hyponyms",
	mcp.WithDescription("Return narrower/more-specific terms for a word by following WordNet's hyponym (is-a) hierarchy. E.g. animal → dog, cat, bird. Supports British English spelling."),
	mcp.WithString("word",
		mcp.Required(),
		mcp.Description("Word to find hyponyms for"),
	),
	mcp.WithString("pos",
		mcp.Description("Filter by part of speech: noun, verb, adjective, adverb (default: all)"),
		mcp.Enum("noun", "verb", "adjective", "adverb"),
	),
)

func makeHyponymsHandler(db *wordnet.DB) server.ToolHandlerFunc {
	return makeRelatedHandler(db, "Hyponyms", "narrower/more-specific terms", db.Hyponyms)
}

var wordMeronymsTool = mcp.NewTool("word_meronyms",
	mcp.WithDescription("Return part-of / member-of / made-from relationships for a word (WordNet meronyms). E.g. hand → finger, palm, wrist; forest → tree. Supports British English spelling."),
	mcp.WithString("word",
		mcp.Required(),
		mcp.Description("Word to find meronyms for"),
	),
	mcp.WithString("pos",
		mcp.Description("Filter by part of speech: noun, verb, adjective, adverb (default: all)"),
		mcp.Enum("noun", "verb", "adjective", "adverb"),
	),
)

func makeMeronymsHandler(db *wordnet.DB) server.ToolHandlerFunc {
	return makeRelatedHandler(db, "Meronyms", "part-of / member-of / made-from", db.Meronyms)
}

var wordFamilyTool = mcp.NewTool("word_family",
	mcp.WithDescription("Return all words derivationally related to a word across parts of speech, linked by the same root (e.g. act → action, actor, active, activate). Uses WordNet derivational morphology. Supports British English spelling."),
	mcp.WithString("word",
		mcp.Required(),
		mcp.Description("Word to find the family for"),
	),
	mcp.WithString("pos",
		mcp.Description("Filter source senses by part of speech: noun, verb, adjective, adverb (default: all)"),
		mcp.Enum("noun", "verb", "adjective", "adverb"),
	),
)

func makeWordFamilyHandler(db *wordnet.DB) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		word := strings.TrimSpace(req.GetString("word", ""))
		if word == "" {
			return mcp.NewToolResultError("word parameter is required"), nil
		}
		posFilter := req.GetString("pos", "")

		normalised, note := spelling.Normalise(word)
		members, err := db.WordFamily(normalised, posFilter)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("lookup failed: %v", err)), nil
		}
		if len(members) == 0 {
			return mcp.NewToolResultText(fmt.Sprintf("No derivationally related words found for %q.", word)), nil
		}

		var sb strings.Builder
		heading := fmt.Sprintf("**Word family of \"%s\"**", word)
		if note != "" {
			heading += fmt.Sprintf(" *(normalised: %s → %s)*", word, normalised)
		}
		sb.WriteString(heading + "\n\n")
		for _, m := range members {
			sb.WriteString(fmt.Sprintf("- **%s** (%s) — %s\n", m.Word, m.POS, m.Definition))
		}
		return mcp.NewToolResultText(strings.TrimRight(sb.String(), "\n")), nil
	}
}

var semanticSimilarityTool = mcp.NewTool("semantic_similarity",
	mcp.WithDescription("Compute Wu-Palmer semantic similarity (0–1) between two words using the WordNet hypernym hierarchy. 1 = same concept, 0 = no shared ancestor. Also reports the lowest common subsumer (shared concept). Supports British English spelling."),
	mcp.WithString("word1",
		mcp.Required(),
		mcp.Description("First word"),
	),
	mcp.WithString("word2",
		mcp.Required(),
		mcp.Description("Second word"),
	),
	mcp.WithString("pos",
		mcp.Description("Restrict to one part of speech: noun, verb, adjective, adverb (default: noun)"),
		mcp.Enum("noun", "verb", "adjective", "adverb"),
	),
)

func makeSemanticSimilarityHandler(db *wordnet.DB) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		word1 := strings.TrimSpace(req.GetString("word1", ""))
		word2 := strings.TrimSpace(req.GetString("word2", ""))
		if word1 == "" || word2 == "" {
			return mcp.NewToolResultError("word1 and word2 are required"), nil
		}
		// Default to noun — hypernym trees are richest there.
		posFilter := req.GetString("pos", "noun")

		norm1, _ := spelling.Normalise(word1)
		norm2, _ := spelling.Normalise(word2)

		result, err := db.SemanticSimilarity(norm1, norm2, posFilter)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("lookup failed: %v", err)), nil
		}
		if result == nil {
			return mcp.NewToolResultText(fmt.Sprintf(
				"No semantic similarity found between %q and %q (as %s). "+
					"Try a different part of speech or check spelling.", word1, word2, posFilter)), nil
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("**Semantic similarity: \"%s\" ↔ \"%s\"**\n\n", word1, word2))
		sb.WriteString(fmt.Sprintf("**Score: %.3f** (Wu-Palmer, %s senses)\n\n", result.Score, posFilter))
		sb.WriteString(fmt.Sprintf("**Lowest common subsumer:** %s\n\n", result.LCSSynset))
		sb.WriteString(fmt.Sprintf("*Best sense match:*\n- %s: %s\n- %s: %s\n",
			word1, result.Word1Sense, word2, result.Word2Sense))
		return mcp.NewToolResultText(strings.TrimRight(sb.String(), "\n")), nil
	}
}

var analyseReadabilityTool = mcp.NewTool("analyse_readability",
	mcp.WithDescription("Compute readability scores for a passage of English text: Flesch Reading Ease, Flesch-Kincaid Grade Level, Gunning Fog Index, Automated Readability Index, and Coleman-Liau Index. No external data required."),
	mcp.WithString("text",
		mcp.Required(),
		mcp.Description("The passage of text to analyse"),
	),
)

func makeReadabilityHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		text := strings.TrimSpace(req.GetString("text", ""))
		if text == "" {
			return mcp.NewToolResultError("text parameter is required"), nil
		}

		m := readability.Analyse(text)

		var sb strings.Builder
		sb.WriteString("**Readability Analysis**\n\n")
		sb.WriteString("| Metric | Score |\n|--------|-------|\n")
		sb.WriteString(fmt.Sprintf("| Flesch Reading Ease | **%.1f** — %s |\n", m.FleschReadingEase, readability.FleschLabel(m.FleschReadingEase)))
		sb.WriteString(fmt.Sprintf("| Flesch-Kincaid Grade | **%.1f** |\n", m.FleschKincaidGrade))
		sb.WriteString(fmt.Sprintf("| Gunning Fog Index | **%.1f** |\n", m.GunningFog))
		sb.WriteString(fmt.Sprintf("| Automated Readability Index | **%.1f** |\n", m.ARI))
		sb.WriteString(fmt.Sprintf("| Coleman-Liau Index | **%.1f** |\n", m.ColemanLiau))
		sb.WriteString(fmt.Sprintf("\n**Counts:** %d sentences · %d words · %d syllables · %d complex words (3+ syllables)\n",
			m.Sentences, m.Words, m.Syllables, m.ComplexWords))

		return mcp.NewToolResultText(sb.String()), nil
	}
}

type relatedFn func(word, posFilter string) ([]wordnet.RelatedGroup, error)

func makeRelatedHandler(db *wordnet.DB, label, subtitle string, fn relatedFn) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		word := strings.TrimSpace(req.GetString("word", ""))
		if word == "" {
			return mcp.NewToolResultError("word parameter is required"), nil
		}
		posFilter := req.GetString("pos", "")

		normalised, note := spelling.Normalise(word)
		groups, err := fn(normalised, posFilter)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("lookup failed: %v", err)), nil
		}
		if len(groups) == 0 {
			return mcp.NewToolResultText(fmt.Sprintf("No %s found for %q.", strings.ToLower(label), word)), nil
		}

		var sb strings.Builder
		heading := fmt.Sprintf("**%s of \"%s\"** (%s)", label, word, subtitle)
		if note != "" {
			heading += fmt.Sprintf(" *(normalised: %s → %s)*", word, normalised)
		}
		sb.WriteString(heading + "\n\n")

		for i, g := range groups {
			sb.WriteString(fmt.Sprintf("**Sense %d** (%s) — %s\n", i+1, g.SensePOS, g.SenseDefinition))
			for _, r := range g.Related {
				sb.WriteString(fmt.Sprintf("  → **%s** — %s\n", strings.Join(r.Words, ", "), r.Definition))
			}
			sb.WriteString("\n")
		}

		return mcp.NewToolResultText(strings.TrimRight(sb.String(), "\n")), nil
	}
}
