package db

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"

	_ "modernc.org/sqlite"
)

// Open opens a SQLite connection with pragmas applied and schema migrated.
func Open(dbPath string) (*sql.DB, error) {
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	conn.SetMaxOpenConns(1)

	if _, err := conn.Exec(`PRAGMA foreign_keys = ON; PRAGMA journal_mode = WAL;`); err != nil {
		conn.Close()
		return nil, fmt.Errorf("configure sqlite pragmas: %w", err)
	}

	if err := Migrate(conn); err != nil {
		conn.Close()
		return nil, fmt.Errorf("migrate sqlite: %w", err)
	}

	if err := Seed(conn); err != nil {
		conn.Close()
		return nil, fmt.Errorf("seed sqlite: %w", err)
	}

	if err := SeedVocabulary(conn); err != nil {
		conn.Close()
		return nil, fmt.Errorf("seed vocabulary: %w", err)
	}

	if dbPath != ":memory:" && !strings.HasPrefix(dbPath, "file:") {
		for _, path := range []string{dbPath, dbPath + "-wal", dbPath + "-shm"} {
			if err := os.Chmod(path, 0o600); err != nil && !errors.Is(err, os.ErrNotExist) {
				conn.Close()
				return nil, fmt.Errorf("restrict sqlite file permissions: %w", err)
			}
		}
	}

	return conn, nil
}
