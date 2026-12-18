package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"lang-man/internal/config"
	"lang-man/internal/db"
	"lang-man/internal/server"
)

func main() {
	cfg := config.Load()

	if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0o755); err != nil {
		log.Fatalf("failed to create db directory: %v", err)
	}

	conn, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer conn.Close()

	handler := server.New(conn, server.Options{
		StaticDir:  cfg.StaticDir,
		KeysFile:   cfg.KeysFile,
		AIDefaults: cfg.AIDefaults,
	})

	log.Printf("lang-man backend listening on http://localhost%s (db: %s)", cfg.Addr(), cfg.DBPath)
	if err := http.ListenAndServe(cfg.Addr(), handler); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
