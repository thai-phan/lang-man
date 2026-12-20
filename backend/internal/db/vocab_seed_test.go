package db

import (
	"path/filepath"
	"testing"
)

func TestSeedVocabulary(t *testing.T) {
	conn, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer conn.Close()

	var words, examples int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM vocabulary`).Scan(&words); err != nil {
		t.Fatalf("count vocabulary: %v", err)
	}
	if err := conn.QueryRow(`SELECT COUNT(*) FROM vocabulary_examples`).Scan(&examples); err != nil {
		t.Fatalf("count examples: %v", err)
	}
	if words < 900 {
		t.Fatalf("expected at least 900 seeded words, got %d", words)
	}
	if examples < 1000 {
		t.Fatalf("expected at least 1000 seeded examples, got %d", examples)
	}

	var definition, etymology string
	if err := conn.QueryRow(`SELECT definition, etymology FROM vocabulary WHERE word = 'equivocate'`).Scan(&definition, &etymology); err != nil {
		t.Fatalf("query equivocate: %v", err)
	}
	if definition == "" || etymology == "" {
		t.Fatalf("expected definition and etymology for equivocate, got %q / %q", definition, etymology)
	}
}
