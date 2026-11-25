package main

import (
	"log"
	"net/http"
	"os"
)

func newHandler(version string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(response http.ResponseWriter, request *http.Request) {
		writeGetOnly(response, request, "ok\n")
	})
	mux.HandleFunc("/version", func(response http.ResponseWriter, request *http.Request) {
		writeGetOnly(response, request, version+"\n")
	})
	return mux
}

func writeGetOnly(response http.ResponseWriter, request *http.Request, body string) {
	if request.Method != http.MethodGet {
		response.Header().Set("Allow", http.MethodGet)
		http.Error(response, "method not allowed\n", http.StatusMethodNotAllowed)
		return
	}
	response.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = response.Write([]byte(body))
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	version := os.Getenv("VERSION")
	if version == "" {
		version = "phase0-dev"
	}

	server := &http.Server{
		Addr:    ":" + port,
		Handler: newHandler(version),
	}

	log.Printf("phase 0 signaling service listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}

