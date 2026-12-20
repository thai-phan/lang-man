package vocabulary

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"lang-man/internal/httpx"
)

// Handler exposes vocabulary endpoints.
type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/vocabulary", h.handleList)
	mux.HandleFunc("GET /api/vocabulary/chapters", h.handleChapters)
	mux.HandleFunc("GET /api/vocabulary/pos", h.handlePos)
	mux.HandleFunc("GET /api/vocabulary/stats", h.handleStats)
	mux.HandleFunc("GET /api/vocabulary/{word}", h.handleGet)
}

func (h *Handler) handleList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	search := strings.TrimSpace(q.Get("q"))
	chapter := strings.TrimSpace(q.Get("chapter"))
	source := strings.TrimSpace(q.Get("source"))
	pos := strings.TrimSpace(q.Get("pos"))

	limit := 100
	if raw := q.Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	offset := 0
	if raw := q.Get("offset"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	resp, err := h.repo.List(r.Context(), search, chapter, source, pos, limit, offset)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to load vocabulary")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) handleGet(w http.ResponseWriter, r *http.Request) {
	word := strings.TrimSpace(r.PathValue("word"))
	if word == "" {
		httpx.WriteError(w, http.StatusBadRequest, "word is required")
		return
	}
	item, err := h.repo.GetByWord(r.Context(), word)
	if errors.Is(err, ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "word not found")
		return
	}
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to load word")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, item)
}

func (h *Handler) handleChapters(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.Chapters(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to load chapters")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, items)
}

func (h *Handler) handlePos(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.PosCounts(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to load parts of speech")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, items)
}

func (h *Handler) handleStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.repo.Stats(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to load vocabulary stats")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, stats)
}
