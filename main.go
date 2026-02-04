package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"
)

//go:embed static/*
var staticFS embed.FS

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	logger := log.New(os.Stdout, "[app] ", log.LstdFlags)

	// apiMux := NewMux(logger, &MockClient{})
	apiMux := NewMux(logger, &GreenAPIClient{})

	// Serve embedded static files from the static/ subtree at the root URL.
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		logger.Fatalf("failed to prepare embedded static FS: %v", err)
	}
	apiMux.Handle("/", http.FileServer(http.FS(sub)))

	s := &http.Server{
		Addr:         ":" + port,
		Handler:      apiMux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	logger.Printf("listening on :%s", port)
	if err := s.ListenAndServe(); err != nil {
		logger.Fatalf("server error: %v", err)
	}
}
