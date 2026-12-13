package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"lang-man/internal/db"
	"lang-man/internal/handlers"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = filepath.Join("data", "idioms.db")
	}

	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		log.Fatalf("failed to create db directory: %v", err)
	}

	conn, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer conn.Close()

	mux := http.NewServeMux()
	api := handlers.NewAPI(conn)
	api.RegisterRoutes(mux)

	// Serve built frontend static files if present
	distDir := os.Getenv("STATIC_DIR")
	if distDir == "" {
		distDir = filepath.Join("..", "frontend", "dist")
	}
	if info, err := os.Stat(distDir); err == nil && info.IsDir() {
		fs := http.FileServer(http.Dir(distDir))
		mux.Handle("/", fs)
	}

	addr := ":" + port
	log.Printf("lang-man backend listening on http://localhost%s (db: %s)", addr, dbPath)
	if err := http.ListenAndServe(addr, handlers.CORSMiddleware(mux)); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
