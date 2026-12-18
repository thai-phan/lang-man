package translate

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// MyMemoryTranslator translates English text via the public MyMemory API.
func MyMemoryTranslator(ctx context.Context, text string) (string, error) {
	lines := strings.Split(text, "\n")
	translatedLines := make([]string, 0, len(lines))
	client := &http.Client{Timeout: 10 * time.Second}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			translatedLines = append(translatedLines, "")
			continue
		}

		chunks := splitIntoChunks(trimmed, 420)
		translatedParts := make([]string, 0, len(chunks))
		for _, chunk := range chunks {
			part, err := translateChunkMyMemory(ctx, client, chunk)
			if err != nil {
				return "", err
			}
			translatedParts = append(translatedParts, part)
		}
		translatedLines = append(translatedLines, strings.Join(translatedParts, " "))
	}

	return strings.Join(translatedLines, "\n"), nil
}

func translateChunkMyMemory(ctx context.Context, client *http.Client, chunk string) (string, error) {
	endpoint := "https://api.mymemory.translated.net/get?q=" + url.QueryEscape(chunk) + "&langpair=en|vi"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", err
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("upstream status %d", resp.StatusCode)
	}

	var payload struct {
		ResponseStatus int `json:"responseStatus"`
		ResponseData   struct {
			TranslatedText string `json:"translatedText"`
		} `json:"responseData"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", err
	}
	if payload.ResponseStatus != 200 {
		return "", fmt.Errorf("translation status %d", payload.ResponseStatus)
	}
	return payload.ResponseData.TranslatedText, nil
}

func splitIntoChunks(text string, maxLen int) []string {
	if len(text) <= maxLen {
		return []string{text}
	}
	words := strings.Fields(text)
	var chunks []string
	var cur strings.Builder
	for _, w := range words {
		if cur.Len() > 0 && cur.Len()+1+len(w) > maxLen {
			chunks = append(chunks, cur.String())
			cur.Reset()
		}
		if cur.Len() > 0 {
			cur.WriteByte(' ')
		}
		cur.WriteString(w)
	}
	if cur.Len() > 0 {
		chunks = append(chunks, cur.String())
	}
	return chunks
}
