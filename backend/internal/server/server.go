package server

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"

	"lang-man/internal/ai"
	"lang-man/internal/httpx"
	"lang-man/internal/idiom"
	"lang-man/internal/phonetics"
	"lang-man/internal/quiz"
	"lang-man/internal/translate"
	"lang-man/internal/vocabulary"
)

// Options allows overriding external dependencies (useful in tests).
type Options struct {
	Translator translate.Translator
	PhoneticFn phonetics.Fetcher
	ChatRunner ai.ChatRunner
	AIDefaults ai.ServerDefaults
	KeysFile   string
	StaticDir  string
}

// New builds the HTTP handler with all feature modules registered.
func New(conn *sql.DB, opts Options) http.Handler {
	if opts.Translator == nil {
		opts.Translator = translate.MyMemoryTranslator
	}
	if opts.PhoneticFn == nil {
		opts.PhoneticFn = phonetics.FreeDictionaryFetcher
	}
	if opts.ChatRunner == nil {
		opts.ChatRunner = ai.CallChatCompletions
	}
	if opts.AIDefaults.KeyStore == nil {
		keysFile := opts.KeysFile
		if keysFile == "" {
			keysFile = "config.local.json"
		}
		modelConfigStore := ai.NewFileKeyStore(keysFile)
		keyStore := ai.NewSQLiteKeyStore(conn, modelConfigStore)
		if err := keyStore.MigrateLegacyKeys(context.Background(), modelConfigStore); err != nil {
			log.Printf("failed to migrate AI keys to sqlite: %v", err)
		}
		opts.AIDefaults.KeyStore = keyStore
	}
	if opts.AIDefaults.CatalogStore == nil && conn != nil {
		catStore := ai.NewSQLiteCatalogStore(conn)
		if err := catStore.SyncDefaults(context.Background(), ai.LoadCatalog(opts.AIDefaults.ProvidersFile)); err != nil {
			log.Printf("failed to sync AI catalog to sqlite: %v", err)
		}
		opts.AIDefaults.CatalogStore = catStore
	}

	idiomSvc := idiom.NewService(idiom.NewRepository(conn))
	translateSvc := translate.NewService(opts.Translator, idiomSvc.DetectInText).
		WithAI(opts.AIDefaults, opts.ChatRunner)
	phoneticSvc := phonetics.NewService(phonetics.NewSQLiteCache(conn), opts.PhoneticFn).
		WithAI(opts.AIDefaults, opts.ChatRunner)
	quizSvc := quiz.NewService(idiomSvc.QuizPool)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		if err := conn.PingContext(r.Context()); err != nil {
			httpx.WriteError(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	ai.NewHandler(opts.AIDefaults).RegisterRoutes(mux)
	idiom.NewHandler(idiomSvc).RegisterRoutes(mux)
	translate.NewHandler(translateSvc).RegisterRoutes(mux)
	phonetics.NewHandler(phoneticSvc).RegisterRoutes(mux)
	quiz.NewHandler(quizSvc).RegisterRoutes(mux)
	vocabulary.NewHandler(vocabulary.NewRepository(conn)).RegisterRoutes(mux)

	if opts.StaticDir != "" {
		if info, err := os.Stat(opts.StaticDir); err == nil && info.IsDir() {
			mux.Handle("/", http.FileServer(http.Dir(opts.StaticDir)))
		} else {
			log.Printf("static dir %s not found, serving API only", opts.StaticDir)
		}
	}

	return httpx.CORSMiddleware(mux)
}
