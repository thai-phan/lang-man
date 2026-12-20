package phonetics

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"lang-man/internal/httpx"
)

// Handler exposes POST /api/pronounce.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/pronounce", h.handlePronounce)
	mux.HandleFunc("GET /api/phonetics", h.handleList)
	mux.HandleFunc("GET /api/dictionary/sample", h.handleDictionarySample)
	mux.HandleFunc("DELETE /api/phonetics/{word}", h.handleDelete)
}

func (h *Handler) handlePronounce(w http.ResponseWriter, r *http.Request) {
	var req PronounceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	text := strings.TrimSpace(req.Text)
	if text == "" {
		httpx.WriteJSON(w, http.StatusOK, PronounceResponse{
			Words: []WordPronunciation{},
			Lines: []PronounceLine{},
		})
		return
	}
	if len(text) > 5000 {
		httpx.WriteError(w, http.StatusBadRequest, "text is too long (max 5000 characters)")
		return
	}

	resp, err := h.svc.PronounceWithOptions(r.Context(), req)
	if errors.Is(err, ErrInvalidConfig) {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		httpx.WriteError(w, http.StatusBadGateway, fmt.Sprintf("phonetics failed: %v", err))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) handleList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Has("page") || q.Has("page_size") {
		page, _ := strconv.Atoi(q.Get("page"))
		pageSize, _ := strconv.Atoi(q.Get("page_size"))
		res, err := h.svc.ListSavedWordsPage(r.Context(), q.Get("q"), q.Get("source"), page, pageSize)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "failed to load saved words")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, res)
		return
	}

	items, err := h.svc.ListSavedWords(r.Context(), q.Get("q"), q.Get("source"))
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to load saved words")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, items)
}

func (h *Handler) handleDelete(w http.ResponseWriter, r *http.Request) {
	word := strings.TrimSpace(r.PathValue("word"))
	if word == "" {
		httpx.WriteError(w, http.StatusBadRequest, "word is required")
		return
	}
	if err := h.svc.DeleteSavedWord(r.Context(), word); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "failed to delete saved word")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"deleted": word})
}

func (h *Handler) handleDictionarySample(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	count, _ := strconv.Atoi(q.Get("count"))
	if count <= 0 {
		count = 10
	}
	offset, _ := strconv.Atoi(q.Get("offset"))
	entries, err := SampleStarDictEntries(q.Get("q"), offset, count)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, entries)
}
