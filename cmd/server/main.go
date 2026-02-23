package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/DaniilKalts/http-clean-architecture/internal/adapters/out/transport/http"
)

func main() {
	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}

	deps := transport.Dependencies{}
	router := transport.NewRouter(deps)

	server := &http.Server{
		Addr:              addr,
		Handler:           router.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("HTTP server listening on %s", addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
