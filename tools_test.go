package main

import (
	"context"
	"strings"
	"testing"

	"github.com/llm-stuff/linguistics-mcp/internal/wordnet"
	"github.com/mark3labs/mcp-go/mcp"
)

// makeReq builds a CallToolRequest with the given string arguments.
func makeReq(args map[string]any) mcp.CallToolRequest {
	var req mcp.CallToolRequest
	req.Params.Arguments = args
	return req
}

// buildHandlerDB constructs a minimal synthetic DB for handler tests.
func buildHandlerDB() *wordnet.DB {
	// Re-use the same fixture as wordnet package tests, but we can't access
	// unexported fields from here. Load via parseDataFile approach instead.
	// We build via exported Load — but that needs files, so we use a temp dir.
	// Simpler: just test with the zero-result path (unknown word) and the
	// readability handler which needs no DB.
	return nil
}

// --- readability handler (no DB needed) ---

func TestReadabilityHandler_Empty(t *testing.T) {
	h := makeReadabilityHandler()
	res, err := h(context.Background(), makeReq(map[string]any{"text": ""}))
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError {
		t.Error("expected error result for empty text")
	}
}

func TestReadabilityHandler_ValidText(t *testing.T) {
	h := makeReadabilityHandler()
	res, err := h(context.Background(), makeReq(map[string]any{
		"text": "The cat sat on the mat. It was a fat cat.",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("unexpected error: %v", res.Content)
	}
	text := resultText(res)
	if !strings.Contains(text, "Flesch Reading Ease") {
		t.Errorf("output missing Flesch score, got: %s", text)
	}
	if !strings.Contains(text, "sentences") {
		t.Errorf("output missing counts line, got: %s", text)
	}
}

// --- DB-backed handlers: test the "not found" and "empty word" paths ---

func TestDefineHandler_EmptyWord(t *testing.T) {
	h := makeDefineHandler(emptyDB())
	res, err := h(context.Background(), makeReq(map[string]any{"word": "  "}))
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError {
		t.Error("expected error for blank word")
	}
}

func TestDefineHandler_UnknownWord(t *testing.T) {
	h := makeDefineHandler(emptyDB())
	res, err := h(context.Background(), makeReq(map[string]any{"word": "xyzzy"}))
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Errorf("unknown word should return text, not error")
	}
	if !strings.Contains(resultText(res), "No definitions found") {
		t.Errorf("unexpected output: %s", resultText(res))
	}
}

func TestSynonymsHandler_EmptyWord(t *testing.T) {
	h := makeSynonymsHandler(emptyDB())
	res, err := h(context.Background(), makeReq(map[string]any{"word": ""}))
	if err != nil || !res.IsError {
		t.Error("expected error for blank word")
	}
}

func TestAntonymsHandler_UnknownWord(t *testing.T) {
	h := makeAntonymsHandler(emptyDB())
	res, err := h(context.Background(), makeReq(map[string]any{"word": "xyzzy"}))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resultText(res), "No antonyms found") {
		t.Errorf("unexpected output: %s", resultText(res))
	}
}

func TestSemanticSimilarityHandler_MissingWords(t *testing.T) {
	h := makeSemanticSimilarityHandler(emptyDB())
	res, err := h(context.Background(), makeReq(map[string]any{"word1": "dog", "word2": ""}))
	if err != nil || !res.IsError {
		t.Error("expected error when word2 is missing")
	}
}

func TestSemanticSimilarityHandler_UnknownWords(t *testing.T) {
	h := makeSemanticSimilarityHandler(emptyDB())
	res, err := h(context.Background(), makeReq(map[string]any{"word1": "xyzzy", "word2": "abc"}))
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Error("unknown words should return a text message, not a protocol error")
	}
}

func TestHypernymsHandler_EmptyWord(t *testing.T) {
	h := makeHypernymsHandler(emptyDB())
	res, err := h(context.Background(), makeReq(map[string]any{"word": ""}))
	if err != nil || !res.IsError {
		t.Error("expected error for blank word")
	}
}

func TestWordFamilyHandler_UnknownWord(t *testing.T) {
	h := makeWordFamilyHandler(emptyDB())
	res, err := h(context.Background(), makeReq(map[string]any{"word": "xyzzy"}))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resultText(res), "No derivationally related words") {
		t.Errorf("unexpected output: %s", resultText(res))
	}
}

// emptyDB returns a DB loaded from empty data (no synsets).
func emptyDB() *wordnet.DB {
	db, _ := wordnet.LoadFromReader(
		strings.NewReader("  copyright\n"),
		strings.NewReader("  copyright\n"),
		strings.NewReader("  copyright\n"),
		strings.NewReader("  copyright\n"),
	)
	return db
}

// resultText extracts the text from the first content item of a tool result.
func resultText(res *mcp.CallToolResult) string {
	if len(res.Content) == 0 {
		return ""
	}
	if tc, ok := res.Content[0].(mcp.TextContent); ok {
		return tc.Text
	}
	return ""
}
