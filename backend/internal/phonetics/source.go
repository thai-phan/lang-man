package phonetics

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Fetcher resolves IPA phonetics for a word from an external source.
type Fetcher func(ctx context.Context, word string) []string

// FreeDictionaryFetcher looks up phonetics from dictionaryapi.dev, preferring US audio variants.
func FreeDictionaryFetcher(ctx context.Context, word string) []string {
	lookup := strings.Split(word, "'")[0]
	if lookup == "" {
		return nil
	}
	endpoint := "https://api.dictionaryapi.dev/api/v2/entries/en/" + url.PathEscape(lookup)
	reqCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			resp.Body.Close()
		}
		return nil
	}
	defer resp.Body.Close()

	var entries []struct {
		Phonetic  string `json:"phonetic"`
		Phonetics []struct {
			Text  string `json:"text"`
			Audio string `json:"audio"`
		} `json:"phonetics"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&entries); err != nil || len(entries) == 0 {
		return nil
	}

	var usList, otherList []string
	for _, entry := range entries {
		for _, ph := range entry.Phonetics {
			if ph.Text == "" {
				continue
			}
			if strings.Contains(ph.Audio, "-us") {
				usList = append(usList, ph.Text)
			} else {
				otherList = append(otherList, ph.Text)
			}
		}
		if entry.Phonetic != "" {
			otherList = append(otherList, entry.Phonetic)
		}
	}

	combined := append(usList, otherList...)
	return DedupeStrings(combined)
}
