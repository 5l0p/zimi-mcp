package main

import (
	"log"
	"net/http"
	"os"

	"github.com/mark3labs/mcp-go/server"
)

func main() {
	zimiURL := os.Getenv("ZIMI_BASE_URL")
	if zimiURL == "" {
		zimiURL = "http://localhost:8899"
	}
	port := os.Getenv("MCP_PORT")
	if port == "" {
		port = ":8080"
	}

	client := NewZimiClient(zimiURL)

	s := server.NewMCPServer("zimi", "1.0.0",
		server.WithToolCapabilities(true),
	)

	registerTools(s, client)

	mcpHandler := server.NewStreamableHTTPServer(s)

	mux := http.NewServeMux()
	mux.Handle("/mcp", corsMiddleware(mcpHandler))

	log.Printf("zimi MCP server listening on %s (zimi API: %s)", port, zimiURL)
	log.Fatal(http.ListenAndServe(port, mux))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" {
			origin = "*"
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "*")
		w.Header().Set("Access-Control-Allow-Headers", "*")
		w.Header().Set("Access-Control-Expose-Headers", "*")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
