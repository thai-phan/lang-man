package db

import (
	_ "embed"
	"encoding/json"
	"database/sql"
	"strconv"
	"strings"
)

//go:embed vocab_seed.json
var vocabularySeedJSON []byte

type vocabularySeed struct {
	Word       string `json:"word"`
	Pos        string `json:"pos"`
	Respelling string `json:"respelling"`
	Definition string `json:"definition"`
	Etymology  string `json:"etymology"`
	Examples   []struct {
		Text string `json:"text"`
		Type string `json:"type"`
	} `json:"examples"`
	Chapter  string `json:"chapter"`
	Sessions []int  `json:"sessions"`
}

// SeedVocabulary upserts vocabulary words parsed from Word Power Made Easy into SQLite.
// It is idempotent: existing words keep their data and examples are refreshed only when empty.
func SeedVocabulary(conn *sql.DB) error {
	var seed []vocabularySeed
	if err := json.Unmarshal(vocabularySeedJSON, &seed); err != nil {
		return err
	}

	tx, err := conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmtWord, err := tx.Prepare(`
		INSERT INTO vocabulary (word, pos, respelling, definition, etymology, chapter, sessions, source)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'wordpower.md')
		ON CONFLICT(word) DO UPDATE SET
			pos = CASE WHEN excluded.pos != '' THEN excluded.pos ELSE vocabulary.pos END,
			respelling = CASE WHEN excluded.respelling != '' THEN excluded.respelling ELSE vocabulary.respelling END,
			definition = CASE WHEN excluded.definition != '' THEN excluded.definition ELSE vocabulary.definition END,
			etymology = CASE WHEN excluded.etymology != '' THEN excluded.etymology ELSE vocabulary.etymology END,
			chapter = CASE WHEN excluded.chapter != '' THEN excluded.chapter ELSE vocabulary.chapter END,
			sessions = CASE WHEN excluded.sessions != '' THEN excluded.sessions ELSE vocabulary.sessions END,
			updated_at = CURRENT_TIMESTAMP
	`)
	if err != nil {
		return err
	}
	defer stmtWord.Close()

	stmtGetID, err := tx.Prepare(`SELECT id FROM vocabulary WHERE word = ?`)
	if err != nil {
		return err
	}
	defer stmtGetID.Close()

	stmtCountEx, err := tx.Prepare(`SELECT COUNT(*) FROM vocabulary_examples WHERE vocabulary_id = ?`)
	if err != nil {
		return err
	}
	defer stmtCountEx.Close()

	stmtInsertEx, err := tx.Prepare(`INSERT INTO vocabulary_examples (vocabulary_id, text, type, sort_order) VALUES (?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmtInsertEx.Close()

	for _, item := range seed {
		word := strings.ToLower(strings.TrimSpace(item.Word))
		if word == "" {
			continue
		}
		sessions := make([]string, 0, len(item.Sessions))
		for _, s := range item.Sessions {
			sessions = append(sessions, strconv.Itoa(s))
		}
		if _, err := stmtWord.Exec(
			word,
			item.Pos,
			item.Respelling,
			item.Definition,
			item.Etymology,
			item.Chapter,
			strings.Join(sessions, ","),
		); err != nil {
			return err
		}

		var vocabID int64
		if err := stmtGetID.QueryRow(word).Scan(&vocabID); err != nil {
			return err
		}

		var count int
		if err := stmtCountEx.QueryRow(vocabID).Scan(&count); err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		for i, ex := range item.Examples {
			if strings.TrimSpace(ex.Text) == "" {
				continue
			}
			if _, err := stmtInsertEx.Exec(vocabID, strings.TrimSpace(ex.Text), ex.Type, i); err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}
