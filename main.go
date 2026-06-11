package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/llm-stuff/linguistics-mcp/internal/wordnet"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	port := flag.Int("port", envInt("PORT", 3100), "HTTP port to listen on")
	dataDir := flag.String("data-dir", envStr("DATA_DIR", "./data/wordnet"), "path to WordNet data directory")
	extended := flag.Bool("extended", envBool("EXTENDED", false), "register extended tools (word_hypernyms, word_hyponyms)")
	flag.Parse()

	log.Printf("loading WordNet from %s …", *dataDir)
	db, err := wordnet.Load(*dataDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load WordNet: %v\n\nRun 'make data' to download WordNet 3.1 first.\n", err)
		os.Exit(1)
	}
	log.Printf("WordNet loaded: %d synsets indexed", db.SynsetCount())

	s := server.NewMCPServer("linguistics", "1.0.0",
		server.WithToolCapabilities(false),
	)
	s.AddTool(defineWordTool, makeDefineHandler(db))
	s.AddTool(findSynonymsTool, makeSynonymsHandler(db))
	s.AddTool(findAntonymsTool, makeAntonymsHandler(db))
	s.AddTool(analyseReadabilityTool, makeReadabilityHandler())
	nTools := 4
	if *extended {
		s.AddTool(wordHypernymsTool, makeHypernymsHandler(db))
		s.AddTool(wordHyponymsTool, makeHyponymsHandler(db))
		s.AddTool(wordMeronymsTool, makeMeronymsHandler(db))
		s.AddTool(wordFamilyTool, makeWordFamilyHandler(db))
		s.AddTool(semanticSimilarityTool, makeSemanticSimilarityHandler(db))
		nTools += 5
	}
	log.Printf("registered %d tool(s) (extended: %v)", nTools, *extended)

	addr := ":" + strconv.Itoa(*port)
	baseURL := "http://localhost" + addr
	log.Printf("linguistics MCP starting on %s", baseURL)
	log.Printf("  streamable HTTP : %s/mcp", baseURL)
	log.Printf("  SSE             : %s/sse", baseURL)

	streamable := server.NewStreamableHTTPServer(s, server.WithStateLess(true))
	sse := server.NewSSEServer(s, server.WithBaseURL(baseURL))

	mux := http.NewServeMux()
	mux.Handle("/mcp", streamable)
	mux.Handle("/sse", streamable)
	mux.Handle("/message", sse)

	srv := &http.Server{
		Addr:    addr,
		Handler: corsMiddleware(logMiddleware(mux)),
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
			if req := r.Header.Get("Access-Control-Request-Headers"); req != "" {
				w.Header().Set("Access-Control-Allow-Headers", req)
			} else {
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Mcp-Session-Id, Mcp-Protocol-Version, Last-Event-ID, Authorization")
			}
			w.Header().Set("Access-Control-Expose-Headers", "Mcp-Session-Id")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(&corsWriter{ResponseWriter: w}, r)
	})
}

type corsWriter struct {
	http.ResponseWriter
	done bool
}

func (c *corsWriter) inject() {
	if !c.done {
		c.done = true
		h := c.ResponseWriter.Header()
		h.Set("Access-Control-Allow-Origin", "*")
		h.Set("Access-Control-Expose-Headers", "Mcp-Session-Id")
	}
}

func (c *corsWriter) WriteHeader(code int) {
	c.inject()
	c.ResponseWriter.WriteHeader(code)
}

func (c *corsWriter) Write(b []byte) (int, error) {
	c.inject()
	return c.ResponseWriter.Write(b)
}

func (c *corsWriter) Flush() {
	if f, ok := c.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		var reqBody string
		if r.Method == http.MethodPost && r.Body != nil {
			body, _ := io.ReadAll(r.Body)
			r.Body = io.NopCloser(bytes.NewReader(body))
			reqBody = string(body)
		}

		rw := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rw, r)

		if reqBody != "" {
			log.Printf("%s %s %d %s  req: %s", r.Method, r.RequestURI, rw.status, time.Since(start), reqBody)
		} else {
			log.Printf("%s %s %d %s", r.Method, r.RequestURI, rw.status, time.Since(start))
		}
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func envBool(key string, def bool) bool {
	if v := os.Getenv(key); v != "" {
		return v == "1" || v == "true" || v == "yes"
	}
	return def
}

func envStr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
