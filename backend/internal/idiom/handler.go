package idiom

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"

	"lang-man/internal/httpx"
)

// Handler exposes idiom HTTP endpoints.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats", h.handleStats)
	mux.HandleFunc("GET /api/idioms", h.handleList)
	mux.HandleFunc("POST /api/idioms", h.handleCreate)
	mux.HandleFunc("POST /api/idioms/{id}/favorite", h.handleToggleFavorite)
	mux.HandleFunc("POST /api/idioms/{id}/review", h.handleReview)
}

func (h *Handler) handleStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.svc.Stats(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to load stats")
		return
	}
	stats.AccuracyRate = math.Round(stats.AccuracyRate*10) / 10
	httpx.WriteJSON(w, http.StatusOK, stats)
}

func (h *Handler) handleList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filters := Filters{
		Category:   strings.TrimSpace(q.Get("category")),
		Difficulty: strings.TrimSpace(q.Get("difficulty")),
		Status:     strings.TrimSpace(q.Get("status")),
		Search:     strings.TrimSpace(q.Get("q")),
		Favorite:   q.Get("favorite") == "true",
		Due:        q.Get("due") == "true",
	}
	items, err := h.svc.List(r.Context(), filters)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to query idioms")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, items)
}

func (h *Handler) handleCreate(w http.ResponseWriter, r *http.Request) {
	var req CreateIdiomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if strings.TrimSpace(req.Phrase) == "" ||
		strings.TrimSpace(req.MeaningEN) == "" ||
		strings.TrimSpace(req.MeaningVI) == "" ||
		strings.TrimSpace(req.ExampleEN) == "" {
		httpx.WriteError(w, http.StatusBadRequest, "phrase, meaning_en, meaning_vi, and example_en are required")
		return
	}
	item, err := h.svc.Create(r.Context(), req)
	if errors.Is(err, ErrDuplicate) {
		httpx.WriteError(w, http.StatusConflict, "this idiom already exists")
		return
	}
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to create idiom")
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, item)
}

func parseID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

func (h *Handler) handleToggleFavorite(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid idiom id")
		return
	}
	item, err := h.svc.ToggleFavorite(r.Context(), id)
	if errors.Is(err, ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "idiom not found")
		return
	}
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to toggle favorite")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, item)
}

func (h *Handler) handleReview(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid idiom id")
		return
	}
	var req ReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	item, err := h.svc.Review(r.Context(), id, req.Quality)
	if errors.Is(err, ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "idiom not found")
		return
	}
	if errors.Is(err, ErrInvalidQuality) {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to update progress")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, item)
}
