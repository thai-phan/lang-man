package phonetics

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"html"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// StarDictEntry represents a full parsed entry from Merriam-Webster 11th Ed. StarDict.
type StarDictEntry struct {
	Word          string   `json:"word"`
	Pronunciation string   `json:"pronunciation"`
	Respelling    string   `json:"respelling"`
	PartOfSpeech  string   `json:"part_of_speech"`
	Etymology     string   `json:"etymology"`
	Date          string   `json:"date"`
	Definitions   []string `json:"definitions"`
	RawEntry      string   `json:"raw_entry"`
}

var (
	rePron        = regexp.MustCompile(`<co>\\([^\\]+)\\</co>`)
	rePOS         = regexp.MustCompile(`<i><c><co>([^<]+)</co></c></i>`)
	reEtym        = regexp.MustCompile(`<b>Etymology:</b>\s*(.*?)</co>`)
	reDate        = regexp.MustCompile(`<b>Date:</b>\s*([^<]+)</co>`)
	reDtrn        = regexp.MustCompile(`<dtrn>\s*(.*?)</dtrn>`)
	reXMLTag      = regexp.MustCompile(`<[^>]+>`)
	reMultiSpace  = regexp.MustCompile(`\s+`)
)

func stripTags(s string) string {
	clean := reXMLTag.ReplaceAllString(s, "")
	clean = html.UnescapeString(clean)
	clean = reMultiSpace.ReplaceAllString(clean, " ")
	return strings.TrimSpace(clean)
}

func findStarDictBase() (string, error) {
	rel := filepath.Join("data-source", "stardict-Merriam-Webster_s_Collegiate_11th_Ed-2.4.2", "Merriam-Webster_s_Collegiate_11th_Ed")
	candidates := []string{
		rel,
		filepath.Join("..", rel),
		filepath.Join("..", "..", rel),
	}
	for _, c := range candidates {
		if _, err := os.Stat(c + ".idx"); err == nil {
			return c, nil
		}
	}
	return "", errors.New("StarDict Merriam-Webster files not found in data-source/")
}

func parseStarDictEntry(word, raw string) StarDictEntry {
	out := StarDictEntry{
		Word:     word,
		RawEntry: raw,
	}
	if m := rePron.FindStringSubmatch(raw); len(m) > 1 {
		out.Pronunciation = stripTags(m[1])
		first := strings.Split(out.Pronunciation, ",")[0]
		out.Respelling = IPAToRespelling("/"+strings.TrimSpace(first)+"/", word)
	}
	if m := rePOS.FindStringSubmatch(raw); len(m) > 1 {
		out.PartOfSpeech = stripTags(m[1])
	}
	if m := reEtym.FindStringSubmatch(raw); len(m) > 1 {
		out.Etymology = stripTags(m[1])
	}
	if m := reDate.FindStringSubmatch(raw); len(m) > 1 {
		out.Date = stripTags(m[1])
	}
	seenDef := make(map[string]bool)
	for _, m := range reDtrn.FindAllStringSubmatch(raw, 10) {
		if len(m) > 1 {
			d := strings.TrimPrefix(stripTags(m[1]), ":")
			d = strings.TrimSpace(d)
			if d != "" && !seenDef[d] {
				seenDef[d] = true
				out.Definitions = append(out.Definitions, d)
			}
		}
	}
	if out.Definitions == nil {
		out.Definitions = []string{}
	}
	return out
}

// SampleStarDictEntries reads count entries (or searches by query) from Merriam-Webster StarDict.
func SampleStarDictEntries(query string, offset, count int) ([]StarDictEntry, error) {
	if count <= 0 || count > 200 {
		count = 100
	}
	if offset < 0 {
		offset = 0
	}

	base, err := findStarDictBase()
	if err != nil {
		return nil, err
	}

	idxBytes, err := os.ReadFile(base + ".idx")
	if err != nil {
		return nil, err
	}

	dzFile, err := os.Open(base + ".dict.dz")
	if err != nil {
		return nil, err
	}
	defer dzFile.Close()

	gz, err := gzip.NewReader(dzFile)
	if err != nil {
		return nil, err
	}
	defer gz.Close()

	dictBytes, err := io.ReadAll(gz)
	if err != nil {
		return nil, err
	}

	q := strings.ToLower(strings.TrimSpace(query))
	results := make([]StarDictEntry, 0, count)
	matched := 0
	pos := 0

	for pos < len(idxBytes) && len(results) < count {
		nulRel := bytes.IndexByte(idxBytes[pos:], 0)
		if nulRel < 0 {
			break
		}
		nul := pos + nulRel
		if nul+9 > len(idxBytes) {
			break
		}
		word := string(idxBytes[pos:nul])
		entryOffset := int(binary.BigEndian.Uint32(idxBytes[nul+1 : nul+5]))
		entrySize := int(binary.BigEndian.Uint32(idxBytes[nul+5 : nul+9]))
		pos = nul + 9

		if q != "" && !strings.Contains(strings.ToLower(word), q) {
			continue
		}
		if entryOffset < 0 || entryOffset+entrySize > len(dictBytes) {
			continue
		}

		raw := string(dictBytes[entryOffset : entryOffset+entrySize])
		if !rePron.MatchString(raw) && q == "" {
			continue
		}

		if matched < offset {
			matched++
			continue
		}
		matched++
		results = append(results, parseStarDictEntry(word, raw))
	}

	return results, nil
}
