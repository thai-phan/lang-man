package db

import "database/sql"

// Migrate creates the core schema if it does not exist.
func Migrate(conn *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS idioms (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		phrase TEXT NOT NULL UNIQUE,
		meaning_en TEXT NOT NULL,
		meaning_vi TEXT NOT NULL,
		literal_meaning TEXT NOT NULL DEFAULT '',
		example_en TEXT NOT NULL,
		example_vi TEXT NOT NULL,
		category TEXT NOT NULL DEFAULT 'Everyday',
		difficulty TEXT NOT NULL DEFAULT 'Intermediate',
		origin TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS user_progress (
		idiom_id INTEGER PRIMARY KEY REFERENCES idioms(id) ON DELETE CASCADE,
		status TEXT NOT NULL DEFAULT 'new',
		repetitions INTEGER NOT NULL DEFAULT 0,
		ease_factor REAL NOT NULL DEFAULT 2.5,
		interval_days INTEGER NOT NULL DEFAULT 0,
		next_review_at DATETIME,
		last_reviewed_at DATETIME,
		correct_count INTEGER NOT NULL DEFAULT 0,
		wrong_count INTEGER NOT NULL DEFAULT 0,
		is_favorite INTEGER NOT NULL DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS word_phonetics (
		word TEXT PRIMARY KEY,
		phonetic TEXT NOT NULL,
		respelling TEXT NOT NULL DEFAULT '',
		source TEXT NOT NULL DEFAULT 'dictionary',
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS ai_providers (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		kind TEXT NOT NULL,
		base_url TEXT NOT NULL DEFAULT '',
		default_model TEXT NOT NULL DEFAULT '',
		requires_key INTEGER NOT NULL DEFAULT 0,
		is_default INTEGER NOT NULL DEFAULT 0,
		sort_order INTEGER NOT NULL DEFAULT 0,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS ai_models (
		provider_id TEXT NOT NULL REFERENCES ai_providers(id) ON DELETE CASCADE,
		model_id TEXT NOT NULL,
		is_default INTEGER NOT NULL DEFAULT 0,
		is_available INTEGER NOT NULL DEFAULT 1,
		sort_order INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (provider_id, model_id)
	);

	CREATE TABLE IF NOT EXISTS ai_provider_keys (
		provider_id TEXT PRIMARY KEY,
		api_key TEXT NOT NULL,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS vocabulary (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		word TEXT NOT NULL UNIQUE,
		pos TEXT NOT NULL DEFAULT '',
		respelling TEXT NOT NULL DEFAULT '',
		pronunciation TEXT NOT NULL DEFAULT '',
		definition TEXT NOT NULL DEFAULT '',
		meaning_vi TEXT NOT NULL DEFAULT '',
		definitions_json TEXT NOT NULL DEFAULT '[]',
		etymology TEXT NOT NULL DEFAULT '',
		word_date TEXT NOT NULL DEFAULT '',
		chapter TEXT NOT NULL DEFAULT '',
		sessions TEXT NOT NULL DEFAULT '',
		source TEXT NOT NULL DEFAULT 'wordpower.md',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS vocabulary_examples (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		vocabulary_id INTEGER NOT NULL REFERENCES vocabulary(id) ON DELETE CASCADE,
		text TEXT NOT NULL,
		type TEXT NOT NULL DEFAULT 'context',
		sort_order INTEGER NOT NULL DEFAULT 0
	);

	CREATE INDEX IF NOT EXISTS idx_vocabulary_word ON vocabulary(word);
	CREATE INDEX IF NOT EXISTS idx_vocabulary_chapter ON vocabulary(chapter);
	CREATE INDEX IF NOT EXISTS idx_vocabulary_source ON vocabulary(source);
	CREATE INDEX IF NOT EXISTS idx_vocabulary_examples_vocab ON vocabulary_examples(vocabulary_id);
	`
	if _, err := conn.Exec(schema); err != nil {
		return err
	}
	if err := ensureWordPhoneticsColumns(conn); err != nil {
		return err
	}
	return ensureVocabularyColumns(conn)
}

func ensureWordPhoneticsColumns(conn *sql.DB) error {
	rows, err := conn.Query(`PRAGMA table_info(word_phonetics)`)
	if err != nil {
		return err
	}
	defer rows.Close()

	cols := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		cols[name] = true
	}

	if !cols["respelling"] {
		if _, err := conn.Exec(`ALTER TABLE word_phonetics ADD COLUMN respelling TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !cols["source"] {
		if _, err := conn.Exec(`ALTER TABLE word_phonetics ADD COLUMN source TEXT NOT NULL DEFAULT 'dictionary'`); err != nil {
			return err
		}
	}
	if !cols["updated_at"] {
		if _, err := conn.Exec(`ALTER TABLE word_phonetics ADD COLUMN updated_at DATETIME`); err != nil {
			return err
		}
	}
	return nil
}

func ensureVocabularyColumns(conn *sql.DB) error {
	rows, err := conn.Query(`PRAGMA table_info(vocabulary)`)
	if err != nil {
		return err
	}
	defer rows.Close()

	cols := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		cols[name] = true
	}

	if !cols["pronunciation"] {
		if _, err := conn.Exec(`ALTER TABLE vocabulary ADD COLUMN pronunciation TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !cols["definitions_json"] {
		if _, err := conn.Exec(`ALTER TABLE vocabulary ADD COLUMN definitions_json TEXT NOT NULL DEFAULT '[]'`); err != nil {
			return err
		}
	}
	if !cols["word_date"] {
		if _, err := conn.Exec(`ALTER TABLE vocabulary ADD COLUMN word_date TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !cols["meaning_vi"] {
		if _, err := conn.Exec(`ALTER TABLE vocabulary ADD COLUMN meaning_vi TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	return nil
}

// Seed populates the idioms table with default content when empty.
func Seed(conn *sql.DB) error {
	var count int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM idioms`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	idioms := defaultIdioms()
	tx, err := conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmtIdiom, err := tx.Prepare(`
		INSERT INTO idioms (phrase, meaning_en, meaning_vi, literal_meaning, example_en, example_vi, category, difficulty, origin)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmtIdiom.Close()

	stmtProg, err := tx.Prepare(`
		INSERT INTO user_progress (idiom_id, status, repetitions, ease_factor, interval_days)
		VALUES (?, 'new', 0, 2.5, 0)
	`)
	if err != nil {
		return err
	}
	defer stmtProg.Close()

	for _, item := range idioms {
		res, err := stmtIdiom.Exec(
			item.Phrase,
			item.MeaningEN,
			item.MeaningVI,
			item.LiteralMeaning,
			item.ExampleEN,
			item.ExampleVI,
			item.Category,
			item.Difficulty,
			item.Origin,
		)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		if _, err := stmtProg.Exec(id); err != nil {
			return err
		}
	}

	return tx.Commit()
}
