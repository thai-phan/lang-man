package phonetics

import (
	"context"
	"database/sql"
	"strings"
	"sync"
	"unicode"

	"lang-man/internal/ai"
)

// CachedEntry represents a persisted word phonics record in SQLite.
type CachedEntry struct {
	Phonetic   string
	Respelling string
	Source     string
}

// Cache stores previously looked-up phonetics.
type Cache interface {
	Get(ctx context.Context, word string) (CachedEntry, bool)
	Put(ctx context.Context, word string, entry CachedEntry)
	List(ctx context.Context, search, source string) ([]SavedWord, error)
	ListPage(ctx context.Context, search, source string, page, pageSize int) (SavedWordsPage, error)
	Delete(ctx context.Context, word string) error
}

type sqliteCache struct {
	db *sql.DB
}

func NewSQLiteCache(db *sql.DB) Cache {
	return &sqliteCache{db: db}
}

func (c *sqliteCache) Get(ctx context.Context, word string) (CachedEntry, bool) {
	var entry CachedEntry
	err := c.db.QueryRowContext(
		ctx,
		`SELECT phonetic, respelling, source FROM word_phonetics WHERE word = ?`,
		word,
	).Scan(&entry.Phonetic, &entry.Respelling, &entry.Source)
	if err != nil || (entry.Phonetic == "" && entry.Respelling == "") {
		return CachedEntry{}, false
	}
	return entry, true
}

func (c *sqliteCache) Put(ctx context.Context, word string, entry CachedEntry) {
	if strings.HasPrefix(entry.Source, "ai:") {
		_, _ = c.db.ExecContext(
			ctx,
			`INSERT INTO word_phonetics (word, phonetic, respelling, source, updated_at)
			 VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)
			 ON CONFLICT(word) DO UPDATE SET
			   phonetic = CASE WHEN excluded.phonetic != '' THEN excluded.phonetic ELSE word_phonetics.phonetic END,
			   respelling = CASE WHEN excluded.respelling != '' THEN excluded.respelling ELSE word_phonetics.respelling END,
			   source = excluded.source,
			   updated_at = CURRENT_TIMESTAMP`,
			word,
			entry.Phonetic,
			entry.Respelling,
			entry.Source,
		)
		return
	}

	_, _ = c.db.ExecContext(
		ctx,
		`INSERT INTO word_phonetics (word, phonetic, respelling, source, updated_at)
		 VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)
		 ON CONFLICT(word) DO UPDATE SET
		   respelling = CASE WHEN word_phonetics.respelling = '' THEN excluded.respelling ELSE word_phonetics.respelling END,
		   updated_at = CURRENT_TIMESTAMP`,
		word,
		entry.Phonetic,
		entry.Respelling,
		entry.Source,
	)
}

func (c *sqliteCache) List(ctx context.Context, search, source string) ([]SavedWord, error) {
	var clauses []string
	var args []any

	if q := strings.TrimSpace(search); q != "" {
		like := "%" + q + "%"
		clauses = append(clauses, "(word LIKE ? OR phonetic LIKE ? OR respelling LIKE ?)")
		args = append(args, like, like, like)
	}
	if src := strings.TrimSpace(source); src != "" && src != "All" {
		clauses = append(clauses, "source = ?")
		args = append(args, src)
	}

	query := `SELECT word, phonetic, respelling, source, COALESCE(CAST(updated_at AS TEXT), '') FROM word_phonetics`
	if len(clauses) > 0 {
		query += " WHERE " + strings.Join(clauses, " AND ")
	}
	query += " ORDER BY updated_at DESC, word ASC"

	rows, err := c.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]SavedWord, 0)
	for rows.Next() {
		var item SavedWord
		if err := rows.Scan(&item.Word, &item.Phonetic, &item.Respelling, &item.Source, &item.UpdatedAt); err != nil {
			return nil, err
		}
		item.Phonetics = DedupeStrings(strings.Split(item.Phonetic, "|"))
		item.Respellings = DedupeStrings(strings.Split(item.Respelling, "|"))
		if len(item.Respellings) == 0 && len(item.Phonetics) > 0 {
			item.Respellings = buildRespellings(item.Phonetics, item.Word)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (c *sqliteCache) ListPage(ctx context.Context, search, source string, page, pageSize int) (SavedWordsPage, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 25
	}
	if pageSize > 200 {
		pageSize = 200
	}

	var clauses []string
	var args []any

	if q := strings.TrimSpace(search); q != "" {
		like := "%" + q + "%"
		clauses = append(clauses, "(word LIKE ? OR phonetic LIKE ? OR respelling LIKE ?)")
		args = append(args, like, like, like)
	}
	if src := strings.TrimSpace(source); src != "" && src != "All" {
		clauses = append(clauses, "source = ?")
		args = append(args, src)
	}

	where := ""
	if len(clauses) > 0 {
		where = " WHERE " + strings.Join(clauses, " AND ")
	}

	var total int
	if err := c.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM word_phonetics`+where, args...).Scan(&total); err != nil {
		return SavedWordsPage{}, err
	}

	totalPages := 1
	if total > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	if page > totalPages {
		page = totalPages
	}
	offset := (page - 1) * pageSize

	query := `SELECT word, phonetic, respelling, source, COALESCE(CAST(updated_at AS TEXT), '') FROM word_phonetics` +
		where + ` ORDER BY updated_at DESC, word ASC LIMIT ? OFFSET ?`
	pageArgs := append(append([]any{}, args...), pageSize, offset)

	rows, err := c.db.QueryContext(ctx, query, pageArgs...)
	if err != nil {
		return SavedWordsPage{}, err
	}
	defer rows.Close()

	items := make([]SavedWord, 0)
	for rows.Next() {
		var item SavedWord
		if err := rows.Scan(&item.Word, &item.Phonetic, &item.Respelling, &item.Source, &item.UpdatedAt); err != nil {
			return SavedWordsPage{}, err
		}
		item.Phonetics = DedupeStrings(strings.Split(item.Phonetic, "|"))
		item.Respellings = DedupeStrings(strings.Split(item.Respelling, "|"))
		if len(item.Respellings) == 0 && len(item.Phonetics) > 0 {
			item.Respellings = buildRespellings(item.Phonetics, item.Word)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return SavedWordsPage{}, err
	}

	srcRows, err := c.db.QueryContext(ctx, `SELECT DISTINCT source FROM word_phonetics WHERE source != '' ORDER BY source ASC`)
	if err != nil {
		return SavedWordsPage{}, err
	}
	defer srcRows.Close()

	sources := make([]string, 0)
	for srcRows.Next() {
		var s string
		if err := srcRows.Scan(&s); err != nil {
			return SavedWordsPage{}, err
		}
		sources = append(sources, s)
	}
	if err := srcRows.Err(); err != nil {
		return SavedWordsPage{}, err
	}

	return SavedWordsPage{
		Items:      items,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
		Sources:    sources,
	}, nil
}

func (c *sqliteCache) Delete(ctx context.Context, word string) error {
	_, err := c.db.ExecContext(ctx, `DELETE FROM word_phonetics WHERE word = ?`, strings.ToLower(strings.TrimSpace(word)))
	return err
}

// ListSavedWords returns persisted words from SQLite filtered by optional query/source.
func (s *Service) ListSavedWords(ctx context.Context, search, source string) ([]SavedWord, error) {
	return s.cache.List(ctx, search, source)
}

// ListSavedWordsPage returns a paginated slice of persisted words from SQLite.
func (s *Service) ListSavedWordsPage(ctx context.Context, search, source string, page, pageSize int) (SavedWordsPage, error) {
	return s.cache.ListPage(ctx, search, source, page, pageSize)
}

// DeleteSavedWord removes a word from the word_phonetics cache.
func (s *Service) DeleteSavedWord(ctx context.Context, word string) error {
	return s.cache.Delete(ctx, word)
}

// Service resolves word pronunciations using common words, cache and fetcher.
type Service struct {
	cache      Cache
	fetcher    Fetcher
	aiDefaults ai.ServerDefaults
	chatRunner ai.ChatRunner
}

func NewService(cache Cache, fetcher Fetcher) *Service {
	return &Service{
		cache:      cache,
		fetcher:    fetcher,
		chatRunner: ai.CallChatCompletions,
	}
}

// WithAI attaches AI provider defaults and chat runner for AI-assisted phonics.
func (s *Service) WithAI(defaults ai.ServerDefaults, runner ai.ChatRunner) *Service {
	s.aiDefaults = defaults
	if runner != nil {
		s.chatRunner = runner
	}
	return s
}

func cleanTokenWord(raw string) string {
	return strings.TrimFunc(strings.ToLower(raw), func(r rune) bool {
		return !unicode.IsLetter(r) && r != '\'' && r != '’'
	})
}

// DedupeStrings removes empty and duplicate entries while preserving order.
func DedupeStrings(items []string) []string {
	seen := make(map[string]bool, len(items))
	out := make([]string, 0, len(items))
	for _, s := range items {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func buildRespellings(ipas []string, clean string) []string {
	out := make([]string, 0, len(ipas))
	for _, ipa := range ipas {
		out = append(out, IPAToRespelling(ipa, clean))
	}
	return DedupeStrings(out)
}

// Pronounce analyzes text word by word and line by line, persisting every requested word into SQLite.
func (s *Service) Pronounce(ctx context.Context, text string) PronounceResponse {
	rawLines := strings.Split(text, "\n")
	rawTokens := strings.Fields(text)
	uniqueMissing := make([]string, 0)
	seen := make(map[string]bool)
	phoneticMap := make(map[string][]string)
	respellingMap := make(map[string][]string)
	sourceMap := make(map[string]string)

	for _, tok := range rawTokens {
		clean := strings.ReplaceAll(cleanTokenWord(tok), "’", "'")
		if clean == "" || seen[clean] {
			continue
		}
		seen[clean] = true

		if cached, ok := s.cache.Get(ctx, clean); ok {
			ipas := DedupeStrings(strings.Split(cached.Phonetic, "|"))
			resps := DedupeStrings(strings.Split(cached.Respelling, "|"))
			src := cached.Source
			if src == "" {
				src = "dictionaryapi.dev"
			}
			if len(resps) == 0 && len(ipas) > 0 {
				resps = buildRespellings(ipas, clean)
				s.cache.Put(ctx, clean, CachedEntry{
					Phonetic:   strings.Join(ipas, "|"),
					Respelling: strings.Join(resps, "|"),
					Source:     src,
				})
			}
			phoneticMap[clean] = ipas
			respellingMap[clean] = resps
			sourceMap[clean] = src
			continue
		}

		if list, ok := commonPhonetics[clean]; ok {
			resps := buildRespellings(list, clean)
			phoneticMap[clean] = list
			respellingMap[clean] = resps
			sourceMap[clean] = "builtin"
			s.cache.Put(ctx, clean, CachedEntry{
				Phonetic:   strings.Join(list, "|"),
				Respelling: strings.Join(resps, "|"),
				Source:     "builtin",
			})
			continue
		}

		uniqueMissing = append(uniqueMissing, clean)
	}

	if len(uniqueMissing) > 0 {
		var mu sync.Mutex
		var wg sync.WaitGroup
		sem := make(chan struct{}, 6)

		for _, word := range uniqueMissing {
			wg.Add(1)
			go func(wStr string) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				list := DedupeStrings(s.fetcher(ctx, wStr))
				source := "dictionaryapi.dev"
				if len(list) == 0 {
					list = []string{"/" + wStr + "/"}
					source = "fallback"
				}
				resps := buildRespellings(list, wStr)

				mu.Lock()
				phoneticMap[wStr] = list
				respellingMap[wStr] = resps
				sourceMap[wStr] = source
				mu.Unlock()

				s.cache.Put(ctx, wStr, CachedEntry{
					Phonetic:   strings.Join(list, "|"),
					Respelling: strings.Join(resps, "|"),
					Source:     source,
				})
			}(word)
		}
		wg.Wait()
	}

	buildWord := func(tok string) WordPronunciation {
		clean := strings.ReplaceAll(cleanTokenWord(tok), "’", "'")
		var phonetics, respellings []string
		primaryIPA := ""
		primaryRespelling := ""
		src := ""

		if clean != "" {
			phonetics = phoneticMap[clean]
			respellings = respellingMap[clean]
			src = sourceMap[clean]
			if len(respellings) == 0 && len(phonetics) > 0 {
				respellings = buildRespellings(phonetics, clean)
			}
			if len(phonetics) > 0 {
				primaryIPA = phonetics[0]
			}
			if len(respellings) > 0 {
				primaryRespelling = respellings[0]
			}
		}

		return WordPronunciation{
			Word:        tok,
			CleanWord:   clean,
			Phonetic:    primaryIPA,
			Phonetics:   phonetics,
			Respelling:  primaryRespelling,
			Respellings: respellings,
			Source:      src,
		}
	}

	result := make([]WordPronunciation, 0, len(rawTokens))
	for _, tok := range rawTokens {
		result = append(result, buildWord(tok))
	}

	linesOut := make([]PronounceLine, 0, len(rawLines))
	for _, rawLine := range rawLines {
		trimmedLine := strings.TrimSpace(rawLine)
		if trimmedLine == "" {
			continue
		}
		lineTokens := strings.Fields(trimmedLine)
		lineWords := make([]WordPronunciation, 0, len(lineTokens))
		for _, tok := range lineTokens {
			lineWords = append(lineWords, buildWord(tok))
		}
		linesOut = append(linesOut, PronounceLine{
			Line:  trimmedLine,
			Words: lineWords,
		})
	}

	return PronounceResponse{Words: result, Lines: linesOut}
}
