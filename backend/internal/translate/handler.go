package translate

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"lang-man/internal/httpx"
	"lang-man/internal/idiom"
)

// Handler exposes POST /api/translate.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/translate", h.handleTranslate)
}

func (h *Handler) handleTranslate(w http.ResponseWriter, r *http.Request) {
	var req TranslateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	text := strings.TrimSpace(req.Text)
	if text == "" {
		httpx.WriteJSON(w, http.StatusOK, TranslateResponse{
			SourceText:     "",
			TranslatedText: "",
			DetectedIdioms: []idiom.IdiomWithProgress{},
		})
		return
	}
	if len(text) > 5000 {
		httpx.WriteError(w, http.StatusBadRequest, "text is too long (max 5000 characters)")
		return
	}

	req.Text = text
	resp, err := h.svc.TranslateWithOptions(r.Context(), req)
	if errors.Is(err, ErrInvalidConfig) {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		httpx.WriteError(w, http.StatusBadGateway, fmt.Sprintf("translation failed: %v", err))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}
