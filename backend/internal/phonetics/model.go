package phonetics

import "lang-man/internal/ai"

type WordPronunciation struct {
	Word        string   `json:"word"`
	CleanWord   string   `json:"clean_word"`
	Phonetic    string   `json:"phonetic"`
	Phonetics   []string `json:"phonetics"`
	Respelling  string   `json:"respelling"`
	Respellings []string `json:"respellings"`
	Source      string   `json:"source,omitempty"`
}

type PronounceLine struct {
	Line  string              `json:"line"`
	Words []WordPronunciation `json:"words"`
}

type PronounceResponse struct {
	Words    []WordPronunciation `json:"words"`
	Lines    []PronounceLine     `json:"lines"`
	Provider string              `json:"provider,omitempty"`
	Model    string              `json:"model,omitempty"`
}

type PronounceRequest struct {
	Text  string `json:"text"`
	UseAI bool   `json:"use_ai,omitempty"`
	ai.ChatConfig
}

type SavedWord struct {
	Word        string   `json:"word"`
	Phonetic    string   `json:"phonetic"`
	Phonetics   []string `json:"phonetics"`
	Respelling  string   `json:"respelling"`
	Respellings []string `json:"respellings"`
	Source      string   `json:"source"`
	UpdatedAt   string   `json:"updated_at"`
}

// SavedWordsPage represents a paginated response from GET /api/phonetics.
type SavedWordsPage struct {
	Items      []SavedWord `json:"items"`
	Total      int         `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
	Sources    []string    `json:"sources"`
}
