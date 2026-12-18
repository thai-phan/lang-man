package quiz

import (
	"errors"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"lang-man/internal/httpx"
)

// Handler exposes GET /api/quiz.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/quiz", h.handleQuiz)
}

func (h *Handler) handleQuiz(w http.ResponseWriter, r *http.Request) {
	count := 10
	if raw := r.URL.Query().Get("count"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && parsed <= 30 {
			count = parsed
		}
	}
	category := strings.TrimSpace(r.URL.Query().Get("category"))

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	questions, err := h.svc.Generate(r.Context(), category, count, rng)
	if errors.Is(err, ErrNotEnoughIdioms) {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to generate quiz")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, questions)
}
