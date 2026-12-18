package phonetics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const aiPhonicsSystemPrompt = `You are an American English phonetics assistant.
Given a list of unique English words, return ONLY a valid JSON array (no markdown fences, no prose) where each element has:
{"word": "<lowercase word>", "phonetics": ["/<US IPA>/"], "respellings": ["<CLEAR-PHONETIC-RESPELLING>"]}
Rules for respellings:
- Use only plain ASCII letters and hyphens for syllables, UPPERCASE the primary stressed syllable (e.g. "burned" -> "BERND", "midnight" -> "MID-nyte", "schedule" -> "SKEJ-ool", "data" -> "DAY-tuh").
- Include up to 2 common American English variants if a word is commonly pronounced two ways (e.g. "the": ["thuh", "thee"]).
- Never include IPA symbols or parentheses in respellings.`

// ErrInvalidConfig indicates missing/invalid AI provider settings for phonics.
var ErrInvalidConfig = errors.New("invalid provider configuration")

type aiWordEntry struct {
	Word        string   `json:"word"`
	Phonetics   []string `json:"phonetics"`
	Respellings []string `json:"respellings"`
}

func parseAIPhonicsJSON(raw string) ([]aiWordEntry, error) {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)

	start := strings.Index(cleaned, "[")
	end := strings.LastIndex(cleaned, "]")
	if start >= 0 && end > start {
		cleaned = cleaned[start : end+1]
	}

	var entries []aiWordEntry
	if err := json.Unmarshal([]byte(cleaned), &entries); err != nil {
		return nil, fmt.Errorf("parse AI phonics JSON: %w", err)
	}
	return entries, nil
}

// PronounceWithOptions resolves word phonetics via AI when UseAI is enabled and an AI provider is active,
// checking and persisting every requested word in the SQLite word_phonetics table.
func (s *Service) PronounceWithOptions(ctx context.Context, req PronounceRequest) (PronounceResponse, error) {
	if !req.UseAI {
		resp := s.Pronounce(ctx, req.Text)
		resp.Provider = "dictionary"
		return resp, nil
	}

	cfg, preset, err := s.aiDefaults.ResolveContext(ctx, req.ChatConfig)
	if err != nil {
		return PronounceResponse{}, errors.Join(ErrInvalidConfig, err)
	}
	if preset.Kind != "openai_compat" || s.chatRunner == nil {
		resp := s.Pronounce(ctx, req.Text)
		resp.Provider = "dictionary"
		return resp, nil
	}

	rawLines := strings.Split(req.Text, "\n")
	rawTokens := strings.Fields(req.Text)
	missingForAI := make([]string, 0)
	seen := make(map[string]bool)
	ipaMap := make(map[string][]string)
	respellingMap := make(map[string][]string)
	sourceMap := make(map[string]string)
	aiSource := "ai:" + cfg.Provider + "/" + cfg.Model

	for _, tok := range rawTokens {
		clean := strings.ReplaceAll(cleanTokenWord(tok), "’", "'")
		if clean == "" || seen[clean] {
			continue
		}
		seen[clean] = true

		if cached, ok := s.cache.Get(ctx, clean); ok && strings.HasPrefix(cached.Source, "ai:") && cached.Respelling != "" {
			ipaMap[clean] = DedupeStrings(strings.Split(cached.Phonetic, "|"))
			respellingMap[clean] = DedupeStrings(strings.Split(cached.Respelling, "|"))
			sourceMap[clean] = cached.Source
			continue
		}
		missingForAI = append(missingForAI, clean)
	}

	if len(missingForAI) > 0 {
		payloadBytes, _ := json.Marshal(missingForAI)
		reply, err := s.chatRunner(ctx, cfg, aiPhonicsSystemPrompt, "Words: "+string(payloadBytes))
		if err != nil {
			return PronounceResponse{}, err
		}
		entries, err := parseAIPhonicsJSON(reply)
		if err != nil {
			return PronounceResponse{}, err
		}
		for _, entry := range entries {
			key := strings.ToLower(strings.TrimSpace(entry.Word))
			if key == "" {
				continue
			}
			ipas := DedupeStrings(entry.Phonetics)
			resps := DedupeStrings(entry.Respellings)
			if len(resps) == 0 && len(ipas) > 0 {
				resps = buildRespellings(ipas, key)
			}
			if len(ipas) > 0 {
				ipaMap[key] = ipas
			}
			if len(resps) > 0 {
				respellingMap[key] = resps
			}
			if len(ipas) > 0 || len(resps) > 0 {
				sourceMap[key] = aiSource
				s.cache.Put(ctx, key, CachedEntry{
					Phonetic:   strings.Join(ipas, "|"),
					Respelling: strings.Join(resps, "|"),
					Source:     aiSource,
				})
			}
		}
	}

	buildWord := func(tok string) WordPronunciation {
		clean := strings.ReplaceAll(cleanTokenWord(tok), "’", "'")
		if clean == "" {
			return WordPronunciation{Word: tok}
		}
		ipas := ipaMap[clean]
		resps := respellingMap[clean]
		src := sourceMap[clean]
		if len(resps) == 0 && len(ipas) > 0 {
			resps = buildRespellings(ipas, clean)
		}
		if len(resps) == 0 {
			if cached, ok := s.cache.Get(ctx, clean); ok {
				ipas = DedupeStrings(strings.Split(cached.Phonetic, "|"))
				resps = DedupeStrings(strings.Split(cached.Respelling, "|"))
				src = cached.Source
			} else if list, ok := commonPhonetics[clean]; ok {
				ipas = list
				resps = buildRespellings(list, clean)
				src = "builtin"
				s.cache.Put(ctx, clean, CachedEntry{
					Phonetic:   strings.Join(ipas, "|"),
					Respelling: strings.Join(resps, "|"),
					Source:     "builtin",
				})
			}
		}

		primaryIPA := ""
		if len(ipas) > 0 {
			primaryIPA = ipas[0]
		}
		primaryResp := ""
		if len(resps) > 0 {
			primaryResp = resps[0]
		}
		return WordPronunciation{
			Word:        tok,
			CleanWord:   clean,
			Phonetic:    primaryIPA,
			Phonetics:   ipas,
			Respelling:  primaryResp,
			Respellings: resps,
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

	return PronounceResponse{
		Words:    result,
		Lines:    linesOut,
		Provider: cfg.Provider,
		Model:    cfg.Model,
	}, nil
}
